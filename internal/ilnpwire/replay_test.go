package ilnpwire

import (
	"bytes"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestReplayDrops(t *testing.T) {
	const marker = "11112222333344445555666677778888"
	syn := segment(false, 0, 2, "")
	response := segment(true, 0, 18, "")
	request := segment(false, 1, 24, marker)
	echo := segment(true, 1, 24, marker)
	good := capture(syn, response, request, echo)
	retry := capture(syn, response, request, request, echo)
	reverse := capture(syn, response, request, echo, echo)
	// The journal may be recorded after the router decrements the hop limit.
	first := Drop{"send", "r0", 2, bytes.Clone(request)}
	first.Packet[7]--
	reply := Drop{"reply", "rs", 2, echo}
	wrong := first
	wrong.Packet = bytes.Clone(first.Packet)
	wrong.Packet[47]++
	delivered := Evidence{Flows: 1, Packets: 4, Markers: 1}
	for _, tc := range []struct {
		id, class, description string
		access, fixed          []byte
		planned                []string
		records                []Drop
		expected               string
	}{
		{"TRACE-006/missing", "negative", "scheduled loss has no record", retry, good, []string{"send"}, nil, "unexplained packet loss"},
		{"TRACE-006/extra", "negative", "second event was never scheduled", retry, good, []string{"send"}, []Drop{first, reply}, "unused event"},
		{"TRACE-006/wrong", "negative", "record has a different nonce", retry, good, []string{"send"}, []Drop{wrong}, "packet identity mismatch"},
		{"TRACE-007", "positive", "lossless replay gives identical evidence", good, good, nil, nil, ""},
		{"retry", "positive", "deliver only the retransmission", retry, good, []string{"send"}, []Drop{first}, ""},
		{"reverse", "positive", "server retransmits a dropped echo", good, reverse, []string{"reply"}, []Drop{reply}, ""},
		{"both", "corner", "preserve the journal order across interfaces", retry, reverse, []string{"send", "reply"}, []Drop{first, reply}, ""},
		{"no-loss", "negative", "packet declared dropped also reached egress", good, good, []string{"send"}, []Drop{first}, "missing access packet"},
		{"no-event", "negative", "no matching ingress occurrence", retry, good, []string{"send"}, []Drop{{"send", "r0", 4, request}}, "unused event"},
		{"wrong-side", "negative", "egress cannot count as ingress", retry, good, []string{"send"}, []Drop{{"send", "rs", 2, request}}, "packet identity mismatch"},
		{"wrong-order", "negative", "journal disagrees with schedule", retry, reverse, []string{"reply", "send"}, []Drop{first, reply}, "unexpected event"},
		{"duplicate", "negative", "same event ID twice", retry, reverse, []string{"send", "send"}, []Drop{first, first}, "unexpected event"},
		{"repeat", "negative", "cannot consume one ingress twice", retry, good, []string{"send", "again"}, []Drop{first, {"again", "r0", 2, request}}, "out-of-order drop"},
		{"short", "lower boundary", "journal omits the IPv6 header", retry, good, []string{"send"}, []Drop{{"send", "r0", 2, request[:39]}}, "invalid drop record"},
		{"unrecorded", "negative", "no drop schedule preserves exact counts", retry, good, nil, nil, "missing fixed packet"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			t.Logf("%s: %s, expected error %q", tc.class, tc.description, tc.expected)
			want := []Expectation{{Port: 9002, Marker: marker}}
			records := slices.Clone(tc.records)
			for i := range records {
				records[i].Packet = bytes.Clone(records[i].Packet)
			}
			fixed, access := bytes.Clone(tc.fixed), bytes.Clone(tc.access)
			for run := 1; run <= 2; run++ {
				ports := [4]io.Reader{bytes.NewReader(access)}
				for i := 1; i < len(ports); i++ {
					ports[i] = bytes.NewReader(capture())
				}
				got, err := ReplayDrops(bytes.NewReader(fixed), ports, want, 4, 0, tc.planned, records)
				if !bytes.Equal(access, tc.access) || !bytes.Equal(fixed, tc.fixed) || !reflect.DeepEqual(tc.records, records) {
					t.Fatal("replay changed input evidence")
				}
				if tc.expected != "" {
					if err == nil || !strings.Contains(err.Error(), tc.expected) {
						t.Fatalf("run %d: got %v, want %q", run, err, tc.expected)
					}
					continue
				}
				expected := ReplayEvidence{Evidence: delivered, Bytes: [2]int{32, 32}, DropIDs: tc.planned}
				if err != nil || !reflect.DeepEqual(got, expected) {
					t.Fatalf("run %d: got %+v, %v, want %+v", run, got, err, expected)
				}
			}
		})
	}
}

func TestDroppedAcknowledgment(t *testing.T) {
	const marker = "11112222333344445555666677778888"
	tcp := [][]byte{segment(false, 0, 2, ""), segment(true, 0, 18, ""), segment(false, 1, 24, marker), segment(true, 1, 24, marker)}
	offer := fixture(t, update)
	answer := bytes.Clone(offer)
	copy(answer[8:24], offer[24:40])
	copy(answer[24:40], offer[8:24])
	answer[47] = 9
	answer[53] = 2
	answer[51]-- // The operation byte is the only change to the ICMPv6 sum.
	fixed := capture(append(tcp, offer, answer)...)
	want := []Expectation{{Port: 9002, Marker: marker}, {Link: 1, Set: []int{1}}}
	for _, dropped := range []bool{false, true} {
		access := [4]io.Reader{bytes.NewReader(capture(tcp...)), bytes.NewReader(capture(offer, answer)), bytes.NewReader(capture()), bytes.NewReader(capture())}
		var ids []string
		var events []Drop
		if dropped {
			ids = []string{"ack"}
			events = []Drop{{"ack", "rs", 3, answer}}
			access[1] = bytes.NewReader(capture(offer))
		}
		got, err := ReplayDrops(bytes.NewReader(fixed), access, want, 4, 0, ids, events)
		if dropped {
			if err == nil || !strings.Contains(err.Error(), "missing update and acknowledgement") {
				t.Fatalf("dropped reply counted toward publication: %+v, %v", got, err)
			}
		} else if err != nil || got.Exchanges != 1 {
			t.Fatalf("delivered reply: %+v, %v", got, err)
		}
	}
}
