// Package dnstest runs an in-process DNS server on loopback for tests.
//
// A Server listens on one UDP and one TCP socket bound to the same
// 127.0.0.1 port and answers each query through a Handler. Zone builds a
// Handler with authoritative semantics (NXDOMAIN versus NODATA, in-zone CNAME
// chasing) from a list of resource records; tests needing truncation,
// dropped queries or malformed replies write their own Handler.
package dnstest

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

// Reply is a Handler's answer to one query.
type Reply struct {
	// Msg is packed and sent unless Raw is set or Drop is true.
	Msg dnsmessage.Message
	// Raw, when non-nil, is sent as-is instead of Msg.
	Raw []byte
	// Drop sends nothing, so the client times out.
	Drop bool
}

// Handler answers req, which arrived over network ("udp" or "tcp"). It may
// be called from several goroutines at once.
type Handler func(network string, req dnsmessage.Message) Reply

// Server is a running fake DNS server.
type Server struct {
	// Addr is the "127.0.0.1:port" address both sockets listen on.
	Addr string

	udp     net.PacketConn
	tcp     net.Listener
	handler Handler
	wg      sync.WaitGroup
	queries atomic.Int64
}

// NewServer starts a server running h and stops it when the test ends.
func NewServer(t testing.TB, h Handler) *Server {
	t.Helper()
	s := &Server{handler: h}
	// Bind UDP on a free port, then TCP on the same one. A port taken by
	// another process for TCP only is rare; retry a few times.
	var err error
	for range 10 {
		s.udp, err = net.ListenPacket("udp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		s.tcp, err = net.Listen("tcp4", s.udp.LocalAddr().String())
		if err == nil {
			break
		}
		_ = s.udp.Close()
	}
	if err != nil {
		t.Fatalf("dnstest: bind TCP beside UDP: %v", err)
	}
	s.Addr = s.udp.LocalAddr().String()
	s.wg.Go(func() { s.serveUDP(t) })
	s.wg.Go(func() { s.serveTCP(t) })
	t.Cleanup(s.Close)
	return s
}

// Queries reports how many queries the server has received.
func (s *Server) Queries() int { return int(s.queries.Load()) }

// Close stops the server and waits for its goroutines.
func (s *Server) Close() {
	_ = s.udp.Close()
	_ = s.tcp.Close()
	s.wg.Wait()
}

func (s *Server) answer(t testing.TB, network string, q []byte) ([]byte, bool) {
	s.queries.Add(1)
	var req dnsmessage.Message
	if err := req.Unpack(q); err != nil {
		t.Logf("dnstest: unpack query: %v", err)
		return nil, false
	}
	r := s.handler(network, req)
	switch {
	case r.Drop:
		return nil, false
	case r.Raw != nil:
		return r.Raw, true
	}
	b, err := r.Msg.Pack()
	if err != nil {
		t.Errorf("dnstest: pack reply: %v", err)
		return nil, false
	}
	return b, true
}

func (s *Server) serveUDP(t testing.TB) {
	buf := make([]byte, 65535)
	for {
		n, from, err := s.udp.ReadFrom(buf)
		if err != nil {
			return
		}
		// One goroutine per datagram, as TCP has per connection, so a
		// Handler that blocks on one query does not hold up the rest.
		q := bytes.Clone(buf[:n])
		s.wg.Go(func() {
			if b, ok := s.answer(t, "udp", q); ok {
				_, _ = s.udp.WriteTo(b, from)
			}
		})
	}
}

func (s *Server) serveTCP(t testing.TB) {
	for {
		c, err := s.tcp.Accept()
		if err != nil {
			return
		}
		s.wg.Go(func() {
			defer c.Close()
			for {
				var l [2]byte
				if _, err := io.ReadFull(c, l[:]); err != nil {
					return
				}
				q := make([]byte, binary.BigEndian.Uint16(l[:]))
				if _, err := io.ReadFull(c, q); err != nil {
					return
				}
				b, ok := s.answer(t, "tcp", q)
				if !ok {
					return
				}
				out := binary.BigEndian.AppendUint16(nil, uint16(len(b))) //nolint:gosec // DNS messages fit 16 bits
				if _, err := c.Write(append(out, b...)); err != nil {
					return
				}
			}
		})
	}
}

// ReplyTo returns a response header and question section for req.
func ReplyTo(req dnsmessage.Message, rcode dnsmessage.RCode) dnsmessage.Message {
	m := dnsmessage.Message{Questions: req.Questions}
	m.ID = req.ID
	m.Response = true
	m.Authoritative = true
	m.RecursionDesired = req.RecursionDesired
	m.RCode = rcode
	return m
}

// Zone returns a Handler that serves rrs authoritatively: a name with no
// records at all gives NXDOMAIN, a name with records of other types gives
// NODATA, and a CNAME at the queried name is followed within rrs (up to 8
// links). Names compare case-insensitively. A query with other than one
// question gets FORMERR.
func Zone(rrs []dnsmessage.Resource) Handler {
	byName := make(map[string][]dnsmessage.Resource)
	for _, rr := range rrs {
		k := key(rr.Header.Name)
		byName[k] = append(byName[k], rr)
	}
	return func(_ string, req dnsmessage.Message) Reply {
		if len(req.Questions) != 1 {
			return Reply{Msg: ReplyTo(req, dnsmessage.RCodeFormatError)}
		}
		q := req.Questions[0]
		m := ReplyTo(req, dnsmessage.RCodeSuccess)
		name := key(q.Name)
		for range 9 {
			set, ok := byName[name]
			if !ok {
				if len(m.Answers) == 0 {
					m.RCode = dnsmessage.RCodeNameError
				}
				return Reply{Msg: m}
			}
			var cname string
			for _, rr := range set {
				switch rr.Header.Type {
				case q.Type:
					m.Answers = append(m.Answers, rr)
				case dnsmessage.TypeCNAME:
					m.Answers = append(m.Answers, rr)
					cname = key(rr.Body.(*dnsmessage.CNAMEResource).CNAME)
				}
			}
			if cname == "" || q.Type == dnsmessage.TypeCNAME {
				return Reply{Msg: m}
			}
			name = cname
		}
		return Reply{Msg: m}
	}
}

func key(n dnsmessage.Name) string { return strings.ToLower(n.String()) }

// RR builds a resource record for Zone. body's type sets the header type.
func RR(name string, ttl uint32, body dnsmessage.ResourceBody) dnsmessage.Resource {
	h := dnsmessage.ResourceHeader{
		Name:  dnsmessage.MustNewName(name),
		Class: dnsmessage.ClassINET,
		TTL:   ttl,
	}
	switch b := body.(type) {
	case *dnsmessage.UnknownResource:
		h.Type = b.Type
	case *dnsmessage.AAAAResource:
		h.Type = dnsmessage.TypeAAAA
	case *dnsmessage.AResource:
		h.Type = dnsmessage.TypeA
	case *dnsmessage.CNAMEResource:
		h.Type = dnsmessage.TypeCNAME
	case *dnsmessage.TXTResource:
		h.Type = dnsmessage.TypeTXT
	default:
		panic("dnstest.RR: unsupported body type")
	}
	return dnsmessage.Resource{Header: h, Body: body}
}
