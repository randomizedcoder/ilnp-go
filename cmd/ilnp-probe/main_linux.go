// Command ilnp-probe exchanges numbered 64-byte frames on one strict TCP6
// connection. Stdin requests a fresh marker. Stdout confirms its exact echo.
//
// By default it opts in with raw socket options. With -ilnpnet it dials
// through ilnpnet.Dialer, without fallback, listens with
// ilnpnet.ListenConfig and reads the path from ilnpnet.ConnInfo.
//
// The client looks a name up and dials what it finds. -dns names the
// server, as address:port, or "system" for /etc/resolv.conf. -name is
// the name. The defaults are the handover lab's. A server ignores both.
//
// With -fallback the -ilnpnet client dials ordinary IPv6 when the name has
// no ILNP records. It then prints "ordinary" and the address it reached,
// and closes: whatever listens there is no probe.
package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"flag"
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

	"github.com/randomizedcoder/ilnp-go/ilnpnet"
	"github.com/randomizedcoder/ilnp-go/resolver"
)

// config is the parsed command line.
type config struct {
	role, addr, port string
	size             int
	ilnpnet          bool
	// dns is the client's DNS server, "address:port" or systemDNS.
	// name is what the client looks up.
	dns, name string
	// fallback lets the ilnpnet client use ordinary IP.
	fallback bool
}

const (
	usage = "usage: ilnp-probe [-ilnpnet [-fallback]] [-dns address:port|system] [-name host] client|server address nonce-size port"
	// The handover lab's server and name.
	defaultDNS  = "127.0.0.1:5353"
	defaultName = "node.ilnp.test."
	// systemDNS, as the -dns value, takes the servers, the search list
	// and the timeouts from /etc/resolv.conf.
	systemDNS = "system"
)

func parse(args []string) (config, error) {
	fs := flag.NewFlagSet("ilnp-probe", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var cfg config
	fs.BoolVar(&cfg.ilnpnet, "ilnpnet", false, "use the ilnpnet package")
	fs.StringVar(&cfg.dns, "dns", defaultDNS, "the client's DNS server: address:port, or system")
	fs.StringVar(&cfg.name, "name", defaultName, "the name the client looks up")
	fs.BoolVar(&cfg.fallback, "fallback", false, "with -ilnpnet: dial ordinary IPv6 when the name has no ILNP records")
	if err := fs.Parse(args); err != nil || fs.NArg() != 4 {
		return config{}, errors.New(usage)
	}
	cfg.role, cfg.addr, cfg.port = fs.Arg(0), fs.Arg(1), fs.Arg(3)
	if cfg.role != "client" && cfg.role != "server" {
		return config{}, errors.New("invalid role")
	}
	if _, err := netip.ParseAddr(cfg.addr); err != nil {
		return config{}, fmt.Errorf("invalid address: %w", err)
	}
	size, err := strconv.Atoi(fs.Arg(2))
	if err != nil || (size != 4 && size != 12) {
		return config{}, errors.New("invalid nonce length")
	}
	cfg.size = size
	if p, err := strconv.Atoi(cfg.port); err != nil || p < 1 || p > 65535 {
		return config{}, errors.New("invalid port")
	}
	if cfg.dns != systemDNS {
		server, err := netip.ParseAddrPort(cfg.dns)
		if err != nil || server.Port() == 0 {
			return config{}, errors.New("invalid DNS server")
		}
		cfg.dns = server.String()
	}
	if cfg.name == "" {
		return config{}, errors.New("invalid name")
	}
	if cfg.fallback && !cfg.ilnpnet {
		return config{}, errors.New("-fallback needs -ilnpnet")
	}
	return cfg, nil
}

// Private to the v7.4 experimental UAPI and the x86_64 guest.
const (
	strictOpt = 79
	infoOpt   = 81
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
	PeerSize         uint32
}

func option[T info | uint64](fd uintptr, level, opt uintptr, v *T) error {
	// The only supported result types have 8 and 44 byte layouts.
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

// fromConnInfo converts ilnpnet's report into the layout compare checks.
func fromConnInfo(i ilnpnet.Info, err error) (info, error) {
	if err != nil {
		return info{}, err
	}
	if !i.Local.Is6() || !i.Peer.Is6() || i.Local.Is4In6() || i.Peer.Is4In6() {
		return info{}, fmt.Errorf("ilnpnet reported locators %v, %v", i.Local, i.Peer)
	}
	if i.NonceSize < 0 || i.NonceSize > 12 || i.PeerNonceSize < 0 || i.PeerNonceSize > 12 {
		return info{}, fmt.Errorf("ilnpnet reported nonce sizes %d, %d", i.NonceSize, i.PeerNonceSize)
	}
	return info{
		Negotiated: 1,
		Size:       uint32(i.NonceSize),     // #nosec G115 -- bounded above
		PeerSize:   uint32(i.PeerNonceSize), // #nosec G115 -- bounded above
		Local:      i.Local.As16(),
		Peer:       i.Peer.As16(),
	}, nil
}

func (first *identity) check(c *net.TCPConn, size int, seq uint64, viaILNPNet bool) error {
	raw, err := c.SyscallConn()
	if err != nil {
		return err
	}
	var got identity
	var status info
	if viaILNPNet {
		if status, err = fromConnInfo(ilnpnet.ConnInfo(c)); err != nil {
			return err
		}
	}
	if e := raw.Control(func(fd uintptr) {
		if err = option(fd, syscall.SOL_SOCKET, cookieOpt, &got.cookie); err != nil {
			return
		}
		if !viaILNPNet {
			if err = option(fd, syscall.IPPROTO_IPV6, infoOpt, &status); err != nil {
				return
			}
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
	if err = first.compare(got, status, size, seq); err != nil {
		return err
	}
	api := ""
	if viaILNPNet {
		api = " api=ilnpnet"
	}
	log.Printf("frame=%d cookie=%d socket=%v remote=%v nonce_size=%d local=%v peer=%v%s", seq, got.cookie, got.local, got.peer, size, netip.AddrFrom16(status.Local), netip.AddrFrom16(status.Peer), api)
	return nil
}

// compare requires strict mode with the requested nonce size in both
// directions and, after
// frame 0 records it, the same cookie and endpoints on every frame.
func (first *identity) compare(got identity, status info, size int, seq uint64) error {
	if got.cookie == 0 || status.Negotiated != 1 || int(status.Size) != size || int(status.PeerSize) != size {
		return fmt.Errorf("strict mode not negotiated")
	}
	if seq == 0 {
		*first = got
	}
	if *first != got {
		return fmt.Errorf("socket identity changed")
	}
	return nil
}

// lookups returns the client's resolver. With a named server it asks once
// and waits two seconds, so a failed lookup ends inside the deadline of
// the connection.
func (cfg config) lookups() *resolver.Resolver {
	if cfg.dns == systemDNS {
		return &resolver.Resolver{}
	}
	return &resolver.Resolver{Config: &resolver.Config{Servers: []string{cfg.dns}, Attempts: 1, Timeout: 2 * time.Second}}
}

// ordinary returns the dialer the -fallback client falls back to. It looks
// names up through the same DNS server as the ILNP lookup.
func (cfg config) ordinary() *net.Dialer {
	d := &net.Dialer{}
	if cfg.dns != systemDNS {
		d.Resolver = &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, cfg.dns)
		}}
	}
	return d
}

// isOrdinary reports a connection that is no ILNP session: the dialer took
// its fallback.
func isOrdinary(c net.Conn) bool {
	_, err := ilnpnet.ConnInfo(c)
	return errors.Is(err, ilnpnet.ErrNotNegotiated) || errors.Is(err, ilnpnet.ErrUnsupported)
}

// target looks cfg.name up and returns the address the client dials.
func target(ctx context.Context, cfg config) (netip.Addr, error) {
	records, err := cfg.lookups().LookupILNP(ctx, cfg.name)
	if err != nil {
		return netip.Addr{}, err
	}
	return pick(records.Candidates(), cfg.addr)
}

// pick returns the only address the client may dial: the first DNS
// candidate, which must have locator preference 10 and be addr.
func pick(candidates []resolver.Candidate, addr string) (netip.Addr, error) {
	want, err := netip.ParseAddr(addr)
	if err != nil || len(candidates) == 0 || candidates[0].LocatorPreference != 10 || candidates[0].ILV != want {
		return netip.Addr{}, fmt.Errorf("unexpected DNS candidates %v", candidates)
	}
	return want, nil
}

// openILNPNet is open through the ilnpnet package. The client dials the
// name, never falls back and must land on addr.
func openILNPNet(ctx context.Context, cfg config) (net.Conn, error) {
	role, addr, port, size := cfg.role, cfg.addr, cfg.port, cfg.size
	if role == "server" {
		lc := ilnpnet.ListenConfig{NonceSize: size, PeerNonceSize: size, OnReject: func(remote net.Addr, err error) {
			log.Printf("rejected %v: %v", remote, err)
		}}
		l, err := lc.Listen(ctx, "tcp6", net.JoinHostPort(addr, port))
		if err != nil {
			return nil, err
		}
		defer l.Close()
		fmt.Println("listening")
		c, _, err := l.AcceptILNP()
		if err == nil {
			log.Print("accepted")
		}
		return c, err
	}
	if role != "client" {
		return nil, fmt.Errorf("invalid role")
	}
	want, err := netip.ParseAddr(addr)
	if err != nil {
		return nil, err
	}
	d := ilnpnet.Dialer{Resolver: cfg.lookups(), NonceSize: size, PeerNonceSize: size}
	if cfg.fallback {
		d.Fallback = cfg.ordinary()
	}
	log.Print("dial")
	c, err := d.DialContext(ctx, "tcp6", net.JoinHostPort(cfg.name, port))
	if err != nil {
		return nil, err
	}
	if cfg.fallback && isOrdinary(c) {
		return c, nil
	}
	i, err := ilnpnet.ConnInfo(c)
	if err == nil && i.Peer != want {
		err = fmt.Errorf("dialled %v, expected %v", i.Peer, want)
	}
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

func open(ctx context.Context, cfg config) (net.Conn, error) {
	role, addr, port, size := cfg.role, cfg.addr, cfg.port, cfg.size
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
	found, err := target(ctx, cfg)
	if err != nil {
		return nil, err
	}
	dest := net.JoinHostPort(found.String(), port)
	log.Print("dial")
	d := net.Dialer{ControlContext: func(_ context.Context, n, a string, c syscall.RawConn) error { return set(n, a, c) }}
	d.SetMultipathTCP(false)
	return d.DialContext(ctx, "tcp6", dest)
}

func run(cfg config) error {
	role, size := cfg.role, cfg.size
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	opener := open
	if cfg.ilnpnet {
		opener = openILNPNet
	}
	conn, err := opener(ctx, cfg)
	if err != nil {
		return err
	}
	defer conn.Close()
	if cfg.fallback && role == "client" && isOrdinary(conn) {
		fmt.Printf("ordinary %v\n", conn.RemoteAddr())
		return nil
	}
	c, ok := conn.(*net.TCPConn)
	if !ok {
		return fmt.Errorf("expected TCP")
	}
	var first identity
	verify := func(seq uint64) error { return first.check(c, size, seq, cfg.ilnpnet) }
	if err = verify(0); err != nil {
		return err
	}
	markers := make(chan string)
	go func() {
		defer close(markers)
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			markers <- scanner.Text()
		}
	}()
	if role == "client" {
		fmt.Println("connected")
	}
	return exchange(c, role, markers, os.Stdout, 100*time.Millisecond, verify)
}

// exchange normally waits for each echo before writing the next frame.
// The pair and bulk commands send multiple records before the first read.
func exchange(c net.Conn, role string, markers <-chan string, out io.Writer, tick time.Duration, verify func(uint64) error) error {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	last := time.Now()
	var resume string
	var seq uint64
	for {
		var command string
		var frames []probeFrame
		if role == "client" {
			if resume != "" {
				command, resume = resume, ""
			} else {
				select {
				case <-ticker.C:
					frames = make([]probeFrame, 1)
					binary.BigEndian.PutUint64(frames[0][:], seq+1)
				case m, ok := <-markers:
					if !ok {
						return io.ErrUnexpectedEOF
					}
					if m == "pause" {
						fmt.Fprintln(out, "paused")
						<-markers
						return io.EOF
					}
					if m == "hold" {
						// All earlier writes have echoed. Keep the original
						// five-second deadline while the router is sampled.
						fmt.Fprintln(out, "held")
						if <-markers != "release" {
							return fmt.Errorf("expected release")
						}
						fmt.Fprintln(out, "released")
						continue
					}
					command = m
				}
			}
			if frames == nil {
				var err error
				frames, err = commandFrames(command, seq+1)
				if err != nil {
					return err
				}
			}
		}
		if err := c.SetDeadline(last.Add(5 * time.Second)); err != nil {
			return err
		}
		if role == "server" {
			frames = make([]probeFrame, 1)
			if _, err := io.ReadFull(c, frames[0][:]); err != nil {
				return err
			}
			if binary.BigEndian.Uint64(frames[0][:]) != seq+1 {
				return fmt.Errorf("frame sequence mismatch")
			}
		}
		if frames[0][63] == bulkRecord || frames[0][63] == halfCloseRecord {
			if err := bulkEcho(c, role, frames[0], out, verify); err != nil {
				return err
			}
			if role == "client" {
				log.Printf("gap_us=%d", time.Since(last).Microseconds())
			}
			if frames[0][63] == halfCloseRecord {
				return nil
			}
			seq += 64
			last = time.Now()
			continue
		}
		for i := range frames {
			if _, err := c.Write(frames[i][:]); err != nil {
				return err
			}
		}
		for _, frame := range frames {
			if role == "client" {
				var echo probeFrame
				if _, err := io.ReadFull(c, echo[:]); err != nil {
					return err
				}
				if echo != frame {
					return fmt.Errorf("echo mismatch")
				}
				log.Printf("gap_us=%d", time.Since(last).Microseconds())
			}
			last = time.Now()
			seq++
			if err := verify(seq); err != nil {
				return err
			}
		}
		switch frames[0][63] {
		case idleRecord:
			ticker.Stop()
			var err error
			resume, err = waitIdle(c, role, markers, out, seq, verify)
			if err != nil {
				return err
			}
			last = time.Now()
			ticker.Reset(tick)
		case closeRecord:
			if err := finishStream(c, role); err != nil {
				return err
			}
			if role == "client" {
				fmt.Fprintf(out, "closed %d\n", seq)
			}
			return nil
		case 0:
			if command != "" {
				fmt.Fprintln(out, command)
			}
		default:
			return fmt.Errorf("unknown frame command")
		}
	}
}

func main() {
	log.SetFlags(log.Lmicroseconds)
	cfg, err := parse(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	if err = run(cfg); err != nil {
		log.Fatal(err)
	}
}
