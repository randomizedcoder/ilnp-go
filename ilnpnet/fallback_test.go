package ilnpnet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go/dnsrr"
	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
	"github.com/randomizedcoder/ilnp-go/resolver"
)

// TestFallbackLookupIsParallel checks that the ordinary address lookup
// runs beside the NID query. The ILNP server holds each NID answer until
// the ordinary server has seen a query, so a Dialer that asked for
// addresses only after the NID answer would time out.
func TestFallbackLookupIsParallel(t *testing.T) {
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

	notFound := func(err error) bool {
		var d *net.DNSError
		return errors.As(err, &d) && d.IsNotFound && !errors.Is(err, ErrNotILNP)
	}
	noAddress := func(err error) bool {
		var a *net.AddrError
		return errors.As(err, &a) && a.Addr == "web.ilnp.test"
	}
	notILNP := func(err error) bool { return errors.Is(err, ErrNotILNP) }

	for _, tc := range []struct {
		description string
		network     string
		host        string
		fallback    bool
		// expected is the path the connection took, "strict" or
		// "ordinary", or empty when expectedErr must match.
		expected    string
		expectedErr func(error) bool
		// expectedNID and expectedAddr say whether each lookup ran.
		expectedNID, expectedAddr bool
	}{
		{description: "host without ILNP: addresses are asked before the NID answer arrives",
			host: "web.ilnp.test", fallback: true, expected: "ordinary", expectedNID: true, expectedAddr: true},
		{description: "ILNP node: addresses are asked as well and the answer is dropped",
			host: "node.ilnp.test", fallback: true, expected: "strict", expectedNID: true, expectedAddr: true},
		{description: "AAAA and A but no NID: the addresses do not make it an ILNP node",
			host: "plain.ilnp.test", fallback: true, expected: "ordinary", expectedNID: true, expectedAddr: true},
		{description: "no fallback, ILNP node: no address query",
			host: "node.ilnp.test", expected: "strict", expectedNID: true},
		{description: "no fallback, host without ILNP: no address query",
			host: "web.ilnp.test", expectedErr: notILNP, expectedNID: true},
		{description: "IP literal: neither lookup",
			host: "127.0.0.1", fallback: true, expected: "ordinary"},
		{description: "name absent everywhere: the address lookup's error is returned",
			host: "absent.ilnp.test", fallback: true, expectedErr: notFound, expectedNID: true, expectedAddr: true},
		{description: "tcp6 with only an A record: no suitable address",
			network: "tcp6", host: "web.ilnp.test", fallback: true, expectedErr: noAddress, expectedNID: true, expectedAddr: true},
	} {
		t.Run(tc.description, func(t *testing.T) {
			var (
				once  sync.Once
				asked = make(chan struct{})
				mu    sync.Mutex
				late  bool
			)
			z := dnstest.Zone(zone)
			ordinaryDNS := dnstest.NewServer(t, func(network string, req dnsmessage.Message) dnstest.Reply {
				once.Do(func() { close(asked) })
				return z(network, req)
			})
			ilnpDNS := dnstest.NewServer(t, func(network string, req dnsmessage.Message) dnstest.Reply {
				if tc.fallback && len(req.Questions) == 1 && req.Questions[0].Type == dnsrr.TypeNID {
					select {
					case <-asked:
					case <-time.After(time.Second):
						mu.Lock()
						late = true
						mu.Unlock()
					}
				}
				return z(network, req)
			})
			d := &Dialer{
				Resolver: &resolver.Resolver{Config: &resolver.Config{Servers: []string{ilnpDNS.Addr}, Ndots: 1, Timeout: 3 * time.Second, Attempts: 1}},
				dial: func(context.Context, netip.AddrPort, int) (net.Conn, Info, error) {
					a, b := net.Pipe()
					t.Cleanup(func() { _ = a.Close(); _ = b.Close() })
					return a, Info{NonceSize: DefaultNonceSize, PeerNonceSize: DefaultNonceSize}, nil
				},
			}
			if tc.fallback {
				d.Fallback = &net.Dialer{Resolver: &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
					var nd net.Dialer
					return nd.DialContext(ctx, network, ordinaryDNS.Addr)
				}}}
			}
			network := tc.network
			if network == "" {
				network = "tcp"
			}
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			c, err := d.DialContext(ctx, network, net.JoinHostPort(tc.host, fmt.Sprint(port)))
			if c != nil {
				t.Cleanup(func() { _ = c.Close() })
			}
			mu.Lock()
			defer mu.Unlock()
			if late {
				t.Errorf("the NID answer was needed before any address query was sent")
			}
			if got := ilnpDNS.Queries() > 0; got != tc.expectedNID {
				t.Errorf("ILNP lookup ran = %v (%d queries), expected %v", got, ilnpDNS.Queries(), tc.expectedNID)
			}
			if got := ordinaryDNS.Queries() > 0; got != tc.expectedAddr {
				t.Errorf("address lookup ran = %v (%d queries), expected %v", got, ordinaryDNS.Queries(), tc.expectedAddr)
			}
			if tc.expectedErr != nil {
				var op *net.OpError
				if !tc.expectedErr(err) || !errors.As(err, &op) || c != nil {
					t.Fatalf("DialContext = %v, %v; not the expected *net.OpError", c, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("DialContext: %v", err)
			}
			got := "strict"
			if tcp, ok := c.RemoteAddr().(*net.TCPAddr); ok {
				got = "ordinary"
				if tcp.Port != port || !tcp.IP.IsLoopback() {
					t.Errorf("ordinary connection reached %v, expected 127.0.0.1:%d", tcp, port)
				}
			}
			if got != tc.expected {
				t.Fatalf("connected by the %s path, expected %s", got, tc.expected)
			}
		})
	}
}

// taggedConn names the address a fake ordinary attempt connected to and
// reports its Close.
type taggedConn struct {
	net.Conn
	addr   string
	closed func(string)
}

func (c *taggedConn) Close() error {
	c.closed(c.addr)
	return c.Conn.Close()
}

// TestDialOrdinary runs the fallback's connection attempts on a fake clock,
// so the moment each attempt starts is exact.
func TestDialOrdinary(t *testing.T) {
	const (
		v6a  = "[2001:db8::1]:80"
		v6b  = "[2001:db8::2]:80"
		v4a  = "192.0.2.1:80"
		v4b  = "192.0.2.2:80"
		ms   = time.Millisecond
		hang = time.Duration(-1)
	)
	refused6 := errors.New("IPv6 connection refused")
	refused4 := errors.New("IPv4 connection refused")
	// fate is how a fake attempt ends: after the delay, with err or a
	// connection. A hang lasts until the attempt is cancelled. A stubborn
	// attempt ignores cancellation, like a connect that completes just as
	// the other family wins.
	type fate struct {
		after    time.Duration
		err      error
		stubborn bool
	}
	type attempt struct {
		addr string
		at   time.Duration
	}
	for _, tc := range []struct {
		description string
		network     string
		addrs       []string
		delay       time.Duration // Fallback.FallbackDelay
		timeout     time.Duration // Fallback.Timeout
		deadline    time.Duration // Fallback.Deadline, from the start
		parent      time.Duration // the context's timeout
		fates       map[string]fate
		// expected is the address that connected, or empty when
		// expectedErr must match.
		expected    string
		expectedErr error
		// expectedNoAddress expects the *net.AddrError for an empty list.
		expectedNoAddress bool
		expectedAttempts  []attempt
		expectedElapsed   time.Duration
		expectedClosed    []string
	}{
		{description: "one IPv4 address",
			addrs: []string{"192.0.2.1"}, fates: map[string]fate{v4a: {after: 20 * ms}},
			expected: v4a, expectedAttempts: []attempt{{v4a, 0}}, expectedElapsed: 20 * ms},
		{description: "one IPv6 address with a zone",
			addrs:    []string{"fe80::1%eth0"},
			expected: "[fe80::1%eth0]:80", expectedAttempts: []attempt{{"[fe80::1%eth0]:80", 0}}},
		{description: "IPv6 connects before the delay: IPv4 is never tried",
			addrs: []string{"2001:db8::1", "192.0.2.1"}, fates: map[string]fate{v6a: {after: 299 * ms}},
			expected: v6a, expectedAttempts: []attempt{{v6a, 0}}, expectedElapsed: 299 * ms},
		{description: "IPv6 hangs: IPv4 joins after 300ms and wins",
			addrs: []string{"2001:db8::1", "192.0.2.1"}, fates: map[string]fate{v6a: {after: hang}, v4a: {after: 50 * ms}},
			expected: v4a, expectedAttempts: []attempt{{v6a, 0}, {v4a, 300 * ms}}, expectedElapsed: 350 * ms},
		{description: "IPv6 refused at once: IPv4 starts without waiting for the delay",
			addrs: []string{"2001:db8::1", "192.0.2.1"}, fates: map[string]fate{v6a: {after: 10 * ms, err: refused6}},
			expected: v4a, expectedAttempts: []attempt{{v6a, 0}, {v4a, 10 * ms}}, expectedElapsed: 10 * ms},
		{description: "IPv4 leads when the resolver puts it first",
			addrs: []string{"192.0.2.1", "2001:db8::1"}, fates: map[string]fate{v4a: {after: hang}},
			expected: v6a, expectedAttempts: []attempt{{v4a, 0}, {v6a, 300 * ms}}, expectedElapsed: 300 * ms},
		{description: "families interleaved: each keeps the resolver's order",
			addrs:    []string{"2001:db8::1", "192.0.2.1", "2001:db8::2", "192.0.2.2"},
			fates:    map[string]fate{v6a: {after: 400 * ms, err: refused6}, v6b: {after: hang}, v4a: {after: 20 * ms, err: refused4}, v4b: {after: 20 * ms}},
			expected: v4b, expectedAttempts: []attempt{{v6a, 0}, {v4a, 300 * ms}, {v4b, 320 * ms}}, expectedElapsed: 340 * ms},
		{description: "second address of the first family after the first fails",
			addrs: []string{"2001:db8::1", "2001:db8::2", "192.0.2.1"}, fates: map[string]fate{v6a: {after: 10 * ms, err: refused6}},
			expected: v6b, expectedAttempts: []attempt{{v6a, 0}, {v6b, 10 * ms}}, expectedElapsed: 10 * ms},
		{description: "custom delay",
			addrs: []string{"2001:db8::1", "192.0.2.1"}, delay: time.Second, fates: map[string]fate{v6a: {after: hang}},
			expected: v4a, expectedAttempts: []attempt{{v6a, 0}, {v4a, time.Second}}, expectedElapsed: time.Second},
		{description: "negative delay: no race, each address gets a share of the deadline",
			addrs: []string{"2001:db8::1", "192.0.2.1"}, delay: -1, parent: 10 * time.Second, fates: map[string]fate{v6a: {after: hang}},
			expected: v4a, expectedAttempts: []attempt{{v6a, 0}, {v4a, 5 * time.Second}}, expectedElapsed: 5 * time.Second},
		{description: "tcp6: no race among IPv6 addresses",
			network: "tcp6", addrs: []string{"2001:db8::1", "2001:db8::2"}, parent: 10 * time.Second, fates: map[string]fate{v6a: {after: hang}},
			expected: v6b, expectedAttempts: []attempt{{v6a, 0}, {v6b, 5 * time.Second}}, expectedElapsed: 5 * time.Second},
		{description: "every address fails early: the first family's error",
			addrs: []string{"2001:db8::1", "192.0.2.1"}, fates: map[string]fate{v6a: {after: 10 * ms, err: refused6}, v4a: {after: 10 * ms, err: refused4}},
			expectedErr: refused6, expectedAttempts: []attempt{{v6a, 0}, {v4a, 10 * ms}}, expectedElapsed: 20 * ms},
		{description: "the second family fails first: still the first family's error",
			addrs: []string{"2001:db8::1", "192.0.2.1"}, fates: map[string]fate{v6a: {after: 500 * ms, err: refused6}, v4a: {after: 10 * ms, err: refused4}},
			expectedErr: refused6, expectedAttempts: []attempt{{v6a, 0}, {v4a, 300 * ms}}, expectedElapsed: 500 * ms},
		{description: "both families connect: the later connection is closed",
			addrs: []string{"2001:db8::1", "192.0.2.1"}, fates: map[string]fate{v6a: {after: 400 * ms, stubborn: true}, v4a: {after: 50 * ms}},
			expected: v4a, expectedAttempts: []attempt{{v6a, 0}, {v4a, 300 * ms}}, expectedElapsed: 350 * ms, expectedClosed: []string{v6a}},
		{description: "Fallback.Timeout bounds both families together",
			addrs: []string{"2001:db8::1", "192.0.2.1"}, timeout: time.Second, fates: map[string]fate{v6a: {after: hang}, v4a: {after: hang}},
			expectedErr: context.DeadlineExceeded, expectedAttempts: []attempt{{v6a, 0}, {v4a, 300 * ms}}, expectedElapsed: time.Second},
		{description: "Fallback.Deadline bounds the attempts",
			addrs: []string{"192.0.2.1"}, deadline: 2 * time.Second, fates: map[string]fate{v4a: {after: hang}},
			expectedErr: context.DeadlineExceeded, expectedAttempts: []attempt{{v4a, 0}}, expectedElapsed: 2 * time.Second},
		{description: "the earlier of Timeout, Deadline and the context applies",
			addrs: []string{"192.0.2.1"}, timeout: 3 * time.Second, deadline: 2 * time.Second, parent: time.Second, fates: map[string]fate{v4a: {after: hang}},
			expectedErr: context.DeadlineExceeded, expectedAttempts: []attempt{{v4a, 0}}, expectedElapsed: time.Second},
		{description: "no addresses",
			expectedNoAddress: true},
	} {
		t.Run(tc.description, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				var (
					mu       sync.Mutex
					attempts []attempt
					closed   []string
				)
				d := &Dialer{Fallback: &net.Dialer{FallbackDelay: tc.delay, Timeout: tc.timeout}}
				if tc.deadline != 0 {
					d.Fallback.Deadline = start.Add(tc.deadline)
				}
				d.ordinary = func(ctx context.Context, _, address string) (net.Conn, error) {
					mu.Lock()
					attempts = append(attempts, attempt{address, time.Since(start)})
					mu.Unlock()
					f := tc.fates[address]
					switch {
					case f.after == hang:
						<-ctx.Done()
						return nil, ctx.Err()
					case f.stubborn:
						time.Sleep(f.after)
					default:
						select {
						case <-time.After(f.after):
						case <-ctx.Done():
							return nil, ctx.Err()
						}
					}
					if f.err != nil {
						return nil, f.err
					}
					a, b := net.Pipe()
					t.Cleanup(func() { _ = b.Close() })
					return &taggedConn{Conn: a, addr: address, closed: func(addr string) {
						mu.Lock()
						defer mu.Unlock()
						closed = append(closed, addr)
					}}, nil
				}
				var addrs []netip.Addr
				for _, a := range tc.addrs {
					addrs = append(addrs, netip.MustParseAddr(a))
				}
				network := tc.network
				if network == "" {
					network = "tcp"
				}
				ctx := t.Context()
				if tc.parent != 0 {
					var cancel context.CancelFunc
					ctx, cancel = context.WithTimeout(ctx, tc.parent)
					defer cancel()
				}
				c, err := d.dialOrdinary(ctx, network, "host.example", addrs, 80)
				elapsed := time.Since(start)
				// Let a losing attempt finish and close its connection.
				time.Sleep(time.Minute)
				synctest.Wait()

				mu.Lock()
				defer mu.Unlock()
				switch {
				case tc.expectedNoAddress:
					var a *net.AddrError
					var op *net.OpError
					if !errors.As(err, &a) || a.Addr != "host.example" || !errors.As(err, &op) || c != nil {
						t.Fatalf("dialOrdinary = %v, %v; expected an *net.AddrError for host.example", c, err)
					}
				case tc.expectedErr != nil:
					if !errors.Is(err, tc.expectedErr) || c != nil {
						t.Fatalf("dialOrdinary = %v, %v; expected error %v", c, err, tc.expectedErr)
					}
				default:
					if err != nil {
						t.Fatalf("dialOrdinary: %v", err)
					}
					if got := c.(*taggedConn).addr; got != tc.expected {
						t.Errorf("connected to %s, expected %s", got, tc.expected)
					}
				}
				// Attempts of the two families that start at the same
				// instant may be recorded in either order.
				slices.SortStableFunc(attempts, func(a, b attempt) int { return int(a.at - b.at) })
				if !slices.Equal(attempts, tc.expectedAttempts) {
					t.Errorf("attempts %v, expected %v", attempts, tc.expectedAttempts)
				}
				if elapsed != tc.expectedElapsed {
					t.Errorf("returned after %v, expected %v", elapsed, tc.expectedElapsed)
				}
				if !slices.Equal(closed, tc.expectedClosed) {
					t.Errorf("closed connections %v, expected %v", closed, tc.expectedClosed)
				}
				if c != nil {
					_ = c.(*taggedConn).Conn.Close()
				}
			})
		})
	}
}

func TestOrdinaryAddrs(t *testing.T) {
	v4 := net.IPv4(192, 0, 2, 1) // 16 bytes, IPv4-mapped
	v6 := net.ParseIP("2001:db8::1")
	for _, tc := range []struct {
		description string
		network     string
		ips         []net.IPAddr
		expected    []string
	}{
		{description: "empty answer", network: "tcp"},
		{description: "4-byte IPv4", network: "tcp", ips: []net.IPAddr{{IP: v4.To4()}}, expected: []string{"192.0.2.1"}},
		{description: "IPv4-mapped form is unmapped", network: "tcp", ips: []net.IPAddr{{IP: v4}}, expected: []string{"192.0.2.1"}},
		{description: "IPv6", network: "tcp", ips: []net.IPAddr{{IP: v6}}, expected: []string{"2001:db8::1"}},
		{description: "zone kept", network: "tcp", ips: []net.IPAddr{{IP: net.ParseIP("fe80::1"), Zone: "eth0"}}, expected: []string{"fe80::1%eth0"}},
		{description: "order kept", network: "tcp", ips: []net.IPAddr{{IP: v4}, {IP: v6}, {IP: v4.To4()}},
			expected: []string{"192.0.2.1", "2001:db8::1", "192.0.2.1"}},
		{description: "tcp6 drops IPv4, mapped or not", network: "tcp6", ips: []net.IPAddr{{IP: v4}, {IP: v6}, {IP: v4.To4()}},
			expected: []string{"2001:db8::1"}},
		{description: "tcp6 with only IPv4", network: "tcp6", ips: []net.IPAddr{{IP: v4}}},
		{description: "malformed IP skipped", network: "tcp", ips: []net.IPAddr{{IP: net.IP{1, 2, 3}}, {IP: nil}, {IP: v6}},
			expected: []string{"2001:db8::1"}},
	} {
		t.Run(tc.description, func(t *testing.T) {
			var got []string
			for _, a := range ordinaryAddrs(tc.network, tc.ips) {
				got = append(got, a.String())
			}
			if !slices.Equal(got, tc.expected) {
				t.Fatalf("ordinaryAddrs = %v, expected %v", got, tc.expected)
			}
		})
	}
}
