package ilnpv6

import (
	"encoding/binary"
	"fmt"
	"net/netip"
)

// ChecksumMode selects which address bits an upper-layer pseudo-header
// covers.
type ChecksumMode uint8

const (
	// ChecksumIPv6 covers the full source and destination addresses
	// (RFC 8200 §8.1). ILNPv6 ICMPv6 always uses it (RFC 6741 §4.3), as
	// does any classic IPv6 TCP or UDP.
	ChecksumIPv6 ChecksumMode = iota
	// ChecksumILNP zeroes the high 64 bits, the locator, of both addresses
	// (RFC 6741 §4.2, RFC 6744 §3): ILNPv6 TCP and UDP. The checksum then
	// survives a locator change.
	ChecksumILNP
)

func (m ChecksumMode) String() string {
	switch m {
	case ChecksumIPv6:
		return "ipv6"
	case ChecksumILNP:
		return "ilnp"
	}
	return fmt.Sprintf("ChecksumMode(%d)", uint8(m))
}

// Checksum returns the Internet checksum of msg, an upper-layer message
// with next header proto sent from src to dst. Zero msg's own checksum
// field first. Over a received message with its field in place, the result
// is 0 when the message is intact (see VerifyChecksum).
func Checksum(mode ChecksumMode, src, dst netip.Addr, proto uint8, msg []byte) (uint16, error) {
	if !src.Is6() || !dst.Is6() {
		return 0, fmt.Errorf("%w: %v -> %v", ErrNotIPv6, src, dst)
	}
	if mode != ChecksumIPv6 && mode != ChecksumILNP {
		return 0, fmt.Errorf("ilnpv6: unknown %v", mode)
	}
	s, d := src.As16(), dst.As16()
	if mode == ChecksumILNP {
		clear(s[:8])
		clear(d[:8])
	}
	var tail [8]byte                                       // upper-layer length, three zero bytes, next header
	binary.BigEndian.PutUint32(tail[:4], uint32(len(msg))) //nolint:gosec // an IPv6 payload length fits
	tail[7] = proto
	acc := sum16(s[:], 0)
	acc = sum16(d[:], acc)
	acc = sum16(tail[:], acc)
	acc = sum16(msg, acc)
	for acc > 0xffff {
		acc = acc>>16 + acc&0xffff
	}
	return ^uint16(acc), nil
}

// VerifyChecksum checks the checksum carried inside msg. It returns
// ErrChecksum, with the value found, when msg does not sum to zero.
func VerifyChecksum(mode ChecksumMode, src, dst netip.Addr, proto uint8, msg []byte) error {
	c, err := Checksum(mode, src, dst, proto, msg)
	if err != nil {
		return err
	}
	if c != 0 {
		return fmt.Errorf("%w: %v checksum over %v -> %v is off by %#04x", ErrChecksum, mode, src, dst, c)
	}
	return nil
}

// sum16 adds b to acc as big-endian 16-bit words, padding an odd tail with
// a zero byte. A uint64 cannot overflow for any IPv6 payload.
func sum16(b []byte, acc uint64) uint64 {
	for len(b) >= 2 {
		acc += uint64(b[0])<<8 | uint64(b[1])
		b = b[2:]
	}
	if len(b) == 1 {
		acc += uint64(b[0]) << 8
	}
	return acc
}
