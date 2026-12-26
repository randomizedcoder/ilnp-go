package ilnpwire

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

// The two copies of record 14 are byte-identical. A journal naming the
// second copy must fail even though dropping either yields equal counts.
func TestDelivery(t *testing.T) {
	var want []Expectation
	var events []QueueEvent
	router := [][]byte{segment(false, 0, 2, ""), segment(true, 0, 18, "")}
	server := slices.Clone(router)
	var held, pendingEcho []byte
	for seq := 1; seq <= 24; seq++ {
		marker := fmt.Sprintf("%032x", seq)
		var frame [64]byte
		binary.BigEndian.PutUint64(frame[:], uint64(seq))
		copy(frame[8:], marker)
		offset := 1 + 64*(seq-1)
		send := segment(false, offset, 24, string(frame[:]))
		echo := segment(true, offset, 24, string(frame[:]))
		router = append(router, send)
		if seq != 12 {
			want = append(want, Expectation{Port: 9002, Marker: marker})
		}
		switch seq {
		case 11:
			held, pendingEcho = send, echo
			events = append(events, QueueEvent{"hold", "r0", 12, 13, send, 1, 4})
			continue
		case 12:
			want[10].Pair = marker
			router = append(router, pendingEcho)
			server = append(server, send, held, pendingEcho)
			events = append(events, QueueEvent{"pass", "r0", 13, 12, send, 2, 3})
		case 13:
			server = append(server, send)
			events = append(events, QueueEvent{"delay", "r0", 14, 14, send, 5, 25000005})
		case 14:
			router = append(router, send)
			server = append(server, send)
			events = append(events, QueueEvent{"drop", "r0", 15, 0, send, 25000006, 0})
		default:
			server = append(server, send)
		}
		router = append(router, echo)
		server = append(server, echo)
	}
	change := func(edit func([]QueueEvent)) []QueueEvent {
		edited := slices.Clone(events)
		edit(edited)
		return edited
	}
	unordered := slices.Clone(server)
	unordered[22], unordered[23] = unordered[23], unordered[22]
	for _, tc := range []struct {
		class, description string
		records            []QueueEvent
		received           [][]byte
		expected           string
	}{
		{"lower boundary", "exactly 25 ms with a clean retry", events, server, ""},
		{"positive", "router decrements hop limit", change(func(e []QueueEvent) {
			e[3].Packet = bytes.Clone(e[3].Packet)
			e[3].Packet[7]--
		}), server, ""},
		{"negative", "missing drop", events[:3], server, "incomplete queue schedule"},
		{"negative", "extra drop", append(slices.Clone(events), events[3]), server, "incomplete queue schedule"},
		{"negative", "loss on wrong interface", change(func(e []QueueEvent) { e[3].Ingress = "rs" }), server, "unexpected queue event"},
		{"negative", "reverse direction", change(func(e []QueueEvent) { e[0].Packet = pendingEcho }), server, "marker or direction"},
		{"negative", "wrong nonce", change(func(e []QueueEvent) {
			e[2].Packet = bytes.Clone(e[2].Packet)
			e[2].Packet[47]++
		}), server, "identity mismatch"},
		{"corner", "charge loss to retransmission", change(func(e []QueueEvent) { e[3].Ordinal++ }), server, "earlier occurrence"},
		{"lower boundary", "one nanosecond short", change(func(e []QueueEvent) { e[2].OutputNS-- }), server, "short delay"},
		{"corner", "release before second packet", change(func(e []QueueEvent) { e[0].OutputNS = 2 }), server, "invalid release order"},
		{"negative", "wrong output occurrence", change(func(e []QueueEvent) { e[2].Delivered++ }), server, "delivery occurrence"},
		{"negative", "drop with reported output", change(func(e []QueueEvent) { e[3].Delivered = 15 }), server, "drop has output"},
		{"negative", "pair arrived in source order", events, unordered, "server delivery order"},
		{"negative", "extra identical copy", events, slices.Insert(slices.Clone(server), 28, events[3].Packet), "server delivery order"},
		{"negative", "lost last echo", events, server[:len(server)-1], "missing fixed packet"},
		{"negative", "lost last request", events, server[:len(server)-2], "missing server deliveries"},
	} {
		t.Run(tc.class+"/"+tc.description, func(t *testing.T) {
			t.Logf("expected error %q", tc.expected)
			pre := capture(router...)
			access := [4]io.Reader{bytes.NewReader(pre), bytes.NewReader(capture()), bytes.NewReader(capture()), bytes.NewReader(capture())}
			got, err := VerifyDelivery(bytes.NewReader(pre), bytes.NewReader(capture(tc.received...)), access,
				want, 4, []uint16{9002}, "T09-T01", tc.records)
			if tc.expected != "" {
				if err == nil || !strings.Contains(err.Error(), tc.expected) {
					t.Fatalf("got %v, want %q", err, tc.expected)
				}
			} else if err != nil || got != (Evidence{Flows: 1, Packets: 50, Markers: 24}) {
				t.Fatalf("unexpected evidence %+v, %v", got, err)
			}
		})
	}
}
