// Package ilnpnet dials TCP connections over ILNPv6.
//
// It is experimental. Both endpoints need a Linux kernel with the patches
// in upstream/patches/linux and CONFIG_IPV6_ILNP enabled. The package uses
// their private socket options, described in upstream/patches/linux/README.md,
// and changes when that ABI does.
//
// A Dialer resolves the name once with [resolver.Resolver.LookupILNP] and
// connects to its I-LV candidates in order on strict IPv6 sockets. It
// never downgrades to ordinary IP unless Fallback is set.
//
// A name is an ILNP host when an NID query for it returns records, and for
// no other reason. With Fallback set the Dialer also resolves the name's
// ordinary addresses, at the same time as the NID query and never in its
// place, so a host without ILNP costs no extra round trip.
package ilnpnet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"

	"github.com/randomizedcoder/ilnp-go/resolver"
)

var (
	// ErrUnsupported reports a kernel without ILNP strict sockets, or a
	// platform other than Linux. It matches [errors.ErrUnsupported].
	ErrUnsupported = fmt.Errorf("ILNPv6 strict sockets unavailable: %w", errors.ErrUnsupported)
	// ErrNotNegotiated reports a connection on which the kernel did not
	// confirm strict ILNP at the requested nonce size.
	ErrNotNegotiated = errors.New("ILNPv6 not negotiated")
	// ErrNotILNP reports an address that names no ILNPv6 node: an IP
	// literal, or a host whose lookup found no NID or no L64 locator.
	ErrNotILNP = errors.New("not an ILNPv6 host")
)

// DefaultNonceSize is the nonce length in bytes used when
// Dialer.NonceSize is zero. The kernel also accepts 4.
const DefaultNonceSize = 12

// Info is the ILNP state of a strict connection.
type Info struct {
	// NonceSize is the length in bytes of the nonce this end sends, and
	// PeerNonceSize the length the peer sends. RFC 6744 lets each end
	// choose 4 or 12 independently.
	NonceSize, PeerNonceSize int
	// Local and Peer are the current I-LVs. They change when a locator
	// moves; the socket's own addresses and cookie do not.
	Local, Peer netip.Addr
}

// A Dialer connects to ILNPv6 hosts. The zero value resolves with
// resolver.DefaultResolver, uses DefaultNonceSize and never falls back.
type Dialer struct {
	// Resolver looks up the ILNP records. Nil means
	// resolver.DefaultResolver. Its StrictErrors setting is ignored: the
	// Dialer always looks up strictly, so a failed query is never
	// mistaken for a host without ILNP records.
	Resolver *resolver.Resolver
	// NonceSize is the length in bytes, 4 or 12, of the nonce this end
	// sends. Zero means DefaultNonceSize.
	NonceSize int
	// PeerNonceSize, when 4 or 12, rejects a server that sends a nonce
	// of any other length. Zero accepts either.
	PeerNonceSize int
	// Timeout bounds the whole dial: the lookup and every attempt. Each
	// candidate gets a share of what is left, as with net.Dialer. Zero
	// means no limit beyond the context.
	Timeout time.Duration
	// Fallback, when set, dials the original address with ordinary IP
	// when it is not an ILNPv6 host (ErrNotILNP) or the kernel lacks ILNP
	// (ErrUnsupported). Nil never downgrades.
	//
	// A lookup that fails for any other reason, such as a timeout or a
	// server failure, never falls back, nor does a failed strict attempt.
	// DNS is not authenticated, so an attacker who can forge a negative
	// answer can still force the fallback.
	//
	// The Dialer resolves the host with Fallback.Resolver while the ILNP
	// lookup runs, so every dial of a name sends ordinary address queries
	// too, and drops the answer when ILNP connects. It then dials the
	// addresses itself through Fallback, in the resolver's order and with
	// the same race between address families as package net. Fallback's
	// Timeout and Deadline bound those attempts but not the lookup, which
	// the Dialer's own Timeout and the context bound.
	Fallback *net.Dialer

	// dial makes one strict attempt. Nil means dialStrict; tests replace
	// it.
	dial func(ctx context.Context, addr netip.AddrPort, nonceSize int) (net.Conn, Info, error)
	// ordinary makes one fallback attempt to an "ip:port". Nil means
	// Fallback.DialContext; tests replace it.
	ordinary func(ctx context.Context, network, address string) (net.Conn, error)
}

// Dial connects to address on network; see DialContext.
func (d *Dialer) Dial(network, address string) (net.Conn, error) {
	return d.DialContext(context.Background(), network, address)
}

// DialContext connects to address, a "host:port", on network "tcp" or
// "tcp6". The host must be an ILNP name. The returned connection keeps
// its socket addresses through handovers; use ConnInfo for the current
// I-LVs. Since the name is not replaced, a TLS client or an
// http.Transport using DialContext still verifies the original host.
func (d *Dialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	fail := func(err error) (net.Conn, error) {
		return nil, &net.OpError{Op: "dial", Net: network, Err: err}
	}
	if network != "tcp" && network != "tcp6" {
		return fail(net.UnknownNetworkError(network))
	}
	size, err := sizes(d.NonceSize, d.PeerNonceSize)
	if err != nil {
		return fail(err)
	}
	if d.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d.Timeout)
		defer cancel()
	}
	host, service, err := net.SplitHostPort(address)
	if err != nil {
		return fail(err)
	}
	port, err := net.DefaultResolver.LookupPort(ctx, "tcp", service)
	if err != nil {
		return fail(err)
	}
	if _, err := netip.ParseAddr(host); err == nil {
		if d.Fallback == nil {
			return fail(fmt.Errorf("%w: %s is an IP address", ErrNotILNP, host))
		}
		return d.Fallback.DialContext(ctx, network, address)
	}
	// The ordinary addresses are looked up alongside the ILNP records, not
	// after them, so that falling back costs no extra round trip. Their
	// answer never decides whether the host is an ILNP node.
	var ordinary <-chan addrLookup
	if d.Fallback != nil {
		lctx, cancel := context.WithCancel(ctx)
		defer cancel()
		ordinary = d.lookupAddrs(lctx, network, host)
	}
	fallback := func(cause error) (net.Conn, error) {
		if d.Fallback == nil {
			return fail(cause)
		}
		found := <-ordinary
		if found.err != nil {
			return fail(found.err)
		}
		return d.dialOrdinary(ctx, network, host, found.addrs, uint16(port)) // #nosec G115 -- LookupPort returns 0..65535
	}
	// A non-strict lookup skips a search-list candidate whose query failed
	// and may then report a later candidate's negative answer. Treating
	// that as "not ILNP" would turn a server failure into a downgrade, so
	// the lookup always runs with StrictErrors.
	r := *resolver.DefaultResolver
	if d.Resolver != nil {
		r = *d.Resolver
	}
	r.StrictErrors = true
	set, err := r.LookupILNP(ctx, host)
	if err != nil {
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return fallback(fmt.Errorf("%w: %w", ErrNotILNP, err))
		}
		return fail(err)
	}
	candidates := set.Candidates()
	if len(candidates) == 0 {
		return fallback(fmt.Errorf("%w: %s has no L64 locator", ErrNotILNP, host))
	}
	dial := d.dial
	if dial == nil {
		dial = dialStrict
	}
	var errs []error
	for i, c := range candidates {
		addr := netip.AddrPortFrom(c.ILV, uint16(port)) // #nosec G115 -- LookupPort returns 0..65535
		actx, cancel := share(ctx, len(candidates)-i)
		conn, info, err := dial(actx, addr, size)
		cancel()
		if err == nil {
			if err = info.check(size, d.PeerNonceSize); err != nil {
				_ = conn.Close()
			}
		}
		if err == nil {
			return conn, nil
		}
		if errors.Is(err, ErrUnsupported) {
			// The kernel, not the candidate, is at fault.
			return fallback(err)
		}
		errs = append(errs, fmt.Errorf("%v: %w", addr, err))
		if ctx.Err() != nil {
			break
		}
	}
	return fail(errors.Join(errs...))
}

// minShare is the least time an attempt gets when there is that much
// left, as in package net.
const minShare = 2 * time.Second

// share gives the next of remaining attempts its part of ctx's deadline.
func share(ctx context.Context, remaining int) (context.Context, context.CancelFunc) {
	deadline, ok := ctx.Deadline()
	if !ok || remaining <= 1 {
		return context.WithCancel(ctx)
	}
	left := time.Until(deadline)
	each := left / time.Duration(remaining)
	if each < minShare {
		each = min(minShare, left)
	}
	return context.WithTimeout(ctx, each)
}

// sizes returns the nonce size this end sends, after checking both
// configured sizes. Zero means DefaultNonceSize for this end and any
// length for the peer.
func sizes(local, peer int) (int, error) {
	if local == 0 {
		local = DefaultNonceSize
	}
	if local != 4 && local != 12 {
		return 0, fmt.Errorf("ilnpnet: invalid nonce size %d", local)
	}
	if peer != 0 && peer != 4 && peer != 12 {
		return 0, fmt.Errorf("ilnpnet: invalid peer nonce size %d", peer)
	}
	return local, nil
}

// check reports whether i has the nonce sizes a Dialer or Listener asked
// for. A peer of 0 accepts either length.
func (i Info) check(local, peer int) error {
	if i.NonceSize != local {
		return fmt.Errorf("%w: nonce size %d, expected %d", ErrNotNegotiated, i.NonceSize, local)
	}
	if peer != 0 && i.PeerNonceSize != peer {
		return fmt.Errorf("%w: peer nonce size %d, expected %d", ErrNotNegotiated, i.PeerNonceSize, peer)
	}
	return nil
}
