package ilnpv6

import (
	"errors"
	"net/netip"
	"reflect"
	"testing"
)

// Extension headers for hand-built packets.
var (
	hbhPad    = []byte{ProtoDestOpts, 0, 0x01, 0x04, 0, 0, 0, 0} // Hop-by-Hop, PadN, then Destination Options
	routing0  = []byte{ProtoTCP, 0, 0xfd, 0, 0, 0, 0, 0}         // experimental routing type 253, segments left 0
	destNoNon = []byte{ProtoDestOpts, 0, 0x01, 0x04, 0, 0, 0, 0} // Destination Options with PadN only
	fragment  = []byte{ProtoTCP, 0, 0, 1, 0, 0, 0, 1}
)

func TestParsePacket(t *testing.T) {
	type result struct {
		src, dst netip.Addr
		nonce    string
		proto    uint8
		payload  int
	}
	synOpts := fixture(t, "destopts-nonce32")
	syn := ilnpSYN(t, "link0")
	tests := []struct {
		description string
		in          []byte
		expected    result
		err         error
	}{
		{description: "scapy advertisement", in: fixture(t, "pkt-lu-adv1-nonce96"), expected: result{addrC1, addrS, fixtureNonce96, ProtoICMPv6, 20}},
		{description: "scapy acknowledgement", in: fixture(t, "pkt-lu-ack2-nonce32"), expected: result{addrS, addrC1, fixtureNonce32, ProtoICMPv6, 32}},
		{description: "scapy ILNP SYN", in: fixture(t, "pkt-tcp-syn-ilnp-link0"), expected: result{addrC0, addrS, fixtureNonce32, ProtoTCP, 20}},
		{description: "scapy IPv6 SYN, no nonce", in: fixture(t, "pkt-tcp-syn-ipv6-link0"), expected: result{addrC0, addrS, "none", ProtoTCP, 20}},
		{description: "Ethernet padding ignored", in: append(fixture(t, "pkt-tcp-syn-ilnp-link0"), make([]byte, 6)...), expected: result{addrC0, addrS, fixtureNonce32, ProtoTCP, 20}},
		{description: "Hop-by-Hop before the nonce", in: packet(addrC0, addrS, ProtoHopByHop, hbhPad, synOpts, syn), expected: result{addrC0, addrS, fixtureNonce32, ProtoTCP, 20}},
		{description: "nonce before a Routing header", in: packet(addrC0, addrS, ProtoDestOpts, mutate(synOpts, func(b []byte) []byte { b[0] = ProtoRouting; return b }), routing0, syn),
			expected: result{addrC0, addrS, fixtureNonce32, ProtoTCP, 20}},
		{description: "padding-only Destination Options, then the nonce", in: packet(addrC0, addrS, ProtoDestOpts, destNoNon, synOpts, syn), expected: result{addrC0, addrS, fixtureNonce32, ProtoTCP, 20}},
		{description: "No Next Header", in: packet(addrC0, addrS, ProtoNoNext, []byte{1, 2, 3}), expected: result{addrC0, addrS, "none", ProtoNoNext, 3}},
		{description: "empty upper layer", in: packet(addrC0, addrS, ProtoDestOpts, mutate(synOpts, func(b []byte) []byte { b[0] = ProtoNoNext; return b })),
			expected: result{addrC0, addrS, fixtureNonce32, ProtoNoNext, 0}},
		{description: "39 bytes", in: fixture(t, "pkt-tcp-syn-ipv6-link0")[:39], err: ErrTruncated},
		{description: "IPv4 version", in: mutate(fixture(t, "pkt-tcp-syn-ipv6-link0"), func(b []byte) []byte { b[0] = 0x45; return b }), err: ErrNotIPv6},
		{description: "jumbogram: zero length with Hop-by-Hop", in: mutate(packet(addrC0, addrS, ProtoHopByHop, hbhPad, synOpts, syn), func(b []byte) []byte { b[4], b[5] = 0, 0; return b }),
			err: ErrUnsupported},
		{description: "zero length without Hop-by-Hop is empty", in: mutate(fixture(t, "pkt-tcp-syn-ipv6-link0"), func(b []byte) []byte { b[4], b[5] = 0, 0; return b }),
			expected: result{addrC0, addrS, "none", ProtoTCP, 0}},
		{description: "payload cut by one", in: fixture(t, "pkt-tcp-syn-ilnp-link0")[:67], err: ErrTruncated},
		{description: "payload length cuts the Destination Options", in: mutate(fixture(t, "pkt-tcp-syn-ilnp-link0"), func(b []byte) []byte { b[5] = 7; return b }), err: ErrTruncated},
		{description: "payload length cuts the Hop-by-Hop length byte", in: packet(addrC0, addrS, ProtoHopByHop, hbhPad[:1]), err: ErrTruncated},
		{description: "Hop-by-Hop claims more than the payload", in: packet(addrC0, addrS, ProtoHopByHop, hbhPad[:4]), err: ErrTruncated},
		{description: "Routing header with a segment left", in: packet(addrC0, addrS, ProtoRouting, mutate(routing0, func(b []byte) []byte { b[3] = 1; return b }), syn),
			err: ErrUnsupported},
		{description: "fragment", in: packet(addrC0, addrS, ProtoFragment, fragment, syn), err: ErrUnsupported},
		{description: "nonce in two headers", in: packet(addrC0, addrS, ProtoDestOpts, mutate(synOpts, func(b []byte) []byte { b[0] = ProtoDestOpts; return b }), synOpts, syn),
			err: ErrDuplicateNonce},
		{description: "bad nonce length", in: packet(addrC0, addrS, ProtoDestOpts, mustHex(t, "06 00 8b 02 aaaa 00 00"), syn), err: ErrNonceLength},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			p, err := ParsePacket(tt.in)
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, expected %v", err, tt.err)
			}
			if err != nil {
				return
			}
			if got := (result{p.Src, p.Dst, p.Nonce.String(), p.Proto, len(p.Payload)}); got != tt.expected {
				t.Fatalf("got %+v, expected %+v", got, tt.expected)
			}
		})
	}
}

func TestPacketLocatorUpdate(t *testing.T) {
	// An advertisement without its Destination Options header, checksum intact.
	bare := packet(addrC1, addrS, ProtoICMPv6, advMsg(t))
	// A zero-count message with a correct checksum, so the structure check fails.
	zeroCount := mutate(advMsg(t)[:8], func(b []byte) []byte {
		b[2], b[3], b[4] = 0, 0, 0
		c, _ := Checksum(ChecksumIPv6, addrC1, addrS, ProtoICMPv6, b)
		b[2], b[3] = byte(c>>8), byte(c)
		return b
	})
	tests := []struct {
		description string
		in          []byte
		expected    LocatorUpdate
		err         error
	}{
		{description: "scapy advertisement", in: fixture(t, "pkt-lu-adv1-nonce96"), expected: advOne},
		{description: "scapy acknowledgement", in: fixture(t, "pkt-lu-ack2-nonce32"), expected: ackTwo},
		{description: "TCP", in: fixture(t, "pkt-tcp-syn-ilnp-link0"), err: ErrNotLocatorUpdate},
		{description: "ICMPv6 Echo Request", in: packet(addrC1, addrS, ProtoICMPv6, []byte{128, 0, 0, 0, 0, 1, 0, 1}), err: ErrNotLocatorUpdate},
		{description: "no nonce", in: bare, err: ErrMissingNonce},
		{description: "source moved after the checksum", in: mutate(fixture(t, "pkt-lu-adv1-nonce96"), func(b []byte) []byte { b[15] = 2; return b }), err: ErrChecksum},
		{description: "entry changed after the checksum", in: mutate(fixture(t, "pkt-lu-adv1-nonce96"), func(b []byte) []byte { b[len(b)-1]++; return b }), err: ErrChecksum},
		{description: "checksum right, count zero", in: packet(addrC1, addrS, ProtoDestOpts, fixture(t, "destopts-nonce96"), zeroCount), err: ErrLocatorCount},
		{description: "empty ICMPv6 message", in: packet(addrC1, addrS, ProtoDestOpts, fixture(t, "destopts-nonce96")), err: ErrTruncated},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			p, err := ParsePacket(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			got, err := p.LocatorUpdate()
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, expected %v", err, tt.err)
			}
			if err == nil && !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("got %+v, expected %+v", got, tt.expected)
			}
		})
	}
}

func TestPacketVerifyChecksum(t *testing.T) {
	tests := []struct {
		description string
		in          []byte
		mode        ChecksumMode
		expected    error
	}{
		{description: "ILNP SYN, ILNP mode", in: fixture(t, "pkt-tcp-syn-ilnp-link1"), mode: ChecksumILNP},
		{description: "ILNP SYN, IPv6 mode", in: fixture(t, "pkt-tcp-syn-ilnp-link1"), mode: ChecksumIPv6, expected: ErrChecksum},
		{description: "IPv6 SYN, IPv6 mode", in: fixture(t, "pkt-tcp-syn-ipv6-link0"), mode: ChecksumIPv6},
		{description: "Locator Update, IPv6 mode", in: fixture(t, "pkt-lu-ack2-nonce32"), mode: ChecksumIPv6},
		{description: "No Next Header has no checksum", in: packet(addrC0, addrS, ProtoNoNext), mode: ChecksumIPv6, expected: ErrUnsupported},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			p, err := ParsePacket(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if err := p.VerifyChecksum(tt.mode); !errors.Is(err, tt.expected) {
				t.Fatalf("err = %v, expected %v", err, tt.expected)
			}
		})
	}
}
