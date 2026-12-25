package ilnpv6

import (
	"bytes"
	"testing"
)

func addFixtures(f *testing.F) {
	m, err := fixtures()
	if err != nil {
		f.Fatal(err)
	}
	for _, b := range m {
		f.Add(b)
	}
}

// FuzzParsePacket: no panic, the payload lies inside the input, and a
// Locator Update that passes every check re-marshals to the same bytes.
func FuzzParsePacket(f *testing.F) {
	addFixtures(f)
	f.Fuzz(func(t *testing.T, b []byte) {
		p, err := ParsePacket(b)
		if err != nil {
			return
		}
		if len(p.Payload) > len(b)-ipv6HeaderLen {
			t.Fatalf("payload %d bytes from %d", len(p.Payload), len(b))
		}
		u, err := p.LocatorUpdate()
		if err != nil {
			return
		}
		out, err := u.Marshal(p.Src, p.Dst)
		if err != nil {
			t.Fatal(err)
		}
		// A message whose checksum field is 0xffff instead of the 0x0000
		// Marshal writes sums the same; ones' complement has two zeros.
		if !bytes.Equal(out[4:], p.Payload[4:]) || !bytes.Equal(out[:2], p.Payload[:2]) {
			t.Fatalf("got %x, expected %x", out, p.Payload)
		}
	})
}

// FuzzParseDestOptions: no panic, a whole number of 8-byte units, and a
// header holding only a nonce re-encodes to the same bytes.
func FuzzParseDestOptions(f *testing.F) {
	addFixtures(f)
	f.Fuzz(func(t *testing.T, b []byte) {
		d, n, err := ParseDestOptions(b)
		if err != nil {
			return
		}
		if n%8 != 0 || n > len(b) || n < 8 {
			t.Fatalf("header length %d from %d bytes", n, len(b))
		}
		if !d.Nonce.IsValid() || n != 4+d.Nonce.Len() {
			return
		}
		out, err := AppendDestOptions(nil, d.NextHeader, d.Nonce)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(out, b[:n]) {
			t.Fatalf("got %x, expected %x", out, b[:n])
		}
	})
}

// FuzzParseLocatorUpdate: no panic, and a valid message re-marshals to the
// same bytes outside the checksum.
func FuzzParseLocatorUpdate(f *testing.F) {
	addFixtures(f)
	f.Add(make([]byte, 20))
	f.Fuzz(func(t *testing.T, b []byte) {
		u, err := ParseLocatorUpdate(b)
		if err != nil {
			return
		}
		out, err := u.Marshal(addrC1, addrS)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(out[4:], b[4:]) || !bytes.Equal(out[:2], b[:2]) {
			t.Fatalf("got %x, expected %x", out, b)
		}
	})
}
