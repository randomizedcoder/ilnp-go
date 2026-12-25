package ilnpv6

import (
	"encoding/hex"
	"fmt"
)

// OptionNonce is the IPv6 option type of the ILNP Nonce (RFC 6744 §2). Its
// top bits, 10, tell a node that does not know it to discard the packet
// and send an ICMPv6 Parameter Problem; the third bit says it does not
// change en route.
const OptionNonce uint8 = 0x8b

// Nonce lengths every implementation must send and receive (RFC 6744 §2).
const (
	Nonce32Len = 4
	Nonce96Len = 12
)

const (
	optPad1 = 0x00
	optPadN = 0x01
)

// Nonce is an ILNPv6 nonce value, 32 or 96 bits. The zero Nonce is not
// valid and stands for "no nonce". Nonces are comparable, so they can key
// a map.
type Nonce struct {
	n uint8
	b [Nonce96Len]byte
}

// NonceFrom copies b into a Nonce. b must be 4 or 12 bytes long.
func NonceFrom(b []byte) (Nonce, error) {
	if len(b) != Nonce32Len && len(b) != Nonce96Len {
		return Nonce{}, fmt.Errorf("%w: got %d", ErrNonceLength, len(b))
	}
	var n Nonce
	n.n = uint8(copy(n.b[:], b)) //nolint:gosec // at most 12
	return n, nil
}

// IsValid reports whether n holds a value.
func (n Nonce) IsValid() bool { return n.n != 0 }

// Len is the value's length in bytes: 4, 12, or 0 for the zero Nonce.
func (n Nonce) Len() int { return int(n.n) }

// Bytes returns a copy of the value.
func (n Nonce) Bytes() []byte { return append([]byte(nil), n.b[:n.n]...) }

// String is the value in lower-case hex, or "none" for the zero Nonce.
func (n Nonce) String() string {
	if !n.IsValid() {
		return "none"
	}
	return hex.EncodeToString(n.b[:n.n])
}

// DestOptions is a decoded IPv6 Destination Options header.
type DestOptions struct {
	// NextHeader is the header that follows.
	NextHeader uint8
	// Nonce is the header's Nonce option, or the zero Nonce if it has none.
	Nonce Nonce
}

// ParseDestOptions decodes the Destination Options header at the start of
// b and returns it with the header's length in bytes. It skips Pad1, PadN
// and options it does not know, and rejects an option that overruns the
// header, a second Nonce option (RFC 6744 §2 says to discard such a
// packet) and a nonce that is not 4 or 12 bytes.
func ParseDestOptions(b []byte) (DestOptions, int, error) {
	if len(b) < minExtHeaderLen {
		return DestOptions{}, 0, fmt.Errorf("%w: Destination Options header is %d bytes", ErrTruncated, len(b))
	}
	hl := (int(b[1]) + 1) * extLenUnit
	if len(b) < hl {
		return DestOptions{}, 0, fmt.Errorf("%w: Destination Options header claims %d bytes, have %d", ErrTruncated, hl, len(b))
	}
	d := DestOptions{NextHeader: b[0]}
	opts := b[minExtHeaderLen:hl]
	for off := 0; off < len(opts); {
		typ := opts[off]
		if typ == optPad1 {
			off++
			continue
		}
		if off+2 > len(opts) {
			return DestOptions{}, 0, fmt.Errorf("%w: option %#02x at offset %d has no length", ErrOption, typ, off+minExtHeaderLen)
		}
		end := off + 2 + int(opts[off+1])
		if end > len(opts) {
			return DestOptions{}, 0, fmt.Errorf("%w: option %#02x at offset %d overruns the header", ErrOption, typ, off+minExtHeaderLen)
		}
		if typ == OptionNonce {
			if d.Nonce.IsValid() {
				return DestOptions{}, 0, ErrDuplicateNonce
			}
			n, err := NonceFrom(opts[off+2 : end])
			if err != nil {
				return DestOptions{}, 0, err
			}
			d.Nonce = n
		}
		off = end
	}
	return d, hl, nil
}

// AppendDestOptions appends a Destination Options header that carries only
// the Nonce option n, followed by next. Both nonce lengths fill whole
// 8-byte units (8 and 16 bytes), so the header needs no padding.
func AppendDestOptions(dst []byte, next uint8, n Nonce) ([]byte, error) {
	if !n.IsValid() {
		return dst, fmt.Errorf("%w: got the zero Nonce", ErrNonceLength)
	}
	hl := minExtHeaderLen + 2 + n.Len()
	dst = append(dst, next, byte(hl/extLenUnit-1), OptionNonce, n.n) //nolint:gosec // hl is 8 or 16
	return append(dst, n.b[:n.n]...), nil
}
