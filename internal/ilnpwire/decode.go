// Package ilnpwire checks strict-profile packets independently of the kernel.
package ilnpwire

import (
	"encoding/binary"
	"errors"
)

// Locator is one RFC 6743 entry, in host byte order.
type Locator struct {
	Prefix               uint64
	Preference, Lifetime uint16
}

// Packet describes a complete, unfragmented IPv6 datagram. Nonce and TCP
// borrow the input buffer. TCP includes its header.
type Packet struct {
	Source, Destination [16]byte
	Nonce, TCP          []byte
	Operation           byte
	Locators            []Locator
}

var errInvalid = errors.New("invalid ILNPv6 packet")

// Decode accepts the lab's TCP or Locator Update profile. Check the nonce
// against session state separately, after verifying the packet checksum.
func Decode(b []byte) (Packet, error) {
	if len(b) < 40 || b[0]>>4 != 6 || int(binary.BigEndian.Uint16(b[4:])) != len(b)-40 {
		return Packet{}, errInvalid
	}
	p := Packet{Source: [16]byte(b[8:24]), Destination: [16]byte(b[24:40])}
	proto, b := b[6], b[40:]
	for proto == 60 {
		if len(b) < 2 {
			return Packet{}, errInvalid
		}
		n := 8 * (1 + int(b[1]))
		if n > len(b) {
			return Packet{}, errInvalid
		}
		for opts := b[2:n]; len(opts) > 0; {
			if opts[0] == 0 {
				opts = opts[1:]
				continue
			}
			if len(opts) < 2 || int(opts[1])+2 > len(opts) {
				return Packet{}, errInvalid
			}
			size := int(opts[1]) + 2
			switch opts[0] {
			case 1:
				for _, v := range opts[2:size] {
					if v != 0 {
						return Packet{}, errInvalid
					}
				}
			case 0x8b:
				if p.Nonce != nil || (size != 6 && size != 14) {
					return Packet{}, errInvalid
				}
				p.Nonce = opts[2:size]
			default:
				return Packet{}, errInvalid
			}
			opts = opts[size:]
		}
		proto, b = b[0], b[n:]
	}
	switch proto {
	case 6:
		if len(b) < 20 || b[12]>>4 < 5 || int(b[12]>>4)*4 > len(b) {
			return Packet{}, errInvalid
		}
		p.TCP = b
	case 58:
		if p.Nonce == nil || len(b) < 8 || b[0] != 156 || b[1] != 0 || b[4] == 0 ||
			len(b) != 8+12*int(b[4]) || (b[5] != 1 && b[5] != 2) {
			return Packet{}, errInvalid
		}
		p.Operation = b[5]
		for loc := b[8:]; len(loc) > 0; loc = loc[12:] {
			p.Locators = append(p.Locators, Locator{binary.BigEndian.Uint64(loc), binary.BigEndian.Uint16(loc[8:]), binary.BigEndian.Uint16(loc[10:])})
		}
	default:
		return Packet{}, errInvalid
	}
	// The payload length was checked against a 16-bit field above.
	sum := uint64(len(b)) + uint64(proto)
	start := 0
	if proto == 6 {
		start = 8
	}
	for _, part := range [][]byte{p.Source[start:], p.Destination[start:], b} {
		for len(part) >= 2 {
			sum += uint64(binary.BigEndian.Uint16(part))
			part = part[2:]
		}
		if len(part) != 0 {
			sum += uint64(part[0]) << 8
		}
	}
	for sum > 65535 {
		sum = sum>>16 + sum&65535
	}
	if sum != 65535 {
		return Packet{}, errInvalid
	}
	return p, nil
}
