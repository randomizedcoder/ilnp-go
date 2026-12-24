//go:build integration

package dnsrr

import (
	"net"
	"os"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go"
)

// query sends one UDP query to the server in ILNP_DNS_ADDR and returns the
// ILNP answers for name and type.
func query(t *testing.T, name string, typ dnsmessage.Type) []Resource {
	t.Helper()
	addr := os.Getenv("ILNP_DNS_ADDR")
	if addr == "" {
		t.Skip("ILNP_DNS_ADDR not set; run via nix build path:.#checks.<system>.test-dns-zone")
	}
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: 1, RecursionDesired: false})
	if err := b.StartQuestions(); err != nil {
		t.Fatal(err)
	}
	if err := b.Question(dnsmessage.Question{Name: dnsmessage.MustNewName(name), Type: typ, Class: dnsmessage.ClassINET}); err != nil {
		t.Fatal(err)
	}
	q, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	c, err := net.Dial("udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write(q); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4096)
	n, err := c.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	var p dnsmessage.Parser
	h, err := p.Start(buf[:n])
	if err != nil {
		t.Fatal(err)
	}
	if h.ID != 1 || h.RCode != dnsmessage.RCodeSuccess || !h.Authoritative {
		t.Fatalf("response header %+v", h)
	}
	if err := p.SkipAllQuestions(); err != nil {
		t.Fatal(err)
	}
	answers, err := p.AllAnswers()
	if err != nil {
		t.Fatal(err)
	}
	var out []Resource
	for _, a := range answers {
		u, ok := a.Body.(*dnsmessage.UnknownResource)
		if !ok {
			t.Fatalf("answer %v is %T, expected UnknownResource", a.Header, a.Body)
		}
		r, err := Unpack(*u)
		if err != nil {
			t.Fatalf("Unpack %v: %v", a.Header, err)
		}
		out = append(out, r)
	}
	return out
}

func TestIntegrationZone(t *testing.T) {
	nid := ilnp.NodeID{0x00, 0x14, 0x4f, 0xff, 0xff, 0x20, 0xee, 0x64}
	tests := []struct {
		description string
		name        string
		typ         dnsmessage.Type
		expected    []Resource
	}{
		{description: "node NID", name: "node.ilnp.test.", typ: TypeNID, expected: []Resource{NIDResource{Preference: 10, NodeID: nid}}},
		{
			description: "node L64 sorted",
			name:        "node.ilnp.test.",
			typ:         TypeL64,
			expected: []Resource{
				L64Resource{Preference: 10, Locator: ilnp.Locator64{0x20, 0x01, 0x0d, 0xb8, 0x11, 0x40, 0x10, 0x00}},
				L64Resource{Preference: 20, Locator: ilnp.Locator64{0x20, 0x01, 0x0d, 0xb8, 0x21, 0x40, 0x20, 0x00}},
			},
		},
		{description: "mobile LP", name: "mobile.ilnp.test.", typ: TypeLP, expected: []Resource{LPResource{Preference: 10, FQDN: dnsmessage.MustNewName("site.ilnp.test.")}}},
		{description: "site L64", name: "site.ilnp.test.", typ: TypeL64, expected: []Resource{L64Resource{Preference: 10, Locator: ilnp.Locator64{0x20, 0x01, 0x0d, 0xb8, 0x81, 0x40, 0x80, 0x00}}}},
		{description: "v4node L32", name: "v4node.ilnp.test.", typ: TypeL32, expected: []Resource{L32Resource{Preference: 10, Locator: ilnp.Locator32{192, 0, 2, 1}}}},
		{description: "NODATA: node has no LP", name: "node.ilnp.test.", typ: TypeLP, expected: nil},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got := query(t, tt.name, tt.typ)
			SortByPreference(got)
			if len(got) != len(tt.expected) {
				t.Fatalf("got %d records %v, expected %v", len(got), got, tt.expected)
			}
			for i := range got {
				if got[i] != tt.expected[i] {
					t.Fatalf("record %d = %#v, expected %#v", i, got[i], tt.expected[i])
				}
			}
		})
	}

	// The I-LV of the node's preferred locator matches the zone's AAAA.
	l := query(t, "node.ilnp.test.", TypeL64)
	SortByPreference(l)
	n := query(t, "node.ilnp.test.", TypeNID)
	if got := ilnp.ILV(l[0].(L64Resource).Locator, n[0].(NIDResource).NodeID).String(); got != "2001:db8:1140:1000:14:4fff:ff20:ee64" {
		t.Fatalf("I-LV = %s", got)
	}
}
