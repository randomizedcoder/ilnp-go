package resolver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go"
	"github.com/randomizedcoder/ilnp-go/dnsrr"
	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
)

func mustNID(s string) ilnp.NodeID {
	n, err := ilnp.ParseNodeID(s)
	if err != nil {
		panic(err)
	}
	return n
}

func mustL64(s string) ilnp.Locator64 {
	l, err := ilnp.ParseLocator64(s)
	if err != nil {
		panic(err)
	}
	return l
}

func mustL32(s string) ilnp.Locator32 {
	l, err := ilnp.ParseLocator32(s)
	if err != nil {
		panic(err)
	}
	return l
}

// rr packs an ILNP record for dnstest.Zone.
func rr(name string, r dnsrr.Resource) dnsmessage.Resource {
	u, err := r.Pack()
	if err != nil {
		panic(err)
	}
	return dnstest.RR(name, 60, &u)
}

func nidRR(name string, pref uint16, nid string) dnsmessage.Resource {
	return rr(name, dnsrr.NIDResource{Preference: pref, NodeID: mustNID(nid)})
}

func l64RR(name string, pref uint16, l string) dnsmessage.Resource {
	return rr(name, dnsrr.L64Resource{Preference: pref, Locator: mustL64(l)})
}

func l32RR(name string, pref uint16, l string) dnsmessage.Resource {
	return rr(name, dnsrr.L32Resource{Preference: pref, Locator: mustL32(l)})
}

func lpRR(name string, pref uint16, target string) dnsmessage.Resource {
	return rr(name, dnsrr.LPResource{Preference: pref, FQDN: dnsmessage.MustNewName(target)})
}

func cnameRR(name, target string) dnsmessage.Resource {
	return dnstest.RR(name, 60, &dnsmessage.CNAMEResource{CNAME: dnsmessage.MustNewName(target)})
}

func aaaaRR(name, addr string) dnsmessage.Resource {
	return dnstest.RR(name, 60, &dnsmessage.AAAAResource{AAAA: netip.MustParseAddr(addr).As16()})
}

const (
	nid1 = "0014:4fff:ff20:ee64"
	nid2 = "0014:4fff:ff20:ee65"
)

// testZone extends the doc §6 fixture with the cases the lookup tests need.
var testZone = []dnsmessage.Resource{
	nidRR("node.ilnp.test.", 10, nid1),
	l64RR("node.ilnp.test.", 20, "2001:db8:2140:2000"),
	l64RR("node.ilnp.test.", 10, "2001:db8:1140:1000"),
	aaaaRR("node.ilnp.test.", "2001:db8:1140:1000:14:4fff:ff20:ee64"),

	nidRR("mobile.ilnp.test.", 10, nid1),
	lpRR("mobile.ilnp.test.", 20, "site2.ilnp.test."),
	lpRR("mobile.ilnp.test.", 10, "site.ilnp.test."),
	l64RR("site.ilnp.test.", 10, "2001:db8:8140:8000"),
	l64RR("site2.ilnp.test.", 5, "2001:db8:9140:9000"),
	l32RR("site2.ilnp.test.", 5, "198.51.100.1"),

	// Two NIDs listed out of preference order, plus an L32.
	nidRR("multi.ilnp.test.", 20, nid2),
	nidRR("multi.ilnp.test.", 10, nid1),
	l64RR("multi.ilnp.test.", 10, "2001:db8:1140:1000"),
	l32RR("multi.ilnp.test.", 10, "192.0.2.1"),

	nidRR("v4node.ilnp.test.", 10, nid2),
	l32RR("v4node.ilnp.test.", 10, "192.0.2.1"),

	cnameRR("alias.ilnp.test.", "node.ilnp.test."),
	cnameRR("loop1.ilnp.test.", "loop2.ilnp.test."),
	cnameRR("loop2.ilnp.test.", "loop1.ilnp.test."),

	aaaaRR("plain.ilnp.test.", "2001:db8::1"),
	nidRR("noloc.ilnp.test.", 10, nid1),

	nidRR("lpgone.ilnp.test.", 10, nid1),
	lpRR("lpgone.ilnp.test.", 10, "nowhere.ilnp.test."),

	// An LP to its own name, and a second LP to the same target: each
	// (name, type) is asked once.
	nidRR("lpself.ilnp.test.", 10, nid1),
	l64RR("lpself.ilnp.test.", 10, "2001:db8:1140:1000"),
	lpRR("lpself.ilnp.test.", 10, "lpself.ilnp.test."),
	lpRR("lpself.ilnp.test.", 20, "site.ilnp.test."),
	lpRR("lpself.ilnp.test.", 30, "SITE.ilnp.test."),

	// node.other.test has locators but no NID: a search for "node" over
	// other.test then ilnp.test must use node.ilnp.test for everything.
	l64RR("node.other.test.", 10, "2001:db8:dead:beef"),
	aaaaRR("node.other.test.", "2001:db8::2"),

	{
		Header: dnsmessage.ResourceHeader{Name: dnsmessage.MustNewName("bad.ilnp.test."), Type: dnsrr.TypeNID, Class: dnsmessage.ClassINET, TTL: 60},
		Body:   &dnsmessage.UnknownResource{Type: dnsrr.TypeNID, Data: []byte{0, 10, 1}},
	},
}

// summary renders a RecordSet as lines a table row can list.
func summary(s RecordSet) []string {
	out := []string{"name " + s.Name}
	for _, n := range s.NIDs {
		out = append(out, fmt.Sprintf("NID %d %v", n.Preference, n.NodeID))
	}
	for _, l := range s.L64s {
		out = append(out, fmt.Sprintf("L64 %d %v", l.Preference, l.Locator))
	}
	for _, l := range s.L32s {
		out = append(out, fmt.Sprintf("L32 %d %v", l.Preference, l.Locator))
	}
	for _, p := range s.LPs {
		var sub []string
		for _, l := range p.L64s {
			sub = append(sub, fmt.Sprintf("L64 %d %v", l.Preference, l.Locator))
		}
		for _, l := range p.L32s {
			sub = append(sub, fmt.Sprintf("L32 %d %v", l.Preference, l.Locator))
		}
		out = append(out, fmt.Sprintf("LP %d %s [%s]", p.Preference, p.Target, strings.Join(sub, ", ")))
	}
	return out
}

func newResolver(t *testing.T, h dnstest.Handler, search ...string) (*Resolver, *dnstest.Server) {
	t.Helper()
	s := dnstest.NewServer(t, h)
	return &Resolver{Config: &Config{
		Servers:  []string{s.Addr},
		Search:   search,
		Ndots:    1,
		Timeout:  2 * time.Second,
		Attempts: 1,
	}}, s
}

func TestLookupILNP(t *testing.T) {
	tests := []struct {
		description      string
		host             string
		search           []string
		maxLP            int
		expected         []string
		expectedErr      error
		expectedNotFound bool
	}{
		{
			description: "NID and two L64s sorted by preference",
			host:        "node.ilnp.test",
			expected: []string{
				"name node.ilnp.test.",
				"NID 10 " + nid1,
				"L64 10 2001:0db8:1140:1000",
				"L64 20 2001:0db8:2140:2000",
			},
		},
		{
			description: "rooted name",
			host:        "node.ilnp.test.",
			expected: []string{
				"name node.ilnp.test.",
				"NID 10 " + nid1,
				"L64 10 2001:0db8:1140:1000",
				"L64 20 2001:0db8:2140:2000",
			},
		},
		{
			description: "names compare case-insensitively",
			host:        "NODE.Ilnp.Test",
			expected: []string{
				"name NODE.Ilnp.Test.",
				"NID 10 " + nid1,
				"L64 10 2001:0db8:1140:1000",
				"L64 20 2001:0db8:2140:2000",
			},
		},
		{
			description: "LPs followed with their own and their locators' preferences",
			host:        "mobile.ilnp.test",
			expected: []string{
				"name mobile.ilnp.test.",
				"NID 10 " + nid1,
				"LP 10 site.ilnp.test. [L64 10 2001:0db8:8140:8000]",
				"LP 20 site2.ilnp.test. [L64 5 2001:0db8:9140:9000, L32 5 198.51.100.1]",
			},
		},
		{
			description: "MaxLP 1 keeps only the most preferred LP",
			host:        "mobile.ilnp.test",
			maxLP:       1,
			expected: []string{
				"name mobile.ilnp.test.",
				"NID 10 " + nid1,
				"LP 10 site.ilnp.test. [L64 10 2001:0db8:8140:8000]",
			},
		},
		{
			description:      "negative MaxLP keeps no LP, leaving no locator",
			host:             "mobile.ilnp.test",
			maxLP:            -1,
			expected:         []string{"name mobile.ilnp.test.", "NID 10 " + nid1},
			expectedErr:      ErrNoLocator,
			expectedNotFound: true,
		},
		{
			description: "NIDs sorted, L32 alongside L64",
			host:        "multi.ilnp.test",
			expected: []string{
				"name multi.ilnp.test.",
				"NID 10 " + nid1,
				"NID 20 " + nid2,
				"L64 10 2001:0db8:1140:1000",
				"L32 10 192.0.2.1",
			},
		},
		{
			description: "L32 only is a complete ILNPv4 node",
			host:        "v4node.ilnp.test",
			expected:    []string{"name v4node.ilnp.test.", "NID 10 " + nid2, "L32 10 192.0.2.1"},
		},
		{
			description: "CNAME followed; records owned by the target",
			host:        "alias.ilnp.test",
			expected: []string{
				"name node.ilnp.test.",
				"NID 10 " + nid1,
				"L64 10 2001:0db8:1140:1000",
				"L64 20 2001:0db8:2140:2000",
			},
		},
		{
			description: "LP to its own name and duplicate targets",
			host:        "lpself.ilnp.test",
			expected: []string{
				"name lpself.ilnp.test.",
				"NID 10 " + nid1,
				"L64 10 2001:0db8:1140:1000",
				"LP 10 lpself.ilnp.test. [L64 10 2001:0db8:1140:1000]",
				"LP 20 site.ilnp.test. [L64 10 2001:0db8:8140:8000]",
				"LP 30 SITE.ilnp.test. [L64 10 2001:0db8:8140:8000]",
			},
		},
		{
			description: "search list: first suffix lacking NID skipped, owners not mixed",
			host:        "node",
			search:      []string{"other.test.", "ilnp.test."},
			expected: []string{
				"name node.ilnp.test.",
				"NID 10 " + nid1,
				"L64 10 2001:0db8:1140:1000",
				"L64 20 2001:0db8:2140:2000",
			},
		},
		{
			description: "search list: NXDOMAIN suffix skipped",
			host:        "node",
			search:      []string{"absent.test.", "ilnp.test."},
			expected: []string{
				"name node.ilnp.test.",
				"NID 10 " + nid1,
				"L64 10 2001:0db8:1140:1000",
				"L64 20 2001:0db8:2140:2000",
			},
		},
		{
			description:      "NXDOMAIN",
			host:             "absent.ilnp.test",
			expectedNotFound: true,
		},
		{
			description:      "invalid name is not found without a query",
			host:             "a..b",
			expectedNotFound: true,
		},
		{
			description:      "name with only an AAAA is not an ILNP node",
			host:             "plain.ilnp.test",
			expectedErr:      ErrNoNodeID,
			expectedNotFound: true,
		},
		{
			description:      "name with only locators is not an ILNP node",
			host:             "node.other.test",
			expectedErr:      ErrNoNodeID,
			expectedNotFound: true,
		},
		{
			description:      "NID without locators returns the NID and ErrNoLocator",
			host:             "noloc.ilnp.test",
			expected:         []string{"name noloc.ilnp.test.", "NID 10 " + nid1},
			expectedErr:      ErrNoLocator,
			expectedNotFound: true,
		},
		{
			description:      "LP to a missing name is not a locator",
			host:             "lpgone.ilnp.test",
			expected:         []string{"name lpgone.ilnp.test.", "NID 10 " + nid1, "LP 10 nowhere.ilnp.test. []"},
			expectedErr:      ErrNoLocator,
			expectedNotFound: true,
		},
		{
			description:      "CNAME loop ends without records",
			host:             "loop1.ilnp.test",
			expectedErr:      ErrNoNodeID,
			expectedNotFound: true,
		},
		{
			description: "malformed NID RDATA fails the lookup",
			host:        "bad.ilnp.test",
			expectedErr: dnsrr.ErrLength,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r, _ := newResolver(t, dnstest.Zone(testZone), tt.search...)
			r.MaxLP = tt.maxLP
			got, err := r.LookupILNP(context.Background(), tt.host)
			checkErr(t, err, tt.expectedErr, tt.expectedNotFound)
			if tt.expected == nil {
				if !reflect.DeepEqual(got, RecordSet{}) {
					t.Errorf("got %q, expected an empty RecordSet", summary(got))
				}
				return
			}
			if s := summary(got); !reflect.DeepEqual(s, tt.expected) {
				t.Errorf("got\n\t%s\nexpected\n\t%s", strings.Join(s, "\n\t"), strings.Join(tt.expected, "\n\t"))
			}
		})
	}
}

// checkErr asserts err is nil when neither expected nor notFound is set,
// and otherwise a *net.DNSError wrapping expected with IsNotFound notFound.
func checkErr(t *testing.T, err, expected error, notFound bool) {
	t.Helper()
	if expected == nil && !notFound {
		if err != nil {
			t.Fatalf("unexpected error %v", err)
		}
		return
	}
	if err == nil {
		t.Fatal("got nil error")
	}
	var de *net.DNSError
	if !errors.As(err, &de) {
		t.Fatalf("got %T %v, expected *net.DNSError", err, err)
	}
	if expected != nil && !errors.Is(err, expected) {
		t.Errorf("got %v, expected errors.Is %v", err, expected)
	}
	if de.IsNotFound != notFound {
		t.Errorf("IsNotFound = %v, expected %v (%v)", de.IsNotFound, notFound, err)
	}
}

func TestLookupILNPUnrelatedOwners(t *testing.T) {
	// The server adds records for another owner to every reply, and a CNAME
	// for a name the query did not ask about; none may appear in the result.
	zone := dnstest.Zone(testZone)
	extra := []dnsmessage.Resource{
		nidRR("evil.ilnp.test.", 1, "0000:0000:0000:0bad"),
		l64RR("evil.ilnp.test.", 1, "2001:db8:bad:bad"),
		lpRR("evil.ilnp.test.", 1, "site.ilnp.test."),
		cnameRR("other.ilnp.test.", "evil.ilnp.test."),
	}
	r, _ := newResolver(t, func(network string, req dnsmessage.Message) dnstest.Reply {
		rep := zone(network, req)
		// A fresh slice: Pack writes into the records, and replies
		// are built concurrently.
		rep.Msg.Answers = slices.Concat(extra, rep.Msg.Answers)
		return rep
	})
	got, err := r.LookupILNP(context.Background(), "node.ilnp.test")
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{"name node.ilnp.test.", "NID 10 " + nid1, "L64 10 2001:0db8:1140:1000", "L64 20 2001:0db8:2140:2000"}
	if s := summary(got); !reflect.DeepEqual(s, expected) {
		t.Errorf("got %q, expected %q", s, expected)
	}
}

func TestLookupILNPQueriesEachNameOnce(t *testing.T) {
	r, s := newResolver(t, dnstest.Zone(testZone))
	if _, err := r.LookupILNP(context.Background(), "lpself.ilnp.test"); err != nil {
		t.Fatal(err)
	}
	// lpself: NID, L64, L32, LP. site (shared by two LPs): L64, L32.
	// lpself's own L64/L32 are reused for the self-LP.
	if got, expected := s.Queries(), 6; got != expected {
		t.Errorf("server saw %d queries, expected %d", got, expected)
	}
}

func TestLookupILNPOwnerAndTTL(t *testing.T) {
	r, _ := newResolver(t, dnstest.Zone(testZone))
	got, err := r.LookupILNP(context.Background(), "mobile.ilnp.test")
	if err != nil {
		t.Fatal(err)
	}
	if n := got.NIDs[0]; n.Owner != "mobile.ilnp.test." || n.TTL != 60 {
		t.Errorf("NID owner/TTL %q/%d", n.Owner, n.TTL)
	}
	if p := got.LPs[0]; p.Owner != "mobile.ilnp.test." || p.L64s[0].Owner != "site.ilnp.test." {
		t.Errorf("LP owner %q, LP target L64 owner %q", p.Owner, p.L64s[0].Owner)
	}
}

func TestCandidates(t *testing.T) {
	r, _ := newResolver(t, dnstest.Zone(testZone))
	tests := []struct {
		description string
		host        string
		expected    []string
	}{
		{
			description: "direct L64s × one NID, in locator preference order",
			host:        "node.ilnp.test",
			expected: []string{
				"2001:db8:1140:1000:14:4fff:ff20:ee64 L10 N10 via=",
				"2001:db8:2140:2000:14:4fff:ff20:ee64 L20 N10 via=",
			},
		},
		{
			description: "LP-derived locators carry LP target and preference",
			host:        "mobile.ilnp.test",
			expected: []string{
				"2001:db8:8140:8000:14:4fff:ff20:ee64 L10 N10 via=site.ilnp.test./10",
				"2001:db8:9140:9000:14:4fff:ff20:ee64 L5 N10 via=site2.ilnp.test./20",
			},
		},
		{
			description: "two NIDs in NID preference order",
			host:        "multi.ilnp.test",
			expected: []string{
				"2001:db8:1140:1000:14:4fff:ff20:ee64 L10 N10 via=",
				"2001:db8:1140:1000:14:4fff:ff20:ee65 L10 N20 via=",
			},
		},
		{
			description: "duplicate I-LVs through LPs dropped",
			host:        "lpself.ilnp.test",
			expected: []string{
				"2001:db8:1140:1000:14:4fff:ff20:ee64 L10 N10 via=",
				"2001:db8:8140:8000:14:4fff:ff20:ee64 L10 N10 via=site.ilnp.test./20",
			},
		},
		{
			description: "L32-only node has no ILNPv6 candidate",
			host:        "v4node.ilnp.test",
			expected:    nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			set, err := r.LookupILNP(context.Background(), tt.host)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, c := range set.Candidates() {
				via := ""
				if c.Via != "" {
					via = fmt.Sprintf("%s/%d", c.Via, c.LPPreference)
				}
				got = append(got, fmt.Sprintf("%v L%d N%d via=%s", c.ILV, c.LocatorPreference, c.NIDPreference, via))
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("got %q, expected %q", got, tt.expected)
			}
		})
	}
}

func TestLookupILNPConcurrent(t *testing.T) {
	r, _ := newResolver(t, dnstest.Zone(testZone))
	hosts := []string{"node.ilnp.test", "mobile.ilnp.test", "multi.ilnp.test", "lpself.ilnp.test"}
	want := make(map[string][]string)
	for _, h := range hosts {
		s, err := r.LookupILNP(context.Background(), h)
		if err != nil {
			t.Fatal(err)
		}
		want[h] = summary(s)
	}
	var wg sync.WaitGroup
	for i := range 32 {
		h := hosts[i%len(hosts)]
		wg.Go(func() {
			s, err := r.LookupILNP(context.Background(), h)
			if err != nil {
				t.Error(err)
				return
			}
			if got := summary(s); !reflect.DeepEqual(got, want[h]) {
				t.Errorf("%s: got %q, expected %q", h, got, want[h])
			}
		})
	}
	wg.Wait()
}

func TestLookupILNPCNAMEOwnerNotRequeried(t *testing.T) {
	// The NID query for the CNAME target fails if asked directly. The NIDs
	// from the alias reply must be used, not a second, unchecked query.
	zone := dnstest.Zone(testZone)
	var direct int
	var mu sync.Mutex
	h := func(network string, req dnsmessage.Message) dnstest.Reply {
		q := req.Questions[0]
		if q.Type == dnsrr.TypeNID && sameName(q.Name.String(), "node.ilnp.test.") {
			mu.Lock()
			direct++
			mu.Unlock()
			return dnstest.Reply{Msg: dnstest.ReplyTo(req, dnsmessage.RCodeServerFailure)}
		}
		return zone(network, req)
	}
	r, _ := newResolver(t, h)
	got, err := r.LookupILNP(context.Background(), "alias.ilnp.test")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.NIDs) != 1 || got.NIDs[0].Owner != "node.ilnp.test." {
		t.Errorf("NIDs %+v, expected the one from the alias reply", got.NIDs)
	}
	if direct != 0 {
		t.Errorf("NID re-queried at the CNAME target %d times", direct)
	}
}

func TestLookupILNPMaxRecords(t *testing.T) {
	tests := []struct {
		description     string
		n               int
		expected        int
		expectedLowPref uint16
	}{
		{description: "below the cap", n: MaxRecords - 1, expected: MaxRecords - 1, expectedLowPref: 1},
		{description: "at the cap", n: MaxRecords, expected: MaxRecords, expectedLowPref: 1},
		{description: "above the cap keeps the most preferred", n: 200, expected: MaxRecords, expectedLowPref: 1},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var zone []dnsmessage.Resource
			// Listed least preferred first, so the cap must sort before cutting.
			for i := tt.n; i >= 1; i-- {
				zone = append(zone,
					rr("big.ilnp.test.", dnsrr.NIDResource{Preference: uint16(i), NodeID: ilnp.NodeID{0, 0, 0, 0, 0, 0, byte(i >> 8), byte(i)}}),
					rr("big.ilnp.test.", dnsrr.L64Resource{Preference: uint16(i), Locator: ilnp.Locator64{0x20, 0x01, 0x0d, 0xb8, 0, 0, byte(i >> 8), byte(i)}}))
			}
			r, _ := newResolver(t, dnstest.Zone(zone))
			got, err := r.LookupILNP(context.Background(), "big.ilnp.test")
			if err != nil {
				t.Fatal(err)
			}
			if len(got.NIDs) != tt.expected || len(got.L64s) != tt.expected {
				t.Fatalf("kept %d NIDs and %d L64s, expected %d", len(got.NIDs), len(got.L64s), tt.expected)
			}
			if got.NIDs[0].Preference != tt.expectedLowPref || got.L64s[0].Preference != tt.expectedLowPref {
				t.Errorf("first preferences %d/%d, expected %d", got.NIDs[0].Preference, got.L64s[0].Preference, tt.expectedLowPref)
			}
			if c := len(got.Candidates()); c != tt.expected*tt.expected {
				t.Errorf("%d candidates, expected %d", c, tt.expected*tt.expected)
			}
		})
	}
}

func TestLookupILNPUnsafeNames(t *testing.T) {
	zone := []dnsmessage.Resource{
		nidRR("lpesc.ilnp.test.", 10, nid1),
		lpRR("lpesc.ilnp.test.", 10, "si\x1b[2Jte.ilnp.test."),
		nidRR("lpspace.ilnp.test.", 10, nid1),
		lpRR("lpspace.ilnp.test.", 10, "a b.ilnp.test."),
		cnameRR("cnesc.ilnp.test.", "no\x07de.ilnp.test."),
		nidRR("ok.ilnp.test.", 10, nid1),
		l64RR("ok.ilnp.test.", 10, "2001:db8:1140:1000"),
		lpRR("ok.ilnp.test.", 10, "under_score.ilnp.test."),
	}
	tests := []struct {
		description string
		host        string
		expectedErr error
	}{
		{description: "LP target with an escape sequence", host: "lpesc.ilnp.test", expectedErr: ErrMalformed},
		{description: "LP target with a space", host: "lpspace.ilnp.test", expectedErr: ErrMalformed},
		{description: "CNAME target with a control byte", host: "cnesc.ilnp.test", expectedErr: ErrMalformed},
		{description: "underscore in LP target allowed", host: "ok.ilnp.test"},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r, _ := newResolver(t, dnstest.Zone(zone))
			_, err := r.LookupILNP(context.Background(), tt.host)
			checkErr(t, err, tt.expectedErr, false)
		})
	}
}

func TestLookupILNPKelvinOwnerIgnored(t *testing.T) {
	// "K" (KELVIN SIGN) Unicode-folds to "k". A record owned by
	// "Kode.ilnp.test." must not be taken for node.ilnp.test.
	zone := dnstest.Zone(testZone)
	evil := nidRR("Kode.ilnp.test.", 1, "0000:0000:0000:0bad")
	r, _ := newResolver(t, func(network string, req dnsmessage.Message) dnstest.Reply {
		rep := zone(network, req)
		rep.Msg.Answers = append([]dnsmessage.Resource{evil}, rep.Msg.Answers...)
		return rep
	})
	got, err := r.LookupILNP(context.Background(), "node.ilnp.test")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.NIDs) != 1 || got.NIDs[0].NodeID.String() != nid1 {
		t.Errorf("NIDs %+v", got.NIDs)
	}
}

func TestIsHostname(t *testing.T) {
	tests := []struct {
		description string
		name        string
		expected    bool
	}{
		{description: "simple", name: "node.ilnp.test.", expected: true},
		{description: "no final dot", name: "node.ilnp.test", expected: true},
		{description: "digits, hyphen inside, underscore", name: "a-1._srv.test", expected: true},
		{description: "upper case", name: "NODE.Test", expected: true},
		{description: "leading hyphen", name: "-a.test", expected: false},
		{description: "trailing hyphen", name: "a-.test", expected: false},
		{description: "space", name: "a b.test", expected: false},
		{description: "escape byte", name: "a\x1b.test", expected: false},
		{description: "NUL", name: "a\x00.test", expected: false},
		{description: "non-ASCII", name: "café.test", expected: false},
		{description: "backslash", name: `a\.test`, expected: false},
		{description: "empty label", name: "a..test", expected: false},
		{description: "root", name: ".", expected: false},
		{description: "empty", name: "", expected: false},
		{description: "63-byte label", name: strings.Repeat("a", 63) + ".test", expected: true},
		{description: "64-byte label", name: strings.Repeat("a", 64) + ".test", expected: false},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if got := isHostname(tt.name); got != tt.expected {
				t.Errorf("isHostname(%q) = %v, expected %v", tt.name, got, tt.expected)
			}
		})
	}
}

func TestSameName(t *testing.T) {
	tests := []struct {
		description string
		a, b        string
		expected    bool
	}{
		{description: "equal", a: "node.test.", b: "node.test.", expected: true},
		{description: "ASCII case folded", a: "NoDe.TEST.", b: "node.test.", expected: true},
		{description: "different", a: "node.test.", b: "nodf.test.", expected: false},
		{description: "different length", a: "node.test.", b: "node.test", expected: false},
		{description: "Kelvin sign is not k", a: "Kode.test.", b: "kode.test.", expected: false},
		{description: "non-letters not folded", a: "[.test.", b: "{.test.", expected: false},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if got := sameName(tt.a, tt.b); got != tt.expected {
				t.Errorf("sameName(%q, %q) = %v, expected %v", tt.a, tt.b, got, tt.expected)
			}
		})
	}
}
