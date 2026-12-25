package ilnpv6

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

// All successful writers must match the independent Scapy message, including
// its checksum. Decode the fixture separately so a writer cannot mask a
// decoder error.
func checkUpdate(t *testing.T, input LocatorUpdate, fixtureName string, length int) {
	t.Helper()
	want := payloadAt(t, fixtureName, 0)
	if len(want) != length {
		t.Fatalf("%s is %d bytes, want %d", fixtureName, len(want), length)
	}
	wire, err := input.Marshal(addrC1, addrS)
	if err != nil || !bytes.Equal(wire, want) {
		t.Fatalf("Marshal = %x, %v, want %x", wire, err, want)
	}
	if err := VerifyChecksum(ChecksumIPv6, addrC1, addrS, ProtoICMPv6, wire); err != nil {
		t.Fatal(err)
	}
	got, err := ParseLocatorUpdate(want)
	if err != nil || !reflect.DeepEqual(got, input) {
		t.Fatalf("decoded %+v, %v, want %+v", got, err, input)
	}
}

func TestLocatorCount(t *testing.T) {
	for _, tt := range []struct {
		id, class, description string
		count, length          int
		expected               error
	}{
		{"WIRE-003/0", "negative", "empty set", 0, 0, ErrLocatorCount},
		{"WIRE-003/1", "lower boundary", "minimum", 1, 20, nil},
		{"WIRE-003/2", "positive", "overlap", 2, 32, nil},
		{"WIRE-004/3", "upper boundary", "below kernel limit", 3, 44, nil},
		{"WIRE-004/4", "upper boundary", "kernel limit", 4, 56, nil},
		{"WIRE-004/5", "upper boundary", "above kernel limit", 5, 68, nil},
		{"WIRE-005/254", "upper boundary", "below wire limit", 254, 3056, nil},
		{"WIRE-005/255", "upper boundary", "wire limit", 255, 3068, nil},
		{"WIRE-005/256", "upper boundary", "above wire limit", 256, 0, ErrLocatorCount},
	} {
		t.Run(tt.id, func(t *testing.T) {
			t.Logf("%s: %s, count=%d, want length=%d err=%v", tt.class, tt.description, tt.count, tt.length, tt.expected)
			u := LocatorUpdate{Operation: OpAdvertisement, Locators: make([]LocatorEntry, tt.count)}
			for i := range u.Locators {
				e := LocatorEntry{Locator: loc1, Preference: 10, Lifetime: 60}
				e.Locator[6], e.Locator[7] = byte((i+1)>>8), byte(i+1)
				u.Locators[i] = e
			}
			name := fmt.Sprintf("lu-count-%d", tt.count)
			if tt.expected == nil {
				checkUpdate(t, u, name, tt.length)
				return
			}
			wire, err := u.Marshal(addrC1, addrS)
			if !errors.Is(err, tt.expected) || len(wire) != 0 {
				t.Fatalf("got %d bytes, %v, want no output and %v", len(wire), err, tt.expected)
			}
			// 256 cannot be represented in the count byte.
			if tt.count == 0 {
				checkRejectedUpdate(t, payloadAt(t, name, 0), tt.expected)
			}
		})
	}
}

func TestLocatorFields(t *testing.T) {
	for _, tt := range []struct {
		class string
		value uint16
		wire  [2]byte
	}{
		{"lower boundary", 0, [2]byte{0, 0}},
		{"lower boundary", 1, [2]byte{0, 1}},
		{"upper boundary", 65534, [2]byte{0xff, 0xfe}},
		{"upper boundary", 65535, [2]byte{0xff, 0xff}},
	} {
		for _, field := range []string{"preference", "lifetime"} {
			variant := fmt.Sprintf("%s-%d", field, tt.value)
			t.Run("WIRE-007/"+variant, func(t *testing.T) {
				t.Logf("%s: round-trip %s, want %x and unchanged sibling field", tt.class, variant, tt.wire)
				entry := LocatorEntry{Locator: loc1, Preference: 10, Lifetime: 60}
				offset := 16
				if field == "preference" {
					entry.Preference = tt.value
				} else {
					entry.Lifetime = tt.value
					offset = 18
				}
				u := LocatorUpdate{Operation: OpAdvertisement, Locators: []LocatorEntry{entry}}
				name := "lu-" + variant
				checkUpdate(t, u, name, 20)
				if got := [2]byte(payloadAt(t, name, 0)[offset:]); got != tt.wire {
					t.Fatalf("wire %s=%x, want %x", field, got, tt.wire)
				}
			})
		}
	}
}

func checkRejectedUpdate(t *testing.T, msg []byte, expected error) {
	t.Helper()
	if err := VerifyChecksum(ChecksumIPv6, addrC1, addrS, ProtoICMPv6, msg); err != nil {
		t.Fatalf("structural fixture has a bad checksum: %v", err)
	}
	got, err := ParseLocatorUpdate(msg)
	if !errors.Is(err, expected) || got.Operation != 0 || len(got.Locators) != 0 {
		t.Fatalf("parsed %+v, %v, want no update and %v", got, err, expected)
	}
}

func TestLocatorOperation(t *testing.T) {
	for _, tt := range []struct {
		id, class, description string
		op                     Operation
		expected               error
	}{
		{"WIRE-008/0", "negative", "reserved zero", 0, ErrOperation},
		{"WIRE-008/1", "positive", "advertisement", OpAdvertisement, nil},
		{"WIRE-008/2", "positive", "acknowledgement", OpAcknowledgement, nil},
		{"WIRE-008/3", "negative", "first reserved after ACK", 3, ErrOperation},
		{"WIRE-008/255", "negative", "last reserved", 255, ErrOperation},
	} {
		t.Run(tt.id, func(t *testing.T) {
			t.Logf("%s: %s, op=%d, want error=%v", tt.class, tt.description, tt.op, tt.expected)
			name := fmt.Sprintf("lu-op-%d", tt.op)
			if tt.expected != nil {
				checkRejectedUpdate(t, payloadAt(t, name, 0), tt.expected)
				return
			}
			u := LocatorUpdate{Operation: tt.op, Locators: []LocatorEntry{{Locator: loc1, Preference: 10, Lifetime: 60}}}
			checkUpdate(t, u, name, 20)
		})
	}
}

func TestLocatorValidation(t *testing.T) {
	for _, tt := range []struct {
		id, class, description string
		length                 int
		flip                   bool
		parseErr, sumErr       error
	}{
		{"WIRE-009/valid", "positive", "unchanged advertisement", 20, false, nil, nil},
		{"WIRE-009/short", "lower boundary", "remove final byte", 19, false, ErrLength, nil},
		{"WIRE-009/sum", "negative", "toggle checksum bit", 20, true, nil, ErrChecksum},
	} {
		t.Run(tt.id, func(t *testing.T) {
			msg := advMsg(t)[:tt.length]
			if tt.flip {
				msg[2] ^= 1
			}
			t.Logf("%s: %s, input=%x, want parse=%v checksum after parse=%v", tt.class, tt.description, msg, tt.parseErr, tt.sumErr)
			got, err := ParseLocatorUpdate(msg)
			if !errors.Is(err, tt.parseErr) {
				t.Fatalf("parse error=%v, want %v", err, tt.parseErr)
			}
			if err != nil {
				return
			}
			if !reflect.DeepEqual(got, advOne) {
				t.Fatalf("got %+v, want %+v", got, advOne)
			}
			if err := VerifyChecksum(ChecksumIPv6, addrC1, addrS, ProtoICMPv6, msg); !errors.Is(err, tt.sumErr) {
				t.Fatalf("checksum error=%v, want %v", err, tt.sumErr)
			}
		})
	}
}

func TestLocatorReserved(t *testing.T) {
	for _, tt := range []struct {
		id, class, description, fixture string
		expected                        uint16
	}{
		{"WIRE-010/write", "positive", "ordinary offer writes zeros", "lu-count-1", 0},
		{"WIRE-010/read", "corner", "preserve reserved bits on receipt", "lu-reserved", 0x1234},
	} {
		t.Run(tt.id, func(t *testing.T) {
			t.Logf("%s: %s, want reserved=%04x", tt.class, tt.description, tt.expected)
			u := LocatorUpdate{Operation: OpAdvertisement, Reserved: tt.expected, Locators: []LocatorEntry{{Locator: loc1, Preference: 10, Lifetime: 60}}}
			checkUpdate(t, u, tt.fixture, 20)
		})
	}
}
