//go:build integration

package resolver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go/dnsrr"
)

// additionalServer returns the server that serves
// testdata/zones/rfc6742.test.zone and whether it does RFC 6742 additional
// section processing. ILNP_DNS_ADDITIONAL is "rfc6742" for a server that
// does and "none" for one that adds nothing.
func additionalServer(t *testing.T) (addr string, rfc6742 bool) {
	t.Helper()
	addr = os.Getenv("ILNP_DNS_ADDITIONAL_ADDR")
	if addr == "" {
		t.Skip("ILNP_DNS_ADDITIONAL_ADDR not set; run via nix build path:.#checks.<system>.test-pdns-ilnp")
	}
	switch mode := os.Getenv("ILNP_DNS_ADDITIONAL"); mode {
	case "rfc6742":
		return addr, true
	case "none":
		return addr, false
	default:
		t.Fatalf("ILNP_DNS_ADDITIONAL = %q, expected rfc6742 or none", mode)
		return "", false
	}
}

// reply is what a raw query returned. additional lists every record of the
// additional section but OPT, sorted, as "owner TYPE rdata". The rdata is
// given for ILNP records, and for an RRSIG it is the type covered.
type reply struct {
	rcode      dnsmessage.RCode
	truncated  bool
	answers    int
	additional []string
}

// typeName names the ILNP types, which dnsmessage prints as numbers.
func typeName(t dnsmessage.Type) string {
	switch t {
	case dnsrr.TypeNID:
		return "NID"
	case dnsrr.TypeL32:
		return "L32"
	case dnsrr.TypeL64:
		return "L64"
	case dnsrr.TypeLP:
		return "LP"
	case 46:
		return "RRSIG"
	}
	return strings.TrimPrefix(t.String(), "Type")
}

// ask sends one UDP query. size is the EDNS UDP payload size; zero sends
// no OPT record, so the server may answer with at most 512 bytes. do sets
// the DNSSEC OK bit and needs a size.
func ask(t *testing.T, addr, name string, typ dnsmessage.Type, size int, do bool) reply {
	t.Helper()
	q := dnsmessage.Question{Name: dnsmessage.MustNewName(name), Type: typ, Class: dnsmessage.ClassINET}
	id := newID()
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: id})
	b.EnableCompression()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(b.StartQuestions())
	must(b.Question(q))
	if size != 0 {
		must(b.StartAdditionals())
		var opt dnsmessage.ResourceHeader
		must(opt.SetEDNS0(size, dnsmessage.RCodeSuccess, do))
		must(b.OPTResource(opt, dnsmessage.OPTResource{}))
	}
	msg, err := b.Finish()
	must(err)

	c, err := net.Dial("udp", addr)
	must(err)
	defer c.Close()
	must(c.SetDeadline(time.Now().Add(5 * time.Second)))
	_, err = c.Write(msg)
	must(err)
	buf := make([]byte, 65535)
	n, err := c.Read(buf)
	must(err)

	var p dnsmessage.Parser
	h, err := p.Start(buf[:n])
	must(err)
	if h.ID != id || !h.Response {
		t.Fatalf("reply header %+v does not answer query %d", h, id)
	}
	out := reply{rcode: h.RCode, truncated: h.Truncated}
	must(p.SkipAllQuestions())
	answers, err := p.AllAnswers()
	must(err)
	out.answers = len(answers)
	must(p.SkipAllAuthorities())
	for {
		rh, err := p.AdditionalHeader()
		if errors.Is(err, dnsmessage.ErrSectionDone) {
			break
		}
		must(err)
		if rh.Type == dnsmessage.TypeOPT {
			must(p.SkipAdditional())
			continue
		}
		u, err := p.UnknownResource()
		must(err)
		owner := strings.ToLower(rh.Name.String())
		if rh.Type == 46 && len(u.Data) >= 2 {
			covered := dnsmessage.Type(uint16(u.Data[0])<<8 | uint16(u.Data[1]))
			out.additional = append(out.additional, fmt.Sprintf("%s RRSIG %s", owner, typeName(covered)))
			continue
		}
		if !dnsrr.IsILNP(rh.Type) {
			out.additional = append(out.additional, fmt.Sprintf("%s %s", owner, typeName(rh.Type)))
			continue
		}
		rr, err := dnsrr.Unpack(u)
		must(err)
		switch rr := rr.(type) {
		case dnsrr.NIDResource:
			out.additional = append(out.additional, fmt.Sprintf("%s NID %d %v", owner, rr.Preference, rr.NodeID))
		case dnsrr.L32Resource:
			out.additional = append(out.additional, fmt.Sprintf("%s L32 %d %v", owner, rr.Preference, rr.Locator))
		case dnsrr.L64Resource:
			out.additional = append(out.additional, fmt.Sprintf("%s L64 %d %v", owner, rr.Preference, rr.Locator))
		case dnsrr.LPResource:
			out.additional = append(out.additional, fmt.Sprintf("%s LP %d %v", owner, rr.Preference, rr.FQDN))
		}
	}
	slices.Sort(out.additional)
	return out
}

// TestIntegrationAdditional checks the additional section a real
// authoritative server returns for the fixture zone rfc6742.test. With
// ILNP_DNS_ADDITIONAL=rfc6742 the server must add exactly the records
// RFC 6742 allows, and only to replies for NID, L32, L64 and LP queries.
// With ILNP_DNS_ADDITIONAL=none it must add nothing, and every answer
// must be the same.
func TestIntegrationAdditional(t *testing.T) {
	addr, rfc6742 := additionalServer(t)

	const (
		nid       = "NID 10 0014:4fff:ff20:ee64"
		multiL32  = "multi.rfc6742.test. L32 10 192.0.2.1"
		multiL64a = "multi.rfc6742.test. L64 10 2001:0db8:1140:1000"
		multiL64b = "multi.rfc6742.test. L64 20 2001:0db8:2140:2000"
		multiLP   = "multi.rfc6742.test. LP 10 site.rfc6742.test."
		multiNID  = "multi.rfc6742.test. " + nid
		siteL32   = "site.rfc6742.test. L32 10 192.0.2.8"
		siteL64   = "site.rfc6742.test. L64 10 2001:0db8:8140:8000"
	)
	var bigL64s []string
	for i := 1; i <= 40; i++ {
		bigL64s = append(bigL64s, fmt.Sprintf("big.rfc6742.test. L64 %d 2001:0db8:b000:%04x", i, i))
	}
	slices.Sort(bigL64s)

	for _, tc := range []struct {
		description string
		name        string
		qtype       dnsmessage.Type
		// noEDNS limits the reply to 512 bytes.
		noEDNS            bool
		expectedRCode     dnsmessage.RCode
		expectedAnswers   int
		expectedTruncated bool
		// expected is the additional section of a server that does
		// RFC 6742 processing. A server that does none returns nothing.
		expected []string
	}{
		{description: "NID query: the owner's L32, L64 and LP records (§2.1.4)",
			name: "multi.rfc6742.test.", qtype: dnsrr.TypeNID, expectedAnswers: 1,
			expected: []string{multiL32, multiL64a, multiL64b, multiLP}},
		{description: "L32 query: the owner's NID, L64 and LP records (§2.2.4)",
			name: "multi.rfc6742.test.", qtype: dnsrr.TypeL32, expectedAnswers: 1,
			expected: []string{multiL64a, multiL64b, multiLP, multiNID}},
		{description: "L64 query: the owner's NID, L32 and LP records (§2.3.4)",
			name: "multi.rfc6742.test.", qtype: dnsrr.TypeL64, expectedAnswers: 2,
			expected: []string{multiL32, multiLP, multiNID}},
		{description: "LP query: L32 and L64 of the owner and of the target, never the NID (§2.4.4)",
			name: "multi.rfc6742.test.", qtype: dnsrr.TypeLP, expectedAnswers: 1,
			expected: []string{multiL32, multiL64a, multiL64b, siteL32, siteL64}},
		{description: "NID query: an LP record is added but its target's locators are not",
			name: "mobile.rfc6742.test.", qtype: dnsrr.TypeNID, expectedAnswers: 1,
			expected: []string{"mobile.rfc6742.test. LP 10 site.rfc6742.test."}},
		{description: "LP query: owner without locators gets the target's",
			name: "mobile.rfc6742.test.", qtype: dnsrr.TypeLP, expectedAnswers: 1,
			expected: []string{siteL32, siteL64}},
		{description: "LP query: a target outside the zone adds nothing",
			name: "roam.rfc6742.test.", qtype: dnsrr.TypeLP, expectedAnswers: 2,
			expected: []string{siteL32, siteL64}},
		{description: "LP query: a target below a zone cut adds nothing",
			name: "below.rfc6742.test.", qtype: dnsrr.TypeLP, expectedAnswers: 1},
		{description: "LP query: an LP record naming its owner adds the locators once",
			name: "self.rfc6742.test.", qtype: dnsrr.TypeLP, expectedAnswers: 1,
			expected: []string{"self.rfc6742.test. L64 10 2001:0db8:5140:5000"}},
		{description: "NID query through a CNAME: the records of the name that holds the NID",
			name: "alias.rfc6742.test.", qtype: dnsrr.TypeNID, expectedAnswers: 2,
			expected: []string{multiL32, multiL64a, multiL64b, multiLP}},
		{description: "NID query in another case",
			name: "MULTI.RFC6742.TEST.", qtype: dnsrr.TypeNID, expectedAnswers: 1,
			expected: []string{multiL32, multiL64a, multiL64b, multiLP}},
		{description: "NID query answered from a wildcard: nothing added",
			name: "x.wild.rfc6742.test.", qtype: dnsrr.TypeNID, expectedAnswers: 1},
		{description: "LP query answered from a wildcard: the target's locators, not the wildcard's",
			name: "x.wild.rfc6742.test.", qtype: dnsrr.TypeLP, expectedAnswers: 1,
			expected: []string{siteL32, siteL64}},
		{description: "AAAA query for an ILNP node: no ILNP records (§1.2, against RFC 6740 §8)",
			name: "multi.rfc6742.test.", qtype: dnsmessage.TypeAAAA, expectedAnswers: 1},
		{description: "A query for an ILNP node: no ILNP records",
			name: "multi.rfc6742.test.", qtype: dnsmessage.TypeA, expectedAnswers: 1},
		{description: "TXT query with no answer: no ILNP records",
			name: "multi.rfc6742.test.", qtype: dnsmessage.TypeTXT},
		{description: "NID query for a host with only AAAA: empty answer, nothing added",
			name: "plain.rfc6742.test.", qtype: dnsrr.TypeNID},
		{description: "NID query for a name with only locators: empty answer, nothing added",
			name: "site.rfc6742.test.", qtype: dnsrr.TypeNID},
		{description: "NID query for an absent name",
			name: "absent.rfc6742.test.", qtype: dnsrr.TypeNID, expectedRCode: dnsmessage.RCodeNameError},
		{description: "40 L64 records fit beside the NID with EDNS",
			name: "big.rfc6742.test.", qtype: dnsrr.TypeNID, expectedAnswers: 1, expected: bigL64s},
		{description: "40 L64 records do not fit in 512 bytes: left out, reply not truncated (\"if space permits\")",
			name: "big.rfc6742.test.", qtype: dnsrr.TypeNID, noEDNS: true, expectedAnswers: 1},
		{description: "an answer that does not fit is still truncated",
			name: "big.rfc6742.test.", qtype: dnsrr.TypeL64, noEDNS: true, expectedTruncated: true},
		{description: "small additional data fits in 512 bytes",
			name: "multi.rfc6742.test.", qtype: dnsrr.TypeNID, noEDNS: true, expectedAnswers: 1,
			expected: []string{multiL32, multiL64a, multiL64b, multiLP}},
	} {
		t.Run(tc.description, func(t *testing.T) {
			size := ednsSize
			if tc.noEDNS {
				size = 0
			}
			got := ask(t, addr, tc.name, tc.qtype, size, false)
			if got.rcode != tc.expectedRCode {
				t.Errorf("rcode %v, expected %v", got.rcode, tc.expectedRCode)
			}
			if got.truncated != tc.expectedTruncated {
				t.Errorf("truncated %v, expected %v", got.truncated, tc.expectedTruncated)
			}
			if !tc.expectedTruncated && got.answers != tc.expectedAnswers {
				t.Errorf("%d answers, expected %d", got.answers, tc.expectedAnswers)
			}
			var expected []string
			if rfc6742 {
				expected = tc.expected
			}
			if !slices.Equal(got.additional, expected) {
				t.Errorf("additional section\n\t%s\nexpected\n\t%s",
					strings.Join(got.additional, "\n\t"), strings.Join(expected, "\n\t"))
			}
		})
	}
}

// TestIntegrationAdditionalSigned asks a server that signs rfc6742.test for
// DNSSEC records (ILNP_DNS_ADDITIONAL_SIGNED=1). Each RRset added to the
// additional section must come with its signature, and when the signed
// records do not fit they must all go, signatures included.
func TestIntegrationAdditionalSigned(t *testing.T) {
	addr, rfc6742 := additionalServer(t)
	if os.Getenv("ILNP_DNS_ADDITIONAL_SIGNED") != "1" {
		t.Skip("ILNP_DNS_ADDITIONAL_SIGNED not set: the server does not sign the zone")
	}
	const (
		multi = "multi.rfc6742.test. "
		site  = "site.rfc6742.test. "
	)
	multiSigned := []string{
		multi + "L32 10 192.0.2.1",
		multi + "L64 10 2001:0db8:1140:1000",
		multi + "L64 20 2001:0db8:2140:2000",
		multi + "LP 10 site.rfc6742.test.",
		multi + "RRSIG L32",
		multi + "RRSIG L64",
		multi + "RRSIG LP",
	}
	for _, tc := range []struct {
		description string
		name        string
		qtype       dnsmessage.Type
		// size is the EDNS UDP payload size the query advertises.
		size int
		// expectedAnswers counts the answer RRset and its signature.
		expectedAnswers int
		expected        []string
	}{
		{description: "NID query: every added RRset comes with its signature",
			name: "multi.rfc6742.test.", qtype: dnsrr.TypeNID, size: ednsSize, expectedAnswers: 2,
			expected: multiSigned},
		{description: "LP query: the target's locators come with their signatures",
			name: "mobile.rfc6742.test.", qtype: dnsrr.TypeLP, size: ednsSize, expectedAnswers: 2,
			expected: []string{site + "L32 10 192.0.2.8", site + "L64 10 2001:0db8:8140:8000", site + "RRSIG L32", site + "RRSIG L64"}},
		{description: "the same reply is 596 bytes (ECDSA P-256 signatures have one size): it fits exactly",
			name: "multi.rfc6742.test.", qtype: dnsrr.TypeNID, size: 596, expectedAnswers: 2,
			expected: multiSigned},
		{description: "one byte less: all left out with their signatures, reply not truncated",
			name: "multi.rfc6742.test.", qtype: dnsrr.TypeNID, size: 595, expectedAnswers: 2},
		{description: "512 bytes: the same",
			name: "multi.rfc6742.test.", qtype: dnsrr.TypeNID, size: 512, expectedAnswers: 2},
		{description: "AAAA query: no ILNP records and no signatures for them",
			name: "multi.rfc6742.test.", qtype: dnsmessage.TypeAAAA, size: ednsSize, expectedAnswers: 2},
		{description: "NID query answered from a wildcard: nothing added",
			name: "x.wild.rfc6742.test.", qtype: dnsrr.TypeNID, size: ednsSize, expectedAnswers: 2},
		{description: "LP query: a target below a zone cut adds nothing",
			name: "below.rfc6742.test.", qtype: dnsrr.TypeLP, size: ednsSize, expectedAnswers: 2},
	} {
		t.Run(tc.description, func(t *testing.T) {
			got := ask(t, addr, tc.name, tc.qtype, tc.size, true)
			if got.rcode != dnsmessage.RCodeSuccess || got.truncated {
				t.Errorf("rcode %v, truncated %v; expected a whole answer", got.rcode, got.truncated)
			}
			if got.answers != tc.expectedAnswers {
				t.Errorf("%d answers, expected %d", got.answers, tc.expectedAnswers)
			}
			var expected []string
			if rfc6742 {
				expected = tc.expected
			}
			if !slices.Equal(got.additional, expected) {
				t.Errorf("additional section\n\t%s\nexpected\n\t%s",
					strings.Join(got.additional, "\n\t"), strings.Join(expected, "\n\t"))
			}
		})
	}
}

// TestIntegrationAdditionalSavesQueries resolves names from a server with
// and without RFC 6742 processing. The records found must be the same; the
// number of queries is what the additional section saves.
func TestIntegrationAdditionalSavesQueries(t *testing.T) {
	addr, rfc6742 := additionalServer(t)
	for _, tc := range []struct {
		description string
		host        string
		expected    []string
		// expectedQueries is the count without additional records, and
		// expectedSaved how many of those RFC 6742 processing avoids.
		expectedQueries, expectedSaved int
	}{
		{
			description: "every type in the NID reply: only the LP target is left to ask",
			host:        "multi.rfc6742.test.",
			expected: []string{
				"name multi.rfc6742.test.",
				"NID 10 0014:4fff:ff20:ee64",
				"L64 10 2001:0db8:1140:1000",
				"L64 20 2001:0db8:2140:2000",
				"L32 10 192.0.2.1",
				"LP 10 site.rfc6742.test. [L64 10 2001:0db8:8140:8000, L32 10 192.0.2.8]",
			},
			expectedQueries: 6, expectedSaved: 3,
		},
		{
			description: "LP in the NID reply: the absent L64 and L32 types are still asked (§3.1)",
			host:        "mobile.rfc6742.test.",
			expected: []string{
				"name mobile.rfc6742.test.",
				"NID 10 0014:4fff:ff20:ee64",
				"LP 10 site.rfc6742.test. [L64 10 2001:0db8:8140:8000, L32 10 192.0.2.8]",
			},
			expectedQueries: 6, expectedSaved: 1,
		},
		{
			description:     "40 L64 records arrive with the NID; the resolver keeps MaxRecords",
			host:            "big.rfc6742.test.",
			expectedQueries: 4, expectedSaved: 1,
		},
	} {
		t.Run(tc.description, func(t *testing.T) {
			var queries atomic.Int32
			r := &Resolver{
				Config: &Config{Servers: []string{addr}, Ndots: 1, Timeout: 2 * time.Second, Attempts: 2},
				Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
					queries.Add(1)
					var d net.Dialer
					return d.DialContext(ctx, network, address)
				},
			}
			got, err := r.LookupILNP(context.Background(), tc.host)
			if err != nil {
				t.Fatal(err)
			}
			if tc.expected != nil {
				if s := summary(got); !slices.Equal(s, tc.expected) {
					t.Errorf("got\n\t%s\nexpected\n\t%s", strings.Join(s, "\n\t"), strings.Join(tc.expected, "\n\t"))
				}
			} else if len(got.L64s) != MaxRecords {
				t.Errorf("%d L64 records, expected MaxRecords, %d", len(got.L64s), MaxRecords)
			}
			expected := tc.expectedQueries
			if rfc6742 {
				expected -= tc.expectedSaved
			}
			if n := int(queries.Load()); n != expected {
				t.Errorf("%d queries, expected %d", n, expected)
			}
		})
	}
}
