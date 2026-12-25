package ilnpwire

import (
	"encoding/hex"
	"testing"
)

const (
	addresses = "20010db80010000100144fffff20ee6520010db81140100000144fffff20ee64"
	update    = "60000000001c3c40" + addresses + "3a008b0401020304" + "9c003ca90101000020010db800100001000a003c"
	ack       = "6000000000303c40" + addresses + "3a018b0c0102030405060708090a0b0c" + "9c000da10202000020010db800100001000a003c20010db8001000000014001e"
	syn       = "60000000001c3c40" + addresses + "06008b0401020304" + "23282329000000010000000050021000de5d0000"
)

func fixture(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestPackets(t *testing.T) {
	for _, tc := range []struct {
		wire           string
		op             byte
		nonce, entries int
	}{{update, 1, 4, 1}, {ack, 2, 12, 2}, {syn, 0, 4, 0}} {
		b := fixture(t, tc.wire)
		p, err := Decode(b)
		if err != nil || len(p.Nonce) != tc.nonce || p.Operation != tc.op || len(p.Locators) != tc.entries {
			t.Fatalf("%+v: %v", p, err)
		}
		if tc.entries > 0 && p.Locators[0] != (Locator{0x20010db800100001, 10, 60}) {
			t.Fatal(p.Locators)
		}
		if tc.entries == 2 && p.Locators[1] != (Locator{0x20010db800100000, 20, 30}) {
			t.Fatal(p.Locators)
		}
		if tc.op == 0 && len(p.TCP) != 20 {
			t.Fatal(p.TCP)
		}
		b[8] ^= 1
		if _, err = Decode(b); (err == nil) != (tc.op == 0) {
			t.Fatal("wrong pseudo-header")
		}
		b[8] ^= 1
		b[len(b)-1] ^= 1
		if _, err = Decode(b); err == nil {
			t.Fatal("accepted corrupt checksum")
		}
	}
}

func TestMalformed(t *testing.T) {
	for _, tc := range []struct {
		offset int
		value  byte
	}{{5, 25}, {41, 4}, {43, 3}, {43, 12}, {52, 0}, {52, 2}, {53, 3}} {
		b := fixture(t, update)
		b[tc.offset] = tc.value
		if _, err := Decode(b); err == nil {
			t.Fatal(tc)
		}
	}
	b := fixture(t, ack)
	copy(b[42:56], fixture(t, "8b04010203048b04010203040000"))
	if _, err := Decode(b); err == nil {
		t.Fatal("duplicate nonce")
	}
}
