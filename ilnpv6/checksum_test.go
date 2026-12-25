package ilnpv6

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"testing"
)

// The scapy SYNs carry 8 bytes of Destination Options when ILNP.
func ilnpSYN(t testing.TB, link string) []byte {
	return payloadAt(t, "pkt-tcp-syn-ilnp-"+link, 8)
}

func TestVerifyChecksum(t *testing.T) {
	flip := func(b []byte) []byte { b[len(b)-1] ^= 1; return b }
	tests := []struct {
		description string
		mode        ChecksumMode
		src, dst    netip.Addr
		proto       uint8
		msg         []byte
		expected    error
	}{
		{description: "ILNP SYN from link 0", mode: ChecksumILNP, src: addrC0, dst: addrS, proto: ProtoTCP, msg: ilnpSYN(t, "link0")},
		{description: "ILNP SYN from link 1", mode: ChecksumILNP, src: addrC1, dst: addrS, proto: ProtoTCP, msg: ilnpSYN(t, "link1")},
		{description: "link 1 SYN checked as if from link 0", mode: ChecksumILNP, src: addrC0, dst: addrS, proto: ProtoTCP, msg: ilnpSYN(t, "link1")},
		{description: "ILNP SYN, full-address mode", mode: ChecksumIPv6, src: addrC0, dst: addrS, proto: ProtoTCP, msg: ilnpSYN(t, "link0"), expected: ErrChecksum},
		{description: "ILNP SYN, other NID", mode: ChecksumILNP, src: netip.MustParseAddr("2001:db8:10:0::d"), dst: addrS, proto: ProtoTCP, msg: ilnpSYN(t, "link0"), expected: ErrChecksum},
		{description: "ILNP SYN as UDP", mode: ChecksumILNP, src: addrC0, dst: addrS, proto: ProtoUDP, msg: ilnpSYN(t, "link0"), expected: ErrChecksum},
		{description: "ILNP SYN, flipped bit", mode: ChecksumILNP, src: addrC0, dst: addrS, proto: ProtoTCP, msg: mutate(ilnpSYN(t, "link0"), flip), expected: ErrChecksum},
		{description: "IPv6 SYN", mode: ChecksumIPv6, src: addrC0, dst: addrS, proto: ProtoTCP, msg: payloadAt(t, "pkt-tcp-syn-ipv6-link0", 0)},
		{description: "IPv6 SYN, ILNP mode", mode: ChecksumILNP, src: addrC0, dst: addrS, proto: ProtoTCP, msg: payloadAt(t, "pkt-tcp-syn-ipv6-link0", 0), expected: ErrChecksum},
		{description: "Locator Update, full addresses", mode: ChecksumIPv6, src: addrC1, dst: addrS, proto: ProtoICMPv6, msg: advMsg(t)},
		{description: "Locator Update, ILNP mode", mode: ChecksumILNP, src: addrC1, dst: addrS, proto: ProtoICMPv6, msg: advMsg(t), expected: ErrChecksum},
		{description: "Locator Update, swapped addresses still sum", mode: ChecksumIPv6, src: addrS, dst: addrC1, proto: ProtoICMPv6, msg: advMsg(t)},
		{description: "IPv4 destination", mode: ChecksumIPv6, src: addrC0, dst: netip.MustParseAddr("192.0.2.1"), proto: ProtoTCP, msg: ilnpSYN(t, "link0"), expected: ErrNotIPv6},
		{description: "IPv4-mapped is IPv6", mode: ChecksumIPv6, src: netip.MustParseAddr("::ffff:192.0.2.1"), dst: addrS, proto: ProtoTCP, msg: ilnpSYN(t, "link0"), expected: ErrChecksum},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := VerifyChecksum(tt.mode, tt.src, tt.dst, tt.proto, tt.msg)
			if !errors.Is(err, tt.expected) {
				t.Fatalf("err = %v, expected %v", err, tt.expected)
			}
		})
	}
}

// TestChecksumValues checks sums worked by hand and the field values scapy
// wrote. The pseudo-header of :: to :: is all zero but its length and next
// header words.
func TestChecksumValues(t *testing.T) {
	unspec := netip.IPv6Unspecified()
	zeroField := func(b []byte, off int) []byte { b[off], b[off+1] = 0, 0; return b }
	tests := []struct {
		description string
		mode        ChecksumMode
		src, dst    netip.Addr
		proto       uint8
		msg         []byte
		expected    uint16
	}{
		// 0x0001 (length) + 0x0011 (UDP) + 0x0100 (odd byte padded) = 0x0112.
		{description: "odd length pads the last byte", src: unspec, dst: unspec, proto: ProtoUDP, msg: []byte{0x01}, expected: ^uint16(0x0112)},
		// 0x0004 + 0xffff + 0xffff = 0x20002, folded 0x0004.
		{description: "carries fold back in", src: unspec, dst: unspec, msg: []byte{0xff, 0xff, 0xff, 0xff}, expected: ^uint16(0x0004)},
		// Only the length word: 0x0000 + nothing.
		{description: "empty message, next header 0", src: unspec, dst: unspec, expected: 0xffff},
		{description: "ILNP mode equals IPv6 mode on locator-free addresses", mode: ChecksumILNP, src: unspec, dst: unspec, proto: ProtoUDP, msg: []byte{0x01}, expected: ^uint16(0x0112)},
		{description: "scapy ILNP SYN field", mode: ChecksumILNP, src: addrC1, dst: addrS, proto: ProtoTCP, msg: mutate(ilnpSYN(t, "link1"), func(b []byte) []byte { return zeroField(b, 16) }), expected: 0xd1f0},
		{description: "scapy IPv6 SYN field", mode: ChecksumIPv6, src: addrC0, dst: addrS, proto: ProtoTCP, msg: mutate(payloadAt(t, "pkt-tcp-syn-ipv6-link0", 0), func(b []byte) []byte { return zeroField(b, 16) }), expected: 0x552e},
		{description: "scapy advertisement field", mode: ChecksumIPv6, src: addrC1, dst: addrS, proto: ProtoICMPv6, msg: mutate(advMsg(t), func(b []byte) []byte { return zeroField(b, 2) }), expected: 0x7a37},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := Checksum(tt.mode, tt.src, tt.dst, tt.proto, tt.msg)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.expected {
				t.Fatalf("got %#04x, expected %#04x", got, tt.expected)
			}
		})
	}
}

func TestChecksumMode(t *testing.T) {
	tests := []struct {
		description string
		mode        ChecksumMode
		expected    string
		err         bool
	}{
		{description: "ipv6", mode: ChecksumIPv6, expected: "ipv6"},
		{description: "ilnp", mode: ChecksumILNP, expected: "ilnp"},
		{description: "unknown", mode: 2, expected: "ChecksumMode(2)", err: true},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if got := tt.mode.String(); got != tt.expected {
				t.Fatalf("String = %q, expected %q", got, tt.expected)
			}
			_, err := Checksum(tt.mode, addrC0, addrS, ProtoTCP, nil)
			if (err != nil) != tt.err {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

// ExampleChecksum shows why ILNP zeroes the locators: the same TCP segment
// sent from two links carries one checksum.
func ExampleChecksum() {
	seg := make([]byte, 20)
	binary.BigEndian.PutUint16(seg[0:2], 40000)
	src0 := netip.MustParseAddr("2001:db8:10:0::c")
	src1 := netip.MustParseAddr("2001:db8:10:1::c")
	dst := netip.MustParseAddr("2001:db8:1140:1000:14:4fff:ff20:ee64")
	for _, mode := range []ChecksumMode{ChecksumIPv6, ChecksumILNP} {
		c0, _ := Checksum(mode, src0, dst, ProtoTCP, seg)
		c1, _ := Checksum(mode, src1, dst, ProtoTCP, seg)
		fmt.Printf("%v: same on both links: %v\n", mode, c0 == c1)
	}
	// Output:
	// ipv6: same on both links: false
	// ilnp: same on both links: true
}

func TestLocatorChangeChecksums(t *testing.T) {
	for _, tt := range []struct {
		id, description, fixture string
		src, dst                 netip.Addr
	}{
		{"NID-001/local", "change local locator", "lu-local", addrC0, addrS},
		{"NID-001/peer", "change peer locator", "lu-peer", addrC1, netip.MustParseAddr("2001:db8:1140:1001:14:4fff:ff20:ee64")},
	} {
		t.Run(tt.id, func(t *testing.T) {
			t.Logf("positive: %s, %v -> %v, expect stable SYN checksum and new LU checksum", tt.description, tt.src, tt.dst)
			syn := ilnpSYN(t, "link1")
			for _, pair := range [][2]netip.Addr{{addrC1, addrS}, {tt.src, tt.dst}} {
				if err := VerifyChecksum(ChecksumILNP, pair[0], pair[1], ProtoTCP, syn); err != nil {
					t.Fatal(err)
				}
			}
			old := advMsg(t)
			if err := VerifyChecksum(ChecksumIPv6, tt.src, tt.dst, ProtoICMPv6, old); !errors.Is(err, ErrChecksum) {
				t.Fatalf("old LU checksum after move: got %v, want ErrChecksum", err)
			}
			got, err := advOne.Marshal(tt.src, tt.dst)
			if want := payloadAt(t, tt.fixture, 0); err != nil || !bytes.Equal(got, want) {
				t.Fatalf("changed LU=%x, %v, want %x", got, err, want)
			}
		})
	}
}
