package dnsrr

import (
	"bytes"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go"
)

func mustHex(t testing.TB, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.ReplaceAll(s, " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// wireName builds an uncompressed wire-format name from labels.
func wireName(labels ...string) []byte {
	var b []byte
	for _, l := range labels {
		b = append(append(b, byte(len(l))), l...)
	}
	return append(b, 0)
}

// lpData is LP RDATA with preference 1.
func lpData(name []byte) []byte {
	return append([]byte{0, 1}, name...)
}

// TestUnpackFixtures decodes RDATA written independently of the codec: the
// hex of the development plan's §4 example and §6 zone.
func TestUnpackFixtures(t *testing.T) {
	nid := ilnp.NodeID{0x00, 0x14, 0x4f, 0xff, 0xff, 0x20, 0xee, 0x64}
	tests := []struct {
		description string
		typ         dnsmessage.Type
		rdata       string
		expected    Resource
	}{
		{description: "NID pref 10", typ: TypeNID, rdata: "00 0a 00 14 4f ff ff 20 ee 64", expected: NIDResource{Preference: 10, NodeID: nid}},
		{description: "L64 pref 10", typ: TypeL64, rdata: "000a20010db811401000", expected: L64Resource{Preference: 10, Locator: ilnp.Locator64{0x20, 0x01, 0x0d, 0xb8, 0x11, 0x40, 0x10, 0x00}}},
		{description: "L64 pref 20", typ: TypeL64, rdata: "001420010db821402000", expected: L64Resource{Preference: 20, Locator: ilnp.Locator64{0x20, 0x01, 0x0d, 0xb8, 0x21, 0x40, 0x20, 0x00}}},
		{description: "L32 pref 0", typ: TypeL32, rdata: "0000c0000201", expected: L32Resource{Preference: 0, Locator: ilnp.Locator32{192, 0, 2, 1}}},
		{description: "LP site.ilnp.test.", typ: TypeLP, rdata: "000a047369746504696c6e70047465737400", expected: LPResource{Preference: 10, FQDN: dnsmessage.MustNewName("site.ilnp.test.")}},
		{description: "NID max pref", typ: TypeNID, rdata: "ffff 0000000000000000", expected: NIDResource{Preference: 0xffff}},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			data := mustHex(t, tt.rdata)
			got, err := Unpack(dnsmessage.UnknownResource{Type: tt.typ, Data: data})
			if err != nil {
				t.Fatalf("Unpack: %v", err)
			}
			if got != tt.expected {
				t.Fatalf("Unpack = %#v, expected %#v", got, tt.expected)
			}
			packed, err := got.Pack()
			if err != nil {
				t.Fatalf("Pack: %v", err)
			}
			if packed.Type != tt.typ || !bytes.Equal(packed.Data, data) {
				t.Fatalf("Pack = %v %x, expected %v %x", packed.Type, packed.Data, tt.typ, data)
			}
		})
	}
}

func TestUnpackErrors(t *testing.T) {
	label63 := strings.Repeat("a", 63)
	// Four 63-byte labels: 4*64 + 1 = 257 wire bytes, over the 255 limit.
	tooLong := wireName(label63, label63, label63, label63)
	// Three 63-byte labels and one 61-byte label: 3*64 + 62 + 1 = 255.
	maxLen := wireName(label63, label63, label63, strings.Repeat("b", 61))
	tests := []struct {
		description string
		typ         dnsmessage.Type
		data        []byte
		expected    error // nil means success
	}{
		{description: "NID empty", typ: TypeNID, data: nil, expected: ErrLength},
		{description: "NID short by one", typ: TypeNID, data: make([]byte, 9), expected: ErrLength},
		{description: "NID long by one", typ: TypeNID, data: make([]byte, 11), expected: ErrLength},
		{description: "NID exact", typ: TypeNID, data: make([]byte, 10), expected: nil},
		{description: "L32 short by one", typ: TypeL32, data: make([]byte, 5), expected: ErrLength},
		{description: "L32 long by one", typ: TypeL32, data: make([]byte, 7), expected: ErrLength},
		{description: "L32 exact", typ: TypeL32, data: make([]byte, 6), expected: nil},
		{description: "L64 short by one", typ: TypeL64, data: make([]byte, 9), expected: ErrLength},
		{description: "L64 long by one", typ: TypeL64, data: make([]byte, 11), expected: ErrLength},
		{description: "LP empty", typ: TypeLP, data: nil, expected: ErrLength},
		{description: "LP preference only", typ: TypeLP, data: []byte{0, 1}, expected: ErrLength},
		{description: "LP root name", typ: TypeLP, data: lpData([]byte{0}), expected: ErrName},
		{description: "LP missing root label", typ: TypeLP, data: lpData([]byte{4, 's', 'i', 't', 'e'}), expected: ErrName},
		{description: "LP label overruns RDATA", typ: TypeLP, data: lpData([]byte{9, 's', 'i', 't', 'e'}), expected: ErrName},
		{description: "LP compression pointer", typ: TypeLP, data: lpData([]byte{0xC0, 0x0C}), expected: ErrCompressed},
		{description: "LP pointer after a label", typ: TypeLP, data: lpData([]byte{4, 's', 'i', 't', 'e', 0xC0, 0x0C}), expected: ErrCompressed},
		{description: "LP extended label type 0x40", typ: TypeLP, data: lpData([]byte{0x41, 0}), expected: ErrName},
		{description: "LP reserved label type 0x80", typ: TypeLP, data: lpData([]byte{0x81, 0}), expected: ErrName},
		{description: "LP trailing bytes", typ: TypeLP, data: append(lpData(wireName("site")), 0), expected: ErrLength},
		{description: "LP label containing a dot", typ: TypeLP, data: lpData(wireName("a.b")), expected: ErrName},
		{description: "LP 63-byte label", typ: TypeLP, data: lpData(wireName(label63)), expected: nil},
		{description: "LP 255-byte name", typ: TypeLP, data: lpData(maxLen), expected: nil},
		{description: "LP 257-byte name", typ: TypeLP, data: lpData(tooLong), expected: ErrName},
		{description: "A record", typ: dnsmessage.TypeA, data: make([]byte, 4), expected: ErrNotILNP},
		{description: "type 108 just past LP", typ: 108, data: make([]byte, 10), expected: ErrNotILNP},
		{description: "type 103 just before NID", typ: 103, data: make([]byte, 10), expected: ErrNotILNP},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			_, err := Unpack(dnsmessage.UnknownResource{Type: tt.typ, Data: tt.data})
			if tt.expected == nil {
				if err != nil {
					t.Fatalf("Unpack: unexpected error %v", err)
				}
				return
			}
			if !errors.Is(err, tt.expected) {
				t.Fatalf("Unpack error = %v, expected %v", err, tt.expected)
			}
		})
	}
}

func TestPackLPErrors(t *testing.T) {
	label63 := strings.Repeat("a", 63)
	tests := []struct {
		description string
		name        string
		expected    error
	}{
		{description: "absolute name", name: "site.ilnp.test.", expected: nil},
		{description: "single label", name: "site.", expected: nil},
		{description: "63-byte label", name: label63 + ".", expected: nil},
		{description: "64-byte label", name: label63 + "a.", expected: ErrName},
		{description: "relative name", name: "site.ilnp.test", expected: ErrName},
		{description: "root name", name: ".", expected: ErrName},
		{description: "empty name", name: "", expected: ErrName},
		{description: "empty label", name: "site..test.", expected: ErrName},
		{description: "leading dot", name: ".site.", expected: ErrName},
		{description: "255-byte wire name", name: strings.Repeat(label63+".", 3) + strings.Repeat("b", 61) + ".", expected: nil},
		{description: "256-byte wire name", name: strings.Repeat(label63+".", 3) + strings.Repeat("b", 62) + ".", expected: ErrName},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			n, err := dnsmessage.NewName(tt.name)
			if err != nil {
				t.Fatal(err)
			}
			u, err := LPResource{Preference: 5, FQDN: n}.Pack()
			if tt.expected == nil {
				if err != nil {
					t.Fatalf("Pack: unexpected error %v", err)
				}
				back, err := Unpack(u)
				if err != nil {
					t.Fatalf("Unpack of packed name: %v", err)
				}
				if got := back.(LPResource).FQDN.String(); got != tt.name {
					t.Fatalf("round trip = %q, expected %q", got, tt.name)
				}
				return
			}
			if !errors.Is(err, tt.expected) {
				t.Fatalf("Pack error = %v, expected %v", err, tt.expected)
			}
		})
	}
}

// TestMessageRoundTrip builds a whole response with dnsmessage.Builder and
// parses it back, so the records cross a real DNS message, alongside a
// record type the codec must leave alone.
func TestMessageRoundTrip(t *testing.T) {
	owner := dnsmessage.MustNewName("node.ilnp.test.")
	nid, _ := ilnp.ParseNodeID("0014:4fff:ff20:ee64")
	l1, _ := ilnp.ParseLocator64("2001:db8:1140:1000")
	l2, _ := ilnp.ParseLocator64("2001:db8:2140:2000")
	expected := []Resource{
		L64Resource{Preference: 20, Locator: l2},
		NIDResource{Preference: 10, NodeID: nid},
		L64Resource{Preference: 10, Locator: l1},
		LPResource{Preference: 10, FQDN: dnsmessage.MustNewName("site.ilnp.test.")},
	}

	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{Response: true, Authoritative: true})
	b.EnableCompression()
	if err := b.StartAnswers(); err != nil {
		t.Fatal(err)
	}
	h := dnsmessage.ResourceHeader{Name: owner, Class: dnsmessage.ClassINET, TTL: 60}
	for _, r := range expected {
		u, err := r.Pack()
		if err != nil {
			t.Fatal(err)
		}
		if err := b.UnknownResource(h, u); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.AAAAResource(h, dnsmessage.AAAAResource{AAAA: ilnp.ILV(l1, nid).As16()}); err != nil {
		t.Fatal(err)
	}
	msg, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}

	var p dnsmessage.Parser
	if _, err := p.Start(msg); err != nil {
		t.Fatal(err)
	}
	if err := p.SkipAllQuestions(); err != nil {
		t.Fatal(err)
	}
	var got []Resource
	var aaaa int
	for {
		rh, err := p.AnswerHeader()
		if errors.Is(err, dnsmessage.ErrSectionDone) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if rh.Name != owner || rh.TTL != 60 {
			t.Fatalf("header = %v TTL %d, expected %v TTL 60", rh.Name, rh.TTL, owner)
		}
		if !IsILNP(rh.Type) {
			if rh.Type != dnsmessage.TypeAAAA {
				t.Fatalf("unexpected type %v", rh.Type)
			}
			aaaa++
			if err := p.SkipAnswer(); err != nil {
				t.Fatal(err)
			}
			continue
		}
		u, err := p.UnknownResource()
		if err != nil {
			t.Fatal(err)
		}
		r, err := Unpack(u)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	if aaaa != 1 || len(got) != len(expected) {
		t.Fatalf("got %d ILNP and %d AAAA records, expected %d and 1", len(got), aaaa, len(expected))
	}
	for i := range expected {
		if got[i] != expected[i] {
			t.Fatalf("record %d = %#v, expected %#v", i, got[i], expected[i])
		}
	}
}

func TestSortByPreference(t *testing.T) {
	tests := []struct {
		description string
		in          []L64Resource
		expected    []L64Resource
	}{
		{description: "empty", in: nil, expected: nil},
		{description: "single", in: []L64Resource{{Preference: 7}}, expected: []L64Resource{{Preference: 7}}},
		{description: "descending to ascending", in: []L64Resource{{Preference: 20}, {Preference: 10}, {Preference: 0}}, expected: []L64Resource{{Preference: 0}, {Preference: 10}, {Preference: 20}}},
		{description: "extremes", in: []L64Resource{{Preference: 0xffff}, {Preference: 0}}, expected: []L64Resource{{Preference: 0}, {Preference: 0xffff}}},
		{
			description: "ties keep order",
			in:          []L64Resource{{Preference: 10, Locator: ilnp.Locator64{1}}, {Preference: 5}, {Preference: 10, Locator: ilnp.Locator64{2}}},
			expected:    []L64Resource{{Preference: 5}, {Preference: 10, Locator: ilnp.Locator64{1}}, {Preference: 10, Locator: ilnp.Locator64{2}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			SortByPreference(tt.in)
			if len(tt.in) != len(tt.expected) {
				t.Fatalf("len = %d, expected %d", len(tt.in), len(tt.expected))
			}
			for i := range tt.expected {
				if tt.in[i] != tt.expected[i] {
					t.Fatalf("index %d = %v, expected %v", i, tt.in[i], tt.expected[i])
				}
			}
		})
	}
}

func fuzzUnpack(f *testing.F, typ dnsmessage.Type, seeds ...[]byte) {
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		r, err := Unpack(dnsmessage.UnknownResource{Type: typ, Data: data})
		if err != nil {
			return
		}
		u, err := r.Pack()
		if err != nil {
			t.Fatalf("Pack of a decoded record failed: %v", err)
		}
		if !bytes.Equal(u.Data, data) {
			t.Fatalf("round trip changed RDATA: %x -> %x", data, u.Data)
		}
	})
}

func FuzzUnpackNID(f *testing.F) {
	fuzzUnpack(f, TypeNID, mustHex(f, "000a00144fffff20ee64"), nil, make([]byte, 9))
}

func FuzzUnpackL32(f *testing.F) {
	fuzzUnpack(f, TypeL32, mustHex(f, "0000c0000201"), nil)
}

func FuzzUnpackL64(f *testing.F) {
	fuzzUnpack(f, TypeL64, mustHex(f, "000a20010db811401000"), nil)
}

func FuzzUnpackLP(f *testing.F) {
	fuzzUnpack(f, TypeLP,
		mustHex(f, "000a047369746504696c6e70047465737400"),
		lpData([]byte{0xC0, 0x0C}),
		lpData([]byte{0}),
		nil,
	)
}
