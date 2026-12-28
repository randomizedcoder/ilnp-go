package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strconv"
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
	// Docker's DNS server, as a container sees it.
	dockerDNS = "127.0.0.11:53"
	// loopback6 is where the tests listen, and the address of every name
	// of the test zone that has one.
	loopback6 = "::1"
)

// lab returns c with the handover lab's DNS server and name: the defaults.
func lab(c config) config {
	c.dns, c.name = defaultDNS, defaultName
	return c
}

// checkParse runs parse on args and compares the result with expected,
// or, if refused is set, with that error and no configuration.
func checkParse(t *testing.T, args []string, expected config, refused error) {
	t.Helper()
	got, err := parse(args)
	if refused != nil {
		if !errors.Is(err, refused) || got != (config{}) {
			t.Fatalf("parse = %+v, %v; expected error %q", got, err, refused)
		}
		return
	}
	if err != nil || got != expected {
		t.Fatalf("parse = %+v, %v; expected %+v", got, err, expected)
	}
}

// checkOutcome compares what a call gave with a row's expected outcome: a
// value, or "error: " and a text the error must contain.
func checkOutcome(t *testing.T, got string, err error, expected string) {
	t.Helper()
	if err != nil {
		got = "error: " + err.Error()
	}
	want, isErr := strings.CutPrefix(expected, "error: ")
	switch {
	case isErr && want == "":
		t.Fatalf("the row expects an error and does not say which")
	case isErr && (err == nil || !strings.Contains(err.Error(), want)):
		t.Fatalf("got %s; expected an error with %q", got, want)
	case !isErr && got != expected:
		t.Fatalf("got %s; expected %s", got, expected)
	}
}

// TestParseDNS checks the -dns and -name flags. TestParse has the rows for
// the rest of the command line.
func TestParseDNS(t *testing.T) {
	t.Parallel()
	positional := []string{"client", testILV, "4", "9002"}
	args := func(flags ...string) []string { return append(flags, positional...) }
	client := func(dns, name string) config {
		return config{role: "client", addr: testILV, port: "9002", size: 4, dns: dns, name: name}
	}
	for _, tc := range []struct {
		description string
		args        []string
		expected    config
		refused     error
	}{
		// Positive.
		{description: "PROBE-001 no flags: the handover lab's server and name", args: args(),
			expected: client(defaultDNS, defaultName)},
		{description: "PROBE-002 Docker's server and a container's name", args: args("-dns", dockerDNS, "-name", "server"),
			expected: client(dockerDNS, "server")},
		{description: "PROBE-003 system: the servers of resolv.conf", args: args("-dns", "system"),
			expected: client(systemDNS, defaultName)},
		{description: "PROBE-004 system and a name", args: args("-dns", "system", "-name", "server"),
			expected: client(systemDNS, "server")},
		{description: "PROBE-005 IPv6 server", args: args("-dns", "[::1]:53"),
			expected: client("[::1]:53", defaultName)},
		{description: "PROBE-006 a name alone keeps the lab's server", args: args("-name", "server.ilnpa."),
			expected: client(defaultDNS, "server.ilnpa.")},
		{description: "PROBE-007 with -ilnpnet, the name first", args: args("-name", "server", "-ilnpnet", "-dns", dockerDNS),
			expected: config{role: "client", addr: testILV, port: "9002", size: 4, ilnpnet: true, dns: dockerDNS, name: "server"}},
		{description: "PROBE-008 written as -dns=value and --name", args: args("-dns="+dockerDNS, "--name", "server"),
			expected: client(dockerDNS, "server")},
		{description: "PROBE-009 a server takes the flags and does not use them",
			args:     []string{"-dns", dockerDNS, "-name", "server", "server", testILV, "12", "9003"},
			expected: config{role: "server", addr: testILV, port: "9003", size: 12, dns: dockerDNS, name: "server"}},

		// Boundary.
		{description: "PROBE-010 lowest server port", args: args("-dns", "127.0.0.11:1"),
			expected: client("127.0.0.11:1", defaultName)},
		{description: "PROBE-011 highest server port", args: args("-dns", "127.0.0.11:65535"),
			expected: client("127.0.0.11:65535", defaultName)},
		{description: "PROBE-012 server port 0", args: args("-dns", "127.0.0.11:0"), refused: errDNS},
		{description: "PROBE-013 server port 65536", args: args("-dns", "127.0.0.11:65536"), refused: errDNS},
		{description: "PROBE-014 a name of one byte", args: args("-name", "a"),
			expected: client(defaultDNS, "a")},
		{description: "PROBE-015 an empty name", args: args("-name", ""), refused: errName},

		// Negative.
		{description: "PROBE-016 an empty server", args: args("-dns", ""), refused: errDNS},
		{description: "PROBE-017 a server without a port", args: args("-dns", "127.0.0.11"), refused: errDNS},
		{description: "PROBE-018 a server given by name", args: args("-dns", "dns.example:53"), refused: errDNS},
		{description: "PROBE-019 an IPv6 server without brackets", args: args("-dns", "::1:53"), refused: errDNS},
		{description: "PROBE-020 System with a capital", args: args("-dns", "System"), refused: errDNS},
		{description: "PROBE-021 system with a port", args: args("-dns", "system:53"), refused: errDNS},
		{description: "PROBE-030 the name is an IPv6 address: nothing to look up", args: args("-name", "::1"), refused: errName},
		{description: "PROBE-031 the name is an IPv4 address", args: args("-name", "192.0.2.1"), refused: errName},
		{description: "PROBE-032 the name in brackets, which a host:port would drop", args: args("-name", "[server]"), refused: errName},
		{description: "PROBE-033 the name with a zone", args: args("-name", "server%eth0"), refused: errName},
		{description: "PROBE-034 the unspecified IPv4 address as the server", args: args("-dns", "0.0.0.0:53"), refused: errDNS},
		{description: "PROBE-035 the unspecified IPv6 address as the server", args: args("-dns", "[::]:53"), refused: errDNS},
		{description: "PROBE-036 a multicast address as the server", args: args("-dns", "224.0.0.251:53"), refused: errDNS},
		{description: "PROBE-037 a space before the server", args: args("-dns", " 127.0.0.11:53"), refused: errDNS},
		{description: "PROBE-038 an IPv4 server in brackets", args: args("-dns", "[127.0.0.11]:53"), refused: errDNS},

		// Corner.
		{description: "PROBE-022 an IPv6 server written in full is shortened", args: args("-dns", "[0:0:0:0:0:0:0:1]:53"),
			expected: client("[::1]:53", defaultName)},
		{description: "PROBE-023 a link-local server keeps its zone", args: args("-dns", "[fe80::1%eth0]:53"),
			expected: client("[fe80::1%eth0]:53", defaultName)},
		{description: "PROBE-024 the flag twice: the last one counts", args: args("-dns", "127.0.0.1:53", "-dns", dockerDNS),
			expected: client(dockerDNS, defaultName)},
		{description: "PROBE-025 -dns without a value takes the role as its value",
			args: []string{"-dns", "client", testILV, "4", "9002"}, refused: errUsage},
		{description: "PROBE-026 a flag after the role is an argument",
			args: []string{"client", "-dns", dockerDNS, testILV, "4", "9002"}, refused: errUsage},
		{description: "PROBE-027 a wrong port is reported before a wrong server",
			args: []string{"-dns", "nowhere", "client", testILV, "4", "0"}, refused: errPort},
		{description: "PROBE-028 the name is kept as written, with or without the final dot", args: args("-name", "Server.ILNPA"),
			expected: client(defaultDNS, "Server.ILNPA")},
		{description: "PROBE-029 a name that is no host name passes here: the resolver refuses it, PROBE-058",
			args: args("-name", "not a host"), expected: client(defaultDNS, "not a host")},
		{description: "PROBE-039 a server's flags are checked, though it does not use them",
			args: []string{"-dns", "nowhere", "server", testILV, "4", "9002"}, refused: errDNS},
		{description: "PROBE-045 a server port with a leading zero is the same port", args: args("-dns", "127.0.0.11:053"),
			expected: client(dockerDNS, defaultName)},
	} {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			checkParse(t, tc.args, tc.expected, tc.refused)
		})
	}
}

// TestLookups checks the resolver the client builds from -dns, and the
// name the -ilnpnet client dials.
func TestLookups(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		description string
		dns, name   string
		expected    string
	}{
		{description: "PROBE-040 the lab's server: one attempt, two seconds, the name made absolute",
			dns: defaultDNS, name: "server", expected: "[127.0.0.1:5353] attempts=1 timeout=2s dials server."},
		{description: "PROBE-041 Docker's server",
			dns: dockerDNS, name: "server", expected: "[127.0.0.11:53] attempts=1 timeout=2s dials server."},
		{description: "PROBE-042 an IPv6 server",
			dns: "[::1]:53", name: "server", expected: "[[::1]:53] attempts=1 timeout=2s dials server."},
		{description: "PROBE-043 system: no fixed configuration, so resolv.conf is read, and its search list applies to the name",
			dns: systemDNS, name: "server", expected: "resolv.conf dials server"},
		{description: "PROBE-044 a link-local server keeps its zone",
			dns: "[fe80::1%eth0]:53", name: "server", expected: "[[fe80::1%eth0]:53] attempts=1 timeout=2s dials server."},
		{description: "PROBE-046 an absolute name is dialled as written, with a named server",
			dns: dockerDNS, name: "server.ilnpa.", expected: "[127.0.0.11:53] attempts=1 timeout=2s dials server.ilnpa."},
		{description: "PROBE-047 and with the system's",
			dns: systemDNS, name: "server.ilnpa.", expected: "resolv.conf dials server.ilnpa."},
	} {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			cfg := config{dns: tc.dns, name: tc.name}
			got := "resolv.conf"
			if c := cfg.lookups().Config; c != nil {
				got = fmt.Sprintf("%v attempts=%d timeout=%s", c.Servers, c.Attempts, c.Timeout)
			}
			if got += " dials " + cfg.host(); got != tc.expected {
				t.Fatalf("resolver: %s; expected %s", got, tc.expected)
			}
		})
	}
}

// asked records what a test server is queried for: each name and type
// once.
type asked struct {
	mu      sync.Mutex
	queries []string
}

func (a *asked) wrap(h dnstest.Handler) dnstest.Handler {
	return func(network string, req dnsmessage.Message) dnstest.Reply {
		a.mu.Lock()
		for _, q := range req.Questions {
			if query := q.Name.String() + " " + typeName(q.Type); !slices.Contains(a.queries, query) {
				a.queries = append(a.queries, query)
			}
		}
		a.mu.Unlock()
		return h(network, req)
	}
}

// list returns the queries in a fixed order: the order they arrive in is
// not one, since a resolver asks for A and AAAA at once.
func (a *asked) list() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Sorted(slices.Values(a.queries))
}

func typeName(t dnsmessage.Type) string {
	switch t {
	case dnsrr.TypeNID:
		return "NID"
	case dnsrr.TypeL32:
		return "L32"
	case dnsrr.TypeL64:
		return "L64"
	case dnsrr.TypeLP:
		return "LP"
	case dnsmessage.TypeA:
		return "A"
	case dnsmessage.TypeAAAA:
		return "AAAA"
	default:
		return "TYPE" + strconv.Itoa(int(t))
	}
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
	address := func(name string) []dnsmessage.Resource {
		return []dnsmessage.Resource{dnstest.RR(name, 600, &dnsmessage.AAAAResource{AAAA: netip.MustParseAddr(loopback6).As16()})}
	}
	zone := dnstest.Zone(slices.Concat(
		node("node.ilnp.test.", 10, testLocator),
		node("server.", 10, testLocator),
		node("elsewhere.", 10, "2001:db8:1140:2000"),
		node("second.", 20, testLocator),
		[]dnsmessage.Resource{ilnpRR(t, "nolocator.", dnsrr.NIDResource{Preference: 10, NodeID: nid})},
		// An ordinary IPv6 host: an address and no ILNP records.
		address("plain."),
		// An ILNP node that has an address as well.
		node("both.", 10, testLocator), address("both."),
		// Hosts with an address whose ILNP lookup fails: see below.
		address("servfail."), address("silent."),
	))
	return func(network string, req dnsmessage.Message) dnstest.Reply {
		if len(req.Questions) == 1 && req.Questions[0].Type != dnsmessage.TypeAAAA && req.Questions[0].Type != dnsmessage.TypeA {
			switch strings.ToLower(req.Questions[0].Name.String()) {
			case "servfail.":
				return dnstest.Reply{Msg: dnstest.ReplyTo(req, dnsmessage.RCodeServerFailure)}
			case "silent.":
				return dnstest.Reply{Drop: true}
			}
		}
		return zone(network, req)
	}
}

// TestTarget checks that the raw client asks the given server for the
// given name, and dials only the address it was told to expect.
func TestTarget(t *testing.T) {
	t.Parallel()
	label63 := strings.Repeat("a", 63)
	// Four labels: 63+1+63+1+63+1+61 = 253 bytes.
	name253 := strings.Join([]string{label63, label63, label63, strings.Repeat("a", 61)}, ".")
	for _, tc := range []struct {
		description string
		name        string
		down        bool
		expected    string
		asked       []string
	}{
		// Positive.
		{description: "PROBE-050 the lab's name: asked for its Node Identifier, then for the three kinds of locator", name: defaultName,
			expected: testILV, asked: []string{"node.ilnp.test. L32", "node.ilnp.test. L64", "node.ilnp.test. LP", "node.ilnp.test. NID"}},
		{description: "PROBE-051 a container's name, no final dot", name: "server",
			expected: testILV, asked: []string{"server. L32", "server. L64", "server. LP", "server. NID"}},
		{description: "PROBE-052 the same name with the final dot", name: "server.",
			expected: testILV, asked: []string{"server. L32", "server. L64", "server. LP", "server. NID"}},

		// Negative.
		{description: "PROBE-053 a name the server does not have", name: "absent",
			expected: "error: no such host", asked: []string{"absent. NID"}},
		{description: "PROBE-054 the name is a node at another address", name: "elsewhere",
			expected: "error: unexpected DNS candidates", asked: []string{"elsewhere. L32", "elsewhere. L64", "elsewhere. LP", "elsewhere. NID"}},
		{description: "PROBE-055 the server does not answer", name: "server", down: true,
			expected: "error: lookup server"},
		{description: "PROBE-100 the server fails: an error, not 'no such host'", name: "servfail",
			expected: "error: server misbehaving", asked: []string{"servfail. NID"}},

		// Boundary.
		{description: "PROBE-056 the address is there, at preference 20 and not 10", name: "second",
			expected: "error: unexpected DNS candidates", asked: []string{"second. L32", "second. L64", "second. LP", "second. NID"}},
		{description: "PROBE-057 a Node Identifier and no Locator", name: "nolocator",
			expected: "error: ILNP node has no locators", asked: []string{"nolocator. L32", "nolocator. L64", "nolocator. LP", "nolocator. NID"}},
		{description: "PROBE-101 a label of 63 bytes is asked for", name: label63,
			expected: "error: no such host", asked: []string{label63 + ". NID"}},
		{description: "PROBE-102 a label of 64 bytes is refused before any query", name: label63 + "a",
			expected: "error: no such host"},
		{description: "PROBE-103 a name of 253 bytes is asked for", name: name253,
			expected: "error: no such host", asked: []string{name253 + ". NID"}},
		{description: "PROBE-104 a name of 254 bytes is refused before any query", name: "a" + name253,
			expected: "error: no such host"},

		// Corner.
		{description: "PROBE-058 not a host name: refused before any query", name: "not a host",
			expected: "error: no such host"},
		{description: "PROBE-059 the name in capitals is the same name", name: "SERVER",
			expected: testILV, asked: []string{"SERVER. L32", "SERVER. L64", "SERVER. LP", "SERVER. NID"}},
	} {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			var seen asked
			s := dnstest.NewServer(t, seen.wrap(testZone(t)))
			if tc.down {
				s.Close()
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			addr, err := target(ctx, config{role: "client", addr: testILV, dns: s.Addr, name: tc.name})
			if err != nil && addr.IsValid() {
				t.Fatalf("target gave %v with the error %v", addr, err)
			}
			checkOutcome(t, addr.String(), err, tc.expected)
			if queries := seen.list(); !slices.Equal(queries, tc.asked) {
				t.Fatalf("asked for %q; expected %q", queries, tc.asked)
			}
		})
	}
}

// TestILNPNetLookup checks that the -ilnpnet client asks the given server
// for the given name. The ILNP names are at a documentation address, so no
// dial succeeds, and how one fails depends on the kernel: only a name
// without ILNP records has an expected error.
func TestILNPNetLookup(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		description string
		name        string
		down        bool
		expected    []string
		notILNP     bool
	}{
		{description: "PROBE-060 the lab's name", name: defaultName, expected: []string{"node.ilnp.test. L32", "node.ilnp.test. L64", "node.ilnp.test. LP", "node.ilnp.test. NID"}},
		{description: "PROBE-061 a container's name, made absolute", name: "server", expected: []string{"server. L32", "server. L64", "server. LP", "server. NID"}},
		{description: "PROBE-062 a name the server does not have: no ILNP host, and no dial", name: "absent",
			expected: []string{"absent. NID"}, notILNP: true},
		{description: "PROBE-063 the server does not answer: an error, and not 'no ILNP host'", name: "server", down: true},
	} {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			var seen asked
			s := dnstest.NewServer(t, seen.wrap(testZone(t)))
			if tc.down {
				s.Close()
			}
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			c, ordinary, err := openILNPNet(ctx, config{role: "client", addr: testILV, port: "9002", size: 4, ilnpnet: true, dns: s.Addr, name: tc.name})
			if c != nil {
				_ = c.Close()
			}
			if err == nil || c != nil || ordinary {
				t.Fatalf("connection %v, ordinary %t, error %v; expected an error and no connection", c, ordinary, err)
			}
			if queries := seen.list(); !slices.Equal(queries, tc.expected) {
				t.Fatalf("asked for %q; expected %q", queries, tc.expected)
			}
			if errors.Is(err, ilnpnet.ErrNotILNP) != tc.notILNP {
				t.Fatalf("error %v; expected ErrNotILNP: %t", err, tc.notILNP)
			}
		})
	}
}

// TestParseFallback checks the -fallback flag.
func TestParseFallback(t *testing.T) {
	t.Parallel()
	client := func(ilnpnet, fallback bool) config {
		return lab(config{role: "client", addr: testILV, port: "9002", size: 4, ilnpnet: ilnpnet, fallback: fallback})
	}
	for _, tc := range []struct {
		description string
		args        []string
		expected    config
		refused     error
	}{
		// Positive.
		{description: "PROBE-070 -ilnpnet -fallback", args: []string{"-ilnpnet", "-fallback", "client", testILV, "4", "9002"},
			expected: client(true, true)},
		{description: "PROBE-071 with Docker's server and a name",
			args:     []string{"-ilnpnet", "-fallback", "-dns", "system", "-name", "server", "client", testILV, "4", "9002"},
			expected: config{role: "client", addr: testILV, port: "9002", size: 4, ilnpnet: true, fallback: true, dns: systemDNS, name: "server"}},

		// Negative.
		{description: "PROBE-072 -fallback without -ilnpnet: the raw client has no dialer to fall back from",
			args: []string{"-fallback", "client", testILV, "4", "9002"}, refused: errFallback},
		{description: "PROBE-073 -fallback with -ilnpnet=false",
			args: []string{"-fallback", "-ilnpnet=false", "client", testILV, "4", "9002"}, refused: errFallback},

		// Boundary.
		{description: "PROBE-074 -ilnpnet alone: no fallback", args: []string{"-ilnpnet", "client", testILV, "4", "9002"},
			expected: client(true, false)},
		{description: "PROBE-075 -fallback=false without -ilnpnet is no fallback",
			args: []string{"-fallback=false", "client", testILV, "4", "9002"}, expected: client(false, false)},

		// Corner.
		{description: "PROBE-076 -fallback first, -ilnpnet after", args: []string{"-fallback", "-ilnpnet", "client", testILV, "4", "9002"},
			expected: client(true, true)},
		{description: "PROBE-077 a server takes the flag and does not use it",
			args:     []string{"-ilnpnet", "-fallback", "server", testILV, "4", "9002"},
			expected: lab(config{role: "server", addr: testILV, port: "9002", size: 4, ilnpnet: true, fallback: true})},
		{description: "PROBE-078 a wrong role is reported before the missing -ilnpnet",
			args: []string{"-fallback", "router", testILV, "4", "9002"}, refused: errRole},
	} {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			checkParse(t, tc.args, tc.expected, tc.refused)
		})
	}
}

// listener is an ordinary TCP listener on the loopback6 that knows nothing
// of ILNP: it closes what it accepts.
type listener struct {
	addr, port string
	close      func()
}

func listenOrdinary(t *testing.T) listener {
	t.Helper()
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "tcp6", net.JoinHostPort(loopback6, "0"))
	if err != nil {
		t.Fatal(err)
	}
	var once sync.Once
	closeOnce := func() {
		once.Do(func() {
			if err := l.Close(); err != nil {
				t.Error(err)
			}
		})
	}
	t.Cleanup(closeOnce)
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
	return listener{addr: l.Addr().String(), port: port, close: closeOnce}
}

// kernelHasILNP reports whether this kernel has ILNP, by what it says of
// an ordinary connection: "not negotiated" if it has, "unsupported" if not.
func kernelHasILNP(t *testing.T, addr string) bool {
	t.Helper()
	var d net.Dialer
	c, err := d.DialContext(t.Context(), "tcp6", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	}()
	_, err = ilnpnet.ConnInfo(c)
	return !errors.Is(err, ilnpnet.ErrUnsupported)
}

// TestFallback checks when the -ilnpnet client makes an ordinary
// connection. Every address in the test zone is the loopback6, where the
// test listens, and only the test's DNS server knows the names.
func TestFallback(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		description string
		name        string
		addr        string // the address on the command line: the loopback6 if empty
		fallback    bool
		closed      bool // nothing listens
		down        bool // the DNS server does not answer
		expected    string
		// withoutILNP is the outcome on a kernel without ILNP, where it
		// differs: there the dialer falls back for an ILNP node too.
		withoutILNP string
		// asked is the ILNP queries. addresses says whether the server was
		// also asked for the name's address, or is empty where that is a
		// matter of timing: the dialer asks beside the ILNP lookup and
		// abandons the question when that lookup fails.
		asked     []string
		addresses string
	}{
		// Positive.
		{description: "PROBE-080 fallback: an ordinary connection, to the address the same DNS server gave",
			name: "plain", fallback: true,
			expected: "ordinary <listener>", asked: []string{"plain. NID"}, addresses: "asked"},

		// Negative.
		{description: "PROBE-081 no fallback: no ILNP host, no connection, and no query for an address",
			name:     "plain",
			expected: "error: not an ILNPv6 host", asked: []string{"plain. NID"}, addresses: "not asked"},
		{description: "PROBE-082 fallback, and the name has no address either",
			name: "absent", fallback: true,
			expected: "error: no such host", asked: []string{"absent. NID"}, addresses: "asked"},
		{description: "PROBE-085 fallback, and the ILNP lookup fails at the server: an error, never a downgrade to the address the name has",
			name: "servfail", fallback: true,
			expected: "error: server misbehaving", asked: []string{"servfail. NID"}},
		{description: "PROBE-086 fallback, and the ILNP lookup gets no answer: an error, never a downgrade",
			name: "silent", fallback: true,
			expected: "error: i/o timeout", asked: []string{"silent. NID"}},
		{description: "PROBE-087 fallback, and the DNS server is down: an error",
			name: "plain", fallback: true, down: true,
			expected: "error: lookup plain", addresses: "not asked"},
		{description: "PROBE-088 fallback, and the address is not the one on the command line",
			name: "plain", addr: testILV, fallback: true,
			expected: "error: not the expected address: dialled ::1, expected " + testILV, asked: []string{"plain. NID"}, addresses: "asked"},

		// Boundary.
		{description: "PROBE-083 fallback, and nothing listens at the address",
			name: "plain", fallback: true, closed: true,
			expected: "error: connection refused", asked: []string{"plain. NID"}, addresses: "asked"},

		// Corner.
		{description: "PROBE-084 fallback, and the name is an ILNP node with an address too: the strict dial fails and is not replaced by an ordinary one, but for a kernel without ILNP",
			name: "both", fallback: true,
			expected: "error: dial tcp6", withoutILNP: "ordinary <listener>",
			asked: []string{"both. L32", "both. L64", "both. LP", "both. NID"}},
	} {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			l := listenOrdinary(t)
			expected := tc.expected
			if tc.withoutILNP != "" && !kernelHasILNP(t, l.addr) {
				expected = tc.withoutILNP
			}
			if tc.closed {
				l.close()
			}
			var seen asked
			s := dnstest.NewServer(t, seen.wrap(testZone(t)))
			if tc.down {
				s.Close()
			}
			addr := tc.addr
			if addr == "" {
				addr = loopback6
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			c, ordinary, err := openILNPNet(ctx, config{role: "client", addr: addr, port: l.port, size: 4, ilnpnet: true, fallback: tc.fallback, dns: s.Addr, name: tc.name})
			var got string
			switch {
			case err != nil:
			case ordinary:
				got = "ordinary " + strings.Replace(c.RemoteAddr().String(), l.addr, "<listener>", 1)
			default:
				got = "ILNP " + c.RemoteAddr().String()
			}
			if c != nil {
				_ = c.Close()
			}
			checkOutcome(t, got, err, expected)
			queries := seen.list()
			ilnpQueries := slices.DeleteFunc(slices.Clone(queries), func(q string) bool {
				return strings.HasSuffix(q, " A") || strings.HasSuffix(q, " AAAA")
			})
			if !slices.Equal(ilnpQueries, tc.asked) {
				t.Fatalf("ILNP queries %q; expected %q", ilnpQueries, tc.asked)
			}
			if got := len(queries) > len(ilnpQueries); tc.addresses != "" && got != (tc.addresses == "asked") {
				t.Fatalf("queries %q; expected the address to be %s", queries, tc.addresses)
			}
		})
	}
}

// TestRunOrdinary checks what the client prints and returns when its
// connection is ordinary, and that it prints nothing when it has none.
func TestRunOrdinary(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		description string
		fallback    bool
		expected    string
	}{
		{description: "PROBE-090 fallback: one line, the word and the address reached, and status 0", fallback: true,
			expected: "ordinary <listener>\n"},
		{description: "PROBE-091 no fallback: the error, and not a word on stdout",
			expected: "error: not an ILNPv6 host"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			l := listenOrdinary(t)
			s := dnstest.NewServer(t, testZone(t))
			var out bytes.Buffer
			err := run(config{role: "client", addr: loopback6, port: l.port, size: 4, ilnpnet: true, fallback: tc.fallback, dns: s.Addr, name: "plain"}, &out)
			if err != nil && out.Len() != 0 {
				t.Fatalf("printed %q with the error %v", out.String(), err)
			}
			checkOutcome(t, strings.Replace(out.String(), l.addr, "<listener>", 1), err, tc.expected)
		})
	}
}
