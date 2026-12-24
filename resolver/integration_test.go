//go:build integration

package resolver

import (
	"context"
	"errors"
	"net"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestIntegrationLookupILNP resolves the fixture zone served by a real
// authoritative server at ILNP_DNS_ADDR (knotd in the test-dns-zone check).
func TestIntegrationLookupILNP(t *testing.T) {
	addr := os.Getenv("ILNP_DNS_ADDR")
	if addr == "" {
		t.Skip("ILNP_DNS_ADDR not set; run via nix build path:.#checks.<system>.test-dns-zone")
	}
	r := &Resolver{Config: &Config{
		Servers: []string{addr},
		// An in-zone suffix with no names: every query under it is
		// NXDOMAIN, which the search must skip. (An out-of-zone suffix
		// would get REFUSED from an authoritative-only server.)
		Search:   []string{"sub.ilnp.test.", "ilnp.test."},
		Ndots:    1,
		Timeout:  2 * time.Second,
		Attempts: 2,
	}}
	tests := []struct {
		description      string
		host             string
		expected         []string
		expectedILVs     []string
		expectedErr      error
		expectedNotFound bool
	}{
		{
			description: "node: NID and two L64s",
			host:        "node.ilnp.test",
			expected: []string{
				"name node.ilnp.test.",
				"NID 10 0014:4fff:ff20:ee64",
				"L64 10 2001:0db8:1140:1000",
				"L64 20 2001:0db8:2140:2000",
			},
			expectedILVs: []string{"2001:db8:1140:1000:14:4fff:ff20:ee64", "2001:db8:2140:2000:14:4fff:ff20:ee64"},
		},
		{
			description: "mobile: locator through LP",
			host:        "mobile",
			expected: []string{
				"name mobile.ilnp.test.",
				"NID 10 0014:4fff:ff20:ee64",
				"LP 10 site.ilnp.test. [L64 10 2001:0db8:8140:8000]",
			},
			expectedILVs: []string{"2001:db8:8140:8000:14:4fff:ff20:ee64"},
		},
		{
			description: "v4node: L32 only",
			host:        "v4node",
			expected:    []string{"name v4node.ilnp.test.", "NID 10 0014:4fff:ff20:ee65", "L32 10 192.0.2.1"},
		},
		{
			description:      "ns: AAAA only, not an ILNP node",
			host:             "ns.ilnp.test",
			expectedErr:      ErrNoNodeID,
			expectedNotFound: true,
		},
		{
			description:      "site: locators but no NID",
			host:             "site.ilnp.test",
			expectedErr:      ErrNoNodeID,
			expectedNotFound: true,
		},
		{
			description:      "NXDOMAIN",
			host:             "absent.ilnp.test",
			expectedNotFound: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := r.LookupILNP(context.Background(), tt.host)
			if tt.expected == nil {
				var de *net.DNSError
				if !errors.As(err, &de) || de.IsNotFound != tt.expectedNotFound {
					t.Fatalf("got %v, expected a DNSError with IsNotFound %v", err, tt.expectedNotFound)
				}
				if tt.expectedErr != nil && !errors.Is(err, tt.expectedErr) {
					t.Fatalf("got %v, expected errors.Is %v", err, tt.expectedErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if s := summary(got); !reflect.DeepEqual(s, tt.expected) {
				t.Errorf("got\n\t%s\nexpected\n\t%s", strings.Join(s, "\n\t"), strings.Join(tt.expected, "\n\t"))
			}
			var ilvs []string
			for _, c := range got.Candidates() {
				ilvs = append(ilvs, c.ILV.String())
			}
			if !reflect.DeepEqual(ilvs, tt.expectedILVs) {
				t.Errorf("I-LVs %q, expected %q", ilvs, tt.expectedILVs)
			}
		})
	}
}
