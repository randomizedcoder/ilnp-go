package ilnpwire

import (
	"bytes"
	"encoding/binary"
	"io"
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
