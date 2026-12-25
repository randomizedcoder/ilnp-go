package ilnpnet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
	"github.com/randomizedcoder/ilnp-go/resolver"
)

// loopback6 listens on [::1] and accepts until the test ends.
func loopback6(t *testing.T) *net.TCPAddr {
	t.Helper()
	l, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Skipf("no IPv6 loopback: %v", err)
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
	return l.Addr().(*net.TCPAddr)
}

// requireStockKernel skips on a kernel that accepts the strict option:
// there, the KVM handover tests cover the strict path.
func requireStockKernel(t *testing.T) {
	t.Helper()
	c, err := net.ListenPacket("udp6", "[::1]:0")
	if err != nil {
		t.Skipf("no IPv6: %v", err)
	}
	defer c.Close()
	raw, err := c.(*net.UDPConn).SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	// UDP gets EOPNOTSUPP from an ILNP kernel, ENOPROTOOPT from a stock one.
	if err := setStrict(raw, 12); !errors.Is(err, ErrUnsupported) {
		t.Skipf("kernel answers the strict option with %v", err)
	}
}

func TestStockKernel(t *testing.T) {
	requireStockKernel(t)
	addr := loopback6(t)
	// The loopback I-LV ::1 is locator 0 and NID 0:0:0:1.
	dns := dnstest.NewServer(t, dnstest.Zone([]dnsmessage.Resource{
		nidRR("loop.ilnp.test.", "0:0:0:1"),
		l64RR("loop.ilnp.test.", 10, "0:0:0:0"),
		aaaaRR("loop.ilnp.test.", "::1"),
	}))
	r := &resolver.Resolver{Config: &resolver.Config{Servers: []string{dns.Addr}, Ndots: 1, Timeout: 2 * time.Second, Attempts: 1}}
	viaDNS := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, dns.Addr)
	}}
	address := net.JoinHostPort("loop.ilnp.test", strconv.Itoa(addr.Port))

	plain, err := net.Dial("tcp6", addr.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = plain.Close() })
	piped, other := net.Pipe()
	t.Cleanup(func() { _ = piped.Close(); _ = other.Close() })

	for _, tc := range []struct {
		description string
		run         func() error
		expected    func(error) bool
	}{
		{"strict dial reports the missing kernel support", func() error {
			_, _, err := dialStrict(context.Background(), addr.AddrPort(), 12)
			return err
		}, func(err error) bool { return errors.Is(err, ErrUnsupported) }},
		{"strict Dialer does not downgrade", func() error {
			c, err := (&Dialer{Resolver: r}).Dial("tcp", address)
			if c != nil {
				_ = c.Close()
			}
			return err
		}, func(err error) bool { return errors.Is(err, errors.ErrUnsupported) }},
		{"Dialer with Fallback connects ordinarily", func() error {
			c, err := (&Dialer{Resolver: r, Fallback: &net.Dialer{Resolver: viaDNS}}).Dial("tcp6", address)
			if err == nil {
				defer c.Close()
				if _, err := ConnInfo(c); !errors.Is(err, ErrUnsupported) {
					return errors.New("fallback connection claims ILNP")
				}
			}
			return err
		}, func(err error) bool { return err == nil }},
		{"strict listener reports the missing kernel support", func() error {
			l, err := (&ListenConfig{}).Listen(context.Background(), "tcp6", "[::1]:0")
			if l != nil {
				_ = l.Close()
				return errors.New("strict listener opened on a stock kernel")
			}
			var op *net.OpError
			if !errors.As(err, &op) {
				return fmt.Errorf("not a *net.OpError: %w", err)
			}
			return err
		}, func(err error) bool { return errors.Is(err, errors.ErrUnsupported) }},
		// With conntrack, netfilter answers option 80 for this socket.
		{"ConnInfo on ordinary TCP", func() error {
			_, err := ConnInfo(plain)
			return err
		}, func(err error) bool { return errors.Is(err, ErrUnsupported) }},
		{"ConnInfo on a pipe", func() error {
			_, err := ConnInfo(piped)
			return err
		}, func(err error) bool { return err != nil && !errors.Is(err, ErrUnsupported) }},
	} {
		t.Run(tc.description, func(t *testing.T) {
			if err := tc.run(); !tc.expected(err) {
				t.Fatalf("unexpected error %v", err)
			}
		})
	}
}
