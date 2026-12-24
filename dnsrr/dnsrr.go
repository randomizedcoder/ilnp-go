// Package dnsrr encodes and decodes the ILNP DNS resource records of RFC 6742
// on top of golang.org/x/net/dns/dnsmessage.
//
// dnsmessage carries unknown record types as UnknownResource, raw RDATA and
// all, so these records need no change to it: Unpack turns an
// UnknownResource into a typed record, and Pack turns one back.
//
//	Type  Code  RDATA
//	NID   104   uint16 preference, 8-byte node identifier
//	L32   105   uint16 preference, 4-byte locator
//	L64   106   uint16 preference, 8-byte locator
//	LP    107   uint16 preference, uncompressed wire-format FQDN
//
// Smaller preferences rank first. The types are shaped to move into
// dnsmessage itself in an upstream x/net change.
package dnsrr

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go"
)

// RFC 6742 resource record types.
const (
	TypeNID dnsmessage.Type = 104
	TypeL32 dnsmessage.Type = 105
	TypeL64 dnsmessage.Type = 106
	TypeLP  dnsmessage.Type = 107
)

// Errors returned by Unpack and Pack.
var (
	ErrNotILNP    = errors.New("dnsrr: not an ILNP record type")
	ErrLength     = errors.New("dnsrr: invalid RDATA length")
	ErrName       = errors.New("dnsrr: invalid LP target name")
	ErrCompressed = errors.New("dnsrr: LP target name uses compression")
)

const (
	prefLen     = 2
	maxLabelLen = 63
	maxNameLen  = 255 // wire format, root label included
)

// Resource is one of NIDResource, L32Resource, L64Resource or LPResource.
type Resource interface {
	// Type is the record's RR type.
	Type() dnsmessage.Type
	// Pref is the record's preference; smaller ranks first.
	Pref() uint16
	// Pack returns the record as an UnknownResource for a dnsmessage.Builder.
	Pack() (dnsmessage.UnknownResource, error)
}

// NIDResource is a NID record: a node identifier.
type NIDResource struct {
	Preference uint16
	NodeID     ilnp.NodeID
}

// L32Resource is an L32 record: an ILNPv4 locator.
type L32Resource struct {
	Preference uint16
	Locator    ilnp.Locator32
}

// L64Resource is an L64 record: an ILNPv6 locator.
type L64Resource struct {
	Preference uint16
	Locator    ilnp.Locator64
}

// LPResource is an LP record: the name of a network whose L64 or L32
// records hold the node's locators. FQDN is absolute, with a trailing dot.
type LPResource struct {
	Preference uint16
	FQDN       dnsmessage.Name
}

// Type returns TypeNID.
func (NIDResource) Type() dnsmessage.Type { return TypeNID }

// Type returns TypeL32.
func (L32Resource) Type() dnsmessage.Type { return TypeL32 }

// Type returns TypeL64.
func (L64Resource) Type() dnsmessage.Type { return TypeL64 }

// Type returns TypeLP.
func (LPResource) Type() dnsmessage.Type { return TypeLP }

// Pref returns the record's preference.
func (r NIDResource) Pref() uint16 { return r.Preference }

// Pref returns the record's preference.
func (r L32Resource) Pref() uint16 { return r.Preference }

// Pref returns the record's preference.
func (r L64Resource) Pref() uint16 { return r.Preference }

// Pref returns the record's preference.
func (r LPResource) Pref() uint16 { return r.Preference }

// Pack encodes the record's RDATA. It never fails.
func (r NIDResource) Pack() (dnsmessage.UnknownResource, error) {
	return packFixed(TypeNID, r.Preference, r.NodeID[:]), nil
}

// Pack encodes the record's RDATA. It never fails.
func (r L32Resource) Pack() (dnsmessage.UnknownResource, error) {
	return packFixed(TypeL32, r.Preference, r.Locator[:]), nil
}

// Pack encodes the record's RDATA. It never fails.
func (r L64Resource) Pack() (dnsmessage.UnknownResource, error) {
	return packFixed(TypeL64, r.Preference, r.Locator[:]), nil
}

// Pack encodes the target name uncompressed, as RFC 6742 §2.4 requires.
func (r LPResource) Pack() (dnsmessage.UnknownResource, error) {
	data := binary.BigEndian.AppendUint16(make([]byte, 0, prefLen+int(r.FQDN.Length)+1), r.Preference)
	data, err := appendName(data, r.FQDN)
	if err != nil {
		return dnsmessage.UnknownResource{}, err
	}
	return dnsmessage.UnknownResource{Type: TypeLP, Data: data}, nil
}

// Unpack decodes the RDATA of an ILNP record. It returns ErrNotILNP for any
// other type, leaving the caller to handle it.
func Unpack(u dnsmessage.UnknownResource) (Resource, error) {
	switch u.Type {
	case TypeNID:
		var r NIDResource
		err := unpackFixed(u.Data, &r.Preference, r.NodeID[:])
		return r, err
	case TypeL32:
		var r L32Resource
		err := unpackFixed(u.Data, &r.Preference, r.Locator[:])
		return r, err
	case TypeL64:
		var r L64Resource
		err := unpackFixed(u.Data, &r.Preference, r.Locator[:])
		return r, err
	case TypeLP:
		return unpackLP(u.Data)
	default:
		return nil, fmt.Errorf("%w: %v", ErrNotILNP, u.Type)
	}
}

// IsILNP reports whether t is one of the four RFC 6742 types.
func IsILNP(t dnsmessage.Type) bool { return t >= TypeNID && t <= TypeLP }

// SortByPreference stably sorts rs so that smaller preferences come first;
// records of equal preference keep their order.
func SortByPreference[R Resource](rs []R) {
	slices.SortStableFunc(rs, func(a, b R) int { return int(a.Pref()) - int(b.Pref()) })
}

func packFixed(t dnsmessage.Type, pref uint16, body []byte) dnsmessage.UnknownResource {
	data := binary.BigEndian.AppendUint16(make([]byte, 0, prefLen+len(body)), pref)
	return dnsmessage.UnknownResource{Type: t, Data: append(data, body...)}
}

func unpackFixed(data []byte, pref *uint16, body []byte) error {
	if len(data) != prefLen+len(body) {
		return fmt.Errorf("%w: got %d bytes, expected %d", ErrLength, len(data), prefLen+len(body))
	}
	*pref = binary.BigEndian.Uint16(data)
	copy(body, data[prefLen:])
	return nil
}

func unpackLP(data []byte) (LPResource, error) {
	if len(data) < prefLen+1 {
		return LPResource{}, fmt.Errorf("%w: got %d bytes, expected at least %d", ErrLength, len(data), prefLen+1)
	}
	r := LPResource{Preference: binary.BigEndian.Uint16(data)}
	wire := data[prefLen:]
	text := make([]byte, 0, len(wire))
	off := 0
	for {
		if off >= len(wire) {
			return LPResource{}, fmt.Errorf("%w: missing root label", ErrName)
		}
		l := int(wire[off])
		switch l & 0xC0 {
		case 0x00:
		case 0xC0:
			return LPResource{}, ErrCompressed
		default:
			return LPResource{}, fmt.Errorf("%w: reserved label type %#x", ErrName, l&0xC0)
		}
		off++
		if l == 0 {
			break
		}
		if off+l > len(wire) {
			return LPResource{}, fmt.Errorf("%w: label overruns RDATA", ErrName)
		}
		label := wire[off : off+l]
		if slices.Contains(label, '.') {
			return LPResource{}, fmt.Errorf("%w: label contains '.'", ErrName)
		}
		text = append(append(text, label...), '.')
		off += l
	}
	if off > maxNameLen {
		return LPResource{}, fmt.Errorf("%w: %d bytes, longer than %d", ErrName, off, maxNameLen)
	}
	if off != len(wire) {
		return LPResource{}, fmt.Errorf("%w: %d bytes after the name", ErrLength, len(wire)-off)
	}
	if off == 1 {
		return LPResource{}, fmt.Errorf("%w: root name", ErrName)
	}
	n, err := dnsmessage.NewName(string(text))
	if err != nil {
		return LPResource{}, fmt.Errorf("%w: %w", ErrName, err)
	}
	r.FQDN = n
	return r, nil
}

// appendName appends the uncompressed wire form of an absolute, non-root
// name.
func appendName(b []byte, n dnsmessage.Name) ([]byte, error) {
	s := n.Data[:n.Length]
	if len(s) < 2 || s[len(s)-1] != '.' {
		return nil, fmt.Errorf("%w: %q is not an absolute non-root name", ErrName, s)
	}
	start := len(b)
	for len(s) > 0 {
		i := slices.Index(s, '.')
		if i < 1 || i > maxLabelLen {
			return nil, fmt.Errorf("%w: label length %d", ErrName, max(i, 0))
		}
		b = append(append(b, byte(i)), s[:i]...)
		s = s[i+1:]
	}
	b = append(b, 0)
	if len(b)-start > maxNameLen {
		return nil, fmt.Errorf("%w: %d bytes, longer than %d", ErrName, len(b)-start, maxNameLen)
	}
	return b, nil
}
