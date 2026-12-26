package ilnpwire

import (
	"bytes"
	"encoding/binary"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestControlProof(t *testing.T) {
	const first, second = "11112222333344445555666677778888", "88887777666655554444333322221111"
	frame := func(seq uint64, marker string, flag byte) string {
		var b [64]byte
		binary.BigEndian.PutUint64(b[:], seq)
		copy(b[8:], marker)
		b[63] = flag
		return string(b[:])
	}
	a, b := frame(1, first, 0), frame(2, second, 0)
	idle, closeData := frame(1, first, 1), frame(1, first, 2)
	pair := []Expectation{{Port: 9002, Marker: first, Pair: second}}
	resume := []Expectation{{Port: 9002, Marker: first, Control: "idle", Sequence: 1},
		{Port: 9002, Marker: second, Control: "resume", Sequence: 2}}
	closePlan := []Expectation{{Port: 9002, Marker: first, Control: "close", Sequence: 1}}
	send := func(offset int, data string) []byte { return segment(false, offset, 24, data) }
	echo := func(data string) []byte { return segment(true, 1, 24, data) }
	fin, reply := segment(false, 65, 17, ""), segment(true, 65, 17, "")
	for _, tc := range []struct {
		class, description string
		want               []Expectation
		payload            [][]byte
		expected           string
	}{
		{"positive", "two writes and coalesced echo", pair, [][]byte{send(1, a), send(65, b), echo(a + b)}, ""},
		{"negative", "one data segment", pair, [][]byte{send(1, a+b), echo(a + b)}, "expected two distinct data segments"},
		{"negative", "second marker missing", pair, [][]byte{send(1, a), echo(a)}, "unexpected pipeline records"},
		{"corner", "resume at next sequence", resume, [][]byte{send(1, idle), echo(idle), send(65, b), segment(true, 65, 24, b)}, ""},
		{"negative", "unmarked idle", resume, [][]byte{send(1, a+b), echo(a + b)}, "missing idle flag"},
		{"negative", "idle without resume", resume[:1], [][]byte{send(1, idle), echo(idle)}, "missing resume"},
		{"positive", "orderly close", closePlan, [][]byte{send(1, closeData), echo(closeData), fin, reply}, ""},
		{"corner", "retransmitted FIN", closePlan, [][]byte{send(1, closeData), echo(closeData), fin, fin, reply}, ""},
		{"negative", "server FIN absent", closePlan, [][]byte{send(1, closeData), echo(closeData), fin}, "missing or premature FIN"},
		{"negative", "early client FIN", closePlan, [][]byte{send(1, closeData), fin, echo(closeData), reply}, "missing or premature FIN"},
		{"negative", "ordinary close must wait for echo", closePlan, [][]byte{segment(false, 1, 25, closeData), echo(closeData), reply}, "invalid FIN"},
		{"negative", "wrong FIN sequence", closePlan, [][]byte{send(1, closeData), echo(closeData), segment(false, 64, 17, ""), reply}, "invalid FIN"},
		{"negative", "RST despite close plan", closePlan, [][]byte{send(1, closeData), echo(closeData), segment(false, 65, 20, "")}, "connection terminated"},
		{"negative", "unmarked close", closePlan, [][]byte{send(1, a), echo(a), fin, reply}, "unexpected final record"},
	} {
		t.Run(tc.class+"/"+tc.description, func(t *testing.T) {
			packets := [][]byte{segment(false, 0, 2, ""), segment(true, 0, 18, "")}
			packets = append(packets, tc.payload...)
			data := capture(packets...)
			access := [4]io.Reader{bytes.NewReader(data), bytes.NewReader(capture()), bytes.NewReader(capture()), bytes.NewReader(capture())}
			markers := len(tc.want)
			if tc.want[0].Pair != "" {
				markers++
			}
			got, err := Verify(bytes.NewReader(data), access, tc.want, 4)
			if tc.expected != "" {
				if err == nil || err.Error() != tc.expected {
					t.Fatalf("got %v, want %q", err, tc.expected)
				}
			} else if err != nil || got.Flows != 1 || got.Markers != markers {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestBulkProof(t *testing.T) {
	const marker = "11112222333344445555666677778888"
	var block [4096]byte
	for i := range 64 {
		binary.BigEndian.PutUint64(block[i*64:], uint64(i+1))
	}
	copy(block[8:], marker)
	block[63] = 3
	part := func(server bool, start, end int) []byte {
		b := segment(server, start+1, 24, string(make([]byte, 12))+string(block[start:end]))
		b[60] = 0x80
		copy(b[68:], []byte{1, 1, 8, 10})
		return reseal(b)
	}
	a, b, c := part(false, 0, 1420), part(false, 1420, 2840), part(false, 2840, 4096)
	x, y, z := part(true, 0, 1420), part(true, 1420, 2840), part(true, 2840, 4096)
	bad := func(p []byte) []byte { return with(p, func(d []byte) { d[80+64]++ }) }
	for _, tc := range []struct {
		class, description string
		payload            [][]byte
		expected           string
	}{
		{"positive", "block split across records", [][]byte{a, b, c, x, y, z}, ""},
		{"boundary", "short by one byte", [][]byte{a, b, part(false, 2840, 4095), x, y, z}, "missing bulk records"},
		{"negative", "missing timestamp", [][]byte{with(a, func(d []byte) { d[70] = 0 }), b, c, x, y, z}, "unexpected data options on r0"},
		{"negative", "same sequence gap both ways", [][]byte{bad(a), b, c, bad(x), y, z}, "bulk record sequence mismatch"},
		{"corner", "early echo", [][]byte{a, b, x, c, y, z}, "premature bulk echo"},
	} {
		t.Run(tc.class+"/"+tc.description, func(t *testing.T) {
			packets := append([][]byte{segment(false, 0, 2, ""), segment(true, 0, 18, "")}, tc.payload...)
			data := capture(packets...)
			access := [4]io.Reader{bytes.NewReader(data), bytes.NewReader(capture()), bytes.NewReader(capture()), bytes.NewReader(capture())}
			want := []Expectation{{Port: 9002, Marker: marker, Control: "bulk", Sequence: 1}}
			got, err := Verify(bytes.NewReader(data), access, want, 4)
			if tc.expected != "" {
				if err == nil || err.Error() != tc.expected {
					t.Fatalf("got %v, want %q", err, tc.expected)
				}
				return
			}
			if err != nil || got.DataLengths == nil {
				t.Fatalf("got %+v, %v", got, err)
			}
			for _, sizes := range got.DataLengths[0] {
				if !slices.Equal(sizes, []int{1500, 1500, 1336}) {
					t.Fatalf("unexpected sizes %v", sizes)
				}
			}
		})
	}
}

func TestHalfCloseProof(t *testing.T) {
	const marker = "11112222333344445555666677778888"
	var block [4096]byte
	for i := range 64 {
		binary.BigEndian.PutUint64(block[i*64:], uint64(i+1))
	}
	copy(block[8:], marker)
	block[63] = 4
	send := segment(false, 1, 24, string(block[:]))
	echo := segment(true, 1, 24, string(block[:]))
	head := segment(false, 1, 24, string(block[:2840]))
	tail := segment(false, 2841, 25, string(block[2840:]))
	last := segment(true, 1, 25, string(block[:]))
	fin, reply := segment(false, 4097, 17, ""), segment(true, 4097, 17, "")
	for _, tc := range []struct {
		class, description string
		payload            [][]byte
		expected           string
	}{
		{"positive", "FIN before reverse block", [][]byte{send, fin, echo, reply}, ""},
		{"corner", "both FINs carry data", [][]byte{head, tail, last}, ""},
		{"corner", "retransmitted final data and FIN", [][]byte{head, tail, tail, echo, reply}, ""},
		{"boundary", "one byte after FIN", [][]byte{segment(false, 1, 25, string(block[:4095])), segment(false, 4096, 24, string(block[4095:])), last}, "invalid half-close"},
		{"negative", "FIN with reset", [][]byte{head, segment(false, 2841, 29, string(block[2840:])), last}, "invalid FIN"},
		{"corner", "retransmission at original offsets", [][]byte{send, fin, fin, echo, echo, reply}, ""},
		{"negative", "echo before client EOF", [][]byte{send, echo, fin, reply}, "invalid half-close"},
		{"negative", "missing server EOF", [][]byte{send, fin, echo}, "invalid half-close"},
		{"negative", "reset after FIN", [][]byte{send, fin, echo, reply, segment(true, 4098, 20, "")}, "connection terminated"},
		{"boundary", "one byte short", [][]byte{send, fin, segment(true, 1, 24, string(block[:4095]))}, "missing bulk data"},
		{"boundary", "duplicate final record", [][]byte{send, fin, echo, segment(true, 4097, 24, string(block[4032:])), segment(true, 4161, 17, "")}, "invalid half-close"},
	} {
		t.Run(tc.class+"/"+tc.description, func(t *testing.T) {
			packets := append([][]byte{segment(false, 0, 2, ""), segment(true, 0, 18, "")}, tc.payload...)
			data := capture(packets...)
			access := [4]io.Reader{bytes.NewReader(data), bytes.NewReader(capture()), bytes.NewReader(capture()), bytes.NewReader(capture())}
			want := []Expectation{{Port: 9002, Marker: marker, Control: "half-close", Sequence: 1}}
			got, err := Verify(bytes.NewReader(data), access, want, 4)
			if tc.expected != "" {
				if err == nil || !strings.Contains(err.Error(), tc.expected) {
					t.Fatalf("got %v, want %q", err, tc.expected)
				}
			} else if err != nil || got.Markers != 1 {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestTimestampOptions(t *testing.T) {
	ts := []byte{1, 1, 8, 10, 0, 0, 0, 1, 0, 0, 0, 2}
	for _, tc := range []struct {
		class, description string
		tail               []byte
		expected           bool
	}{
		{"positive", "timestamp alone", nil, true},
		{"corner", "duplicate SACK on final echo", []byte{1, 1, 5, 10, 0x33, 0x24, 0x81, 0xf2, 0x33, 0x24, 0x86, 0xea}, true},
		{"boundary", "three blocks fit", append([]byte{1, 1, 5, 26}, make([]byte, 24)...), true},
		{"boundary", "one byte missing", append([]byte{1, 1, 5, 10}, make([]byte, 7)...), false},
		{"negative", "empty SACK", []byte{1, 1, 5, 2}, false},
		{"negative", "wrong length", append([]byte{1, 1, 5, 18}, make([]byte, 8)...), false},
		{"negative", "unexpected option", append([]byte{1, 1, 6, 10}, make([]byte, 8)...), false},
	} {
		t.Run(tc.class+"/"+tc.description, func(t *testing.T) {
			if got := timestampOptions(slices.Concat(ts, tc.tail)); got != tc.expected {
				t.Fatalf("got %t, expected %t", got, tc.expected)
			}
		})
	}
}
