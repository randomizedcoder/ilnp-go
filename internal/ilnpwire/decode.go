// Package ilnpwire checks strict-profile packets independently of the kernel.
package ilnpwire

import (
	"encoding/binary"
	"errors"

	"github.com/randomizedcoder/ilnp-go/ilnpv6"
)

// Locator is one RFC 6743 entry, in host byte order.
type Locator struct {
	Prefix               uint64
	Preference, Lifetime uint16
}

// Packet describes a complete, unfragmented IPv6 datagram. TCP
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
	wire, err := ilnpv6.ParsePacket(b)
	if err != nil {
		return Packet{}, err
	}
	p := Packet{Source: wire.Src.As16(), Destination: wire.Dst.As16(), Nonce: wire.Nonce.Bytes()}
	switch wire.Proto {
	case ilnpv6.ProtoTCP:
		tcp := wire.Payload
		if len(tcp) < 20 || tcp[12]>>4 < 5 || int(tcp[12]>>4)*4 > len(tcp) {
			return Packet{}, errInvalid
		}
		if err = wire.VerifyChecksum(ilnpv6.ChecksumILNP); err != nil {
			return Packet{}, err
		}
		p.TCP = tcp
	case ilnpv6.ProtoICMPv6:
		update, err := wire.LocatorUpdate()
		if err != nil {
			return Packet{}, err
		}
		if update.Reserved != 0 || len(update.Locators) > 4 {
			return Packet{}, errInvalid
		}
		p.Operation = byte(update.Operation)
		for _, l := range update.Locators {
			p.Locators = append(p.Locators, Locator{binary.BigEndian.Uint64(l.Locator[:]), l.Preference, l.Lifetime})
		}
	default:
		return Packet{}, errInvalid
	}
	return p, nil
}
