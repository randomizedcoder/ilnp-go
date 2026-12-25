package ilnpv6

import (
	"encoding/binary"
	"fmt"
	"net/netip"

	"github.com/randomizedcoder/ilnp-go"
)

// ICMPTypeLocatorUpdate is the ICMPv6 type of an ILNPv6 Locator Update
// (RFC 6743 §2). Its code is always 0.
const ICMPTypeLocatorUpdate uint8 = 156

const (
	updateHeaderLen = 8  // type, code, checksum, count, operation, reserved
	updateEntryLen  = 12 // 64-bit locator, 16-bit preference, 16-bit lifetime
	maxLocators     = 255
)

// Operation says whether a Locator Update advertises a locator set or
// acknowledges one. Other values are reserved.
type Operation uint8

// RFC 6743 §2 operations.
const (
	OpAdvertisement   Operation = 1
	OpAcknowledgement Operation = 2
)

func (o Operation) String() string {
	switch o {
	case OpAdvertisement:
		return "advertisement"
	case OpAcknowledgement:
		return "acknowledgement"
	}
	return fmt.Sprintf("Operation(%d)", uint8(o))
}

// LocatorEntry is one locator of a Locator Update.
type LocatorEntry struct {
	Locator ilnp.Locator64
	// Preference ranks the locator like an L64 record's: smaller first.
	Preference uint16
	// Lifetime is how many seconds the locator stays valid.
	Lifetime uint16
}

// LocatorUpdate is the body of an ICMPv6 Locator Update: the sender's full
// set of valid locators (RFC 6743 §4), which replaces the set the receiver
// holds.
type LocatorUpdate struct {
	Operation Operation
	// Reserved must be zero from a sender and is ignored by receivers. It
	// is kept so a verifier can flag a sender that sets it.
	Reserved uint16
	// Locators holds 1 to 255 entries, in wire order.
	Locators []LocatorEntry
}

// Ack returns the Acknowledgement of an Advertisement: the same body with
// the operation changed (RFC 6743 §2).
func (u LocatorUpdate) Ack() LocatorUpdate {
	u.Operation = OpAcknowledgement
	u.Locators = append([]LocatorEntry(nil), u.Locators...)
	return u
}

// ParseLocatorUpdate decodes an ICMPv6 Locator Update message, from its
// Type byte to its last entry. It checks the structure only: verify the
// checksum, which needs the addresses, with VerifyChecksum and
// ChecksumIPv6, or use Packet.LocatorUpdate.
func ParseLocatorUpdate(msg []byte) (LocatorUpdate, error) {
	if len(msg) < updateHeaderLen {
		return LocatorUpdate{}, fmt.Errorf("%w: Locator Update is %d bytes", ErrTruncated, len(msg))
	}
	if msg[0] != ICMPTypeLocatorUpdate {
		return LocatorUpdate{}, fmt.Errorf("%w: ICMPv6 type %d", ErrNotLocatorUpdate, msg[0])
	}
	if msg[1] != 0 {
		return LocatorUpdate{}, fmt.Errorf("%w: got %d", ErrCode, msg[1])
	}
	count := int(msg[4])
	if count == 0 {
		return LocatorUpdate{}, fmt.Errorf("%w: zero", ErrLocatorCount)
	}
	if want := updateHeaderLen + count*updateEntryLen; len(msg) != want {
		return LocatorUpdate{}, fmt.Errorf("%w: %d locators need %d bytes, have %d", ErrLength, count, want, len(msg))
	}
	op := Operation(msg[5])
	if op != OpAdvertisement && op != OpAcknowledgement {
		return LocatorUpdate{}, fmt.Errorf("%w: %d", ErrOperation, msg[5])
	}
	u := LocatorUpdate{
		Operation: op,
		Reserved:  binary.BigEndian.Uint16(msg[6:8]),
		Locators:  make([]LocatorEntry, count),
	}
	for i := range u.Locators {
		e := msg[updateHeaderLen+i*updateEntryLen:]
		u.Locators[i] = LocatorEntry{
			Locator:    ilnp.Locator64(e[:8]),
			Preference: binary.BigEndian.Uint16(e[8:10]),
			Lifetime:   binary.BigEndian.Uint16(e[10:12]),
		}
	}
	return u, nil
}

// Marshal returns u as an ICMPv6 message from src to dst, with its checksum
// over the full addresses (RFC 6741 §4.3). Reserved is written as given.
func (u LocatorUpdate) Marshal(src, dst netip.Addr) ([]byte, error) {
	if n := len(u.Locators); n == 0 || n > maxLocators {
		return nil, fmt.Errorf("%w: %d", ErrLocatorCount, n)
	}
	if u.Operation != OpAdvertisement && u.Operation != OpAcknowledgement {
		return nil, fmt.Errorf("%w: %d", ErrOperation, u.Operation)
	}
	msg := make([]byte, updateHeaderLen, updateHeaderLen+len(u.Locators)*updateEntryLen)
	msg[0] = ICMPTypeLocatorUpdate
	msg[4] = byte(len(u.Locators)) //nolint:gosec // checked against maxLocators
	msg[5] = byte(u.Operation)
	binary.BigEndian.PutUint16(msg[6:8], u.Reserved)
	for _, e := range u.Locators {
		msg = append(msg, e.Locator[:]...)
		msg = binary.BigEndian.AppendUint16(msg, e.Preference)
		msg = binary.BigEndian.AppendUint16(msg, e.Lifetime)
	}
	c, err := Checksum(ChecksumIPv6, src, dst, ProtoICMPv6, msg)
	if err != nil {
		return nil, err
	}
	binary.BigEndian.PutUint16(msg[2:4], c)
	return msg, nil
}
