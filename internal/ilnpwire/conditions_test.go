package ilnpwire

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestLinkConditions(t *testing.T) {
	for _, tc := range []struct {
		class, scenario, description string
		edit                         func([][]byte, []QueueEvent) []QueueEvent
		expected                     string
	}{
		{"positive", "MOVE-011/25ms", "overlap echo and withdrawal delayed", nil, ""},
		{"upper boundary", "MOVE-011/100ms", "exactly 100 ms each", nil, ""},
		{"corner", "MOVE-014", "only first post-cut request held", nil, ""},
		{"lower boundary", "MOVE-011/25ms", "one ns short on withdrawal", func(_ [][]byte, e []QueueEvent) []QueueEvent {
			e[1].OutputNS--
			return e
		}, "short or overlapping"},
		{"lower boundary", "MOVE-014", "one ns short on interruption", func(_ [][]byte, e []QueueEvent) []QueueEvent {
			e[0].OutputNS--
			return e
		}, "short or overlapping"},
		{"negative", "MOVE-011/100ms", "queue inactive at withdrawal", func(_ [][]byte, e []QueueEvent) []QueueEvent {
			return e[:1]
		}, "missing condition event"},
		{"negative", "MOVE-011/25ms", "overlapping FIFO events", func(_ [][]byte, e []QueueEvent) []QueueEvent {
			e[1].InputNS = e[0].OutputNS - 1
			return e
		}, "short or overlapping"},
		{"negative", "MOVE-014", "later occurrence", func(_ [][]byte, e []QueueEvent) []QueueEvent {
			e[0].Ordinal++
			return e
		}, "wrong condition packet"},
		{"negative", "MOVE-014", "different request bytes", func(_ [][]byte, e []QueueEvent) []QueueEvent {
			e[0].Packet = e[0].Packet[:48]
			return e
		}, "wrong condition packet"},
		{"negative", "MOVE-014", "second interruption", func(_ [][]byte, e []QueueEvent) []QueueEvent {
			return append(e, e[0])
		}, "unused event"},
		{"corner", "MOVE-011/100ms", "server receives last two requests reversed", func(server [][]byte, e []QueueEvent) []QueueEvent {
			n := len(server)
			server[n-2], server[n-4] = server[n-4], server[n-2]
			return e
		}, "server delivery order"},
	} {
		t.Run(tc.scenario+"/"+tc.description, func(t *testing.T) {
			t.Logf("%s, expected error %q", tc.class, tc.expected)
			server, router, want, _ := recoveryFixture(t, tc.scenario)
			// The fixture has a SYN, ten requests and an offer before
			// the overlap request (13), withdrawal (14) and new data (15).
			event := func(action string, n int, duration time.Duration) QueueEvent {
				start := int64(n) * int64(time.Second)
				return QueueEvent{Action: action, Ingress: "rs", Ordinal: n, Delivered: n,
					InputNS: start, OutputNS: start + int64(duration), Packet: router[2*(n-1)]}
			}
			delay := 25 * time.Millisecond
			if tc.scenario == "MOVE-011/100ms" {
				delay = 100 * time.Millisecond
			}
			events := []QueueEvent{event("delay", 13, delay), event("delay", 14, delay)}
			if tc.scenario == "MOVE-014" {
				events = []QueueEvent{event("interrupt", 15, 250*time.Millisecond)}
			}
			if tc.edit != nil {
				events = tc.edit(server, events)
			}
			got, err := VerifyDelivery(bytes.NewReader(capture(router...)), bytes.NewReader(capture(server...)),
				accessCaptures(t, router), want, 4, []uint16{9002}, tc.scenario, events)
			if tc.expected != "" {
				if err == nil || !strings.Contains(err.Error(), tc.expected) {
					t.Fatalf("got %v, want %q", err, tc.expected)
				}
			} else if err != nil || got.Flows != 1 || got.Markers != 21 || got.Exchanges != 2 || got.Packets != len(router) {
				t.Fatalf("unexpected result %+v, %v", got, err)
			}
		})
	}
}

func TestSeededDelay(t *testing.T) {
	for _, tc := range []struct {
		class, description string
		delay              int
		edit               func([]QueueEvent) []QueueEvent
		expected           string
	}{
		{"positive", "minimum delay on both odd moves", 25, nil, ""},
		{"corner", "return to the same delayed candidate", 100, nil, ""},
		{"lower boundary", "one ns short on second overlap", 100, func(q []QueueEvent) []QueueEvent { q[2].OutputNS--; return q }, "short or overlapping"},
		{"negative", "missed withdrawal", 25, func(q []QueueEvent) []QueueEvent { return q[:3] }, "missing delay"},
		{"negative", "wrong occurrence on reused path", 25, func(q []QueueEvent) []QueueEvent { q[2].Packet = q[0].Packet; return q }, "wrong condition packet"},
		{"negative", "delay on clean move", 25, func(q []QueueEvent) []QueueEvent { return append(q, q[3]) }, "unused delay"},
		{"upper boundary", "unscheduled delay", 101, nil, "invalid seeded move"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			t.Logf("%s: %s, expected error %q", tc.class, tc.description, tc.expected)
			server, router, want, _ := recoveryFixture(t, "SOAK-002")
			moves := []SeedMove{{3, tc.delay}, {2, 0}, {3, tc.delay}, {0, 0}}
			var events []QueueEvent
			// Each move has two updates and eleven marked requests.
			for _, n := range []int{13, 14, 39, 40} {
				start := int64(n) * int64(time.Second)
				events = append(events, QueueEvent{Action: "delay", Ingress: "rs", Ordinal: n, Delivered: n,
					InputNS: start, OutputNS: start + int64(tc.delay)*int64(time.Millisecond), Packet: router[2*(n-1)]})
			}
			if tc.edit != nil {
				events = tc.edit(events)
			}
			got, err := VerifySeeded(bytes.NewReader(capture(router...)), bytes.NewReader(capture(server...)), accessCaptures(t, router), want, 4, 0, []uint16{9002}, moves, events)
			if tc.expected != "" {
				if err == nil || !strings.Contains(err.Error(), tc.expected) {
					t.Fatalf("got %v want %s", err, tc.expected)
				}
			} else if err != nil || got.Markers != 54 || got.Exchanges != 8 {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}
