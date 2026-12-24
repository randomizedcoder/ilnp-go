package ilnp

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

// NodeID is a 64-bit ILNP node identifier (RFC 6740 §3.1).
type NodeID [8]byte

// Locator64 is a 64-bit ILNPv6 locator: the routing prefix of an I-LV.
type Locator64 [8]byte

// Locator32 is a 32-bit ILNPv4 locator. It is not combined into an I-LV:
// ILNPv4 is a separate protocol.
type Locator32 [4]byte

// ErrSyntax reports a malformed presentation-format value.
var ErrSyntax = errors.New("ilnp: invalid syntax")

// String formats n as RFC 6742 presentation format: four colon-separated
// groups of four hexadecimal digits, e.g. "0014:4fff:ff20:ee64".
func (n NodeID) String() string { return format64(n) }

// String formats l like NodeID.String.
func (l Locator64) String() string { return format64(l) }

// String formats l as a dotted quad, e.g. "192.0.2.1".
func (l Locator32) String() string { return netip.AddrFrom4(l).String() }

// MarshalText implements encoding.TextMarshaler with the String form.
func (n NodeID) MarshalText() ([]byte, error) { return []byte(n.String()), nil }

// UnmarshalText implements encoding.TextUnmarshaler with ParseNodeID.
func (n *NodeID) UnmarshalText(b []byte) error {
	v, err := ParseNodeID(string(b))
	if err == nil {
		*n = v
	}
	return err
}

// MarshalText implements encoding.TextMarshaler with the String form.
func (l Locator64) MarshalText() ([]byte, error) { return []byte(l.String()), nil }

// UnmarshalText implements encoding.TextUnmarshaler with ParseLocator64.
func (l *Locator64) UnmarshalText(b []byte) error {
	v, err := ParseLocator64(string(b))
	if err == nil {
		*l = v
	}
	return err
}

// MarshalText implements encoding.TextMarshaler with the String form.
func (l Locator32) MarshalText() ([]byte, error) { return []byte(l.String()), nil }

// UnmarshalText implements encoding.TextUnmarshaler with ParseLocator32.
func (l *Locator32) UnmarshalText(b []byte) error {
	v, err := ParseLocator32(string(b))
	if err == nil {
		*l = v
	}
	return err
}

// ParseNodeID parses the RFC 6742 presentation format of a NID.
func ParseNodeID(s string) (NodeID, error) {
	v, err := parse64(s)
	if err != nil {
		return NodeID{}, fmt.Errorf("parse node identifier %q: %w", s, err)
	}
	return NodeID(v), nil
}

// ParseLocator64 parses the RFC 6742 presentation format of an L64.
func ParseLocator64(s string) (Locator64, error) {
	v, err := parse64(s)
	if err != nil {
		return Locator64{}, fmt.Errorf("parse locator %q: %w", s, err)
	}
	return Locator64(v), nil
}

// ParseLocator32 parses a dotted-quad L32 locator.
func ParseLocator32(s string) (Locator32, error) {
	a, err := netip.ParseAddr(s)
	if err != nil || !a.Is4() {
		return Locator32{}, fmt.Errorf("parse locator %q: %w", s, ErrSyntax)
	}
	return Locator32(a.As4()), nil
}

// ILV assembles the ILNPv6 identifier-locator vector: the locator in the
// upper 64 bits, the node identifier in the lower 64 bits.
func ILV(l Locator64, n NodeID) netip.Addr {
	var v [16]byte
	copy(v[:8], l[:])
	copy(v[8:], n[:])
	return netip.AddrFrom16(v)
}

// SplitILV splits an I-LV into its locator and node identifier. It reports
// false for an address that is not a 128-bit IPv6 address, including an
// IPv4-mapped one.
func SplitILV(a netip.Addr) (Locator64, NodeID, bool) {
	if !a.Is6() || a.Is4In6() {
		return Locator64{}, NodeID{}, false
	}
	v := a.As16()
	var l Locator64
	var n NodeID
	copy(l[:], v[:8])
	copy(n[:], v[8:])
	return l, n, true
}

func format64(v [8]byte) string {
	var b strings.Builder
	b.Grow(19)
	for i := 0; i < 8; i += 2 {
		if i > 0 {
			b.WriteByte(':')
		}
		fmt.Fprintf(&b, "%04x", binary.BigEndian.Uint16(v[i:]))
	}
	return b.String()
}

// parse64 accepts exactly four groups of one to four hex digits.
func parse64(s string) ([8]byte, error) {
	var v [8]byte
	groups := strings.Split(s, ":")
	if len(groups) != 4 {
		return v, ErrSyntax
	}
	for i, g := range groups {
		if len(g) == 0 || len(g) > 4 {
			return v, ErrSyntax
		}
		u, err := strconv.ParseUint(g, 16, 16)
		if err != nil {
			return v, ErrSyntax
		}
		binary.BigEndian.PutUint16(v[2*i:], uint16(u))
	}
	return v, nil
}
