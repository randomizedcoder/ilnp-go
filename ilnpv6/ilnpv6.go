// Package ilnpv6 decodes and encodes the ILNPv6 wire formats that an IPv6
// stack does not already know:
//
//   - the Nonce option (RFC 6744 §2), option type 0x8b in an IPv6
//     Destination Options header, with 32- or 96-bit values;
//   - the ICMPv6 Locator Update (RFC 6743 §2), type 156, as an
//     Advertisement or Acknowledgement;
//   - the checksum rules of RFC 6741 §4: TCP and UDP pseudo-headers carry
//     only the identifier halves of the addresses, ICMPv6 the full ones.
//
// ParsePacket walks a captured IPv6 packet down to its upper layer and
// collects the nonce on the way, so a trace verifier can check what an ILNP
// kernel sent without trusting the kernel's own view of it.
//
// The Locator Update byte after the locator count is the operation, as in
// RFC 6743 §2 and verified erratum 5911; the §2.1 example labels it reserved.
//
// The package parses bytes and holds no session state: it neither checks
// that a nonce belongs to a session nor applies a locator set.
package ilnpv6

import "errors"

// IPv6 next-header values the package reads.
const (
	ProtoHopByHop   uint8 = 0
	ProtoTCP        uint8 = 6
	ProtoUDP        uint8 = 17
	ProtoRouting    uint8 = 43
	ProtoFragment   uint8 = 44
	ProtoICMPv6     uint8 = 58
	ProtoNoNext     uint8 = 59
	ProtoDestOpts   uint8 = 60
	ipv6HeaderLen         = 40
	extLenUnit            = 8
	minExtHeaderLen       = 2
)

// Errors. Each is wrapped with detail; test with errors.Is.
var (
	ErrTruncated        = errors.New("ilnpv6: truncated")
	ErrOption           = errors.New("ilnpv6: malformed option")
	ErrNonceLength      = errors.New("ilnpv6: nonce is not 4 or 12 bytes")
	ErrDuplicateNonce   = errors.New("ilnpv6: more than one Nonce option")
	ErrMissingNonce     = errors.New("ilnpv6: no Nonce option")
	ErrNotLocatorUpdate = errors.New("ilnpv6: not an ICMPv6 Locator Update")
	ErrCode             = errors.New("ilnpv6: Locator Update code is not 0")
	ErrLocatorCount     = errors.New("ilnpv6: invalid locator count")
	ErrLength           = errors.New("ilnpv6: length does not match contents")
	ErrOperation        = errors.New("ilnpv6: unknown Locator Update operation")
	ErrChecksum         = errors.New("ilnpv6: bad checksum")
	ErrNotIPv6          = errors.New("ilnpv6: not an IPv6 packet or address")
	ErrUnsupported      = errors.New("ilnpv6: unsupported header")
)
