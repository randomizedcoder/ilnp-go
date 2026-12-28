package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/randomizedcoder/ilnp-go/ilnpnet"
	"github.com/randomizedcoder/ilnp-go/resolver"
)

const marker = "11112222333344445555666677778888"

func TestPick(t *testing.T) {
	fixed := netip.MustParseAddr("2001:db8:1140:1000:14:4fff:ff20:ee64")
	other := netip.MustParseAddr("2001:db8:1140:2000:14:4fff:ff20:ee64")
	c := func(a netip.Addr, pref uint16) resolver.Candidate {
		return resolver.Candidate{ILV: a, LocatorPreference: pref}
	}
	for _, tc := range []struct {
		description string
		candidates  []resolver.Candidate
		addr        string
		expected    netip.Addr
	}{
		{"preference 10 first", []resolver.Candidate{c(fixed, 10), c(other, 20)}, fixed.String(), fixed},
		{"only candidate", []resolver.Candidate{c(fixed, 10)}, fixed.String(), fixed},
		{"same address written in full", []resolver.Candidate{c(fixed, 10)}, "2001:0DB8:1140:1000:0014:4FFF:FF20:EE64", fixed},
		{"no candidates", nil, fixed.String(), netip.Addr{}},
		{"first is preference 20", []resolver.Candidate{c(fixed, 20)}, fixed.String(), netip.Addr{}},
		{"preference 10 only second", []resolver.Candidate{c(other, 20), c(fixed, 10)}, fixed.String(), netip.Addr{}},
		{"preference 11", []resolver.Candidate{c(fixed, 11)}, fixed.String(), netip.Addr{}},
		{"preference 10 at another address", []resolver.Candidate{c(other, 10)}, fixed.String(), netip.Addr{}},
		{"address not parseable", []resolver.Candidate{c(fixed, 10)}, "node.ilnp.test", netip.Addr{}},
		{"empty address", []resolver.Candidate{c(fixed, 10)}, "", netip.Addr{}},
	} {
		t.Run(tc.description, func(t *testing.T) {
			got, err := pick(tc.candidates, tc.addr)
			if got != tc.expected || (err == nil) != tc.expected.IsValid() {
				t.Fatalf("pick = %v, %v; expected %v", got, err, tc.expected)
			}
		})
	}
}

func TestCompare(t *testing.T) {
	a := identity{
		cookie: 7,
		local:  netip.MustParseAddrPort("[2001:db8:10:0:14:4fff:ff20:ee65]:40567"),
		peer:   netip.MustParseAddrPort("[2001:db8:1140:1000:14:4fff:ff20:ee64]:9002"),
	}
	moved := a
	moved.peer = netip.MustParseAddrPort("[2001:db8:1140:1000:14:4fff:ff20:ee64]:9003")
	recookied := a
	recookied.cookie = 8
	strict4 := info{Negotiated: 1, Size: 4, PeerSize: 4}
	for _, tc := range []struct {
		description string
		first       identity
		got         identity
		status      info
		size        int
		seq         uint64
		expected    string
		recorded    identity
	}{
		{description: "frame 0 records the identity", got: a, status: strict4, size: 4, expected: "", recorded: a},
		{description: "later frame unchanged", first: a, got: a, status: strict4, size: 4, seq: 5, expected: "", recorded: a},
		{description: "12-byte nonce", got: a, status: info{Negotiated: 1, Size: 12, PeerSize: 12}, size: 12, expected: "", recorded: a},
		{description: "zero cookie", got: identity{local: a.local, peer: a.peer}, status: strict4, size: 4, expected: "strict mode not negotiated"},
		{description: "not negotiated", got: a, status: info{Size: 4, PeerSize: 4}, size: 4, expected: "strict mode not negotiated"},
		{description: "negotiated value 2", got: a, status: info{Negotiated: 2, Size: 4, PeerSize: 4}, size: 4, expected: "strict mode not negotiated"},
		{description: "nonce size differs", got: a, status: info{Negotiated: 1, Size: 12, PeerSize: 4}, size: 4, expected: "strict mode not negotiated"},
		{description: "peer sends a 12-byte nonce", got: a, status: info{Negotiated: 1, Size: 4, PeerSize: 12}, size: 4, expected: "strict mode not negotiated"},
		{description: "peer sends a 4-byte nonce", got: a, status: info{Negotiated: 1, Size: 12, PeerSize: 4}, size: 12, expected: "strict mode not negotiated"},
		{description: "peer size not reported", got: a, status: info{Negotiated: 1, Size: 4}, size: 4, expected: "strict mode not negotiated"},
		{description: "cookie changes", first: a, got: recookied, status: strict4, size: 4, seq: 3, expected: "socket identity changed", recorded: a},
		{description: "peer port changes", first: a, got: moved, status: strict4, size: 4, seq: 1, expected: "socket identity changed", recorded: a},
		{description: "frame 0 replaces a stale record", first: moved, got: a, status: strict4, size: 4, expected: "", recorded: a},
		{description: "no record before frame 1", got: a, status: strict4, size: 4, seq: 1, expected: "socket identity changed"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			first := tc.first
			err := first.compare(tc.got, tc.status, tc.size, tc.seq)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tc.expected {
				t.Fatalf("compare error = %q, expected %q", got, tc.expected)
			}
			if first != tc.recorded && tc.expected == "" {
				t.Fatalf("recorded %+v, expected %+v", first, tc.recorded)
			}
		})
	}
}

func TestAddress(t *testing.T) {
	ip := netip.MustParseAddr("2001:db8::1")
	failed := errors.New("getsockname failed")
	for _, tc := range []struct {
		description string
		sa          syscall.Sockaddr
		err         error
		expected    netip.AddrPort
	}{
		{"IPv6 endpoint", &syscall.SockaddrInet6{Port: 9002, Addr: ip.As16()}, nil, netip.AddrPortFrom(ip, 9002)},
		{"highest port", &syscall.SockaddrInet6{Port: 65535, Addr: ip.As16()}, nil, netip.AddrPortFrom(ip, 65535)},
		{"lowest port", &syscall.SockaddrInet6{Port: 1, Addr: ip.As16()}, nil, netip.AddrPortFrom(ip, 1)},
		{"port 0", &syscall.SockaddrInet6{Addr: ip.As16()}, nil, netip.AddrPort{}},
		{"port beyond 16 bits", &syscall.SockaddrInet6{Port: 65536, Addr: ip.As16()}, nil, netip.AddrPort{}},
		{"IPv4 endpoint", &syscall.SockaddrInet4{Port: 9002}, nil, netip.AddrPort{}},
		{"syscall error", nil, failed, netip.AddrPort{}},
		{"nil endpoint", nil, nil, netip.AddrPort{}},
	} {
		t.Run(tc.description, func(t *testing.T) {
			got, err := address(tc.sa, tc.err)
			if got != tc.expected || (err == nil) != tc.expected.IsValid() {
				t.Fatalf("address = %v, %v; expected %v", got, err, tc.expected)
			}
			if tc.err != nil && !errors.Is(err, tc.err) {
				t.Fatalf("error %v does not wrap %v", err, tc.err)
			}
		})
	}
}

func frame(seq uint64, m string) []byte {
	b := make([]byte, 64)
	binary.BigEndian.PutUint64(b, seq)
	copy(b[8:], m)
	return b
}

// Peers stand in for the other end of the connection.
func echoServer(c net.Conn) {
	_ = exchange(c, "server", nil, io.Discard, time.Hour, func(uint64) error { return nil })
}

func corrupt(c net.Conn) {
	b := make([]byte, 64)
	if _, err := io.ReadFull(c, b); err == nil {
		b[63] ^= 1
		_, _ = c.Write(b)
	}
}

func truncate(c net.Conn) {
	b := make([]byte, 64)
	if _, err := io.ReadFull(c, b); err == nil {
		_, _ = c.Write(b[:10])
	}
	_ = c.Close()
}

func silent(net.Conn) {}

func sends(frames ...[]byte) func(net.Conn) {
	return func(c net.Conn) {
		for _, f := range frames {
			if _, err := c.Write(f); err != nil {
				return
			}
			if _, err := io.ReadFull(c, make([]byte, 64)); err != nil {
				return
			}
		}
		_ = c.Close()
	}
}

// loopback returns both ends of a TCP connection on 127.0.0.1. Unlike
// net.Pipe, a closed peer then shows as EOF on the next read.
func loopback(t *testing.T) (net.Conn, net.Conn) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	accepted := make(chan net.Conn, 1)
	go func() {
		c, _ := l.Accept()
		accepted <- c
	}()
	local, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	remote := <-accepted
	if remote == nil {
		t.Fatal("accept failed")
	}
	return local, remote
}

func TestExchange(t *testing.T) {
	stop := errors.New("verify stopped the loop")
	for _, tc := range []struct {
		description string
		role        string
		peer        func(net.Conn)
		markers     []string
		stdinOpen   bool
		tick        time.Duration
		failAt      uint64
		expected    error
		message     string
		out         string
		verified    []uint64
	}{
		{description: "marker echoed, then pause", role: "client", peer: echoServer, markers: []string{marker, "pause"},
			expected: io.EOF, out: marker + "\npaused\n", verified: []uint64{1}},
		{description: "two markers in order", role: "client", peer: echoServer, markers: []string{marker, strings.Repeat("9", 32), "pause"},
			expected: io.EOF, out: marker + "\n" + strings.Repeat("9", 32) + "\npaused\n", verified: []uint64{1, 2}},
		{description: "ticks send frames", role: "client", peer: echoServer, stdinOpen: true, tick: time.Millisecond, failAt: 3,
			expected: stop, verified: []uint64{1, 2, 3}},
		{description: "verify failure hides the marker", role: "client", peer: echoServer, markers: []string{marker}, failAt: 1,
			expected: stop, verified: []uint64{1}},
		{description: "stdin closed", role: "client", peer: silent, expected: io.ErrUnexpectedEOF},
		{description: "31-byte marker", role: "client", peer: silent, markers: []string{marker[:31]}, message: "invalid marker"},
		{description: "33-byte marker", role: "client", peer: silent, markers: []string{marker + "9"}, message: "invalid marker"},
		{description: "empty marker", role: "client", peer: silent, markers: []string{""}, message: "invalid marker"},
		{description: "echo altered", role: "client", peer: corrupt, markers: []string{marker}, message: "echo mismatch"},
		{description: "echo cut short", role: "client", peer: truncate, markers: []string{marker}, expected: io.ErrUnexpectedEOF},
		{description: "server echoes frames in order", role: "server", peer: sends(frame(1, ""), frame(2, marker), frame(3, "")),
			expected: io.EOF, verified: []uint64{1, 2, 3}},
		{description: "server sees a skipped frame", role: "server", peer: sends(frame(1, ""), frame(3, "")),
			message: "frame sequence mismatch", verified: []uint64{1}},
		{description: "server sees frame 0", role: "server", peer: sends(frame(0, "")), message: "frame sequence mismatch"},
		{description: "server verify failure", role: "server", peer: sends(frame(1, ""), frame(2, "")), failAt: 1,
			expected: stop, verified: []uint64{1}},
	} {
		t.Run(tc.description, func(t *testing.T) {
			local, remote := loopback(t)
			done := make(chan struct{})
			go func() {
				defer close(done)
				tc.peer(remote)
			}()
			t.Cleanup(func() {
				_ = local.Close()
				_ = remote.Close()
				<-done
			})
			markers := make(chan string)
			go func() {
				for _, m := range tc.markers {
					markers <- m
				}
				if !tc.stdinOpen {
					close(markers)
				}
			}()
			tick := tc.tick
			if tick == 0 {
				tick = time.Hour
			}
			var out bytes.Buffer
			var verified []uint64
			err := exchange(local, tc.role, markers, &out, tick, func(seq uint64) error {
				verified = append(verified, seq)
				if seq == tc.failAt {
					return stop
				}
				return nil
			})
			switch {
			case tc.message != "":
				if err == nil || err.Error() != tc.message {
					t.Fatalf("exchange error = %v, expected %q", err, tc.message)
				}
			case !errors.Is(err, tc.expected):
				t.Fatalf("exchange error = %v, expected %v (verified %v)", err, tc.expected, verified)
			}
			if out.String() != tc.out {
				t.Fatalf("output %q, expected %q", out.String(), tc.out)
			}
			if !slices.Equal(verified, tc.verified) {
				t.Fatalf("verified frames %v, expected %v", verified, tc.verified)
			}
		})
	}
}

func TestParse(t *testing.T) {
	const ilv = "2001:db8:1140:1000:14:4fff:ff20:ee64"
	for _, tc := range []struct {
		description string
		args        []string
		expected    config
		message     string
	}{
		{description: "raw client", args: []string{"client", ilv, "4", "9002"},
			expected: config{role: "client", addr: ilv, port: "9002", size: 4}},
		{description: "raw server, 12-byte nonce", args: []string{"server", ilv, "12", "9003"},
			expected: config{role: "server", addr: ilv, port: "9003", size: 12}},
		{description: "ilnpnet client", args: []string{"-ilnpnet", "client", ilv, "4", "9002"},
			expected: config{role: "client", addr: ilv, port: "9002", size: 4, ilnpnet: true}},
		{description: "double-dash flag", args: []string{"--ilnpnet", "server", ilv, "12", "9002"},
			expected: config{role: "server", addr: ilv, port: "9002", size: 12, ilnpnet: true}},
		{description: "explicit false", args: []string{"-ilnpnet=false", "client", ilv, "4", "9002"},
			expected: config{role: "client", addr: ilv, port: "9002", size: 4}},
		{description: "lowest port", args: []string{"client", ilv, "4", "1"},
			expected: config{role: "client", addr: ilv, port: "1", size: 4}},
		{description: "highest port", args: []string{"client", ilv, "4", "65535"},
			expected: config{role: "client", addr: ilv, port: "65535", size: 4}},
		{description: "flag after the role is an argument", args: []string{"client", "-ilnpnet", ilv, "4", "9002"}, message: usage},
		{description: "unknown flag", args: []string{"-fallback", "client", ilv, "4", "9002"}, message: usage},
		{description: "no arguments", args: nil, message: usage},
		{description: "three arguments", args: []string{"client", ilv, "4"}, message: usage},
		{description: "five arguments", args: []string{"client", ilv, "4", "9002", "x"}, message: usage},
		{description: "unknown role", args: []string{"router", ilv, "4", "9002"}, message: "invalid role"},
		{description: "host name", args: []string{"client", "node.ilnp.test", "4", "9002"}, message: "invalid address"},
		{description: "nonce size 8", args: []string{"client", ilv, "8", "9002"}, message: "invalid nonce length"},
		{description: "nonce size 0", args: []string{"client", ilv, "0", "9002"}, message: "invalid nonce length"},
		{description: "nonce size not a number", args: []string{"client", ilv, "four", "9002"}, message: "invalid nonce length"},
		{description: "port 0", args: []string{"client", ilv, "4", "0"}, message: "invalid port"},
		{description: "port 65536", args: []string{"client", ilv, "4", "65536"}, message: "invalid port"},
		{description: "named port", args: []string{"client", ilv, "4", "http"}, message: "invalid port"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			got, err := parse(tc.args)
			if tc.message != "" {
				if err == nil || !strings.HasPrefix(err.Error(), tc.message) || got != (config{}) {
					t.Fatalf("parse = %+v, %v; expected error %q", got, err, tc.message)
				}
				return
			}
			expected := tc.expected
			expected.dns, expected.name = defaultDNS, defaultName
			if err != nil || got != expected {
				t.Fatalf("parse = %+v, %v; expected %+v", got, err, expected)
			}
		})
	}
}

func TestFromConnInfo(t *testing.T) {
	local := netip.MustParseAddr("2001:db8:10:0:14:4fff:ff20:ee65")
	peer := netip.MustParseAddr("2001:db8:1140:1000:14:4fff:ff20:ee64")
	mapped := netip.MustParseAddr("::ffff:192.0.2.1")
	failed := errors.New("getsockopt failed")
	for _, tc := range []struct {
		description string
		in          ilnpnet.Info
		err         error
		expected    info
		message     string
	}{
		{description: "4-byte nonces", in: ilnpnet.Info{NonceSize: 4, PeerNonceSize: 4, Local: local, Peer: peer},
			expected: info{Negotiated: 1, Size: 4, PeerSize: 4, Local: local.As16(), Peer: peer.As16()}},
		{description: "mixed nonce sizes are carried for compare to reject", in: ilnpnet.Info{NonceSize: 12, PeerNonceSize: 4, Local: local, Peer: peer},
			expected: info{Negotiated: 1, Size: 12, PeerSize: 4, Local: local.As16(), Peer: peer.As16()}},
		{description: "ilnpnet error passes through", err: ilnpnet.ErrNotNegotiated, message: ilnpnet.ErrNotNegotiated.Error()},
		{description: "socket error passes through", err: failed, message: failed.Error()},
		{description: "missing locators", in: ilnpnet.Info{NonceSize: 4, PeerNonceSize: 4}, message: "ilnpnet reported locators"},
		{description: "IPv4-mapped peer", in: ilnpnet.Info{NonceSize: 4, PeerNonceSize: 4, Local: local, Peer: mapped}, message: "ilnpnet reported locators"},
		{description: "IPv4 local", in: ilnpnet.Info{NonceSize: 4, PeerNonceSize: 4, Local: netip.MustParseAddr("192.0.2.1"), Peer: peer}, message: "ilnpnet reported locators"},
		{description: "nonce size 13", in: ilnpnet.Info{NonceSize: 13, PeerNonceSize: 4, Local: local, Peer: peer}, message: "ilnpnet reported nonce sizes"},
		{description: "negative peer nonce size", in: ilnpnet.Info{NonceSize: 4, PeerNonceSize: -1, Local: local, Peer: peer}, message: "ilnpnet reported nonce sizes"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			got, err := fromConnInfo(tc.in, tc.err)
			if tc.message != "" {
				if err == nil || !strings.HasPrefix(err.Error(), tc.message) || got != (info{}) {
					t.Fatalf("fromConnInfo = %+v, %v; expected error %q", got, err, tc.message)
				}
				if tc.err != nil && !errors.Is(err, tc.err) {
					t.Fatalf("error %v does not wrap %v", err, tc.err)
				}
				return
			}
			if err != nil || got != tc.expected {
				t.Fatalf("fromConnInfo = %+v, %v; expected %+v", got, err, tc.expected)
			}
		})
	}
}
