package ilnp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"testing"
)

func TestParseNodeID(t *testing.T) {
	tests := []struct {
		description string
		in          string
		expected    NodeID
		expectedErr bool
	}{
		{description: "RFC 6742 example", in: "0014:4fff:ff20:ee64", expected: NodeID{0x00, 0x14, 0x4f, 0xff, 0xff, 0x20, 0xee, 0x64}},
		{description: "leading zeros omitted", in: "14:4fff:ff20:ee64", expected: NodeID{0x00, 0x14, 0x4f, 0xff, 0xff, 0x20, 0xee, 0x64}},
		{description: "upper case hex", in: "0014:4FFF:FF20:EE64", expected: NodeID{0x00, 0x14, 0x4f, 0xff, 0xff, 0x20, 0xee, 0x64}},
		{description: "all zero, single digits", in: "0:0:0:0", expected: NodeID{}},
		{description: "all ones", in: "ffff:ffff:ffff:ffff", expected: NodeID{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}},
		{description: "empty string", in: "", expectedErr: true},
		{description: "three groups", in: "0014:4fff:ff20", expectedErr: true},
		{description: "five groups", in: "0014:4fff:ff20:ee64:0", expectedErr: true},
		{description: "empty group", in: "0014::ff20:ee64", expectedErr: true},
		{description: "five digit group", in: "00014:4fff:ff20:ee64", expectedErr: true},
		{description: "non-hex digit", in: "0014:4fff:ff20:ee6g", expectedErr: true},
		{description: "sign prefix", in: "+014:4fff:ff20:ee64", expectedErr: true},
		{description: "hex prefix", in: "0x14:4fff:ff20:ee64", expectedErr: true},
		{description: "underscore", in: "0_14:4fff:ff20:ee64", expectedErr: true},
		{description: "trailing colon", in: "0014:4fff:ff20:ee64:", expectedErr: true},
		{description: "surrounding space", in: " 0014:4fff:ff20:ee64", expectedErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := ParseNodeID(tt.in)
			if tt.expectedErr {
				if !errors.Is(err, ErrSyntax) {
					t.Fatalf("ParseNodeID(%q) error = %v, expected ErrSyntax", tt.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseNodeID(%q) unexpected error: %v", tt.in, err)
			}
			if got != tt.expected {
				t.Fatalf("ParseNodeID(%q) = %v, expected %v", tt.in, got, tt.expected)
			}
		})
	}
}

func TestLocator64RoundTrip(t *testing.T) {
	tests := []struct {
		description string
		in          string
		expected    string
	}{
		{description: "documentation prefix", in: "2001:db8:1140:1000", expected: "2001:0db8:1140:1000"},
		{description: "already canonical", in: "2001:0db8:2140:2000", expected: "2001:0db8:2140:2000"},
		{description: "zero", in: "0:0:0:0", expected: "0000:0000:0000:0000"},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			l, err := ParseLocator64(tt.in)
			if err != nil {
				t.Fatalf("ParseLocator64(%q): %v", tt.in, err)
			}
			if got := l.String(); got != tt.expected {
				t.Fatalf("String() = %q, expected %q", got, tt.expected)
			}
		})
	}
}

func TestParseLocator32(t *testing.T) {
	tests := []struct {
		description string
		in          string
		expected    Locator32
		expectedErr bool
	}{
		{description: "documentation address", in: "192.0.2.1", expected: Locator32{192, 0, 2, 1}},
		{description: "zero", in: "0.0.0.0", expected: Locator32{}},
		{description: "broadcast", in: "255.255.255.255", expected: Locator32{255, 255, 255, 255}},
		{description: "octet out of range", in: "192.0.2.256", expectedErr: true},
		{description: "three octets", in: "192.0.2", expectedErr: true},
		{description: "IPv6 address", in: "2001:db8::1", expectedErr: true},
		{description: "IPv4-mapped IPv6", in: "::ffff:192.0.2.1", expectedErr: true},
		{description: "empty", in: "", expectedErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := ParseLocator32(tt.in)
			if tt.expectedErr {
				if !errors.Is(err, ErrSyntax) {
					t.Fatalf("ParseLocator32(%q) error = %v, expected ErrSyntax", tt.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseLocator32(%q): %v", tt.in, err)
			}
			if got != tt.expected {
				t.Fatalf("ParseLocator32(%q) = %v, expected %v", tt.in, got, tt.expected)
			}
			if got.String() != tt.in {
				t.Fatalf("String() = %q, expected %q", got.String(), tt.in)
			}
		})
	}
}

func TestILV(t *testing.T) {
	tests := []struct {
		description string
		locator     string
		nid         string
		expected    string
	}{
		{description: "doc fixture node, first locator", locator: "2001:db8:1140:1000", nid: "0014:4fff:ff20:ee64", expected: "2001:db8:1140:1000:14:4fff:ff20:ee64"},
		{description: "doc fixture node, second locator", locator: "2001:db8:2140:2000", nid: "0014:4fff:ff20:ee64", expected: "2001:db8:2140:2000:14:4fff:ff20:ee64"},
		{description: "zero locator and identifier", locator: "0:0:0:0", nid: "0:0:0:0", expected: "::"},
		{description: "all ones", locator: "ffff:ffff:ffff:ffff", nid: "ffff:ffff:ffff:ffff", expected: "ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff"},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			l, err := ParseLocator64(tt.locator)
			if err != nil {
				t.Fatal(err)
			}
			n, err := ParseNodeID(tt.nid)
			if err != nil {
				t.Fatal(err)
			}
			a := ILV(l, n)
			if got := a.String(); got != tt.expected {
				t.Fatalf("ILV() = %s, expected %s", got, tt.expected)
			}
			gl, gn, ok := SplitILV(a)
			if !ok || gl != l || gn != n {
				t.Fatalf("SplitILV(%s) = %v, %v, %v; expected %v, %v, true", a, gl, gn, ok, l, n)
			}
		})
	}
}

func TestSplitILVRejects(t *testing.T) {
	tests := []struct {
		description string
		in          netip.Addr
		expected    bool
	}{
		{description: "IPv6 address", in: netip.MustParseAddr("2001:db8::1"), expected: true},
		{description: "IPv4 address", in: netip.MustParseAddr("192.0.2.1"), expected: false},
		{description: "IPv4-mapped IPv6", in: netip.MustParseAddr("::ffff:192.0.2.1"), expected: false},
		{description: "zero Addr", in: netip.Addr{}, expected: false},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if _, _, ok := SplitILV(tt.in); ok != tt.expected {
				t.Fatalf("SplitILV(%v) ok = %v, expected %v", tt.in, ok, tt.expected)
			}
		})
	}
}

func FuzzParseNodeID(f *testing.F) {
	for _, s := range []string{"0014:4fff:ff20:ee64", "0:0:0:0", "", "::::", "ffff:ffff:ffff:ffff"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n, err := ParseNodeID(s)
		if err != nil {
			return
		}
		again, err := ParseNodeID(n.String())
		if err != nil || again != n {
			t.Fatalf("String() of %q does not round-trip: %q, %v", s, n.String(), err)
		}
	})
}

func ExampleILV() {
	l, _ := ParseLocator64("2001:db8:1140:1000")
	n, _ := ParseNodeID("0014:4fff:ff20:ee64")
	fmt.Println(ILV(l, n))
	// Output: 2001:db8:1140:1000:14:4fff:ff20:ee64
}

func TestJSON(t *testing.T) {
	type doc struct {
		N   NodeID    `json:"n"`
		L64 Locator64 `json:"l64"`
		L32 Locator32 `json:"l32"`
	}
	tests := []struct {
		description string
		input       string
		expected    doc
		expectedErr bool
	}{
		{
			description: "round trip",
			input:       `{"n":"0014:4fff:ff20:ee64","l64":"2001:0db8:1140:1000","l32":"192.0.2.1"}`,
			expected: doc{
				N:   NodeID{0x00, 0x14, 0x4f, 0xff, 0xff, 0x20, 0xee, 0x64},
				L64: Locator64{0x20, 0x01, 0x0d, 0xb8, 0x11, 0x40, 0x10, 0x00},
				L32: Locator32{192, 0, 2, 1},
			},
		},
		{
			description: "zero values",
			input:       `{"n":"0000:0000:0000:0000","l64":"0000:0000:0000:0000","l32":"0.0.0.0"}`,
		},
		{description: "bad NodeID", input: `{"n":"0014:4fff:ff20"}`, expectedErr: true},
		{description: "bad Locator64", input: `{"l64":"2001:db8::"}`, expectedErr: true},
		{description: "bad Locator32", input: `{"l32":"192.0.2"}`, expectedErr: true},
		{description: "number, not string", input: `{"n":5}`, expectedErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var got doc
			err := json.Unmarshal([]byte(tt.input), &got)
			if (err != nil) != tt.expectedErr {
				t.Fatalf("err = %v, expectedErr %v", err, tt.expectedErr)
			}
			if tt.expectedErr {
				return
			}
			if got != tt.expected {
				t.Fatalf("got %+v, expected %+v", got, tt.expected)
			}
			out, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != tt.input {
				t.Errorf("marshal = %s, expected %s", out, tt.input)
			}
		})
	}
}

func TestILVBoundaries(t *testing.T) {
	for _, tt := range []struct {
		variant, class string
		value          [8]byte
	}{
		{"0", "lower boundary", [8]byte{}},
		{"1", "lower boundary", [8]byte{7: 1}},
		{"fffffffffffffffe", "upper boundary", [8]byte{255, 255, 255, 255, 255, 255, 255, 254}},
		{"ffffffffffffffff", "upper boundary", [8]byte{255, 255, 255, 255, 255, 255, 255, 255}},
	} {
		for _, half := range []string{"locator", "identifier"} {
			t.Run("NID-004/"+half+"-"+tt.variant, func(t *testing.T) {
				const fixed = "0123456789abcdef"
				other := [8]byte{1, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef}
				hi, lo := tt.value, other
				want := fmt.Sprintf("%016s%s", tt.variant, fixed)
				if half == "identifier" {
					hi, lo = other, tt.value
					want = fmt.Sprintf("%s%016s", fixed, tt.variant)
				}
				t.Logf("%s: set %s to %x, expect %s", tt.class, half, tt.value, want)
				addr := ILV(hi, lo)
				if got := fmt.Sprintf("%x", addr.As16()); got != want {
					t.Fatalf("ILV=%s, want %s", got, want)
				}
				l, n, ok := SplitILV(addr)
				if !ok || l != hi || n != lo {
					t.Fatalf("SplitILV(%v)=%v %v %t, want %x %x true", addr, l, n, ok, hi, lo)
				}
			})
		}
	}
}
