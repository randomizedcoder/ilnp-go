package ilnpnet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
)

// A ListenConfig opens strict ILNPv6 TCP listeners. The zero value uses
// DefaultNonceSize. A strict listener completes only ILNP handshakes;
// serve ordinary clients from a separate listener on another port.
type ListenConfig struct {
	// NonceSize is the length in bytes, 4 or 12, of the nonce the
	// listener's connections send; zero means DefaultNonceSize. A client
	// may still send a nonce of the other length: the experimental kernel
	// neither rejects nor reports it (see Info.NonceSize).
	NonceSize int
	// OnReject, when set, is told about each accepted connection that
	// failed the ILNP check and was closed. Accept then waits for the next
	// one rather than returning an error, which would stop a server.
	OnReject func(remote net.Addr, err error)

	// listen opens the strict socket and info reads an accepted one. Nil
	// means listenStrict and ConnInfo; tests replace them.
	listen func(ctx context.Context, addr netip.AddrPort, nonceSize int) (net.Listener, error)
	info   func(net.Conn) (Info, error)
}

// Listen announces on address, a "[host]:port" with an IPv6 literal host
// (empty means "::"), on network "tcp" or "tcp6". The socket is IPv6-only
// and opted in before listen; without kernel support it returns an error
// matching ErrUnsupported.
func (lc *ListenConfig) Listen(ctx context.Context, network, address string) (*Listener, error) {
	fail := func(err error) (*Listener, error) {
		return nil, &net.OpError{Op: "listen", Net: network, Err: err}
	}
	if network != "tcp" && network != "tcp6" {
		return fail(net.UnknownNetworkError(network))
	}
	size := lc.NonceSize
	if size == 0 {
		size = DefaultNonceSize
	}
	if size != 4 && size != 12 {
		return fail(fmt.Errorf("ilnpnet: invalid nonce size %d", size))
	}
	host, service, err := net.SplitHostPort(address)
	if err != nil {
		return fail(err)
	}
	if host == "" {
		host = "::"
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.Is6() || ip.Is4In6() {
		return fail(&net.AddrError{Err: "not an IPv6 address", Addr: host})
	}
	port, err := net.DefaultResolver.LookupPort(ctx, "tcp", service)
	if err != nil {
		return fail(err)
	}
	listen, info := lc.listen, lc.info
	if listen == nil {
		listen = listenStrict
	}
	if info == nil {
		info = ConnInfo
	}
	l, err := listen(ctx, netip.AddrPortFrom(ip, uint16(port)), size) // #nosec G115 -- LookupPort returns 0..65535
	if err != nil {
		return fail(err)
	}
	return &Listener{Listener: l, size: size, info: info, onReject: lc.OnReject}, nil
}

// A Listener is a strict ILNPv6 TCP listener. Accept returns only
// connections on which the kernel reports ILNP negotiated, with this end
// sending a nonce of the configured size.
type Listener struct {
	net.Listener
	size     int
	info     func(net.Conn) (Info, error)
	onReject func(net.Addr, error)
}

// Accept waits for the next ILNP connection.
func (l *Listener) Accept() (net.Conn, error) {
	c, _, err := l.AcceptILNP()
	return c, err
}

// AcceptILNP waits for the next ILNP connection and returns its state.
// A connection that fails the check is closed and reported to OnReject.
// An error is returned only from the underlying Accept.
func (l *Listener) AcceptILNP() (net.Conn, Info, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, Info{}, err
		}
		i, err := l.info(c)
		if err == nil && i.NonceSize != l.size {
			err = fmt.Errorf("%w: nonce size %d, expected %d", ErrNotNegotiated, i.NonceSize, l.size)
		}
		if err == nil {
			return c, i, nil
		}
		remote := c.RemoteAddr()
		_ = c.Close()
		if l.onReject != nil {
			l.onReject(remote, err)
		}
		if errors.Is(err, ErrUnsupported) {
			// The kernel cannot report ILNP state, so no connection can
			// pass; say so instead of dropping every client.
			return nil, Info{}, err
		}
	}
}
