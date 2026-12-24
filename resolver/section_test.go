package resolver

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go/dnsrr"
	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
)

// rawRR is a record of type typ for sectionOwner whose RDATA is data,
// well-formed or not.
func rawRR(typ dnsmessage.Type, data ...byte) dnsmessage.Resource {
	return dnstest.RR(sectionOwner, 60, &dnsmessage.UnknownResource{Type: typ, Data: data})
}

// sectionSummary lists a section as "TYPE owner" lines, adding the RDATA
// length of ILNP records and the target of CNAMEs.
func sectionSummary(rs []dnsmessage.Resource) []string {
	var out []string
	for _, r := range rs {
		line := typeNames[r.Header.Type] + " " + r.Header.Name.String()
		switch b := r.Body.(type) {
		case *dnsmessage.UnknownResource:
			line += fmt.Sprintf(" %d bytes", len(b.Data))
		case *dnsmessage.CNAMEResource:
			line = "CNAME " + r.Header.Name.String() + " " + b.CNAME.String()
		default:
			line += fmt.Sprintf(" unexpected body %T", b)
		}
		out = append(out, line)
	}
	return out
}

const sectionOwner = "node.ilnp.test."

func TestReadSection(t *testing.T) {
	q := dnsmessage.Question{Name: dnsmessage.MustNewName(sectionOwner), Type: dnsrr.TypeNID, Class: dnsmessage.ClassINET}
	nid := nidRR(sectionOwner, 10, nid1)
	a := rawRR(dnsmessage.TypeA, 192, 0, 2, 1)

	tests := []struct {
		description string
		answers     []dnsmessage.Resource
		additionals []dnsmessage.Resource
		cut         int // bytes dropped from the end of the packed reply
		expected    []string
		expectedAdd []string
		malformed   bool
	}{
		{
			description: "empty answer section",
			expected:    nil,
		},
		{
			description: "NID kept raw",
			answers:     []dnsmessage.Resource{nid},
			expected:    []string{"NID node.ilnp.test. 10 bytes"},
		},
		{
			description: "all four ILNP types kept, in order",
			answers: []dnsmessage.Resource{
				l64RR(sectionOwner, 10, "2001:db8:1140:1000"), nid,
				l32RR(sectionOwner, 10, "192.0.2.1"), lpRR(sectionOwner, 10, "lp.ilnp.test."),
			},
			expected: []string{
				"L64 node.ilnp.test. 10 bytes", "NID node.ilnp.test. 10 bytes",
				"L32 node.ilnp.test. 6 bytes", "LP node.ilnp.test. 16 bytes",
			},
		},
		{
			description: "CNAME parsed",
			answers:     []dnsmessage.Resource{cnameRR(sectionOwner, "real.ilnp.test."), nid},
			expected:    []string{"CNAME node.ilnp.test. real.ilnp.test.", "NID node.ilnp.test. 10 bytes"},
		},
		{
			description: "A, AAAA and TXT skipped",
			answers: []dnsmessage.Resource{
				a, nid, aaaaRR(sectionOwner, "2001:db8::1"),
				dnstest.RR(sectionOwner, 60, &dnsmessage.TXTResource{TXT: []string{"v=ilnp1"}}),
			},
			expected: []string{"NID node.ilnp.test. 10 bytes"},
		},
		{
			description: "malformed ILNP RDATA kept raw for dnsrr to reject",
			answers:     []dnsmessage.Resource{rawRR(dnsrr.TypeL64, 0, 30, 1)},
			expected:    []string{"L64 node.ilnp.test. 3 bytes"},
		},
		{
			description: "zero-length ILNP RDATA kept raw",
			answers:     []dnsmessage.Resource{rawRR(dnsrr.TypeNID)},
			expected:    []string{"NID node.ilnp.test. 0 bytes"},
		},
		{
			description: "malformed A skipped, not an error",
			answers:     []dnsmessage.Resource{rawRR(dnsmessage.TypeA, 192, 0, 2), nid},
			expected:    []string{"NID node.ilnp.test. 10 bytes"},
		},
		{
			description: "malformed SVCB skipped, not an error",
			answers:     []dnsmessage.Resource{rawRR(dnsmessage.TypeSVCB, 0xff, 0xff, 0xff), nid},
			expected:    []string{"NID node.ilnp.test. 10 bytes"},
		},
		{
			description: "malformed MX after the NID skipped",
			answers:     []dnsmessage.Resource{nid, rawRR(dnsmessage.TypeMX, 0)},
			expected:    []string{"NID node.ilnp.test. 10 bytes"},
		},
		{
			description: "CNAME with a truncated label is malformed",
			answers:     []dnsmessage.Resource{rawRR(dnsmessage.TypeCNAME, 5, 'r', 'e')},
			malformed:   true,
		},
		{
			description: "CNAME with a forward pointer is malformed",
			answers:     []dnsmessage.Resource{rawRR(dnsmessage.TypeCNAME, 0xc0, 0xff)},
			malformed:   true,
		},
		{
			// The A record is the last 16 bytes: 2 of compressed name,
			// 10 of header, 4 of RDATA.
			description: "skipped record with RDATA cut short is malformed",
			answers:     []dnsmessage.Resource{nid, a},
			cut:         1,
			malformed:   true,
		},
		{
			description: "record header cut short is malformed",
			answers:     []dnsmessage.Resource{nid, a},
			cut:         12,
			malformed:   true,
		},
		{
			description: "ILNP record with RDATA cut short is malformed",
			answers:     []dnsmessage.Resource{nid},
			cut:         1,
			malformed:   true,
		},
		{
			description: "additional section read the same way",
			answers:     []dnsmessage.Resource{nid},
			additionals: []dnsmessage.Resource{
				a, rawRR(dnsmessage.TypeSVCB, 0xff), l64RR(sectionOwner, 10, "2001:db8:1140:1000"),
			},
			expected:    []string{"NID node.ilnp.test. 10 bytes"},
			expectedAdd: []string{"L64 node.ilnp.test. 10 bytes"},
		},
		{
			description: "malformed additional CNAME drops the additionals only",
			answers:     []dnsmessage.Resource{nid},
			additionals: []dnsmessage.Resource{
				l64RR(sectionOwner, 10, "2001:db8:1140:1000"), rawRR(dnsmessage.TypeCNAME, 5, 'r'),
			},
			expected: []string{"NID node.ilnp.test. 10 bytes"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			msg := dnsmessage.Message{
				Header:      dnsmessage.Header{ID: 7, Response: true},
				Questions:   []dnsmessage.Question{q},
				Answers:     tt.answers,
				Additionals: tt.additionals,
			}
			b, err := msg.Pack()
			if err != nil {
				t.Fatal(err)
			}
			resp, trunc, err := parseResponse(b[:len(b)-tt.cut], 7, q)
			if trunc {
				t.Fatal("unexpected truncation")
			}
			if tt.malformed {
				if !errors.Is(err, ErrMalformed) {
					t.Fatalf("err %v, expected ErrMalformed", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseResponse: %v", err)
			}
			if got := sectionSummary(resp.answers); !slices.Equal(got, tt.expected) {
				t.Errorf("answers %q, expected %q", got, tt.expected)
			}
			if got := sectionSummary(resp.additionals); !slices.Equal(got, tt.expectedAdd) {
				t.Errorf("additionals %q, expected %q", got, tt.expectedAdd)
			}
		})
	}
}
