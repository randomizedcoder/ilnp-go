// Command ilnp-probe exchanges numbered 64-byte frames on one strict TCP6
// connection. Stdin requests a fresh marker. Stdout confirms its exact echo.
package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"net/netip"
	"os"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"github.com/randomizedcoder/ilnp-go/resolver"
)

// Private to the v7.4 experimental UAPI and the x86_64 guest.
const (
	strictOpt = 79
	infoOpt   = 80
	cookieOpt = 57
)

func strict(size int) func(string, string, syscall.RawConn) error {
	return func(network, _ string, raw syscall.RawConn) error {
		if network != "tcp6" {
			return fmt.Errorf("unexpected network %s", network)
		}
		var err error
		if e := raw.Control(func(fd uintptr) {
			err = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IPV6, strictOpt, size)
		}); e != nil {
			return e
		}
		return err
	}
}

type info struct {
	Negotiated, Size uint32
	Local, Peer      [16]byte
}

func option[T info | uint64](fd uintptr, level, opt uintptr, v *T) error {
	// The only supported result types have 8 and 40 byte layouts.
	size := uint32(unsafe.Sizeof(*v))                                                                                                      // #nosec G115 -- constrained above
	_, _, errno := syscall.Syscall6(syscall.SYS_GETSOCKOPT, fd, level, opt, uintptr(unsafe.Pointer(v)), uintptr(unsafe.Pointer(&size)), 0) // #nosec G103 -- syscall writes only the two fixed-size output buffers
	if errno != 0 {
		return errno
	}
	if uintptr(size) != unsafe.Sizeof(*v) {
		return fmt.Errorf("short socket option %d", opt)
	}
	return nil
}

type identity struct {
	cookie      uint64
	local, peer netip.AddrPort
}

func address(sa syscall.Sockaddr, err error) (netip.AddrPort, error) {
	if err != nil {
		return netip.AddrPort{}, err
	}
	a, ok := sa.(*syscall.SockaddrInet6)
	if !ok || a.Port < 1 || a.Port > 65535 {
		return netip.AddrPort{}, fmt.Errorf("expected IPv6 TCP endpoint")
	}
	return netip.AddrPortFrom(netip.AddrFrom16(a.Addr), uint16(a.Port)), nil
}

func (first *identity) check(c *net.TCPConn, size int, seq uint64) error {
	raw, err := c.SyscallConn()
	if err != nil {
		return err
	}
	var got identity
	var status info
	if e := raw.Control(func(fd uintptr) {
		if err = option(fd, syscall.SOL_SOCKET, cookieOpt, &got.cookie); err != nil {
			return
		}
		if err = option(fd, syscall.IPPROTO_IPV6, infoOpt, &status); err != nil {
			return
		}
		if got.local, err = address(syscall.Getsockname(int(fd))); err != nil {
			return
		}
		got.peer, err = address(syscall.Getpeername(int(fd)))
	}); e != nil {
		return e
	}
	if err != nil {
		return err
	}
	if got.cookie == 0 || status.Negotiated != 1 || int(status.Size) != size {
		return fmt.Errorf("strict mode not negotiated")
	}
	if seq == 0 {
		*first = got
	}
	if *first != got {
		return fmt.Errorf("socket identity changed")
	}
	log.Printf("frame=%d cookie=%d socket=%v remote=%v nonce_size=%d local=%v peer=%v", seq, got.cookie, got.local, got.peer, size, netip.AddrFrom16(status.Local), netip.AddrFrom16(status.Peer))
	return nil
}

func open(ctx context.Context, role, addr, port string, size int) (net.Conn, error) {
	set := strict(size)
	if role == "server" {
		lc := net.ListenConfig{Control: set}
		lc.SetMultipathTCP(false)
		l, err := lc.Listen(ctx, "tcp6", net.JoinHostPort(addr, port))
		if err != nil {
			return nil, err
		}
		defer l.Close()
		fmt.Println("listening")
		c, err := l.Accept()
		if err == nil {
			log.Print("accepted")
		}
		return c, err
	}
	if role != "client" {
		return nil, fmt.Errorf("invalid role")
	}
	r := resolver.Resolver{Config: &resolver.Config{Servers: []string{"127.0.0.1:5353"}, Attempts: 1, Timeout: 2 * time.Second}}
	records, err := r.LookupILNP(ctx, "node.ilnp.test.")
	if err != nil {
		return nil, err
	}
	candidates := records.Candidates()
	if len(candidates) == 0 || candidates[0].LocatorPreference != 10 || candidates[0].ILV.String() != addr {
		return nil, fmt.Errorf("unexpected DNS candidates %v", candidates)
	}
	dest := net.JoinHostPort(candidates[0].ILV.String(), port)
	log.Print("dial")
	d := net.Dialer{ControlContext: func(_ context.Context, n, a string, c syscall.RawConn) error { return set(n, a, c) }}
	d.SetMultipathTCP(false)
	return d.DialContext(ctx, "tcp6", dest)
}

func run(role, addr, port string, size int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	conn, err := open(ctx, role, addr, port, size)
	if err != nil {
		return err
	}
	defer conn.Close()
	c, ok := conn.(*net.TCPConn)
	if !ok {
		return fmt.Errorf("expected TCP")
	}
	var first identity
	if err = first.check(c, size, 0); err != nil {
		return err
	}
	markers := make(chan string)
	if role == "client" {
		go func() {
			defer close(markers)
			scanner := bufio.NewScanner(os.Stdin)
			for scanner.Scan() {
				markers <- scanner.Text()
			}
		}()
		fmt.Println("connected")
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	last := time.Now()
	for seq := uint64(1); ; seq++ {
		var frame, echo [64]byte
		var marker string
		if role == "client" {
			select {
			case <-ticker.C:
			case m, ok := <-markers:
				if !ok {
					return io.ErrUnexpectedEOF
				}
				if m == "pause" {
					fmt.Println("paused")
					<-markers
					return io.EOF
				}
				if len(m) != 32 {
					return fmt.Errorf("invalid marker")
				}
				marker = m
			}
			binary.BigEndian.PutUint64(frame[:], seq)
			copy(frame[8:], marker)
		}
		if err = c.SetDeadline(last.Add(5 * time.Second)); err != nil {
			return err
		}
		if role == "server" {
			if _, err = io.ReadFull(c, frame[:]); err != nil {
				return err
			}
			if binary.BigEndian.Uint64(frame[:]) != seq {
				return fmt.Errorf("frame sequence mismatch")
			}
		}
		if _, err = c.Write(frame[:]); err != nil {
			return err
		}
		if role == "client" {
			if _, err = io.ReadFull(c, echo[:]); err != nil {
				return err
			}
			if echo != frame {
				return fmt.Errorf("echo mismatch")
			}
		}
		if role == "client" {
			log.Printf("gap_us=%d", time.Since(last).Microseconds())
		}
		last = time.Now()
		if err = first.check(c, size, seq); err != nil {
			return err
		}
		if marker != "" {
			fmt.Println(marker)
		}
	}
}

func main() {
	log.SetFlags(log.Lmicroseconds)
	if len(os.Args) != 5 {
		log.Fatal("usage: ilnp-probe client|server address nonce-size port")
	}
	size, err := strconv.Atoi(os.Args[3])
	if err != nil || (size != 4 && size != 12) {
		log.Fatal("invalid nonce length")
	}
	if err = run(os.Args[1], os.Args[2], os.Args[4], size); err != nil {
		log.Fatal(err)
	}
}
