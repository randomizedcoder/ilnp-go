package resolver

import (
	"context"
	"errors"
	"net"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
)

// nodeExpected is the summary of node.ilnp.test from testZone.
var nodeExpected = []string{
	"name node.ilnp.test.",
	"NID 10 " + nid1,
	"L64 10 2001:0db8:1140:1000",
	"L64 20 2001:0db8:2140:2000",
}

func TestLookupILNPTransport(t *testing.T) {
	zone := dnstest.Zone(testZone)
	servfail := func(_ string, req dnsmessage.Message) dnstest.Reply {
		return dnstest.Reply{Msg: dnstest.ReplyTo(req, dnsmessage.RCodeServerFailure)}
	}
	tests := []struct {
		description string
		// handlers, one per server, in the order the resolver tries them.
		handlers []dnstest.Handler
		timeout  time.Duration
		// ctx derives the lookup context; nil means Background.
		ctx             func() (context.Context, context.CancelFunc)
		expected        []string
		expectedTimeout bool
		expectedTemp    bool
		expectedErr     error
		expectedTCP     bool
	}{
		{
			description: "truncated UDP reply retried over TCP",
			handlers: []dnstest.Handler{func(network string, req dnsmessage.Message) dnstest.Reply {
				if network == "udp" {
					m := dnstest.ReplyTo(req, dnsmessage.RCodeSuccess)
					m.Truncated = true
					return dnstest.Reply{Msg: m}
				}
				return zone(network, req)
			}},
			expected:    nodeExpected,
			expectedTCP: true,
		},
		{
			description: "no reply times out",
			handlers: []dnstest.Handler{func(string, dnsmessage.Message) dnstest.Reply {
				return dnstest.Reply{Drop: true}
			}},
			expectedTimeout: true,
			expectedTemp:    true,
		},
		{
			description:  "SERVFAIL is a temporary error",
			handlers:     []dnstest.Handler{servfail},
			expectedTemp: true,
			expectedErr:  errServer,
		},
		{
			description: "SERVFAIL from the first server, answer from the second",
			handlers:    []dnstest.Handler{servfail, zone},
			expected:    nodeExpected,
		},
		{
			description: "REFUSED from the first server, answer from the second",
			handlers: []dnstest.Handler{func(_ string, req dnsmessage.Message) dnstest.Reply {
				return dnstest.Reply{Msg: dnstest.ReplyTo(req, dnsmessage.RCodeRefused)}
			}, zone},
			expected: nodeExpected,
		},
		{
			description: "reply with another ID is ignored",
			handlers: []dnstest.Handler{func(network string, req dnsmessage.Message) dnstest.Reply {
				rep := zone(network, req)
				rep.Msg.ID++
				return rep
			}},
			expectedTimeout: true,
			expectedTemp:    true,
		},
		{
			description: "reply for another question is ignored",
			handlers: []dnstest.Handler{func(network string, req dnsmessage.Message) dnstest.Reply {
				rep := zone(network, req)
				rep.Msg.Questions[0].Type = dnsmessage.TypeAAAA
				return rep
			}},
			expectedTimeout: true,
			expectedTemp:    true,
		},
		{
			description: "unparseable datagram is ignored",
			handlers: []dnstest.Handler{func(string, dnsmessage.Message) dnstest.Reply {
				return dnstest.Reply{Raw: []byte{1, 2, 3}}
			}},
			expectedTimeout: true,
			expectedTemp:    true,
		},
		{
			description: "answer section cut short is malformed",
			handlers: []dnstest.Handler{func(network string, req dnsmessage.Message) dnstest.Reply {
				m := zone(network, req).Msg
				b, err := m.Pack()
				if err != nil || len(m.Answers) == 0 {
					return dnstest.Reply{Msg: m}
				}
				return dnstest.Reply{Raw: b[:len(b)-3]}
			}},
			expectedErr: ErrMalformed,
		},
		{
			description: "cancelled context",
			handlers:    []dnstest.Handler{zone},
			ctx: func() (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx, cancel
			},
			expectedErr: context.Canceled,
		},
		{
			description: "context deadline before the per-query timeout",
			handlers: []dnstest.Handler{func(string, dnsmessage.Message) dnstest.Reply {
				return dnstest.Reply{Drop: true}
			}},
			timeout: 10 * time.Second,
			ctx: func() (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), 100*time.Millisecond)
			},
			expectedTimeout: true,
			expectedErr:     context.DeadlineExceeded,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var tcp atomic.Bool
			cfg := &Config{Ndots: 1, Timeout: 200 * time.Millisecond, Attempts: 1}
			if tt.timeout != 0 {
				cfg.Timeout = tt.timeout
			}
			for _, h := range tt.handlers {
				s := dnstest.NewServer(t, func(network string, req dnsmessage.Message) dnstest.Reply {
					if network == "tcp" {
						tcp.Store(true)
					}
					return h(network, req)
				})
				cfg.Servers = append(cfg.Servers, s.Addr)
			}
			ctx, cancel := context.Background(), context.CancelFunc(func() {})
			if tt.ctx != nil {
				ctx, cancel = tt.ctx()
			}
			defer cancel()

			start := time.Now()
			got, err := (&Resolver{Config: cfg}).LookupILNP(ctx, "node.ilnp.test")
			if elapsed := time.Since(start); elapsed > 5*time.Second {
				t.Errorf("lookup took %v", elapsed)
			}
			if tcp.Load() != tt.expectedTCP {
				t.Errorf("TCP used = %v, expected %v", tcp.Load(), tt.expectedTCP)
			}
			if tt.expected != nil {
				if err != nil {
					t.Fatal(err)
				}
				if s := summary(got); !slices.Equal(s, tt.expected) {
					t.Errorf("got %q, expected %q", s, tt.expected)
				}
				return
			}
			var de *net.DNSError
			if !errors.As(err, &de) {
				t.Fatalf("got %T %v, expected *net.DNSError", err, err)
			}
			if de.IsTimeout != tt.expectedTimeout || de.IsTemporary != tt.expectedTemp || de.IsNotFound {
				t.Errorf("timeout/temporary/notfound = %v/%v/%v, expected %v/%v/false (%v)",
					de.IsTimeout, de.IsTemporary, de.IsNotFound, tt.expectedTimeout, tt.expectedTemp, err)
			}
			if tt.expectedErr != nil && !errors.Is(err, tt.expectedErr) {
				t.Errorf("got %v, expected errors.Is %v", err, tt.expectedErr)
			}
		})
	}
}

func TestBuildQuery(t *testing.T) {
	q := dnsmessage.Question{Name: dnsmessage.MustNewName("node.ilnp.test."), Type: 104, Class: dnsmessage.ClassINET}
	b, err := buildQuery(0x1234, q)
	if err != nil {
		t.Fatal(err)
	}
	var m dnsmessage.Message
	if err := m.Unpack(b); err != nil {
		t.Fatal(err)
	}
	if m.ID != 0x1234 || m.Response || !m.RecursionDesired || len(m.Questions) != 1 || m.Questions[0] != q {
		t.Errorf("header/question %+v %+v", m.Header, m.Questions)
	}
	if len(m.Additionals) != 1 || m.Additionals[0].Header.Type != dnsmessage.TypeOPT ||
		m.Additionals[0].Header.Class != ednsSize {
		t.Errorf("additionals %+v, expected one OPT advertising %d", m.Additionals, ednsSize)
	}
}

func TestLookupILNPSearchErrors(t *testing.T) {
	zone := dnstest.Zone(testZone)
	// failing.test. SERVFAILs; everything else comes from testZone.
	h := func(network string, req dnsmessage.Message) dnstest.Reply {
		if len(req.Questions) == 1 && strings.HasSuffix(strings.ToLower(req.Questions[0].Name.String()), "failing.test.") {
			return dnstest.Reply{Msg: dnstest.ReplyTo(req, dnsmessage.RCodeServerFailure)}
		}
		return zone(network, req)
	}
	tests := []struct {
		description      string
		host             string
		search           []string
		strict           bool
		expected         []string
		expectedTemp     bool
		expectedNotFound bool
	}{
		{
			description: "failing suffix skipped, later suffix answers",
			host:        "node",
			search:      []string{"failing.test.", "ilnp.test."},
			expected:    nodeExpected,
		},
		{
			description:  "StrictErrors: failing suffix fails the lookup",
			host:         "node",
			search:       []string{"failing.test.", "ilnp.test."},
			strict:       true,
			expectedTemp: true,
		},
		{
			description:  "failure reported over a later NXDOMAIN",
			host:         "absent",
			search:       []string{"failing.test.", "ilnp.test."},
			expectedTemp: true,
		},
		{
			description:      "NODATA reported over a failure",
			host:             "plain",
			search:           []string{"failing.test.", "ilnp.test."},
			expectedNotFound: true,
		},
		{
			description:      "NXDOMAIN everywhere is not found",
			host:             "absent",
			search:           []string{"other.test.", "ilnp.test."},
			expectedNotFound: true,
		},
		{
			description: "StrictErrors: answer before the failing suffix",
			host:        "node",
			search:      []string{"ilnp.test.", "failing.test."},
			strict:      true,
			expected:    nodeExpected,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			r, _ := newResolver(t, h, tt.search...)
			r.StrictErrors = tt.strict
			got, err := r.LookupILNP(context.Background(), tt.host)
			if tt.expected != nil {
				if err != nil {
					t.Fatal(err)
				}
				if s := summary(got); !slices.Equal(s, tt.expected) {
					t.Errorf("got %q, expected %q", s, tt.expected)
				}
				return
			}
			var de *net.DNSError
			if !errors.As(err, &de) {
				t.Fatalf("got %T %v, expected *net.DNSError", err, err)
			}
			if de.IsTemporary != tt.expectedTemp || de.IsNotFound != tt.expectedNotFound {
				t.Errorf("temporary/notfound = %v/%v, expected %v/%v (%v)", de.IsTemporary, de.IsNotFound, tt.expectedTemp, tt.expectedNotFound, err)
			}
		})
	}
}
