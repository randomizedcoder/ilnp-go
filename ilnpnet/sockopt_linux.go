package ilnpnet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"syscall"
	"unsafe"
)

// Private to the experimental Linux 7.4 ABI in upstream/patches/linux.
const (
	optStrict = 79 // IPV6_ILNP_STRICT: int nonce size, before connect or listen
	// IPV6_ILNP_INFO: struct info. 80 is also netfilter's
	// IP6T_SO_ORIGINAL_DST. Without ILNP, a conntracked socket answers it
	// with a sockaddr_in6, whose leading family and port never read as 0
	// or 1, and others fail with ENOENT.
	optInfo = 80
)

// info is the 40-byte IPV6_ILNP_INFO result: two native-endian fields,
// then the current addresses in network order.
type info struct {
	Negotiated, Size uint32
	Local, Peer      [16]byte
}

func unsupported(op string, err error) error {
	if errors.Is(err, syscall.ENOPROTOOPT) {
		return ErrUnsupported
	}
	return os.NewSyscallError(op, err)
}

func setStrict(raw syscall.RawConn, size int) error {
	var err error
	if e := raw.Control(func(fd uintptr) {
		err = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IPV6, optStrict, size)
	}); e != nil {
		return e
	}
	if err != nil {
		return unsupported("setsockopt", err)
	}
	return nil
}

func dialStrict(ctx context.Context, addr netip.AddrPort, size int) (net.Conn, Info, error) {
	d := net.Dialer{ControlContext: func(_ context.Context, _, _ string, raw syscall.RawConn) error {
		return setStrict(raw, size)
	}}
	d.SetMultipathTCP(false)
	c, err := d.DialContext(ctx, "tcp6", addr.String())
	if err != nil {
		return nil, Info{}, err
	}
	i, err := ConnInfo(c)
	if err != nil {
		_ = c.Close()
		return nil, Info{}, err
	}
	return c, i, nil
}

func listenStrict(ctx context.Context, addr netip.AddrPort, size int) (net.Listener, error) {
	lc := net.ListenConfig{Control: func(_, _ string, raw syscall.RawConn) error {
		return setStrict(raw, size)
	}}
	lc.SetMultipathTCP(false)
	return lc.Listen(ctx, "tcp6", addr.String())
}

// ConnInfo reports the ILNP state of a connection from a Dialer or Listener. It
// returns ErrNotNegotiated for an ordinary connection on an ILNP kernel
// and ErrUnsupported without one.
func ConnInfo(c net.Conn) (Info, error) {
	sc, ok := c.(syscall.Conn)
	if !ok {
		return Info{}, fmt.Errorf("ilnpnet: %T is not a socket", c)
	}
	raw, err := sc.SyscallConn()
	if err != nil {
		return Info{}, err
	}
	var v info
	size := uint32(unsafe.Sizeof(v))
	var errno syscall.Errno
	if e := raw.Control(func(fd uintptr) {
		_, _, errno = syscall.Syscall6(syscall.SYS_GETSOCKOPT, fd, syscall.IPPROTO_IPV6, optInfo,
			uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&size)), 0) // #nosec G103 -- the kernel writes only v and size
	}); e != nil {
		return Info{}, e
	}
	if errno == syscall.ENOENT {
		return Info{}, ErrUnsupported
	}
	if errno != 0 {
		return Info{}, unsupported("getsockopt", errno)
	}
	if uintptr(size) != unsafe.Sizeof(v) {
		return Info{}, fmt.Errorf("ilnpnet: short IPV6_ILNP_INFO of %d bytes", size)
	}
	switch v.Negotiated {
	case 0:
		return Info{}, ErrNotNegotiated
	case 1:
	default:
		return Info{}, ErrUnsupported
	}
	return Info{NonceSize: int(v.Size), Local: netip.AddrFrom16(v.Local), Peer: netip.AddrFrom16(v.Peer)}, nil
}
