package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go"
	"github.com/randomizedcoder/ilnp-go/dnsrr"
	"github.com/randomizedcoder/ilnp-go/ilnpnet"
	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
)

// The node every test zone describes, and the address those records make.
const (
	testNID     = "14:4fff:ff20:ee64"
	testLocator = "2001:db8:1140:1000"
	testILV     = "2001:db8:1140:1000:14:4fff:ff20:ee64"
)

// TestParseDNS checks the -dns and -name flags. TestParse has the rows for
// the rest of the command line.
func TestParseDNS(t *testing.T) {
	positional := []string{"client", testILV, "4", "9002"}
	args := func(flags ...string) []string { return append(flags, positional...) }
	client := func(dns, name string) config {
		return config{role: "client", addr: testILV, port: "9002", size: 4, dns: dns, name: name}
	}
	for _, tc := range []struct {
		description string
		args        []string
		expected    config
		message     string
	}{
		// Positive.
		{description: "PROBE-001 no flags: the handover lab's server and name", args: args(),
			expected: client("127.0.0.1:5353", "node.ilnp.test.")},
		{description: "PROBE-002 Docker's server and a container's name", args: args("-dns", "127.0.0.11:53", "-name", "server"),
			expected: client("127.0.0.11:53", "server")},
		{description: "PROBE-003 system: the servers of resolv.conf", args: args("-dns", "system"),
			expected: client("system", "node.ilnp.test.")},
		{description: "PROBE-004 system and a name", args: args("-dns", "system", "-name", "server"),
			expected: client("system", "server")},
		{description: "PROBE-005 IPv6 server", args: args("-dns", "[::1]:53"),
			expected: client("[::1]:53", "node.ilnp.test.")},
		{description: "PROBE-006 a name alone keeps the lab's server", args: args("-name", "server.ilnpa."),
			expected: client("127.0.0.1:5353", "server.ilnpa.")},
		{description: "PROBE-007 with -ilnpnet, the name first", args: args("-name", "server", "-ilnpnet", "-dns", "127.0.0.11:53"),
			expected: config{role: "client", addr: testILV, port: "9002", size: 4, ilnpnet: true, dns: "127.0.0.11:53", name: "server"}},
		{description: "PROBE-008 written as -dns=value and --name", args: args("-dns=127.0.0.11:53", "--name", "server"),
			expected: client("127.0.0.11:53", "server")},
		{description: "PROBE-009 a server takes the flags and does not use them", args: []string{"-dns", "127.0.0.11:53", "-name", "server", "server", testILV, "12", "9003"},
			expected: config{role: "server", addr: testILV, port: "9003", size: 12, dns: "127.0.0.11:53", name: "server"}},

		// Boundary.
		{description: "PROBE-010 lowest server port", args: args("-dns", "127.0.0.11:1"),
			expected: client("127.0.0.11:1", "node.ilnp.test.")},
		{description: "PROBE-011 highest server port", args: args("-dns", "127.0.0.11:65535"),
			expected: client("127.0.0.11:65535", "node.ilnp.test.")},
		{description: "PROBE-012 server port 0", args: args("-dns", "127.0.0.11:0"), message: "invalid DNS server"},
		{description: "PROBE-013 server port 65536", args: args("-dns", "127.0.0.11:65536"), message: "invalid DNS server"},
		{description: "PROBE-014 a name of one byte", args: args("-name", "a"),
			expected: client("127.0.0.1:5353", "a")},
		{description: "PROBE-015 an empty name", args: args("-name", ""), message: "invalid name"},

		// Negative.
		{description: "PROBE-016 an empty server", args: args("-dns", ""), message: "invalid DNS server"},
		{description: "PROBE-017 a server without a port", args: args("-dns", "127.0.0.11"), message: "invalid DNS server"},
		{description: "PROBE-018 a server given by name", args: args("-dns", "dns.example:53"), message: "invalid DNS server"},
		{description: "PROBE-019 an IPv6 server without brackets", args: args("-dns", "::1:53"), message: "invalid DNS server"},
		{description: "PROBE-020 System with a capital", args: args("-dns", "System"), message: "invalid DNS server"},
		{description: "PROBE-021 system with a port", args: args("-dns", "system:53"), message: "invalid DNS server"},

		// Corner.
		{description: "PROBE-022 an IPv6 server written in full is shortened", args: args("-dns", "[0:0:0:0:0:0:0:1]:53"),
			expected: client("[::1]:53", "node.ilnp.test.")},
		{description: "PROBE-023 a link-local server keeps its zone", args: args("-dns", "[fe80::1%eth0]:53"),
			expected: client("[fe80::1%eth0]:53", "node.ilnp.test.")},
		{description: "PROBE-024 the flag twice: the last one counts", args: args("-dns", "127.0.0.1:53", "-dns", "127.0.0.11:53"),
			expected: client("127.0.0.11:53", "node.ilnp.test.")},
		{description: "PROBE-025 -dns without a value takes the role as its value", args: []string{"-dns", "client", testILV, "4", "9002"}, message: usage},
		{description: "PROBE-026 a flag after the role is an argument", args: []string{"client", "-dns", "127.0.0.11:53", testILV, "4", "9002"}, message: usage},
		{description: "PROBE-027 a wrong port is reported before a wrong server", args: []string{"-dns", "nowhere", "client", testILV, "4", "0"}, message: "invalid port"},
		{description: "PROBE-028 the name is kept as written, with or without the final dot", args: args("-name", "Server.ILNPA"),
			expected: client("127.0.0.1:5353", "Server.ILNPA")},
		{description: "PROBE-029 a name that is no host name passes here: the resolver refuses it, PROBE-058", args: args("-name", "not a host"),
			expected: client("127.0.0.1:5353", "not a host")},
	} {
		t.Run(tc.description, func(t *testing.T) {
			got, err := parse(tc.args)
			if tc.message != "" {
				if err == nil || !strings.HasPrefix(err.Error(), tc.message) || got != (config{}) {
					t.Fatalf("parse = %+v, %v; expected error %q", got, err, tc.message)
				}
				return
			}
			if err != nil || got != tc.expected {
				t.Fatalf("parse = %+v, %v; expected %+v", got, err, tc.expected)
			}
		})
	}
}

// TestLookups checks the resolver the client builds from -dns.
func TestLookups(t *testing.T) {
	for _, tc := range []struct {
		description string
		dns         string
		expected    string
	}{
		{"PROBE-040 the lab's server: one attempt, two seconds", defaultDNS, "[127.0.0.1:5353] attempts=1 timeout=2s"},
		{"PROBE-041 Docker's server", "127.0.0.11:53", "[127.0.0.11:53] attempts=1 timeout=2s"},
		{"PROBE-042 an IPv6 server", "[::1]:53", "[[::1]:53] attempts=1 timeout=2s"},
		{"PROBE-043 system: no fixed configuration, so resolv.conf is read", systemDNS, "resolv.conf"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			got := "resolv.conf"
			if c := (config{dns: tc.dns}).lookups().Config; c != nil {
				got = fmt.Sprintf("%v attempts=%d timeout=%s", c.Servers, c.Attempts, c.Timeout)
			}
			if got != tc.expected {
				t.Fatalf("resolver = %s; expected %s", got, tc.expected)
			}
		})
	}
}

// asked records the names a test server is queried for, each once, in the
// order they first arrive.
type asked struct {
	mu    sync.Mutex
	names []string
}

func (a *asked) wrap(h dnstest.Handler) dnstest.Handler {
	return func(network string, req dnsmessage.Message) dnstest.Reply {
		a.mu.Lock()
		for _, q := range req.Questions {
			if n := q.Name.String(); !slices.Contains(a.names, n) {
				a.names = append(a.names, n)
			}
		}
		a.mu.Unlock()
		return h(network, req)
	}
}

func (a *asked) list() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.names)
}

func ilnpRR(t *testing.T, name string, r dnsrr.Resource) dnsmessage.Resource {
	t.Helper()
	u, err := r.Pack()
	if err != nil {
		t.Fatal(err)
	}
	return dnstest.RR(name, 600, &u)
}

// testZone is what the test server knows. node.ilnp.test. and server. are
// the node at testILV. The other names each differ from it in one way.
func testZone(t *testing.T) dnstest.Handler {
	t.Helper()
	nid, err := ilnp.ParseNodeID(testNID)
	if err != nil {
		t.Fatal(err)
	}
	locator := func(s string) ilnp.Locator64 {
		l, err := ilnp.ParseLocator64(s)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	node := func(name string, preference uint16, l string) []dnsmessage.Resource {
		return []dnsmessage.Resource{
			ilnpRR(t, name, dnsrr.NIDResource{Preference: 10, NodeID: nid}),
			ilnpRR(t, name, dnsrr.L64Resource{Preference: preference, Locator: locator(l)}),
		}
	}
	return dnstest.Zone(slices.Concat(
		node("node.ilnp.test.", 10, testLocator),
		node("server.", 10, testLocator),
		node("elsewhere.", 10, "2001:db8:1140:2000"),
		node("second.", 20, testLocator),
		[]dnsmessage.Resource{ilnpRR(t, "nolocator.", dnsrr.NIDResource{Preference: 10, NodeID: nid})},
		// An ordinary IPv6 host: an address and no ILNP records.
		[]dnsmessage.Resource{dnstest.RR("plain.", 600, &dnsmessage.AAAAResource{AAAA: netip.IPv6Loopback().As16()})},
	))
}

// TestTarget checks that the raw client asks the given server for the
// given name, and dials only the address it was told to expect.
func TestTarget(t *testing.T) {
	for _, tc := range []struct {
		description string
		name        string
		down        bool
		expected    string
		asked       []string
	}{
		// Positive.
		{description: "PROBE-050 the lab's name", name: defaultName, expected: testILV, asked: []string{"node.ilnp.test."}},
		{description: "PROBE-051 a container's name, no final dot", name: "server", expected: testILV, asked: []string{"server."}},
		{description: "PROBE-052 the same name with the final dot", name: "server.", expected: testILV, asked: []string{"server."}},

		// Negative.
		{description: "PROBE-053 a name the server does not have", name: "absent", expected: "error: no such host", asked: []string{"absent."}},
		{description: "PROBE-054 the name is a node at another address", name: "elsewhere", expected: "error: unexpected DNS candidates", asked: []string{"elsewhere."}},
		{description: "PROBE-055 the server does not answer", name: "server", down: true, expected: "error: lookup server"},

		// Boundary.
		{description: "PROBE-056 the address is there, at preference 20 and not 10", name: "second", expected: "error: unexpected DNS candidates", asked: []string{"second."}},
		{description: "PROBE-057 a Node Identifier and no Locator", name: "nolocator", expected: "error: ILNP node has no locators", asked: []string{"nolocator."}},

		// Corner.
		{description: "PROBE-058 not a host name: refused before any query", name: "not a host", expected: "error: no such host"},
		{description: "PROBE-059 the name in capitals is the same name", name: "SERVER", expected: testILV, asked: []string{"SERVER."}},
	} {
		t.Run(tc.description, func(t *testing.T) {
			var seen asked
			s := dnstest.NewServer(t, seen.wrap(testZone(t)))
			if tc.down {
				s.Close()
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			addr, err := target(ctx, config{role: "client", addr: testILV, dns: s.Addr, name: tc.name})
			got := addr.String()
			if err != nil {
				got = "error: " + err.Error()
			}
			if want, isErr := strings.CutPrefix(tc.expected, "error: "); isErr {
				if err == nil || !strings.Contains(err.Error(), want) || addr.IsValid() {
					t.Fatalf("target = %s; expected an error with %q", got, want)
				}
			} else if got != tc.expected {
				t.Fatalf("target = %s; expected %s", got, tc.expected)
			}
			if names := seen.list(); !slices.Equal(names, tc.asked) {
				t.Fatalf("asked for %q; expected %q", names, tc.asked)
			}
		})
	}
}

// TestILNPNetLookup checks that the -ilnpnet client asks the given server
// for the given name. Whether the dial that follows succeeds depends on
// the kernel, so only a name without ILNP records has an expected error.
func TestILNPNetLookup(t *testing.T) {
	for _, tc := range []struct {
		description string
		name        string
		expected    []string
		notILNP     bool
	}{
		{description: "PROBE-060 the lab's name", name: defaultName, expected: []string{"node.ilnp.test."}},
		{description: "PROBE-061 a container's name", name: "server", expected: []string{"server."}},
		{description: "PROBE-062 a name the server does not have: no ILNP host, and no dial", name: "absent", expected: []string{"absent."}, notILNP: true},
	} {
		t.Run(tc.description, func(t *testing.T) {
			var seen asked
			s := dnstest.NewServer(t, seen.wrap(testZone(t)))
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			c, err := openILNPNet(ctx, config{role: "client", addr: testILV, port: "9002", size: 4, ilnpnet: true, dns: s.Addr, name: tc.name})
			if c != nil {
				_ = c.Close()
			}
			if names := seen.list(); !slices.Equal(names, tc.expected) {
				t.Fatalf("asked for %q; expected %q", names, tc.expected)
			}
			if errors.Is(err, ilnpnet.ErrNotILNP) != tc.notILNP {
				t.Fatalf("error %v; expected ErrNotILNP: %t", err, tc.notILNP)
			}
		})
	}
}

// TestParseFallback checks the -fallback flag.
func TestParseFallback(t *testing.T) {
	client := func(ilnpnet, fallback bool) config {
		return config{role: "client", addr: testILV, port: "9002", size: 4, ilnpnet: ilnpnet, fallback: fallback, dns: defaultDNS, name: defaultName}
	}
	for _, tc := range []struct {
		description string
		args        []string
		expected    config
		message     string
	}{
		// Positive.
		{description: "PROBE-070 -ilnpnet -fallback", args: []string{"-ilnpnet", "-fallback", "client", testILV, "4", "9002"},
			expected: client(true, true)},
		{description: "PROBE-071 with Docker's server and a name", args: []string{"-ilnpnet", "-fallback", "-dns", "system", "-name", "server", "client", testILV, "4", "9002"},
			expected: config{role: "client", addr: testILV, port: "9002", size: 4, ilnpnet: true, fallback: true, dns: "system", name: "server"}},

		// Negative.
		{description: "PROBE-072 -fallback without -ilnpnet: the raw client has no dialer to fall back from", args: []string{"-fallback", "client", testILV, "4", "9002"},
			message: "-fallback needs -ilnpnet"},
		{description: "PROBE-073 -fallback with -ilnpnet=false", args: []string{"-fallback", "-ilnpnet=false", "client", testILV, "4", "9002"},
			message: "-fallback needs -ilnpnet"},

		// Boundary.
		{description: "PROBE-074 -ilnpnet alone: no fallback", args: []string{"-ilnpnet", "client", testILV, "4", "9002"},
			expected: client(true, false)},
		{description: "PROBE-075 -fallback=false without -ilnpnet is no fallback", args: []string{"-fallback=false", "client", testILV, "4", "9002"},
			expected: client(false, false)},

		// Corner.
		{description: "PROBE-076 -fallback first, -ilnpnet after", args: []string{"-fallback", "-ilnpnet", "client", testILV, "4", "9002"},
			expected: client(true, true)},
		{description: "PROBE-077 a server takes the flag and does not use it", args: []string{"-ilnpnet", "-fallback", "server", testILV, "4", "9002"},
			expected: config{role: "server", addr: testILV, port: "9002", size: 4, ilnpnet: true, fallback: true, dns: defaultDNS, name: defaultName}},
		{description: "PROBE-078 a wrong role is reported before the missing -ilnpnet", args: []string{"-fallback", "router", testILV, "4", "9002"},
			message: "invalid role"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			got, err := parse(tc.args)
			if tc.message != "" {
				if err == nil || !strings.HasPrefix(err.Error(), tc.message) || got != (config{}) {
					t.Fatalf("parse = %+v, %v; expected error %q", got, err, tc.message)
				}
				return
			}
			if err != nil || got != tc.expected {
				t.Fatalf("parse = %+v, %v; expected %+v", got, err, tc.expected)
			}
		})
	}
}

// TestFallback checks what the -ilnpnet client does with a name that has an
// address and no ILNP records. The address is the loopback, where the test
// listens, and only the test's DNS server knows the name.
func TestFallback(t *testing.T) {
	for _, tc := range []struct {
		description string
		name        string
		fallback    bool
		closed      bool
		expected    string
	}{
		// Positive.
		{description: "PROBE-080 fallback: an ordinary connection, to the address the same DNS server gave", name: "plain", fallback: true,
			expected: "ordinary <listener>"},

		// Negative.
		{description: "PROBE-081 no fallback: no ILNP host, and no connection", name: "plain",
			expected: "error: not an ILNPv6 host"},
		{description: "PROBE-082 fallback, and the name has no address either", name: "absent", fallback: true,
			expected: "error: no such host"},

		// Boundary.
		{description: "PROBE-083 fallback, and nothing listens at the address", name: "plain", fallback: true, closed: true,
			expected: "error: connection refused"},

		// Corner.
		{description: "PROBE-084 fallback, and the name has ILNP records but no address: never an ordinary connection", name: "server", fallback: true,
			expected: "error: "},
	} {
		t.Run(tc.description, func(t *testing.T) {
			l, err := net.Listen("tcp6", "[::1]:0")
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			go func() {
				for {
					c, err := l.Accept()
					if err != nil {
						return
					}
					_ = c.Close()
				}
			}()
			_, port, err := net.SplitHostPort(l.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			if tc.closed {
				_ = l.Close()
			}
			s := dnstest.NewServer(t, testZone(t))
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			c, err := openILNPNet(ctx, config{role: "client", addr: testILV, port: port, size: 4, ilnpnet: true, fallback: tc.fallback, dns: s.Addr, name: tc.name})
			var got string
			switch {
			case err != nil:
				got = "error: " + err.Error()
			case isOrdinary(c):
				got = "ordinary " + strings.Replace(c.RemoteAddr().String(), l.Addr().String(), "<listener>", 1)
			default:
				got = "ILNP " + c.RemoteAddr().String()
			}
			if c != nil {
				_ = c.Close()
			}
			if want, isErr := strings.CutPrefix(tc.expected, "error: "); isErr {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("client: %s; expected an error with %q", got, want)
				}
			} else if got != tc.expected {
				t.Fatalf("client: %s; expected %s", got, tc.expected)
			}
		})
	}
}
