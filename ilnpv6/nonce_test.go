package ilnpv6

import (
	"bytes"
	"errors"
	"testing"
)

func TestNonceFrom(t *testing.T) {
	tests := []struct {
		description string
		in          []byte
		expected    error
	}{
		{description: "32-bit", in: make([]byte, 4)},
		{description: "96-bit", in: make([]byte, 12)},
		{description: "empty", in: nil, expected: ErrNonceLength},
		{description: "3 bytes, one short of 32-bit", in: make([]byte, 3), expected: ErrNonceLength},
		{description: "5 bytes, one past 32-bit", in: make([]byte, 5), expected: ErrNonceLength},
		{description: "8 bytes, aligned but not allowed", in: make([]byte, 8), expected: ErrNonceLength},
		{description: "11 bytes, one short of 96-bit", in: make([]byte, 11), expected: ErrNonceLength},
		{description: "13 bytes, one past 96-bit", in: make([]byte, 13), expected: ErrNonceLength},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			n, err := NonceFrom(tt.in)
			if !errors.Is(err, tt.expected) {
				t.Fatalf("err = %v, expected %v", err, tt.expected)
			}
			if err != nil {
				if n.IsValid() {
					t.Fatalf("got valid %v on error", n)
				}
				return
			}
			if n.Len() != len(tt.in) || !bytes.Equal(n.Bytes(), tt.in) || !n.IsValid() {
				t.Fatalf("got %v (len %d), expected %x", n, n.Len(), tt.in)
			}
		})
	}
}

func TestNonceValue(t *testing.T) {
	in := mustHex(t, fixtureNonce32)
	n, err := NonceFrom(in)
	if err != nil {
		t.Fatal(err)
	}
	in[0] = 0
	n.Bytes()[1] = 0
	tests := []struct {
		description string
		got         string
		expected    string
	}{
		{description: "copies its input and output", got: n.String(), expected: fixtureNonce32},
		{description: "zero Nonce", got: Nonce{}.String(), expected: "none"},
		{description: "96-bit", got: mustNonce(t, fixtureNonce96).String(), expected: fixtureNonce96},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Fatalf("got %q, expected %q", tt.got, tt.expected)
			}
		})
	}
	if mustNonce(t, "00000000") == mustNonce(t, "000000000000000000000000") {
		t.Fatal("32- and 96-bit zero values compare equal")
	}
}

func TestParseDestOptions(t *testing.T) {
	type result struct {
		next  uint8
		nonce string
		len   int
	}
	tests := []struct {
		description string
		in          []byte
		expected    result
		err         error
	}{
		{description: "scapy 32-bit nonce", in: fixture(t, "destopts-nonce32"), expected: result{ProtoTCP, fixtureNonce32, 8}},
		{description: "scapy 96-bit nonce", in: fixture(t, "destopts-nonce96"), expected: result{ProtoICMPv6, fixtureNonce96, 16}},
		{description: "PadN only, no nonce", in: mustHex(t, "3b 00 01 04 00000000"), expected: result{ProtoNoNext, "none", 8}},
		{description: "Pad1s, nonce, PadN", in: mustHex(t, "06 01 00 00 00 00 8b 04 deadbeef 01 02 0000"), expected: result{ProtoTCP, fixtureNonce32, 16}},
		{description: "unknown option skipped before nonce", in: mustHex(t, "06 01 1e 02 aaaa 8b 04 deadbeef 00 00 00 00"), expected: result{ProtoTCP, fixtureNonce32, 16}},
		{description: "unknown option, no nonce", in: mustHex(t, "06 00 1e 04 aaaaaaaa"), expected: result{ProtoTCP, "none", 8}},
		{description: "bytes after the header are not read", in: append(fixture(t, "destopts-nonce32"), 0xff, 0xff), expected: result{ProtoTCP, fixtureNonce32, 8}},
		{description: "empty", in: nil, err: ErrTruncated},
		{description: "one byte", in: []byte{6}, err: ErrTruncated},
		{description: "claims 16 bytes, has 8", in: mutate(fixture(t, "destopts-nonce32"), func(b []byte) []byte { b[1] = 1; return b }), err: ErrTruncated},
		{description: "96-bit fixture cut by one", in: fixture(t, "destopts-nonce96")[:15], err: ErrTruncated},
		{description: "2-byte nonce", in: mustHex(t, "06 00 8b 02 aaaa 00 00"), err: ErrNonceLength},
		{description: "zero-length nonce", in: mustHex(t, "06 00 8b 00 01 02 0000"), err: ErrNonceLength},
		{description: "option overruns the header", in: mustHex(t, "06 00 8b 06 deadbeef"), err: ErrOption},
		{description: "last byte is an option type without length", in: mustHex(t, "06 00 01 03 000000 1e"), err: ErrOption},
		{description: "two nonces", in: mustHex(t, "06 01 8b 04 deadbeef 8b 04 cafef00d 00 00"), err: ErrDuplicateNonce},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			d, n, err := ParseDestOptions(tt.in)
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, expected %v", err, tt.err)
			}
			if err != nil {
				return
			}
			if got := (result{d.NextHeader, d.Nonce.String(), n}); got != tt.expected {
				t.Fatalf("got %+v, expected %+v", got, tt.expected)
			}
		})
	}
}

func TestAppendDestOptions(t *testing.T) {
	tests := []struct {
		description string
		next        uint8
		nonce       Nonce
		expected    []byte
		err         error
	}{
		{description: "32-bit matches scapy", next: ProtoTCP, nonce: mustNonce(t, fixtureNonce32), expected: fixture(t, "destopts-nonce32")},
		{description: "96-bit matches scapy", next: ProtoICMPv6, nonce: mustNonce(t, fixtureNonce96), expected: fixture(t, "destopts-nonce96")},
		{description: "zero Nonce", next: ProtoTCP, err: ErrNonceLength},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			prefix := []byte{0xaa}
			got, err := AppendDestOptions(prefix, tt.next, tt.nonce)
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, expected %v", err, tt.err)
			}
			if err != nil {
				if !bytes.Equal(got, prefix) {
					t.Fatalf("appended %x on error", got)
				}
				return
			}
			if !bytes.Equal(got[1:], tt.expected) || got[0] != 0xaa {
				t.Fatalf("got %x, expected aa%x", got, tt.expected)
			}
		})
	}
}
