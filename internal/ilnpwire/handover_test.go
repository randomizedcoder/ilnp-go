package ilnpwire

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net/netip"
	"slices"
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
		for len(part) >= 2 {
			sum += uint32(binary.BigEndian.Uint16(part))
			part = part[2:]
		}
		if len(part) == 1 {
			sum += uint32(part[0]) << 8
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
	single := capture(syn, response, segment(false, 1, 24, marker), echo)
	split := capture(syn, response, segment(false, 1, 24, marker[:31]), segment(false, 32, 24, marker[31:]), echo)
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
		id, class, description string
		fixed                  []byte
		access                 [4][]byte
		want                   []Expectation
		nonceSize              int
		expected               string
		packets                int
	}{
		{id: "TRACE-001", class: "positive", description: "reordered retransmission with wrap", fixed: good, access: [4][]byte{good}, want: want, expected: "", packets: 6},
		{id: "TRACE-002/reconnect", class: "negative", description: "reconnect", fixed: reconnect, access: [4][]byte{reconnect}, want: want, expected: "new handshake"},
		{id: "TRACE-002/stale-marker", class: "negative", description: "stale marker", fixed: good, access: [4][]byte{good}, want: []Expectation{request, request}, expected: "unknown flow or stale marker"},
		{id: "TRACE-002/missing-LU", class: "negative", description: "absent update", fixed: good, access: [4][]byte{good}, want: []Expectation{request, {Set: []int{1, 0}}}, expected: "missing update and acknowledgement for [1 0] via r0"},
		{id: "TRACE-002/wrong-link", class: "negative", description: "wrong link", fixed: good, access: [4][]byte{good}, want: []Expectation{{Link: 1, Port: 9002, Marker: marker}}, expected: "marker out of order or on wrong link"},
		{description: "silent downgrade", fixed: downgrade, access: [4][]byte{downgrade}, want: want, expected: "plain TCP on a strict port"},
		{id: "TRACE-003/access", class: "negative", description: "capture loss on the access link", fixed: good, access: [4][]byte{capture(syn, response, first, second, echo)}, want: want, expected: "missing access packet"},
		{id: "TRACE-003/fixed", class: "negative", description: "capture loss on the fixed link", fixed: capture(syn, response, first, second, echo), access: [4][]byte{good}, want: want, expected: "missing fixed packet"},
		{id: "TRACE-002/conflict", class: "negative", description: "conflicting bytes", fixed: conflict, access: [4][]byte{conflict}, want: want, expected: "conflicting retransmission"},
		{description: "nonce changes mid-flow", fixed: capture(syn, response, first, forged, echo), access: [4][]byte{capture(syn, response, first, forged, echo)}, want: want, expected: "nonce mismatch"},
		{description: "12-byte nonce expected", fixed: good, access: [4][]byte{good}, want: want, nonceSize: 12, expected: "unexpected nonce size"},
		{description: "reset ends the flow", fixed: capture(syn, response, first, second, echo, reset), access: [4][]byte{capture(syn, response, first, second, echo, reset)}, want: want, expected: "connection terminated"},
		// No SYN means no nonce was learned, so the first check to fail is the nonce.
		{description: "FIN ends the flow", fixed: capture(syn, response, first, second, echo, fin), access: [4][]byte{capture(syn, response, first, second, echo, fin)}, want: want, expected: "connection terminated"},
		{description: "data without a handshake", fixed: capture(first, second, echo), access: [4][]byte{capture(first, second, echo)}, want: want, expected: "nonce mismatch"},
		{description: "second flow without a handshake", fixed: capture(syn, response, first, second, echo, other), access: [4][]byte{capture(syn, response, first, second, echo, other)}, want: want, expected: "missing client SYN"},
		{description: "port outside the lab", fixed: capture(wrongPort), access: [4][]byte{capture(wrongPort)}, want: want, expected: "unexpected port 9001"},
		{id: "TRACE-002/changed-port", class: "negative", description: "client port changes", fixed: capture(syn, response, movedClient), access: [4][]byte{capture(syn, response, movedClient)}, want: want, expected: "changed client port"},
		{description: "SYN-ACK acknowledges the wrong sequence", fixed: capture(syn, badAck), access: [4][]byte{capture(syn, badAck)}, want: want, expected: "unexpected handshake"},
		{description: "echo never seen", fixed: capture(syn, response, first, second), access: [4][]byte{capture(syn, response, first, second)}, want: want, expected: "echo mismatch"},
		{description: "packets on the wrong access port", fixed: good, access: [4][]byte{empty, good}, want: want, expected: "unexpected path on r1"},
		{description: "unknown identifier", fixed: capture(stranger), access: [4][]byte{capture(stranger)}, want: want, expected: "unexpected path on r0"},
		{description: "no expectations", fixed: good, access: [4][]byte{good}, want: nil, expected: "missing marker evidence"},
		{description: "link beyond r3", fixed: good, access: [4][]byte{good}, want: []Expectation{{Link: 4, Port: 9002, Marker: marker}}, expected: "invalid link"},
		{id: "TRACE-005/31", class: "lower boundary", description: "short marker", fixed: good, access: [4][]byte{good}, want: []Expectation{{Port: 9002, Marker: marker[:31]}}, expected: "unknown flow or stale marker"},
		{id: "TRACE-005/32", class: "positive", description: "complete marker", fixed: single, access: [4][]byte{single}, want: want, packets: 4},
		{id: "TRACE-005/33", class: "upper boundary", description: "long marker", fixed: good, access: [4][]byte{good}, want: []Expectation{{Port: 9002, Marker: marker + "0"}}, expected: "unknown flow or stale marker"},
		{id: "TRACE-005/split", class: "corner", description: "split marker", fixed: split, access: [4][]byte{split}, want: want, packets: 5},
		{description: "marker on an unused port", fixed: good, access: [4][]byte{good}, want: []Expectation{{Port: 9003, Marker: marker}}, expected: "unknown flow or stale marker"},
	} {
		name := tc.id
		if name == "" {
			name = tc.description
		}
		t.Run(name, func(t *testing.T) {
			t.Logf("%s: %s, want error=%q and %d packets on success", tc.class, tc.description, tc.expected, tc.packets)
			// Keep the shared fixture pristine and check the bytes supplied
			// to Verify even when it returns early.
			reader := func(b []byte) io.Reader {
				data := bytes.Clone(b)
				t.Cleanup(func() {
					if !bytes.Equal(data, b) {
						t.Error("Verify changed capture bytes")
					}
				})
				return bytes.NewReader(data)
			}
			var access [4]io.Reader
			for i, b := range tc.access {
				if b == nil {
					b = empty
				}
				access[i] = reader(b)
			}
			size := tc.nonceSize
			if size == 0 {
				size = 4
			}
			evidence, err := Verify(reader(tc.fixed), access, tc.want, size)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tc.expected {
				t.Fatalf("Verify error = %q, expected %q (evidence %+v)", got, tc.expected, evidence)
			}
			if tc.expected == "" && evidence != (Evidence{Flows: 1, Packets: tc.packets, Markers: 1}) {
				t.Fatalf("evidence = %+v", evidence)
			}
		})
	}
}

func TestStreamBudget(t *testing.T) {
	for _, tt := range []struct {
		end                   int
		description, expected string
	}{
		{4194303, "last byte below budget", ""},
		{4194304, "exact fit", ""},
		{4194305, "one byte too many", "sequence range outside lab budget"},
	} {
		t.Run(fmt.Sprintf("TRACE-004/%d", tt.end), func(t *testing.T) {
			t.Logf("upper boundary: %s, exclusive end=%d, want error=%q", tt.description, tt.end, tt.expected)
			var s stream
			if err := s.add(segment(false, 0, 2, "")[48:], 0, 1); err != nil {
				t.Fatal(err)
			}
			// Preallocate the three backing arrays to avoid repeated growth
			// while the stream fills the gap before the final byte.
			if tt.expected == "" {
				s.data = make([]byte, 0, tt.end)
				s.links = make([]int, 0, tt.end)
				s.order = make([]int, 0, tt.end)
			}
			tcp := segment(false, tt.end, 24, "x")[48:]
			original := bytes.Clone(tcp)
			err := s.add(tcp, 1, 2)
			if !bytes.Equal(tcp, original) {
				t.Fatal("input segment changed")
			}
			if tt.expected != "" {
				if err == nil || err.Error() != tt.expected || len(s.data) != 0 {
					t.Fatalf("err=%v length=%d, want %q and no data", err, len(s.data), tt.expected)
				}
				return
			}
			if err != nil || len(s.data) != tt.end || s.data[tt.end-1] != 'x' || s.links[tt.end-1] != 1 || s.order[tt.end-1] != 2 {
				t.Fatalf("err=%v length=%d, want final byte x at end=%d on link 1 in packet 2", err, len(s.data), tt.end)
			}
		})
	}
}

func TestHandshakeLink(t *testing.T) {
	const marker = "11112222333344445555666677778888"
	// Locator changes leave the ILNP TCP checksum untouched.
	on3 := func(server bool, offset int, flags byte, data string) []byte {
		b := segment(server, offset, flags, data)
		if server {
			b[31] = 3
		} else {
			b[15] = 3
		}
		return b
	}
	syn := on3(false, 0, 2, "")
	data := on3(false, 1, 24, marker)
	echo := on3(true, 1, 24, marker)
	want := []Expectation{{Link: 3, Port: 9002, Marker: marker}}
	for _, tt := range []struct {
		description string
		start       int
		split       bool
		expected    string
	}{
		{"reverse starts on 3", 3, false, ""},
		{"default still requires 0", 0, false, "missing client SYN"},
		{"SYN-ACK uses another link", 3, true, "unexpected handshake"},
		{"below range", -1, false, "invalid initial link -1"},
		{"above range", 4, false, "invalid initial link 4"},
	} {
		t.Run(tt.description, func(t *testing.T) {
			response := on3(true, 0, 18, "")
			var access [4]io.Reader
			for i := range access {
				access[i] = bytes.NewReader(capture())
			}
			if tt.split {
				response = segment(true, 0, 18, "")
				access[0] = bytes.NewReader(capture(response))
				access[3] = bytes.NewReader(capture(syn, data, echo))
			} else {
				access[3] = bytes.NewReader(capture(syn, response, data, echo))
			}
			result, err := VerifyFrom(bytes.NewReader(capture(syn, response, data, echo)), access, want, 4, tt.start)
			if tt.expected != "" {
				if err == nil || err.Error() != tt.expected {
					t.Fatalf("got %v, want %s", err, tt.expected)
				}
			} else if err != nil || result != (Evidence{Flows: 1, Packets: 4, Markers: 1}) {
				t.Fatalf("got %+v, %v", result, err)
			}
		})
	}
}

func TestScheduledPorts(t *testing.T) {
	const first, second = "11112222333344445555666677778888", "88887777666655554444333322221111"
	flow := func(client, listener uint16, marker string) [][]byte {
		packets := [][]byte{segment(false, 0, 2, ""), segment(true, 0, 18, ""),
			segment(false, 1, 24, marker), segment(true, 1, 24, marker)}
		for i, p := range packets {
			src, dst := client, listener
			if i%2 == 1 {
				src, dst = dst, src
			}
			binary.BigEndian.PutUint16(p[48:], src)
			binary.BigEndian.PutUint16(p[50:], dst)
			reseal(p)
		}
		return packets
	}
	plain := func(src, dst uint16) []byte {
		p := segment(false, 0, 2, "")
		p[6] = 6
		binary.BigEndian.PutUint16(p[4:], 20)
		copy(p[40:], p[48:])
		binary.BigEndian.PutUint16(p[40:], src)
		binary.BigEndian.PutUint16(p[42:], dst)
		return p[:60]
	}
	low := flow(40567, 1, first)
	both := slices.Concat(low, flow(40568, 65535, second))
	want := []Expectation{{Port: 1, Marker: first}, {Port: 65535, Marker: second}}
	ports := []uint16{1, 65535}
	for _, tc := range []struct {
		class, description string
		ports              []uint16
		packets            [][]byte
		want               []Expectation
		expected           string
	}{
		{"positive", "two distinct streams", ports, both, want, ""},
		{"lower boundary", "first valid port", ports[:1], low, want[:1], ""},
		{"upper boundary", "last valid port", ports[1:], both[4:], want[1:], ""},
		{"corner", "ordinary client uses a listener number", ports, append(both, plain(65535, 9001)), want, ""},
		{"negative", "plain TCP on declared listener", ports, append(both, plain(40569, 65535)), want, "plain TCP on a strict port"},
		{"negative", "absent listener", ports, low, want, "unknown flow or stale marker"},
		{"negative", "missing marker journal entry", ports, both, want[:1], "missing marker for port 65535"},
		{"negative", "undeclared flow", ports[:1], both, want[:1], "unexpected port 65535"},
		{"negative", "duplicate listener", []uint16{1, 1}, low, want[:1], "invalid or duplicate scenario port 1"},
		{"negative", "ordinary listener", []uint16{9001}, low, want[:1], "invalid or duplicate scenario port 9001"},
		{"negative", "zero listener", []uint16{0}, low, want[:1], "invalid or duplicate scenario port 0"},
		{"negative", "empty schedule", nil, low, want[:1], "missing scenario ports"},
	} {
		t.Run(tc.class+"/"+tc.description, func(t *testing.T) {
			data := capture(tc.packets...)
			access := [4]io.Reader{bytes.NewReader(data), bytes.NewReader(capture()), bytes.NewReader(capture()), bytes.NewReader(capture())}
			got, err := VerifyPorts(bytes.NewReader(data), access, tc.want, 4, 0, tc.ports)
			if tc.expected != "" {
				if err == nil || err.Error() != tc.expected {
					t.Fatalf("got %v, want %s", err, tc.expected)
				}
				return
			}
			n := len(tc.ports)
			if err != nil || got != (Evidence{Flows: n, Packets: 4 * n, Markers: n}) {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestCStreamSummary(t *testing.T) {
	const marker = "11112222333344445555666677778888"
	// C probe vectors for one marked record and a following unmarked tick.
	record := func(n uint64, payload string) string {
		var b [64]byte
		binary.BigEndian.PutUint64(b[:], n)
		copy(b[8:], payload)
		return string(b[:])
	}
	first := record(1, marker+"\n")
	both := first + record(2, "")
	for _, tc := range []struct {
		class, description string
		data               string
		summary            StreamSummary
		expected           string
	}{
		{"lower boundary", "one marked record", first, StreamSummary{40567, 1, "7ece7e98c6ba3058"}, ""},
		{"positive", "tick after last marker", both, StreamSummary{40567, 2, "96be580e5e6f60fe"}, ""},
		{"corner", "repeated sequence", first + record(1, ""), StreamSummary{40567, 2, ""}, "port 9002: record sequence 1, expected 2"},
		{"negative", "skipped sequence", first + record(3, ""), StreamSummary{40567, 2, ""}, "port 9002: record sequence 3, expected 2"},
		{"upper boundary", "one byte over", first + "x", StreamSummary{40567, 1, ""}, "port 9002: got 65 bytes, expected 1 complete records"},
		{"negative", "wrong count", both, StreamSummary{40567, 1, ""}, "port 9002: got 128 bytes, expected 1 complete records"},
		{"negative", "wrong tuple", first, StreamSummary{40568, 1, ""}, "port 9002: client port 40567, expected 40568"},
		{"negative", "wrong digest", first, StreamSummary{40567, 1, "0000000000000000"}, "port 9002: stream digest 7ece7e98c6ba3058, expected 0000000000000000"},
	} {
		t.Run(tc.class+"/"+tc.description, func(t *testing.T) {
			// Split through the marker and replay one TCP segment twice.
			part := segment(false, 1, 24, tc.data[:16])
			data := capture(segment(false, 0, 2, ""), segment(true, 0, 18, ""), part, part,
				segment(false, 17, 24, tc.data[16:]), segment(true, 1, 24, tc.data))
			access := [4]io.Reader{bytes.NewReader(data), bytes.NewReader(capture()), bytes.NewReader(capture()), bytes.NewReader(capture())}
			want := []Expectation{{Port: 9002, Marker: marker, Stream: &tc.summary}}
			got, err := Verify(bytes.NewReader(data), access, want, 4)
			if tc.expected != "" {
				if err == nil || err.Error() != tc.expected {
					t.Fatalf("got %v, want %q", err, tc.expected)
				}
			} else if err != nil || got != (Evidence{Flows: 1, Packets: 6, Markers: 1}) {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}
