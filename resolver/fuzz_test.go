package resolver

import (
	"strings"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

// FuzzParseResponse feeds arbitrary bytes to the reply parser: it must not
// panic, and every record extracted must belong to the chain's owner.
func FuzzParseResponse(f *testing.F) {
	q := dnsmessage.Question{Name: dnsmessage.MustNewName("node.ilnp.test."), Type: 104, Class: dnsmessage.ClassINET}
	m := dnsmessage.Message{Questions: []dnsmessage.Question{q}, Answers: []dnsmessage.Resource{nidRR("node.ilnp.test.", 10, nid1)}}
	m.ID, m.Response = 1, true
	good, err := m.Pack()
	if err != nil {
		f.Fatal(err)
	}
	f.Add(good)
	f.Add(good[:12])
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, b []byte) {
		resp, _, err := parseResponse(b, 1, q)
		if err != nil {
			return
		}
		owner, rrs, err := extract("node.ilnp.test.", 104, resp.answers)
		if err != nil {
			return
		}
		for _, r := range rrs {
			if !sameName(r.owner, owner) {
				t.Fatalf("record owned by %q returned for owner %q", r.owner, owner)
			}
		}
	})
}

// FuzzParseConfig checks ParseConfig never panics and keeps its bounds.
func FuzzParseConfig(f *testing.F) {
	f.Add("nameserver 192.0.2.1\nsearch a.test b.test\noptions ndots:3 timeout:2 attempts:4\n")
	f.Add("options ndots:-1 timeout:999999999999999999999\n")
	f.Fuzz(func(t *testing.T, s string) {
		c, err := ParseConfig(strings.NewReader(s))
		if err != nil {
			return
		}
		if len(c.Servers) == 0 || len(c.Servers) > 3 {
			t.Fatalf("servers %q", c.Servers)
		}
		if c.Ndots < 0 || c.Ndots > maxNdots || c.Timeout <= 0 || c.Timeout > maxTimeout || c.Attempts < 1 || c.Attempts > maxAttempts {
			t.Fatalf("out of bounds %+v", c)
		}
		for _, d := range c.Search {
			if !strings.HasSuffix(d, ".") {
				t.Fatalf("search %q not absolute", d)
			}
		}
	})
}
