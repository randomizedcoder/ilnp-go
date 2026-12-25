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
	return reseal(b)
}

// reseal recomputes the ILNP TCP checksum of a segment from segment, which
// covers only the identifiers. It lets a row change ports or numbers.
func reseal(b []byte) []byte {
	tcp := b[48:]
	tcp[16], tcp[17] = 0, 0
	sum := uint32(6 + len(tcp))
	for _, part := range [][]byte{b[16:24], b[32:40], tcp} {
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

// with returns a resealed copy of b after change.
func with(b []byte, change func([]byte)) []byte {
	c := bytes.Clone(b)
	change(c)
	return reseal(c)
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
	// The nonce option is outside the checksum, so no reseal is needed.
	forged := bytes.Clone(second)
	forged[47] = 7
	reset := segment(false, 33, 20, "")
	fin := segment(false, 33, 17, "")
	wrongPort := with(syn, func(b []byte) { binary.BigEndian.PutUint16(b[50:], 9001) })
	movedClient := with(first, func(b []byte) { binary.BigEndian.PutUint16(b[48:], 40568) })
	badAck := with(response, func(b []byte) { binary.BigEndian.PutUint32(b[56:], 7) })
	stranger := with(syn, func(b []byte) { b[39] = 0x66 })
	other := with(first, func(b []byte) { binary.BigEndian.PutUint16(b[50:], 9003) })
	empty := capture()
	for _, tc := range []struct {
		description string
		fixed       []byte
		access      [4][]byte
		want        []Expectation
		nonceSize   int
		expected    string
	}{
		{description: "reordered retransmission with wrap", fixed: good, access: [4][]byte{good}, want: want, expected: ""},
		{description: "reconnect", fixed: reconnect, access: [4][]byte{reconnect}, want: want, expected: "new handshake"},
		{description: "stale marker", fixed: good, access: [4][]byte{good}, want: []Expectation{request, request}, expected: "unknown flow or stale marker"},
		{description: "absent update", fixed: good, access: [4][]byte{good}, want: []Expectation{request, {Set: []int{1, 0}}}, expected: "missing update and acknowledgement for [1 0] via r0"},
		{description: "wrong link", fixed: good, access: [4][]byte{good}, want: []Expectation{{Link: 1, Port: 9002, Marker: marker}}, expected: "marker out of order or on wrong link"},
		{description: "silent downgrade", fixed: downgrade, access: [4][]byte{downgrade}, want: want, expected: "plain TCP on a strict port"},
		{description: "capture loss on the access link", fixed: good, access: [4][]byte{capture(syn, response, first, second, echo)}, want: want, expected: "missing access packet"},
		{description: "capture loss on the fixed link", fixed: capture(syn, response, first, second, echo), access: [4][]byte{good}, want: want, expected: "missing fixed packet"},
		{description: "conflicting bytes", fixed: conflict, access: [4][]byte{conflict}, want: want, expected: "conflicting retransmission"},
		{description: "nonce changes mid-flow", fixed: capture(syn, response, first, forged, echo), access: [4][]byte{capture(syn, response, first, forged, echo)}, want: want, expected: "nonce mismatch"},
		{description: "12-byte nonce expected", fixed: good, access: [4][]byte{good}, want: want, nonceSize: 12, expected: "unexpected nonce size"},
		{description: "reset ends the flow", fixed: capture(syn, response, first, second, echo, reset), access: [4][]byte{capture(syn, response, first, second, echo, reset)}, want: want, expected: "connection terminated"},
		// No SYN means no nonce was learned, so the first check to fail is the nonce.
		{description: "FIN ends the flow", fixed: capture(syn, response, first, second, echo, fin), access: [4][]byte{capture(syn, response, first, second, echo, fin)}, want: want, expected: "connection terminated"},
		{description: "data without a handshake", fixed: capture(first, second, echo), access: [4][]byte{capture(first, second, echo)}, want: want, expected: "nonce mismatch"},
		{description: "second flow without a handshake", fixed: capture(syn, response, first, second, echo, other), access: [4][]byte{capture(syn, response, first, second, echo, other)}, want: want, expected: "missing client SYN"},
		{description: "port outside the lab", fixed: capture(wrongPort), access: [4][]byte{capture(wrongPort)}, want: want, expected: "unexpected port 9001"},
		{description: "client port changes", fixed: capture(syn, response, movedClient), access: [4][]byte{capture(syn, response, movedClient)}, want: want, expected: "changed client port"},
		{description: "SYN-ACK acknowledges the wrong sequence", fixed: capture(syn, badAck), access: [4][]byte{capture(syn, badAck)}, want: want, expected: "unexpected handshake"},
		{description: "echo never seen", fixed: capture(syn, response, first, second), access: [4][]byte{capture(syn, response, first, second)}, want: want, expected: "echo mismatch"},
		{description: "packets on the wrong access port", fixed: good, access: [4][]byte{empty, good}, want: want, expected: "unexpected path on r1"},
		{description: "unknown identifier", fixed: capture(stranger), access: [4][]byte{capture(stranger)}, want: want, expected: "unexpected path on r0"},
		{description: "no expectations", fixed: good, access: [4][]byte{good}, want: nil, expected: "missing marker evidence"},
		{description: "link beyond r3", fixed: good, access: [4][]byte{good}, want: []Expectation{{Link: 4, Port: 9002, Marker: marker}}, expected: "invalid link"},
		{description: "short marker", fixed: good, access: [4][]byte{good}, want: []Expectation{{Port: 9002, Marker: marker[:31]}}, expected: "unknown flow or stale marker"},
		{description: "marker on an unused port", fixed: good, access: [4][]byte{good}, want: []Expectation{{Port: 9003, Marker: marker}}, expected: "unknown flow or stale marker"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			var access [4]io.Reader
			for i, b := range tc.access {
				if b == nil {
					b = empty
				}
				access[i] = bytes.NewReader(b)
			}
			size := tc.nonceSize
			if size == 0 {
				size = 4
			}
			evidence, err := Verify(bytes.NewReader(tc.fixed), access, tc.want, size)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tc.expected {
				t.Fatalf("Verify error = %q, expected %q (evidence %+v)", got, tc.expected, evidence)
			}
			if tc.expected == "" && evidence != (Evidence{Flows: 1, Packets: 6, Markers: 1}) {
				t.Fatalf("evidence = %+v", evidence)
			}
		})
	}
}
