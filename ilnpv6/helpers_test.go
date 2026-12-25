package ilnpv6

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"net/netip"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/randomizedcoder/ilnp-go"
)

// Addresses of testdata/scapy_fixtures.py: server S and client C, NID ::c,
// on links 0 and 1.
var (
	addrS  = netip.MustParseAddr("2001:db8:1140:1000:14:4fff:ff20:ee64")
	addrC0 = netip.MustParseAddr("2001:db8:10:0::c")
	addrC1 = netip.MustParseAddr("2001:db8:10:1::c")

	loc1 = ilnp.Locator64{0x20, 0x01, 0x0d, 0xb8, 0x00, 0x10, 0x00, 0x01}
	loc2 = ilnp.Locator64{0x20, 0x01, 0x0d, 0xb8, 0x00, 0x10, 0x00, 0x02}
)

const (
	fixtureNonce32 = "deadbeef"
	fixtureNonce96 = "000102030405060708090a0b"
)

var fixtures = sync.OnceValues(func() (map[string][]byte, error) {
	f, err := os.Open("testdata/fixtures.txt")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	m := map[string][]byte{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, h, _ := strings.Cut(line, " ")
		b, err := hex.DecodeString(h)
		if err != nil {
			return nil, err
		}
		m[name] = b
	}
	return m, sc.Err()
})

// fixture returns a fresh copy of the named scapy fixture.
func fixture(t testing.TB, name string) []byte {
	t.Helper()
	m, err := fixtures()
	if err != nil {
		t.Fatal(err)
	}
	b, ok := m[name]
	if !ok {
		t.Fatalf("no fixture %q", name)
	}
	return append([]byte(nil), b...)
}

func mustHex(t testing.TB, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.ReplaceAll(s, " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func mustNonce(t testing.TB, s string) Nonce {
	t.Helper()
	n, err := NonceFrom(mustHex(t, s))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// mutate returns a copy of b changed by f.
func mutate(b []byte, f func([]byte) []byte) []byte {
	return f(append([]byte(nil), b...))
}

// packet builds an IPv6 packet from src to dst whose first next header is
// next, with the given headers and payload concatenated after it.
func packet(src, dst netip.Addr, next uint8, parts ...[]byte) []byte {
	var body []byte
	for _, p := range parts {
		body = append(body, p...)
	}
	b := make([]byte, ipv6HeaderLen, ipv6HeaderLen+len(body))
	b[0] = 0x60
	binary.BigEndian.PutUint16(b[4:6], uint16(len(body))) //nolint:gosec // test sizes are small
	b[6], b[7] = next, 64
	s, d := src.As16(), dst.As16()
	copy(b[8:24], s[:])
	copy(b[24:40], d[:])
	return append(b, body...)
}

// payloadAt is the upper-layer message of a fixture whose extension
// headers end hdrs bytes past the IPv6 header.
func payloadAt(t testing.TB, name string, hdrs int) []byte {
	t.Helper()
	return fixture(t, name)[ipv6HeaderLen+hdrs:]
}
