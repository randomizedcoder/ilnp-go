package ilnpwire

import (
	"bytes"
	"encoding/binary"
	"io"
	"net/netip"
	"testing"
)

// Make data segments with independent sequence numbers, start offsets and
// a fixed server port. The production decoder has separate fixed vectors.
func segment(server bool, offset int, flags byte, data string) []byte {
	b := make([]byte, 68+len(data))
	b[0], b[6], b[7] = 0x60, 60, 64
	binary.BigEndian.PutUint16(b[4:], uint16(len(b)-40))
	client := netip.MustParseAddr("2001:db8:10:0:14:4fff:ff20:ee65").As16()
	fixed := netip.MustParseAddr("2001:db8:1140:1000:14:4fff:ff20:ee64").As16()
	a, d := client, fixed
	src, dst := uint16(40567), uint16(9002)
	seq, ack := uint32(0xfffffff0), uint32(21)
	if server {
		a, d = fixed, client
		src, dst = dst, src
		seq, ack = 20, 0xfffffff1
	}
	copy(b[8:], a[:])
	copy(b[24:], d[:])
	copy(b[40:], []byte{6, 0, 0x8b, 4, 1, 2, 3, 4})
	if server {
		b[47] = 9
	}
	tcp := b[48:]
	binary.BigEndian.PutUint16(tcp, src)
	binary.BigEndian.PutUint16(tcp[2:], dst)
	binary.BigEndian.PutUint32(tcp[4:], seq+uint32(offset))
	if flags&16 != 0 {
		binary.BigEndian.PutUint32(tcp[8:], ack)
	}
	tcp[12], tcp[13] = 0x50, flags
	copy(tcp[20:], data)
	sum := uint32(6 + len(tcp))
	for _, part := range [][]byte{a[8:], d[8:], tcp} {
		for i := 0; i < len(part); i += 2 {
			sum += uint32(binary.BigEndian.Uint16(part[i:]))
		}
	}
	for sum > 0xffff {
		sum = (sum & 65535) + (sum >> 16)
	}
	binary.BigEndian.PutUint16(tcp[16:], ^uint16(sum))
	return b
}

func TestHandoverProof(t *testing.T) {
	const marker = "11112222333344445555666677778888"
	syn := segment(false, 0, 2, "")
	response := segment(true, 0, 18, "")
	first := segment(false, 1, 24, marker[:16])
	second := segment(false, 17, 24, marker[16:])
	echo := segment(true, 1, 24, marker)
	good := capture(syn, response, second, first, second, echo)
	request := Expectation{Port: 9002, Marker: marker}
	want := []Expectation{request}
	plain := bytes.Clone(echo)
	plain[6] = 6
	copy(plain[40:], echo[48:])
	downgrade := capture(syn, response, first, second, plain)
	conflict := capture(syn, response, first, segment(false, 1, 24, "2222111133334444"), second, echo)
	reconnect := capture(syn, response, first, second, echo, syn)
	for _, tc := range []struct {
		name          string
		fixed, access []byte
		expected      []Expectation
		pass          bool
	}{
		{"reordered retransmission with wrap", good, good, want, true},
		{"reconnect", reconnect, reconnect, want, false},
		{"stale marker", good, good, []Expectation{request, request}, false},
		{"absent update", good, good, []Expectation{request, {Set: []int{1, 0}}}, false},
		{"wrong link", good, good, []Expectation{{Link: 1, Port: 9002, Marker: marker}}, false},
		{"silent downgrade", downgrade, downgrade, want, false},
		{"capture loss", good, capture(syn, response, first, second, echo), want, false},
		{"conflicting bytes", conflict, conflict, want, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			access := [4]io.Reader{bytes.NewReader(tc.access), bytes.NewReader(capture()), bytes.NewReader(capture()), bytes.NewReader(capture())}
			evidence, err := Verify(bytes.NewReader(tc.fixed), access, tc.expected, 4)
			if (err == nil) != tc.pass {
				t.Fatalf("unexpected verdict %+v: %v", evidence, err)
			}
		})
	}
}
