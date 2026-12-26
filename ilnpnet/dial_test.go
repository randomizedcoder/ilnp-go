package ilnpnet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go"
	"github.com/randomizedcoder/ilnp-go/dnsrr"
	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
	"github.com/randomizedcoder/ilnp-go/resolver"
)

const nid = "0014:4fff:ff20:ee64"

func ilnpRR(name string, r dnsrr.Resource) dnsmessage.Resource {
	u, err := r.Pack()
	if err != nil {
		panic(err)
	}
	return dnstest.RR(name, 60, &u)
}

func nidRR(name, id string) dnsmessage.Resource { //nolint:unparam // the Linux-only stock kernel test passes the loopback identifier
	n, err := ilnp.ParseNodeID(id)
	if err != nil {
		panic(err)
	}
	return ilnpRR(name, dnsrr.NIDResource{Preference: 10, NodeID: n})
}

func l64RR(name string, pref uint16, l string) dnsmessage.Resource {
	v, err := ilnp.ParseLocator64(l)
	if err != nil {
		panic(err)
	}
	return ilnpRR(name, dnsrr.L64Resource{Preference: pref, Locator: v})
}

func l32RR(name string, l string) dnsmessage.Resource {
	v, err := ilnp.ParseLocator32(l)
	if err != nil {
		panic(err)
	}
	return ilnpRR(name, dnsrr.L32Resource{Preference: 10, Locator: v})
}

// loopbackRR is an A record for 127.0.0.1, where the fallback listener runs.
func loopbackRR(name string) dnsmessage.Resource {
	return dnstest.RR(name, 60, &dnsmessage.AResource{A: [4]byte{127, 0, 0, 1}})
}

func aaaaRR(name, addr string) dnsmessage.Resource {
	return dnstest.RR(name, 60, &dnsmessage.AAAAResource{AAAA: netip.MustParseAddr(addr).As16()})
}

// zone serves the dial tests. A records point the fallback at loopback.
var zone = []dnsmessage.Resource{
	nidRR("node.ilnp.test.", nid),
	l64RR("node.ilnp.test.", 20, "2001:db8:2140:2000"),
	l64RR("node.ilnp.test.", 10, "2001:db8:1140:1000"),
	loopbackRR("node.ilnp.test."),

	nidRR("mobile.ilnp.test.", nid),
	ilnpRR("mobile.ilnp.test.", dnsrr.LPResource{Preference: 20, FQDN: dnsmessage.MustNewName("site2.ilnp.test.")}),
	ilnpRR("mobile.ilnp.test.", dnsrr.LPResource{Preference: 10, FQDN: dnsmessage.MustNewName("site.ilnp.test.")}),
	l64RR("site.ilnp.test.", 10, "2001:db8:8140:8000"),
	l64RR("site2.ilnp.test.", 10, "2001:db8:9140:9000"),

	nidRR("v4.ilnp.test.", nid),
	l32RR("v4.ilnp.test.", "192.0.2.1"),
	nidRR("noloc.ilnp.test.", nid),
	loopbackRR("plain.ilnp.test."),
	aaaaRR("plain.ilnp.test.", "2001:db8::1"),
	loopbackRR("web.ilnp.test."),
	loopbackRR("broken.ilnp.test."),
	// The search list turns broken.ilnp.test into this NODATA name after
	// the as-is query fails.
	loopbackRR("broken.ilnp.test.ilnp.test."),
}

const (
	n10 = "2001:db8:1140:1000:14:4fff:ff20:ee64"
	n20 = "2001:db8:2140:2000:14:4fff:ff20:ee64"
	m10 = "2001:db8:8140:8000:14:4fff:ff20:ee64"
	m20 = "2001:db8:9140:9000:14:4fff:ff20:ee64"
)

// handler answers from zone but fails NID queries for broken.ilnp.test, whose
// A record still resolves: a wrongful fallback would then connect.
func handler() dnstest.Handler {
	z := dnstest.Zone(zone)
	return func(network string, req dnsmessage.Message) dnstest.Reply {
		if len(req.Questions) == 1 && req.Questions[0].Name.String() == "broken.ilnp.test." &&
			req.Questions[0].Type == dnsrr.TypeNID {
			return dnstest.Reply{Msg: dnstest.ReplyTo(req, dnsmessage.RCodeServerFailure)}
		}
		return z(network, req)
	}
}

// outcome is how a candidate answers. Zero sizes mean the size dialled.
type outcome struct {
	err            error
	size, peerSize int
}

func TestDialContext(t *testing.T) {
	dns := dnstest.NewServer(t, handler())
	r := &resolver.Resolver{Config: &resolver.Config{Servers: []string{dns.Addr}, Search: []string{"ilnp.test."}, Ndots: 1, Timeout: 2 * time.Second, Attempts: 1}}

	// The fallback's connections land here.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	port := l.Addr().(*net.TCPAddr).Port

	refused := errors.New("connection refused")
	bothRefused := func(err error) bool {
		var joined interface{ Unwrap() []error }
		if !errors.As(err, &joined) || len(joined.Unwrap()) != 2 {
			return false
		}
		causes := joined.Unwrap()
		return errors.Is(causes[0], refused) && errors.Is(causes[1], refused)
	}
	is := func(target error) func(error) bool {
		return func(err error) bool { return errors.Is(err, target) }
	}
	unknownNetwork := func(err error) bool {
		var u net.UnknownNetworkError
		return errors.As(err, &u)
	}
	addrError := func(err error) bool {
		var a *net.AddrError
		return errors.As(err, &a)
	}
	// A lookup failure that is not a negative answer must not fall back.
	serverFailure := func(err error) bool {
		var d *net.DNSError
		return errors.As(err, &d) && d.Name == "broken.ilnp.test" && d.IsTemporary &&
			!d.IsTimeout && !d.IsNotFound && !errors.Is(err, ErrNotILNP)
	}
	// An IP literal is rejected before any lookup.
	literal := func(err error) bool {
		return errors.Is(err, ErrNotILNP) && strings.Contains(err.Error(), "is an IP address")
	}
	timeout := func(err error) bool {
		var e net.Error
		return errors.As(err, &e) && e.Timeout()
	}
	anyErr := func(err error) bool { return err != nil }

	for _, tc := range []struct {
		id, class, description string
		network                string
		host                   string
		service                string
		nonceSize              int
		peerSize               int
		timeout                time.Duration
		fallback               bool
		outcomes               map[string]outcome
		attempts               []string
		port                   int
		// expected is nil when the dial must succeed.
		expected    func(error) bool
		viaFallback bool
	}{
		{description: "preference 10 connects first", host: "node.ilnp.test", attempts: []string{n10 + "/12"}},
		{description: "4-byte nonce", host: "node.ilnp.test", nonceSize: 4, attempts: []string{n10 + "/4"}},
		{description: "tcp6 network", network: "tcp6", host: "node.ilnp.test", attempts: []string{n10 + "/12"}},
		{description: "trailing dot", host: "node.ilnp.test.", attempts: []string{n10 + "/12"}},
		{id: "GO-001/nid", class: "positive", description: "next candidate after a refusal", host: "node.ilnp.test", outcomes: map[string]outcome{n10: {err: refused}},
			attempts: []string{n10 + "/12", n20 + "/12"}},
		{id: "GO-002/refused", class: "negative", description: "all refused never falls back", host: "node.ilnp.test", fallback: true,
			outcomes: map[string]outcome{n10: {err: refused}, n20: {err: refused}},
			attempts: []string{n10 + "/12", n20 + "/12"}, expected: bothRefused},
		{description: "wrong nonce size moves on", host: "node.ilnp.test", outcomes: map[string]outcome{n10: {size: 4}},
			attempts: []string{n10 + "/12", n20 + "/12"}},
		{id: "GO-002/size", class: "negative", description: "wrong nonce size everywhere", host: "node.ilnp.test",
			outcomes: map[string]outcome{n10: {size: 4}, n20: {size: 4}},
			attempts: []string{n10 + "/12", n20 + "/12"}, expected: is(ErrNotNegotiated)},
		{description: "peer nonce of the other length accepted by default", host: "node.ilnp.test", outcomes: map[string]outcome{n10: {peerSize: 4}},
			attempts: []string{n10 + "/12"}},
		{description: "required peer nonce size", host: "node.ilnp.test", peerSize: 4, outcomes: map[string]outcome{n10: {peerSize: 4}},
			attempts: []string{n10 + "/12"}},
		{description: "wrong peer nonce size moves on", host: "node.ilnp.test", peerSize: 12, outcomes: map[string]outcome{n10: {peerSize: 4}},
			attempts: []string{n10 + "/12", n20 + "/12"}},
		{description: "wrong peer nonce size everywhere", host: "node.ilnp.test", peerSize: 4, fallback: true,
			attempts: []string{n10 + "/12", n20 + "/12"}, expected: is(ErrNotNegotiated)},
		{description: "not negotiated", host: "node.ilnp.test", outcomes: map[string]outcome{n10: {err: ErrNotNegotiated}, n20: {err: ErrNotNegotiated}},
			attempts: []string{n10 + "/12", n20 + "/12"}, expected: is(ErrNotNegotiated)},
		{id: "GO-003/unsupported-default", class: "negative", description: "kernel without ILNP stops", host: "node.ilnp.test", outcomes: map[string]outcome{n10: {err: ErrUnsupported}},
			attempts: []string{n10 + "/12"}, expected: func(err error) bool {
				return errors.Is(err, ErrUnsupported) && errors.Is(err, errors.ErrUnsupported)
			}},
		{id: "GO-003/unsupported-fallback", class: "corner", description: "kernel without ILNP falls back", host: "node.ilnp.test", fallback: true,
			outcomes: map[string]outcome{n10: {err: ErrUnsupported}}, attempts: []string{n10 + "/12"}, viaFallback: true},
		{id: "GO-001/lp", class: "positive", description: "LP targets in preference order", host: "mobile.ilnp.test", outcomes: map[string]outcome{m10: {err: refused}},
			attempts: []string{m10 + "/12", m20 + "/12"}},
		{description: "named port", host: "node.ilnp.test", service: "https", port: 443, attempts: []string{n10 + "/12"}},
		{description: "IPv4 literal", host: "127.0.0.1", expected: literal},
		{description: "IPv6 literal", host: n10, expected: literal},
		{description: "IP literal falls back", host: "127.0.0.1", fallback: true, viaFallback: true},
		{id: "GO-003/negative-DNS-default", class: "negative", description: "NODATA without fallback",
			host: "web.ilnp.test", expected: is(ErrNotILNP)},
		{id: "GO-003/negative-DNS-fallback", class: "corner", description: "NODATA with explicit fallback",
			host: "web.ilnp.test", fallback: true, viaFallback: true},
		{description: "AAAA only", host: "plain.ilnp.test", expected: is(ErrNotILNP)},
		{description: "AAAA only falls back with the name", host: "plain.ilnp.test", fallback: true, viaFallback: true},
		{description: "no such host", host: "absent.ilnp.test", expected: is(ErrNotILNP)},
		{description: "L32 only", host: "v4.ilnp.test", expected: is(ErrNotILNP)},
		{description: "NID without locators", host: "noloc.ilnp.test", expected: is(ErrNotILNP)},
		{id: "GO-004", class: "negative", description: "server failure never falls back", host: "broken.ilnp.test", fallback: true, expected: serverFailure},
		{description: "server failure is not hidden by a NODATA search name", host: "broken.ilnp.test", expected: serverFailure},
		{description: "lookup out of time", host: "node.ilnp.test", fallback: true, timeout: time.Nanosecond, expected: timeout},
		{description: "nonce size 8", host: "node.ilnp.test", nonceSize: 8, expected: anyErr},
		{description: "negative nonce size", host: "node.ilnp.test", nonceSize: -4, expected: anyErr},
		{description: "peer nonce size 8", host: "node.ilnp.test", peerSize: 8, expected: anyErr},
		{description: "negative peer nonce size", host: "node.ilnp.test", peerSize: -12, expected: anyErr},
		{description: "udp", network: "udp", host: "node.ilnp.test", expected: unknownNetwork},
		{description: "tcp4", network: "tcp4", host: "node.ilnp.test", expected: unknownNetwork},
		{description: "missing port", host: "node.ilnp.test", service: "-", expected: addrError},
		{description: "port out of range", host: "node.ilnp.test", service: "65536", expected: anyErr},
	} {
		name := tc.id
		if name == "" {
			name = tc.description
		}
		t.Run(name, func(t *testing.T) {
			if tc.id != "" {
				t.Logf("%s (%s), expected attempts %v, fallback %t", tc.description, tc.class, tc.attempts, tc.viaFallback)
			}
			var (
				mu        sync.Mutex
				attempts  []string
				deadlines []time.Time
				ordinary  []string
			)
			d := &Dialer{Resolver: r, NonceSize: tc.nonceSize, PeerNonceSize: tc.peerSize, Timeout: tc.timeout}
			var fallbackDNS *dnstest.Server
			if tc.fallback {
				fallbackDNS = dns
				if tc.id != "" {
					// Only the original hostname resolves on the ordinary path.
					fallbackDNS = dnstest.NewServer(t, dnstest.Zone([]dnsmessage.Resource{loopbackRR(tc.host + ".")}))
				}
				viaDNS := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
					var nd net.Dialer
					return nd.DialContext(ctx, network, fallbackDNS.Addr)
				}}
				d.Fallback = &net.Dialer{Resolver: viaDNS, ControlContext: func(_ context.Context, _, address string, _ syscall.RawConn) error {
					mu.Lock()
					defer mu.Unlock()
					ordinary = append(ordinary, address)
					return nil
				}}
			}
			want := tc.port
			if want == 0 {
				want = port
			}
			d.dial = func(ctx context.Context, addr netip.AddrPort, size int) (net.Conn, Info, error) {
				mu.Lock()
				deadline, _ := ctx.Deadline()
				deadlines = append(deadlines, deadline)
				attempts = append(attempts, fmt.Sprintf("%v/%d", addr.Addr(), size))
				mu.Unlock()
				if int(addr.Port()) != want {
					return nil, Info{}, fmt.Errorf("dialled port %d, expected %d", addr.Port(), want)
				}
				o := tc.outcomes[addr.Addr().String()]
				if o.err != nil {
					return nil, Info{}, o.err
				}
				peerSize := size
				if o.peerSize != 0 {
					peerSize = o.peerSize
				}
				if o.size != 0 {
					size = o.size
				}
				a, b := net.Pipe()
				t.Cleanup(func() { _ = a.Close(); _ = b.Close() })
				return a, Info{NonceSize: size, PeerNonceSize: peerSize}, nil
			}
			network := tc.network
			if network == "" {
				network = "tcp"
			}
			address := net.JoinHostPort(tc.host, fmt.Sprint(port))
			switch tc.service {
			case "":
			case "-":
				address = tc.host
			default:
				address = net.JoinHostPort(tc.host, tc.service)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			c, err := d.DialContext(ctx, network, address)
			if c != nil {
				t.Cleanup(func() { _ = c.Close() })
			}
			mu.Lock()
			defer mu.Unlock()
			if tc.id != "" {
				t.Logf("strict attempts %v, ordinary attempts %v, error %v", attempts, ordinary, err)
				var wantOrdinary []string
				if tc.viaFallback {
					wantOrdinary = []string{l.Addr().String()}
				}
				if !slices.Equal(ordinary, wantOrdinary) {
					t.Errorf("ordinary dials %v, expected %v", ordinary, wantOrdinary)
				}
				// The ordinary lookup runs beside the ILNP one whenever a
				// fallback is configured, so its queries do not show that
				// the dial fell back. The ordinary dials above do.
				if tc.viaFallback && fallbackDNS.Queries() == 0 {
					t.Errorf("fell back without an ordinary DNS query")
				}
				if len(tc.attempts) == 2 {
					end, _ := ctx.Deadline()
					if len(deadlines) != 2 || deadlines[0].IsZero() || !deadlines[0].Before(end) || !deadlines[1].Equal(end) {
						t.Fatalf("attempt deadlines %v, expected first share then parent deadline %v", deadlines, end)
					}
				}
			}
			if tc.expected == nil && err != nil {
				t.Fatalf("DialContext: %v", err)
			}
			if tc.expected != nil {
				var op *net.OpError
				if !tc.expected(err) || !errors.As(err, &op) || c != nil {
					t.Fatalf("DialContext = %v, %v; not the expected *net.OpError", c, err)
				}
			}
			if !slices.Equal(attempts, tc.attempts) {
				t.Fatalf("attempts %v, expected %v", attempts, tc.attempts)
			}
			if err == nil {
				_, tcp := c.(*net.TCPConn)
				if tcp != tc.viaFallback {
					t.Fatalf("fallback used = %v, expected %v", tcp, tc.viaFallback)
				}
				if tcp && c.RemoteAddr().(*net.TCPAddr).Port != port {
					t.Fatalf("fallback reached %v", c.RemoteAddr())
				}
			}
		})
	}
}

func TestShare(t *testing.T) {
	for _, tc := range []struct {
		description string
		timeout     time.Duration
		remaining   int
		expected    time.Duration
	}{
		{"no deadline", 0, 3, 0},
		{"last attempt gets the rest", 10 * time.Second, 1, 10 * time.Second},
		{"two attempts split evenly", 10 * time.Second, 2, 5 * time.Second},
		{"floor of two seconds", 10 * time.Second, 10, 2 * time.Second},
		{"less than the floor left", time.Second, 3, time.Second},
		{"zero remaining", 10 * time.Second, 0, 10 * time.Second},
	} {
		t.Run(tc.description, func(t *testing.T) {
			ctx := context.Background()
			if tc.timeout > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, tc.timeout)
				defer cancel()
			}
			got, cancel := share(ctx, tc.remaining)
			defer cancel()
			deadline, ok := got.Deadline()
			if ok != (tc.expected != 0) {
				t.Fatalf("deadline set = %v, expected %v", ok, tc.expected != 0)
			}
			if left := time.Until(deadline); ok && (left > tc.expected || left < tc.expected-100*time.Millisecond) {
				t.Fatalf("share left %v, expected about %v", left, tc.expected)
			}
		})
	}
}
