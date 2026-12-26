package ilnpwire

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net/netip"
	"strings"
	"testing"

	"github.com/randomizedcoder/ilnp-go/ilnpv6"
)

// Build captures independently of the live queue. In particular, both
// replies in the retry fixture have identical bytes and different ordinals.
func recoveryFixture(t *testing.T, scenario string) ([][]byte, [][]byte, []Expectation, []QueueEvent) {
	t.Helper()
	var pre, post [][]byte
	var want []Expectation
	var events []QueueEvent
	ordinal, seq := 0, 0
	add := func(ip []byte, action string) {
		pre = append(pre, ip)
		if [16]byte(ip[8:24]) == serverAddress {
			ordinal++
		}
		if action != "" {
			e := QueueEvent{Action: action, Ingress: "s0", Ordinal: ordinal, InputNS: int64(ordinal), Packet: ip}
			if action == "hold" {
				e.Delivered, e.OutputNS = ordinal, e.InputNS+1
			}
			events = append(events, e)
		}
		if action != "drop" {
			post = append(post, ip)
		}
	}
	add(segment(false, 0, 2, ""), "")
	add(segment(true, 0, 18, ""), "")
	echo := func(link, count int) {
		for range count {
			marker := fmt.Sprintf("f%030xe", seq+1)
			want = append(want, Expectation{Port: 9002, Link: link, Marker: marker})
			request := segment(false, 1+32*seq, 24, marker)
			reply := segment(true, 1+32*seq, 24, marker)
			request[15], reply[31] = byte(link), byte(link)
			add(request, "")
			add(reply, "")
			seq++
		}
	}
	exchange := func(via int, set []int, action string) {
		lu := ilnpv6.LocatorUpdate{Operation: ilnpv6.OpAdvertisement}
		for i, link := range set {
			entry := ilnpv6.LocatorEntry{Lifetime: 60, Preference: uint16(10 + i)}
			binary.BigEndian.PutUint64(entry.Locator[:], basePrefix+uint64(link))
			lu.Locators = append(lu.Locators, entry)
		}
		for _, reply := range []bool{false, true} {
			ip := segment(reply, 0, 2, "")[:48]
			ip[40] = 58
			if reply {
				ip[31] = byte(via)
				lu = lu.Ack()
			} else {
				ip[15] = byte(via)
			}
			data, err := lu.Marshal(netip.AddrFrom16([16]byte(ip[8:])), netip.AddrFrom16([16]byte(ip[24:])))
			if err != nil {
				t.Fatal(err)
			}
			binary.BigEndian.PutUint16(ip[4:], uint16(8+len(data)))
			if reply {
				add(append(ip, data...), action)
			} else {
				add(append(ip, data...), "")
			}
		}
		if action != "drop" {
			want = append(want, Expectation{Link: via, Set: set})
		}
	}
	echo(0, 10)
	target := 2
	switch scenario {
	case "SOAK-002":
		old := 0
		for _, next := range []int{3, 2, 3, 0} {
			exchange(old, []int{next, old}, "")
			echo(next, 1)
			exchange(next, []int{next}, "")
			echo(next, 10)
			old = next
		}
		return pre, post, want, nil
	case "MOVE-011/25ms", "MOVE-011/100ms", "MOVE-014":
		target = 1
	case "MOVE-007":
		exchange(0, []int{1, 0}, "hold")
		echo(0, 10)
	case "MOVE-008":
		target = 1
		exchange(0, []int{1, 0}, "drop")
		echo(0, 1)
	case "MOVE-013":
		for range 5 {
			exchange(0, []int{1, 0}, "drop")
		}
		echo(0, 10)
	}
	exchange(0, []int{target, 0}, "")
	echo(target, 1)
	exchange(target, []int{target}, "")
	echo(target, 10)
	return pre, post, want, events
}

func TestRecovery(t *testing.T) {
	for _, tc := range []struct {
		class, scenario, description string
		edit                         func([][]byte, []QueueEvent)
		expected                     string
	}{
		{"positive", "MOVE-007", "late reply and fresh move", nil, ""},
		{"corner", "MOVE-008", "first of two identical replies dropped", nil, ""},
		{"upper boundary", "MOVE-013", "five drops then C", nil, ""},
		{"negative", "MOVE-007", "release before input", func(_ [][]byte, e []QueueEvent) {
			e[0].OutputNS = e[0].InputNS - 1
		}, "invalid held reply"},
		{"negative", "MOVE-007", "held reply never delivered", func(_ [][]byte, e []QueueEvent) {
			e[0].Delivered = 1000
		}, "missing release occurrence"},
		{"negative", "MOVE-008", "charge drop to second copy", func(_ [][]byte, e []QueueEvent) {
			e[0].Ordinal += 2
		}, "wrong reply occurrence"},
		{"negative", "MOVE-008", "drop marked as delivered", func(_ [][]byte, e []QueueEvent) {
			e[0].Delivered = 1
		}, "invalid reply drop"},
		{"negative", "MOVE-008", "extra data loss", func(pre [][]byte, _ []QueueEvent) {
			pre[3] = pre[5]
		}, "delivery order"},
		{"corner", "MOVE-008", "A marker before first reply", func(pre [][]byte, _ []QueueEvent) {
			pre[23], pre[24] = pre[24], pre[23]
		}, "outside recovery window"},
		{"lower boundary", "MOVE-013", "last ordinal repeated", func(_ [][]byte, e []QueueEvent) {
			e[4].Ordinal--
		}, "wrong reply occurrence"},
	} {
		t.Run(tc.scenario+"/"+tc.description, func(t *testing.T) {
			t.Logf("%s, expected error %q", tc.class, tc.expected)
			pre, post, want, events := recoveryFixture(t, tc.scenario)
			if tc.edit != nil {
				tc.edit(pre, events)
			}
			access := accessCaptures(t, post)
			got, err := VerifyDelivery(bytes.NewReader(capture(post...)), bytes.NewReader(capture(pre...)),
				access, want, 4, []uint16{9002}, tc.scenario, events)
			if tc.expected != "" {
				if err == nil || !strings.Contains(err.Error(), tc.expected) {
					t.Fatalf("got %v, want %q", err, tc.expected)
				}
			} else if err != nil || got.Packets != len(post) || got.Flows != 1 || got.Markers+got.Exchanges != len(want) {
				t.Fatalf("unexpected result %+v, %v", got, err)
			}
		})
	}
}

func accessCaptures(t *testing.T, packets [][]byte) [4]io.Reader {
	t.Helper()
	var links [4][][]byte
	for _, ip := range packets {
		p, err := Decode(ip)
		if err != nil {
			t.Fatal(err)
		}
		_, link, err := directionOf(p)
		if err != nil {
			t.Fatal(err)
		}
		links[link] = append(links[link], ip)
	}
	var access [4]io.Reader
	for i := range links {
		access[i] = bytes.NewReader(capture(links[i]...))
	}
	return access
}
