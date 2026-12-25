package ilnpv6

import (
	"encoding/binary"
	"fmt"
	"net/netip"
)

// Packet is an IPv6 packet walked down to its upper layer. Payload aliases
// the buffer given to ParsePacket.
type Packet struct {
	Src, Dst netip.Addr
	// Nonce is the packet's ILNP Nonce option, or the zero Nonce if it has
	// none. A Nonce in the first packets of a session marks it as ILNPv6
	// (RFC 6744 §3); established traffic may omit it.
	Nonce Nonce
	// Proto is the upper-layer next header, such as ProtoTCP or ProtoICMPv6.
	Proto uint8
	// Payload is the upper-layer message, from its first byte to the end
	// of the IPv6 payload.
	Payload []byte
}

// ParsePacket decodes an IPv6 packet. It skips Hop-by-Hop and Routing
// headers, reads the Nonce from Destination Options headers and stops at
// the first other header, which it takes as the upper layer. Bytes past
// the IPv6 payload length, such as Ethernet padding, are ignored. It
// rejects a jumbogram, a fragment, a Routing header with segments left
// and a second Nonce anywhere in the packet.
func ParsePacket(b []byte) (Packet, error) {
	if len(b) < ipv6HeaderLen {
		return Packet{}, fmt.Errorf("%w: IPv6 header is %d bytes", ErrTruncated, len(b))
	}
	if b[0]>>4 != 6 {
		return Packet{}, fmt.Errorf("%w: version %d", ErrNotIPv6, b[0]>>4)
	}
	plen := int(binary.BigEndian.Uint16(b[4:6]))
	if plen == 0 && b[6] == ProtoHopByHop {
		// RFC 2675: a zero length with Hop-by-Hop is a jumbogram. Without
		// Hop-by-Hop it is an empty payload.
		return Packet{}, fmt.Errorf("%w: zero payload length with Hop-by-Hop (jumbogram)", ErrUnsupported)
	}
	if len(b) < ipv6HeaderLen+plen {
		return Packet{}, fmt.Errorf("%w: payload length %d, have %d bytes", ErrTruncated, plen, len(b)-ipv6HeaderLen)
	}
	p := Packet{
		Src: netip.AddrFrom16([16]byte(b[8:24])),
		Dst: netip.AddrFrom16([16]byte(b[24:40])),
	}
	next, rest := b[6], b[ipv6HeaderLen:ipv6HeaderLen+plen]
	for {
		switch next {
		case ProtoHopByHop, ProtoRouting:
			if len(rest) < minExtHeaderLen {
				return Packet{}, fmt.Errorf("%w: extension header %d is %d bytes", ErrTruncated, next, len(rest))
			}
			hl := (int(rest[1]) + 1) * extLenUnit
			if len(rest) < hl {
				return Packet{}, fmt.Errorf("%w: extension header %d claims %d bytes, have %d", ErrTruncated, next, hl, len(rest))
			}
			// With segments left, the header's destination is not the final
			// one the pseudo-header needs (RFC 8200 §8.1).
			if next == ProtoRouting && len(rest) >= 4 && rest[3] != 0 {
				return Packet{}, fmt.Errorf("%w: Routing header with %d segments left", ErrUnsupported, rest[3])
			}
			next, rest = rest[0], rest[hl:]
		case ProtoDestOpts:
			d, hl, err := ParseDestOptions(rest)
			if err != nil {
				return Packet{}, err
			}
			if d.Nonce.IsValid() {
				if p.Nonce.IsValid() {
					return Packet{}, fmt.Errorf("%w: in two Destination Options headers", ErrDuplicateNonce)
				}
				p.Nonce = d.Nonce
			}
			next, rest = d.NextHeader, rest[hl:]
		case ProtoFragment:
			return Packet{}, fmt.Errorf("%w: fragment", ErrUnsupported)
		default:
			p.Proto, p.Payload = next, rest
			return p, nil
		}
	}
}

// VerifyChecksum checks the upper-layer checksum of a TCP, UDP or ICMPv6
// payload in the given mode. The caller chooses the mode: ICMPv6 is always
// ChecksumIPv6, and ILNP TCP stays ChecksumILNP on packets that omit the
// nonce.
func (p Packet) VerifyChecksum(mode ChecksumMode) error {
	switch p.Proto {
	case ProtoTCP, ProtoUDP, ProtoICMPv6:
		return VerifyChecksum(mode, p.Src, p.Dst, p.Proto, p.Payload)
	}
	return fmt.Errorf("%w: no checksum known for next header %d", ErrUnsupported, p.Proto)
}

// LocatorUpdate decodes the packet's Locator Update and checks that the
// packet carries a Nonce (RFC 6743 §2 requires one) and that its ICMPv6
// checksum over the full addresses is right. Structure is checked first,
// so a capture cut short reports ErrTruncated or ErrLength, not
// ErrChecksum.
func (p Packet) LocatorUpdate() (LocatorUpdate, error) {
	if p.Proto != ProtoICMPv6 {
		return LocatorUpdate{}, fmt.Errorf("%w: next header %d", ErrNotLocatorUpdate, p.Proto)
	}
	u, err := ParseLocatorUpdate(p.Payload)
	if err != nil {
		return LocatorUpdate{}, err
	}
	if !p.Nonce.IsValid() {
		return LocatorUpdate{}, ErrMissingNonce
	}
	if err := p.VerifyChecksum(ChecksumIPv6); err != nil {
		return LocatorUpdate{}, err
	}
	return u, nil
}
