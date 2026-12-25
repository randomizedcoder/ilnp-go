package ilnpv6

import (
	"bytes"
	"errors"
	"net/netip"
	"reflect"
	"testing"
)

// The fixtures' Locator Update messages: the advertisement follows 16
// bytes of Destination Options (96-bit nonce), the acknowledgement 8.
func advMsg(t testing.TB) []byte { return payloadAt(t, "pkt-lu-adv1-nonce96", 16) }
func ackMsg(t testing.TB) []byte { return payloadAt(t, "pkt-lu-ack2-nonce32", 8) }

var (
	advOne = LocatorUpdate{Operation: OpAdvertisement, Locators: []LocatorEntry{
		{Locator: loc1, Preference: 10, Lifetime: 60},
	}}
	ackTwo = LocatorUpdate{Operation: OpAcknowledgement, Locators: []LocatorEntry{
		{Locator: loc1, Preference: 10, Lifetime: 60},
		{Locator: loc2, Preference: 20, Lifetime: 60},
	}}
)

func TestParseLocatorUpdate(t *testing.T) {
	tests := []struct {
		description string
		in          []byte
		expected    LocatorUpdate
		err         error
	}{
		{description: "scapy one-entry advertisement, 20 bytes", in: advMsg(t), expected: advOne},
		{description: "scapy two-entry acknowledgement, 32 bytes", in: ackMsg(t), expected: ackTwo},
		{description: "nonzero reserved is kept, not rejected", in: mutate(advMsg(t), func(b []byte) []byte { b[6], b[7] = 0x12, 0x34; return b }),
			expected: LocatorUpdate{Operation: OpAdvertisement, Reserved: 0x1234, Locators: advOne.Locators}},
		{description: "checksum is not checked here", in: mutate(advMsg(t), func(b []byte) []byte { b[2] ^= 0xff; return b }), expected: advOne},
		{description: "empty", in: nil, err: ErrTruncated},
		{description: "7 bytes, one short of a header", in: advMsg(t)[:7], err: ErrTruncated},
		{description: "ICMPv6 Echo Request", in: mutate(advMsg(t), func(b []byte) []byte { b[0] = 128; return b }), err: ErrNotLocatorUpdate},
		{description: "code 1", in: mutate(advMsg(t), func(b []byte) []byte { b[1] = 1; return b }), err: ErrCode},
		{description: "zero count, header only", in: mutate(advMsg(t)[:8], func(b []byte) []byte { b[4] = 0; return b }), err: ErrLocatorCount},
		{description: "zero count with an entry", in: mutate(advMsg(t), func(b []byte) []byte { b[4] = 0; return b }), err: ErrLocatorCount},
		{description: "header only, count 1", in: advMsg(t)[:8], err: ErrLength},
		{description: "entry one byte short", in: advMsg(t)[:19], err: ErrLength},
		{description: "one trailing byte", in: append(advMsg(t), 0), err: ErrLength},
		{description: "count 2 over one entry", in: mutate(advMsg(t), func(b []byte) []byte { b[4] = 2; return b }), err: ErrLength},
		{description: "count 1 over two entries", in: mutate(ackMsg(t), func(b []byte) []byte { b[4] = 1; return b }), err: ErrLength},
		{description: "count 255 over two entries", in: mutate(ackMsg(t), func(b []byte) []byte { b[4] = 255; return b }), err: ErrLength},
		{description: "operation 0, the §2.1 example's reserved byte", in: mutate(advMsg(t), func(b []byte) []byte { b[5] = 0; return b }), err: ErrOperation},
		{description: "operation 3", in: mutate(advMsg(t), func(b []byte) []byte { b[5] = 3; return b }), err: ErrOperation},
		{description: "operation 255", in: mutate(advMsg(t), func(b []byte) []byte { b[5] = 255; return b }), err: ErrOperation},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := ParseLocatorUpdate(tt.in)
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, expected %v", err, tt.err)
			}
			if err == nil && !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("got %+v, expected %+v", got, tt.expected)
			}
		})
	}
}

func TestMarshalLocatorUpdate(t *testing.T) {
	many := LocatorUpdate{Operation: OpAdvertisement, Locators: make([]LocatorEntry, 255)}
	for i := range many.Locators {
		many.Locators[i] = LocatorEntry{Locator: loc1, Preference: uint16(i), Lifetime: 60} //nolint:gosec // i < 255
	}
	tests := []struct {
		description string
		update      LocatorUpdate
		src, dst    netip.Addr
		expected    []byte
		err         error
	}{
		{description: "advertisement matches scapy", update: advOne, src: addrC1, dst: addrS, expected: advMsg(t)},
		{description: "acknowledgement matches scapy", update: ackTwo, src: addrS, dst: addrC1, expected: ackMsg(t)},
		{description: "Ack of the advertisement S received", update: LocatorUpdate{Operation: OpAdvertisement, Locators: ackTwo.Locators}.Ack(),
			src: addrS, dst: addrC1, expected: ackMsg(t)},
		{description: "no locators", update: LocatorUpdate{Operation: OpAdvertisement}, src: addrC1, dst: addrS, err: ErrLocatorCount},
		{description: "256 locators", update: LocatorUpdate{Operation: OpAdvertisement, Locators: make([]LocatorEntry, 256)}, src: addrC1, dst: addrS, err: ErrLocatorCount},
		{description: "operation 0", update: LocatorUpdate{Locators: advOne.Locators}, src: addrC1, dst: addrS, err: ErrOperation},
		{description: "IPv4 source", update: advOne, src: netip.MustParseAddr("192.0.2.1"), dst: addrS, err: ErrNotIPv6},
		{description: "zero address", update: advOne, dst: addrS, err: ErrNotIPv6},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := tt.update.Marshal(tt.src, tt.dst)
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, expected %v", err, tt.err)
			}
			if err == nil && !bytes.Equal(got, tt.expected) {
				t.Fatalf("got\n%x, expected\n%x", got, tt.expected)
			}
		})
	}

	t.Run("255 locators round-trip", func(t *testing.T) {
		b, err := many.Marshal(addrC1, addrS)
		if err != nil {
			t.Fatal(err)
		}
		if len(b) != 8+255*12 {
			t.Fatalf("got %d bytes", len(b))
		}
		if err := VerifyChecksum(ChecksumIPv6, addrC1, addrS, ProtoICMPv6, b); err != nil {
			t.Fatal(err)
		}
		got, err := ParseLocatorUpdate(b)
		if err != nil || !reflect.DeepEqual(got, many) {
			t.Fatalf("got %+v, %v", got.Locators[:2], err)
		}
	})
}

func TestAckCopies(t *testing.T) {
	adv := LocatorUpdate{Operation: OpAdvertisement, Locators: []LocatorEntry{{Locator: loc1, Preference: 10}}}
	ack := adv.Ack()
	ack.Locators[0].Preference = 99
	tests := []struct {
		description string
		got         any
		expected    any
	}{
		{description: "Ack sets the operation", got: ack.Operation, expected: OpAcknowledgement},
		{description: "original keeps its operation", got: adv.Operation, expected: OpAdvertisement},
		{description: "original keeps its locators", got: adv.Locators[0].Preference, expected: uint16(10)},
		{description: "operation names", got: OpAdvertisement.String() + " " + OpAcknowledgement.String() + " " + Operation(7).String(),
			expected: "advertisement acknowledgement Operation(7)"},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Fatalf("got %v, expected %v", tt.got, tt.expected)
			}
		})
	}
}
