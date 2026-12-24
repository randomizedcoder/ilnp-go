package dnstest

import (
	"net/netip"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

func TestZone(t *testing.T) {
	aaaa := func(name string) dnsmessage.Resource {
		return RR(name, 60, &dnsmessage.AAAAResource{AAAA: netip.MustParseAddr("2001:db8::1").As16()})
	}
	cname := func(name, target string) dnsmessage.Resource {
		return RR(name, 60, &dnsmessage.CNAMEResource{CNAME: dnsmessage.MustNewName(target)})
	}
	h := Zone([]dnsmessage.Resource{
		aaaa("host.test."),
		RR("host.test.", 60, &dnsmessage.UnknownResource{Type: 104, Data: make([]byte, 10)}),
		cname("alias.test.", "host.test."),
		cname("dangling.test.", "gone.test."),
		cname("loop.test.", "loop.test."),
	})
	tests := []struct {
		description string
		name        string
		typ         dnsmessage.Type
		questions   int
		expected    dnsmessage.RCode
		answers     int
	}{
		{description: "known type", name: "host.test.", typ: dnsmessage.TypeAAAA, expected: dnsmessage.RCodeSuccess, answers: 1},
		{description: "unknown type served", name: "host.test.", typ: 104, expected: dnsmessage.RCodeSuccess, answers: 1},
		{description: "case-insensitive", name: "HOST.test.", typ: dnsmessage.TypeAAAA, expected: dnsmessage.RCodeSuccess, answers: 1},
		{description: "NODATA", name: "host.test.", typ: dnsmessage.TypeA, expected: dnsmessage.RCodeSuccess, answers: 0},
		{description: "NXDOMAIN", name: "none.test.", typ: dnsmessage.TypeAAAA, expected: dnsmessage.RCodeNameError, answers: 0},
		{description: "CNAME followed", name: "alias.test.", typ: dnsmessage.TypeAAAA, expected: dnsmessage.RCodeSuccess, answers: 2},
		{description: "CNAME query not followed", name: "alias.test.", typ: dnsmessage.TypeCNAME, expected: dnsmessage.RCodeSuccess, answers: 1},
		{description: "dangling CNAME keeps NOERROR", name: "dangling.test.", typ: dnsmessage.TypeAAAA, expected: dnsmessage.RCodeSuccess, answers: 1},
		{description: "CNAME loop bounded", name: "loop.test.", typ: dnsmessage.TypeAAAA, expected: dnsmessage.RCodeSuccess, answers: 9},
		{description: "no question is FORMERR", questions: -1, expected: dnsmessage.RCodeFormatError},
		{description: "two questions is FORMERR", name: "host.test.", typ: dnsmessage.TypeAAAA, questions: 2, expected: dnsmessage.RCodeFormatError},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var req dnsmessage.Message
			req.ID = 7
			if tt.questions >= 0 {
				q := dnsmessage.Question{Name: dnsmessage.MustNewName(tt.name), Type: tt.typ, Class: dnsmessage.ClassINET}
				for range max(tt.questions, 1) {
					req.Questions = append(req.Questions, q)
				}
			}
			got := h("udp", req).Msg
			if got.ID != 7 || !got.Response || !got.Authoritative {
				t.Errorf("header %+v", got.Header)
			}
			if got.RCode != tt.expected || len(got.Answers) != tt.answers {
				t.Errorf("rcode %v answers %d, expected %v and %d", got.RCode, len(got.Answers), tt.expected, tt.answers)
			}
			if _, err := got.Pack(); err != nil {
				t.Errorf("reply does not pack: %v", err)
			}
		})
	}
}
