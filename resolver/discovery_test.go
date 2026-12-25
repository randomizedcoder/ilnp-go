package resolver

import (
	"context"
	"reflect"
	"slices"
	"sync"
	"testing"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
)

// loggingHandler answers from testZone, appends extra to the additional
// section of every reply, and logs each question as "TYPE name". Types
// other than the four ILNP ones are logged by their dnsmessage name, so
// an A or AAAA query shows up in the log.
func loggingHandler(extra []dnsmessage.Resource) (dnstest.Handler, func() []string) {
	zone := dnstest.Zone(testZone)
	var (
		mu  sync.Mutex
		log []string
	)
	h := func(network string, req dnsmessage.Message) dnstest.Reply {
		q := req.Questions[0]
		name, ok := typeNames[q.Type]
		if !ok {
			name = q.Type.String()
		}
		mu.Lock()
		log = append(log, name+" "+q.Name.String())
		mu.Unlock()
		reply := zone(network, req)
		reply.Msg.Additionals = append(reply.Msg.Additionals, extra...)
		return reply
	}
	return h, func() []string {
		mu.Lock()
		defer mu.Unlock()
		out := slices.Clone(log)
		slices.Sort(out)
		return out
	}
}

// TestDiscoveryByNIDQuery pins the choice made in
// docs/ilnp-dns-additional-section-conflict.md: RFC 6742 governs. Whether
// a name is an ILNP node is decided by the answer to an NID query and by
// nothing else, and the resolver never sends an A or AAAA query to find
// out (RFC 6740 §8 would have it read the reply to one).
func TestDiscoveryByNIDQuery(t *testing.T) {
	tests := []struct {
		description      string
		host             string
		extra            []dnsmessage.Resource // added to every reply's additional section
		expected         []string
		expectedErr      error
		expectedNotFound bool
		expectedQueries  []string
	}{
		{
			description: "ILNP node: only NID, L64, L32 and LP queries are sent",
			host:        "node.ilnp.test",
			expected: []string{
				"name node.ilnp.test.", "NID 10 " + nid1,
				"L64 10 2001:0db8:1140:1000", "L64 20 2001:0db8:2140:2000",
			},
			expectedQueries: []string{
				"L32 node.ilnp.test.", "L64 node.ilnp.test.", "LP node.ilnp.test.", "NID node.ilnp.test.",
			},
		},
		{
			description: "ILNP node behind LPs: each target is asked for its locators only",
			host:        "mobile.ilnp.test",
			expected: []string{
				"name mobile.ilnp.test.", "NID 10 " + nid1,
				"LP 10 site.ilnp.test. [L64 10 2001:0db8:8140:8000]",
				"LP 20 site2.ilnp.test. [L64 5 2001:0db8:9140:9000, L32 5 198.51.100.1]",
			},
			expectedQueries: []string{
				"L32 mobile.ilnp.test.", "L32 site.ilnp.test.", "L32 site2.ilnp.test.",
				"L64 mobile.ilnp.test.", "L64 site.ilnp.test.", "L64 site2.ilnp.test.",
				"LP mobile.ilnp.test.", "NID mobile.ilnp.test.",
			},
		},
		{
			description:      "name with an AAAA record and no NID: one NID query decides",
			host:             "plain.ilnp.test",
			expectedErr:      ErrNoNodeID,
			expectedNotFound: true,
			expectedQueries:  []string{"NID plain.ilnp.test."},
		},
		{
			description:      "name with an L64 and an AAAA but no NID: the locator is never asked for",
			host:             "node.other.test",
			expectedErr:      ErrNoNodeID,
			expectedNotFound: true,
			expectedQueries:  []string{"NID node.other.test."},
		},
		{
			description:      "missing name: one NID query decides",
			host:             "absent.ilnp.test",
			expectedNotFound: true,
			expectedQueries:  []string{"NID absent.ilnp.test."},
		},
		{
			description: "NID and L64 in the additional section of an empty NID answer do not make a node",
			host:        "plain.ilnp.test",
			extra: []dnsmessage.Resource{
				nidRR("plain.ilnp.test.", 10, nid1),
				l64RR("plain.ilnp.test.", 10, "2001:db8:1140:1000"),
			},
			expectedErr:      ErrNoNodeID,
			expectedNotFound: true,
			expectedQueries:  []string{"NID plain.ilnp.test."},
		},
		{
			description: "an AAAA in the additional section of the NID reply is ignored",
			host:        "noloc.ilnp.test",
			extra:       []dnsmessage.Resource{aaaaRR("noloc.ilnp.test.", "2001:db8:1140:1000:14:4fff:ff20:ee64")},
			expected:    []string{"name noloc.ilnp.test.", "NID 10 " + nid1},
			expectedErr: ErrNoLocator, expectedNotFound: true,
			expectedQueries: []string{
				"L32 noloc.ilnp.test.", "L64 noloc.ilnp.test.", "LP noloc.ilnp.test.", "NID noloc.ilnp.test.",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			h, queries := loggingHandler(tt.extra)
			r, _ := newResolver(t, h)
			got, err := r.LookupILNP(context.Background(), tt.host)
			checkErr(t, err, tt.expectedErr, tt.expectedNotFound)
			if tt.expected != nil {
				if s := summary(got); !reflect.DeepEqual(s, tt.expected) {
					t.Errorf("records\n got %q\nwant %q", s, tt.expected)
				}
			}
			if q := queries(); !reflect.DeepEqual(q, tt.expectedQueries) {
				t.Errorf("queries\n got %q\nwant %q", q, tt.expectedQueries)
			}
		})
	}
}
