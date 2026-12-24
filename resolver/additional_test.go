package resolver

import (
	"context"
	"reflect"
	"slices"
	"sync"
	"testing"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go/dnsrr"
	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
)

var typeNames = map[dnsmessage.Type]string{
	dnsrr.TypeNID: "NID",
	dnsrr.TypeL64: "L64",
	dnsrr.TypeL32: "L32",
	dnsrr.TypeLP:  "LP",
}

// additionalHandler answers from testZone, adds extra to the additional
// section of every reply to a query of type on, and logs each question
// as "TYPE name". cut, when non-zero, drops that many bytes from the end
// of those replies, leaving the answers whole but the additional section
// unparseable.
func additionalHandler(on dnsmessage.Type, extra []dnsmessage.Resource, cut int) (dnstest.Handler, func() []string) {
	zone := dnstest.Zone(testZone)
	var (
		mu  sync.Mutex
		log []string
	)
	h := func(network string, req dnsmessage.Message) dnstest.Reply {
		q := req.Questions[0]
		mu.Lock()
		log = append(log, typeNames[q.Type]+" "+q.Name.String())
		mu.Unlock()
		reply := zone(network, req)
		if q.Type != on {
			return reply
		}
		reply.Msg.Additionals = append(reply.Msg.Additionals, extra...)
		if cut == 0 {
			return reply
		}
		b, err := reply.Msg.Pack()
		if err != nil {
			panic(err)
		}
		return dnstest.Reply{Raw: b[:len(b)-cut]}
	}
	return h, func() []string {
		mu.Lock()
		defer mu.Unlock()
		out := slices.Clone(log)
		slices.Sort(out)
		return out
	}
}

func withClass(r dnsmessage.Resource, c dnsmessage.Class) dnsmessage.Resource {
	r.Header.Class = c
	return r
}

func TestLookupILNPAdditional(t *testing.T) {
	// The zone's node.ilnp.test L64s have preferences 10 and 20; extra
	// records use 30 and up, so a summary shows where each came from.
	const extraL64 = "L64 30 2001:0db8:3140:3000"
	nodeL64s := []string{"L64 10 2001:0db8:1140:1000", "L64 20 2001:0db8:2140:2000"}
	node := func(lines ...string) []string {
		return append([]string{"name node.ilnp.test.", "NID 10 " + nid1}, lines...)
	}
	badL64 := dnsmessage.Resource{
		Header: dnsmessage.ResourceHeader{Name: dnsmessage.MustNewName("node.ilnp.test."), Type: dnsrr.TypeL64, Class: dnsmessage.ClassINET, TTL: 60},
		Body:   &dnsmessage.UnknownResource{Type: dnsrr.TypeL64, Data: []byte{0, 30, 1}},
	}

	tests := []struct {
		description      string
		host             string
		on               dnsmessage.Type
		extra            []dnsmessage.Resource
		cut              int
		ignoreAdditional bool
		expected         []string
		expectedQueries  []string
	}{
		{
			description: "no additional records: every type is queried",
			host:        "node.ilnp.test",
			on:          dnsrr.TypeNID,
			expected:    node(nodeL64s...),
			expectedQueries: []string{
				"L32 node.ilnp.test.", "L64 node.ilnp.test.", "LP node.ilnp.test.", "NID node.ilnp.test.",
			},
		},
		{
			description: "L64, L32 and LP all in the NID reply: none queried, LP target still is",
			host:        "node.ilnp.test",
			on:          dnsrr.TypeNID,
			extra: []dnsmessage.Resource{
				l64RR("node.ilnp.test.", 30, "2001:db8:3140:3000"),
				l32RR("node.ilnp.test.", 30, "192.0.2.30"),
				lpRR("node.ilnp.test.", 30, "site.ilnp.test."),
			},
			expected: node(extraL64, "L32 30 192.0.2.30", "LP 30 site.ilnp.test. [L64 10 2001:0db8:8140:8000]"),
			expectedQueries: []string{
				"L32 site.ilnp.test.", "L64 site.ilnp.test.", "NID node.ilnp.test.",
			},
		},
		{
			description:     "only L64 in the NID reply: missing L32 and LP are queried (RFC 6742 §3.1)",
			host:            "node.ilnp.test",
			on:              dnsrr.TypeNID,
			extra:           []dnsmessage.Resource{l64RR("node.ilnp.test.", 30, "2001:db8:3140:3000")},
			expected:        node(extraL64),
			expectedQueries: []string{"L32 node.ilnp.test.", "LP node.ilnp.test.", "NID node.ilnp.test."},
		},
		{
			description:      "IgnoreAdditional queries every type and uses the answers",
			host:             "node.ilnp.test",
			on:               dnsrr.TypeNID,
			extra:            []dnsmessage.Resource{l64RR("node.ilnp.test.", 30, "2001:db8:3140:3000")},
			ignoreAdditional: true,
			expected:         node(nodeL64s...),
			expectedQueries: []string{
				"L32 node.ilnp.test.", "L64 node.ilnp.test.", "LP node.ilnp.test.", "NID node.ilnp.test.",
			},
		},
		{
			description: "records for another owner are ignored",
			host:        "node.ilnp.test",
			on:          dnsrr.TypeNID,
			extra:       []dnsmessage.Resource{l64RR("node.other.test.", 30, "2001:db8:3140:3000")},
			expected:    node(nodeL64s...),
			expectedQueries: []string{
				"L32 node.ilnp.test.", "L64 node.ilnp.test.", "LP node.ilnp.test.", "NID node.ilnp.test.",
			},
		},
		{
			description: "non-ILNP and NID records for the owner are ignored",
			host:        "node.ilnp.test",
			on:          dnsrr.TypeNID,
			extra: []dnsmessage.Resource{
				aaaaRR("node.ilnp.test.", "2001:db8::30"),
				nidRR("node.ilnp.test.", 30, nid2),
			},
			expected: node(nodeL64s...),
			expectedQueries: []string{
				"L32 node.ilnp.test.", "L64 node.ilnp.test.", "LP node.ilnp.test.", "NID node.ilnp.test.",
			},
		},
		{
			description: "a record of another class is ignored",
			host:        "node.ilnp.test",
			on:          dnsrr.TypeNID,
			extra:       []dnsmessage.Resource{withClass(l64RR("node.ilnp.test.", 30, "2001:db8:3140:3000"), dnsmessage.ClassCHAOS)},
			expected:    node(nodeL64s...),
			expectedQueries: []string{
				"L32 node.ilnp.test.", "L64 node.ilnp.test.", "LP node.ilnp.test.", "NID node.ilnp.test.",
			},
		},
		{
			description: "a malformed record makes its type be queried, and does not fail the lookup",
			host:        "node.ilnp.test",
			on:          dnsrr.TypeNID,
			extra:       []dnsmessage.Resource{l64RR("node.ilnp.test.", 40, "2001:db8:4140:4000"), badL64},
			expected:    node(nodeL64s...),
			expectedQueries: []string{
				"L32 node.ilnp.test.", "L64 node.ilnp.test.", "LP node.ilnp.test.", "NID node.ilnp.test.",
			},
		},
		{
			description: "an LP whose target is not a host name makes LP be queried",
			host:        "node.ilnp.test",
			on:          dnsrr.TypeNID,
			extra: []dnsmessage.Resource{
				l64RR("node.ilnp.test.", 30, "2001:db8:3140:3000"),
				lpRR("node.ilnp.test.", 30, "bad\x07.ilnp.test."),
			},
			expected:        node(extraL64),
			expectedQueries: []string{"L32 node.ilnp.test.", "LP node.ilnp.test.", "NID node.ilnp.test."},
		},
		{
			description: "an unparseable additional section is dropped, the answers kept",
			host:        "node.ilnp.test",
			on:          dnsrr.TypeNID,
			extra:       []dnsmessage.Resource{l64RR("node.ilnp.test.", 30, "2001:db8:3140:3000")},
			cut:         2,
			expected:    node(nodeL64s...),
			expectedQueries: []string{
				"L32 node.ilnp.test.", "L64 node.ilnp.test.", "LP node.ilnp.test.", "NID node.ilnp.test.",
			},
		},
		{
			description: "through a CNAME the canonical owner's records are used",
			host:        "alias.ilnp.test",
			on:          dnsrr.TypeNID,
			extra:       []dnsmessage.Resource{l64RR("node.ilnp.test.", 30, "2001:db8:3140:3000")},
			expected:    node(extraL64),
			expectedQueries: []string{
				"L32 node.ilnp.test.", "LP node.ilnp.test.", "NID alias.ilnp.test.",
			},
		},
		{
			description: "through a CNAME the alias's records are ignored",
			host:        "alias.ilnp.test",
			on:          dnsrr.TypeNID,
			extra:       []dnsmessage.Resource{l64RR("alias.ilnp.test.", 30, "2001:db8:3140:3000")},
			expected:    node(nodeL64s...),
			expectedQueries: []string{
				"L32 node.ilnp.test.", "L64 node.ilnp.test.", "LP node.ilnp.test.", "NID alias.ilnp.test.",
			},
		},
		{
			description: "the owner's name matches case-insensitively",
			host:        "node.ilnp.test",
			on:          dnsrr.TypeNID,
			extra:       []dnsmessage.Resource{l64RR("NODE.ilnp.TEST.", 30, "2001:db8:3140:3000")},
			expected:    node(extraL64),
			expectedQueries: []string{
				"L32 node.ilnp.test.", "LP node.ilnp.test.", "NID node.ilnp.test.",
			},
		},
		{
			description: "an LP target's L64 reply is not used for its L32",
			host:        "mobile.ilnp.test",
			on:          dnsrr.TypeL64,
			extra:       []dnsmessage.Resource{l32RR("site.ilnp.test.", 30, "192.0.2.30")},
			expected: []string{
				"name mobile.ilnp.test.",
				"NID 10 " + nid1,
				"LP 10 site.ilnp.test. [L64 10 2001:0db8:8140:8000]",
				"LP 20 site2.ilnp.test. [L64 5 2001:0db8:9140:9000, L32 5 198.51.100.1]",
			},
			expectedQueries: []string{
				"L32 mobile.ilnp.test.", "L32 site.ilnp.test.", "L32 site2.ilnp.test.",
				"L64 mobile.ilnp.test.", "L64 site.ilnp.test.", "L64 site2.ilnp.test.",
				"LP mobile.ilnp.test.", "NID mobile.ilnp.test.",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			h, queries := additionalHandler(tt.on, tt.extra, tt.cut)
			r, _ := newResolver(t, h)
			r.IgnoreAdditional = tt.ignoreAdditional
			got, err := r.LookupILNP(context.Background(), tt.host)
			if err != nil {
				t.Fatal(err)
			}
			if s := summary(got); !reflect.DeepEqual(s, tt.expected) {
				t.Errorf("records\n got %q\nwant %q", s, tt.expected)
			}
			if q := queries(); !reflect.DeepEqual(q, tt.expectedQueries) {
				t.Errorf("queries\n got %q\nwant %q", q, tt.expectedQueries)
			}
		})
	}
}

func TestParseResponseAdditional(t *testing.T) {
	q := dnsmessage.Question{Name: dnsmessage.MustNewName("node.ilnp.test."), Type: dnsrr.TypeNID, Class: dnsmessage.ClassINET}
	msg := dnsmessage.Message{
		Header:      dnsmessage.Header{ID: 7, Response: true},
		Questions:   []dnsmessage.Question{q},
		Answers:     []dnsmessage.Resource{nidRR("node.ilnp.test.", 10, nid1)},
		Authorities: []dnsmessage.Resource{aaaaRR("ns.ilnp.test.", "2001:db8::53")},
		Additionals: []dnsmessage.Resource{l64RR("node.ilnp.test.", 10, "2001:db8:1140:1000")},
	}
	b, err := msg.Pack()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		description string
		msg         []byte
		expected    int // additional records parsed
	}{
		{description: "whole reply", msg: b, expected: 1},
		{description: "additional record cut short", msg: b[:len(b)-1], expected: 0},
		{description: "additional section missing", msg: b[:len(b)-22], expected: 0},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			resp, trunc, err := parseResponse(tt.msg, 7, q)
			if err != nil || trunc {
				t.Fatalf("parseResponse: trunc %v, err %v", trunc, err)
			}
			if len(resp.answers) != 1 {
				t.Errorf("answers %d, expected 1", len(resp.answers))
			}
			if len(resp.additionals) != tt.expected {
				t.Errorf("additionals %d, expected %d", len(resp.additionals), tt.expected)
			}
		})
	}
}
