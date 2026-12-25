package ilnpnet

import (
	"context"
	"net"
	"net/netip"
	"time"
)

// addrLookup is the result of resolving a host to ordinary IP addresses.
type addrLookup struct {
	addrs []netip.Addr
	err   error
}

// lookupAddrs resolves host for the fallback in the background, so that
// the answer is ready when the ILNP lookup comes back negative. Cancelling
// ctx abandons the lookup. For network "tcp6" only IPv6 addresses are kept.
func (d *Dialer) lookupAddrs(ctx context.Context, network, host string) <-chan addrLookup {
	done := make(chan addrLookup, 1)
	r := d.Fallback.Resolver
	if r == nil {
		r = net.DefaultResolver
	}
	go func() {
		ips, err := r.LookupIPAddr(ctx, host)
		done <- addrLookup{addrs: ordinaryAddrs(network, ips), err: err}
	}()
	return done
}

// ordinaryAddrs converts a resolver's answer, keeping its order and zones.
func ordinaryAddrs(network string, ips []net.IPAddr) []netip.Addr {
	var addrs []netip.Addr
	for _, ip := range ips {
		a, ok := netip.AddrFromSlice(ip.IP)
		if !ok {
			continue
		}
		a = a.Unmap()
		if network == "tcp6" && a.Is4() {
			continue
		}
		addrs = append(addrs, a.WithZone(ip.Zone))
	}
	return addrs
}

// defaultFallbackDelay is how long the first address family gets before
// the other is tried as well, as in package net (RFC 6555).
const defaultFallbackDelay = 300 * time.Millisecond

// dialOrdinary connects to the first of addrs that answers, the way
// net.Dialer does for a name. The addresses are tried in order. When they
// span both families and network is "tcp", the family of the first address
// starts and the other joins after Fallback.FallbackDelay, or at once if
// the first family fails sooner; the first connection wins. Fallback's
// Timeout and Deadline bound all the attempts together.
func (d *Dialer) dialOrdinary(ctx context.Context, network, host string, addrs []netip.Addr, port uint16) (net.Conn, error) {
	if len(addrs) == 0 {
		return nil, &net.OpError{Op: "dial", Net: network, Err: &net.AddrError{Err: "no suitable address found", Addr: host}}
	}
	f := d.Fallback
	if f.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, f.Timeout)
		defer cancel()
	}
	if !f.Deadline.IsZero() {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, f.Deadline)
		defer cancel()
	}
	primaries, others := addrs, []netip.Addr(nil)
	if network == "tcp" && f.FallbackDelay >= 0 {
		primaries, others = byFamily(addrs)
	}
	if len(others) == 0 {
		return d.dialSerial(ctx, network, primaries, port)
	}
	delay := f.FallbackDelay
	if delay == 0 {
		delay = defaultFallbackDelay
	}

	// Cancelling ctx stops the losing family. A loser that connects anyway
	// finds returned closed and closes its connection.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	returned := make(chan struct{})
	defer close(returned)
	type result struct {
		conn    net.Conn
		err     error
		primary bool
	}
	results := make(chan result)
	race := func(addrs []netip.Addr, primary bool) {
		conn, err := d.dialSerial(ctx, network, addrs, port)
		select {
		case results <- result{conn, err, primary}:
		case <-returned:
			if conn != nil {
				_ = conn.Close()
			}
		}
	}
	go race(primaries, true)
	timer := time.NewTimer(delay)
	defer timer.Stop()
	var (
		othersStarted bool
		failed        int
		primaryErr    error
	)
	for {
		select {
		case <-timer.C:
			othersStarted = true
			go race(others, false)
		case res := <-results:
			if res.err == nil {
				return res.conn, nil
			}
			failed++
			if res.primary {
				primaryErr = res.err
			}
			if failed == 2 {
				return nil, primaryErr
			}
			if !othersStarted {
				// The first family failed before the delay ran out.
				timer.Stop()
				othersStarted = true
				go race(others, false)
			}
		}
	}
}

// dialSerial tries addrs in order, giving each a share of ctx's deadline,
// and returns the first connection or the first error.
func (d *Dialer) dialSerial(ctx context.Context, network string, addrs []netip.Addr, port uint16) (net.Conn, error) {
	dial := d.ordinary
	if dial == nil {
		dial = d.Fallback.DialContext
	}
	var first error
	for i, a := range addrs {
		actx, cancel := share(ctx, len(addrs)-i)
		conn, err := dial(actx, network, netip.AddrPortFrom(a, port).String())
		cancel()
		if err == nil {
			return conn, nil
		}
		if first == nil {
			first = err
		}
		if ctx.Err() != nil {
			break
		}
	}
	return nil, first
}

// byFamily splits addrs into those of the first address's family and the
// rest, keeping the order within each.
func byFamily(addrs []netip.Addr) (primaries, others []netip.Addr) {
	for _, a := range addrs {
		if a.Is4() == addrs[0].Is4() {
			primaries = append(primaries, a)
		} else {
			others = append(others, a)
		}
	}
	return primaries, others
}
