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
	"time"
)

func TestListen(t *testing.T) {
	refused := errors.New("refused")
	unknownNetwork := func(err error) bool {
		var u net.UnknownNetworkError
		return errors.As(err, &u)
	}
	addrError := func(err error) bool {
		var a *net.AddrError
		return errors.As(err, &a)
	}
	anyErr := func(err error) bool { return err != nil }

	for _, tc := range []struct {
		description string
		network     string
		address     string
		nonceSize   int
		peerSize    int
		listenErr   error
		// opened is the "addr/size" the strict socket was asked for.
		opened   string
		expected func(error) bool
	}{
		{description: "explicit I-LV", address: "[" + n10 + "]:8080", opened: "[" + n10 + "]:8080/12"},
		{description: "wildcard", address: "[::]:8080", opened: "[::]:8080/12"},
		{description: "empty host is the IPv6 wildcard", address: ":8080", opened: "[::]:8080/12"},
		{description: "tcp6", network: "tcp6", address: "[::1]:0", opened: "[::1]:0/12"},
		{description: "4-byte nonce", address: "[::1]:1", nonceSize: 4, opened: "[::1]:1/4"},
		{description: "named port", address: "[::1]:http", opened: "[::1]:80/12"},
		{description: "highest port", address: "[::1]:65535", opened: "[::1]:65535/12"},
		{description: "link-local with zone", address: "[fe80::1%lo]:9", opened: "[fe80::1%lo]:9/12"},
		{description: "kernel refuses", address: "[::1]:0", listenErr: refused, opened: "[::1]:0/12", expected: func(err error) bool { return errors.Is(err, refused) }},
		{description: "kernel lacks ILNP", address: "[::1]:0", listenErr: ErrUnsupported, opened: "[::1]:0/12", expected: func(err error) bool { return errors.Is(err, errors.ErrUnsupported) }},
		{description: "IPv4", address: "127.0.0.1:80", expected: addrError},
		{description: "IPv4-mapped", address: "[::ffff:127.0.0.1]:80", expected: addrError},
		{description: "host name", address: "node.ilnp.test:80", expected: addrError},
		{description: "missing port", address: "[::1]", expected: addrError},
		{description: "port out of range", address: "[::1]:65536", expected: anyErr},
		{description: "nonce size 8", address: "[::1]:0", nonceSize: 8, expected: anyErr},
		{description: "negative nonce size", address: "[::1]:0", nonceSize: -12, expected: anyErr},
		{description: "required peer nonce size", address: "[::1]:0", peerSize: 4, opened: "[::1]:0/12"},
		{description: "peer nonce size 8", address: "[::1]:0", peerSize: 8, expected: anyErr},
		{description: "negative peer nonce size", address: "[::1]:0", peerSize: -4, expected: anyErr},
		{description: "udp", network: "udp", address: "[::1]:0", expected: unknownNetwork},
		{description: "tcp4", network: "tcp4", address: "[::1]:0", expected: unknownNetwork},
	} {
		t.Run(tc.description, func(t *testing.T) {
			var opened string
			lc := &ListenConfig{NonceSize: tc.nonceSize, PeerNonceSize: tc.peerSize}
			lc.listen = func(_ context.Context, addr netip.AddrPort, size int) (net.Listener, error) {
				opened = fmt.Sprintf("%v/%d", addr, size)
				if tc.listenErr != nil {
					return nil, tc.listenErr
				}
				return net.Listen("tcp", "127.0.0.1:0")
			}
			network := tc.network
			if network == "" {
				network = "tcp"
			}
			l, err := lc.Listen(context.Background(), network, tc.address)
			if l != nil {
				t.Cleanup(func() { _ = l.Close() })
			}
			switch {
			case tc.expected == nil && err != nil:
				t.Fatalf("Listen: %v", err)
			case tc.expected != nil:
				var op *net.OpError
				if !tc.expected(err) || !errors.As(err, &op) || op.Op != "listen" || l != nil {
					t.Fatalf("Listen = %v, %v; not the expected *net.OpError", l, err)
				}
			}
			if opened != tc.opened {
				t.Fatalf("opened %q, expected %q", opened, tc.opened)
			}
		})
	}
}

func TestAcceptILNP(t *testing.T) {
	peer := netip.MustParseAddr(n10)
	sent := func(size, peerSize int) func() (Info, error) {
		return func() (Info, error) { return Info{NonceSize: size, PeerNonceSize: peerSize, Peer: peer}, nil }
	}
	ok := func(size int) func() (Info, error) { return sent(size, size) }
	fails := func(err error) func() (Info, error) {
		return func() (Info, error) { return Info{}, err }
	}
	other := errors.New("getsockopt failed")

	for _, tc := range []struct {
		description string
		nonceSize   int
		peerSize    int
		// infos answers each accepted connection in turn.
		infos    []func() (Info, error)
		onReject bool
		// rejected counts the connections closed before the result.
		rejected int
		expected func(error) bool
	}{
		{description: "negotiated", infos: []func() (Info, error){ok(12)}},
		{description: "4-byte nonce", nonceSize: 4, infos: []func() (Info, error){ok(4)}},
		{description: "plain client skipped", infos: []func() (Info, error){fails(ErrNotNegotiated), ok(12)}, onReject: true, rejected: 1},
		{description: "nonce size mismatch skipped", infos: []func() (Info, error){ok(4), ok(12)}, onReject: true, rejected: 1},
		{description: "query failure skipped", infos: []func() (Info, error){fails(other), ok(12)}, onReject: true, rejected: 1},
		{description: "several rejected in a row", infos: []func() (Info, error){fails(ErrNotNegotiated), ok(4), fails(other), ok(12)}, onReject: true, rejected: 3},
		{description: "rejects without a hook", infos: []func() (Info, error){fails(ErrNotNegotiated), ok(12)}, rejected: 1},
		{description: "kernel cannot report ILNP", infos: []func() (Info, error){fails(ErrUnsupported)}, onReject: true, rejected: 1, expected: func(err error) bool { return errors.Is(err, ErrUnsupported) }},
		{description: "client nonce of the other length accepted by default", infos: []func() (Info, error){sent(12, 4)}},
		{description: "required client nonce size", peerSize: 4, infos: []func() (Info, error){sent(12, 4)}},
		{description: "client nonce size mismatch skipped", peerSize: 12, infos: []func() (Info, error){sent(12, 4), ok(12)}, onReject: true, rejected: 1},
		{description: "client nonce size unreported", peerSize: 4, infos: []func() (Info, error){sent(4, 0), sent(4, 4)}, nonceSize: 4, onReject: true, rejected: 1},
		{description: "listener closed", expected: func(err error) bool { return errors.Is(err, net.ErrClosed) }},
	} {
		t.Run(tc.description, func(t *testing.T) {
			var (
				mu      sync.Mutex
				calls   int
				reports []error
				closed  []net.Conn
			)
			lc := &ListenConfig{NonceSize: tc.nonceSize, PeerNonceSize: tc.peerSize}
			if tc.onReject {
				lc.OnReject = func(remote net.Addr, err error) {
					mu.Lock()
					defer mu.Unlock()
					if remote == nil {
						err = fmt.Errorf("no remote address: %w", err)
					}
					reports = append(reports, err)
				}
			}
			lc.listen = func(context.Context, netip.AddrPort, int) (net.Listener, error) {
				return net.Listen("tcp", "127.0.0.1:0")
			}
			lc.info = func(c net.Conn) (Info, error) {
				mu.Lock()
				defer mu.Unlock()
				f := tc.infos[calls]
				calls++
				i, err := f()
				want := tc.nonceSize
				if want == 0 {
					want = DefaultNonceSize
				}
				if err != nil || i.NonceSize != want || tc.peerSize != 0 && i.PeerNonceSize != tc.peerSize {
					closed = append(closed, c)
				}
				return i, err
			}
			l, err := lc.Listen(context.Background(), "tcp", "[::1]:0")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = l.Close() })

			var clients []net.Conn
			for range tc.infos {
				c, err := net.Dial("tcp", l.Addr().String())
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = c.Close() })
				clients = append(clients, c)
			}
			if len(tc.infos) == 0 {
				_ = l.Close()
			}

			c, i, err := l.AcceptILNP()
			if c != nil {
				t.Cleanup(func() { _ = c.Close() })
			}
			switch {
			case tc.expected == nil && err != nil:
				t.Fatalf("AcceptILNP: %v", err)
			case tc.expected != nil && (c != nil || !tc.expected(err)):
				t.Fatalf("AcceptILNP = %v, %v; not the expected error", c, err)
			}
			if err == nil && (i.Peer != peer || i.NonceSize == 0) {
				t.Fatalf("info %+v", i)
			}

			mu.Lock()
			defer mu.Unlock()
			if len(closed) != tc.rejected {
				t.Fatalf("%d rejected, expected %d", len(closed), tc.rejected)
			}
			want := 0
			if tc.onReject {
				want = tc.rejected
			}
			if len(reports) != want || slices.ContainsFunc(reports, func(e error) bool { return e == nil }) {
				t.Fatalf("OnReject reports %v, expected %d", reports, want)
			}
			// A rejected connection is closed: its client reads EOF.
			for _, rc := range closed {
				_ = rc.SetReadDeadline(time.Now().Add(time.Second))
				if _, err := rc.Read(make([]byte, 1)); !errors.Is(err, net.ErrClosed) {
					t.Fatalf("rejected connection still open: %v", err)
				}
			}
			for n := range clients[:tc.rejected] {
				_ = clients[n].SetReadDeadline(time.Now().Add(2 * time.Second))
				if _, err := clients[n].Read(make([]byte, 1)); err == nil {
					t.Fatalf("client %d still connected", n)
				}
			}
		})
	}
}
