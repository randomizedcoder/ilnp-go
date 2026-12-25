package dnstest

import (
	"encoding/binary"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"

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

// TestServerAnswersConcurrently checks that a Handler blocked on one
// query does not hold up others, over either transport, so tests can keep
// queries in flight together.
func TestServerAnswersConcurrently(t *testing.T) {
	tests := []struct {
		description string
		network     string
		expected    string
	}{
		{description: "UDP", network: "udp", expected: "fast.test."},
		{description: "TCP", network: "tcp", expected: "fast.test."},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			release := make(chan struct{})
			held := make(chan struct{})
			s := NewServer(t, func(_ string, req dnsmessage.Message) Reply {
				if req.Questions[0].Name.String() == "slow.test." {
					close(held)
					<-release
				}
				return Reply{Msg: ReplyTo(req, dnsmessage.RCodeSuccess)}
			})
			// Runs before the server's own cleanup, which waits for the
			// held Handler.
			t.Cleanup(func() { close(release) })

			slow := dialQuery(t, tt.network, s.Addr)
			slow.send(t, "slow.test.")
			<-held
			fast := dialQuery(t, tt.network, s.Addr)
			fast.send(t, "fast.test.")
			if got := fast.recv(t); got != tt.expected {
				t.Errorf("answered %q, expected %q", got, tt.expected)
			}
		})
	}
}

// queryConn is a client connection to a Server.
type queryConn struct {
	net.Conn
	tcp bool
}

func dialQuery(t *testing.T, network, addr string) queryConn {
	t.Helper()
	c, err := net.Dial(network, addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if err := c.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return queryConn{c, network == "tcp"}
}

func (c queryConn) send(t *testing.T, name string) {
	t.Helper()
	m := dnsmessage.Message{Questions: []dnsmessage.Question{{Name: dnsmessage.MustNewName(name), Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}}}
	b, err := m.Pack()
	if err != nil {
		t.Fatal(err)
	}
	if c.tcp {
		b = append(binary.BigEndian.AppendUint16(nil, uint16(len(b))), b...) //nolint:gosec // tiny query
	}
	if _, err := c.Write(b); err != nil {
		t.Fatal(err)
	}
}

// recv reads one reply and returns its question name.
func (c queryConn) recv(t *testing.T) string {
	t.Helper()
	buf := make([]byte, 512)
	var (
		n   int
		err error
	)
	if c.tcp {
		var l [2]byte
		if _, err = io.ReadFull(c, l[:]); err == nil {
			n = int(binary.BigEndian.Uint16(l[:]))
			_, err = io.ReadFull(c, buf[:n])
		}
	} else {
		n, err = c.Read(buf)
	}
	if err != nil {
		t.Fatalf("no reply: %v", err)
	}
	var m dnsmessage.Message
	if err := m.Unpack(buf[:n]); err != nil || len(m.Questions) != 1 {
		t.Fatalf("bad reply %x: %v", buf[:n], err)
	}
	return m.Questions[0].Name.String()
}
