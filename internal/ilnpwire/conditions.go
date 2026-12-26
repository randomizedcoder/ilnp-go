package ilnpwire

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"time"
)

// The forward queue is FIFO. Check the event for every affected packet
// against rs, then require the same sequence at s0 before stream replay.
func verifyConditions(router io.Reader, server io.ReadSeeker, access [4]io.Reader, want []Expectation,
	size int, ports []uint16, scenario string, events []QueueEvent) (Evidence, error) {
	if len(ports) != 1 || len(want) != 23 || !slices.Equal(want[10].Set, []int{1, 0}) ||
		!slices.Equal(want[12].Set, []int{1}) || len(want[11].Marker) != 32 || len(want[13].Marker) != 32 {
		return Evidence{}, fmt.Errorf("incomplete condition schedule")
	}
	listeners := listenerPorts{ports[0]: true}
	action, minimum, marker := "delay", 25*time.Millisecond, want[11].Marker
	switch scenario {
	case "MOVE-011/100ms":
		minimum = 100 * time.Millisecond
	case "MOVE-014":
		action, minimum, marker = "interrupt", 250*time.Millisecond, want[13].Marker
	}
	var expected [][]byte
	var previous int64
	var withdrawn, marked bool
	err := walk(router, listeners, func(p Packet, ip []byte) error {
		side, link, err := directionOf(p)
		if err != nil || side != 0 {
			return err
		}
		expected = append(expected, ip)
		ordinal := len(expected)
		if link == 1 {
			first := !marked && p.Operation == 0 && bytes.Contains(p.TCP[4*int(p.TCP[12]>>4):], []byte(marker))
			if first {
				if withdrawn != (action == "interrupt") {
					return fmt.Errorf("marked request outside condition window")
				}
				marked = true
			}
			if (action == "delay" && !withdrawn) || (action == "interrupt" && first) {
				if len(events) == 0 {
					return fmt.Errorf("missing condition event at %d", ordinal)
				}
				e := events[0]
				events = events[1:]
				if err := checkInterval(e, ip, ordinal, action, previous, minimum); err != nil {
					return err
				}
				previous = e.OutputNS
			}
			if p.Operation == 1 {
				if withdrawn || len(p.Locators) != 1 || p.Locators[0].Prefix != basePrefix+1 {
					return fmt.Errorf("unexpected B withdrawal")
				}
				withdrawn = true
			}
		}
		ip[7] = 0
		return nil
	})
	if err != nil {
		return Evidence{}, err
	}
	if !withdrawn || !marked || len(events) != 0 {
		return Evidence{}, fmt.Errorf("incomplete condition or unused event")
	}
	if err := checkServerOrder(server, listeners, expected); err != nil {
		return Evidence{}, err
	}
	got, err := VerifyPorts(server, access, want, size, 0, ports)
	if err != nil {
		return Evidence{}, err
	}
	if got.Flows != 1 || got.Exchanges != 2 || got.Markers != 21 {
		return Evidence{}, fmt.Errorf("unexpected condition totals")
	}
	return got, nil
}

// SeedMove is one expanded SOAK-002 transition. Replay never regenerates
// the route from a seed.
type SeedMove struct {
	To      int
	DelayMS int `json:"delay_ms"`
}

// VerifySeeded reconstructs the delay windows from advertisements on rs.
// Every candidate packet from the offer through the withdrawal must pass
// the FIFO on odd moves, even when the same prefix was used earlier.
func VerifySeeded(router io.Reader, server io.ReadSeeker, access [4]io.Reader, want []Expectation,
	size, initial int, ports []uint16, moves []SeedMove, events []QueueEvent) (Evidence, error) {
	if len(moves) != 4 || len(ports) < 1 || len(ports) > 2 {
		return Evidence{}, fmt.Errorf("incomplete seeded schedule")
	}
	current := initial
	for i, m := range moves {
		if m.To < 0 || m.To > 3 || m.To == current ||
			(i%2 == 0 && (m.DelayMS != 25 && m.DelayMS != 100 || m.DelayMS != moves[0].DelayMS)) ||
			(i%2 == 1 && m.DelayMS != 0) {
			return Evidence{}, fmt.Errorf("invalid seeded move %d", i+1)
		}
		current = m.To
	}
	listeners := make(listenerPorts)
	for _, port := range ports {
		listeners[port] = true
	}
	var expected [][]byte
	var previous int64
	var active bool
	current, step := initial, 0
	err := walk(router, listeners, func(p Packet, ip []byte) error {
		side, link, err := directionOf(p)
		if err != nil || side != 0 {
			return err
		}
		expected = append(expected, ip)
		ordinal := len(expected)
		if !active && p.Operation == 1 {
			if step >= len(moves) || link != current || len(p.Locators) != 2 ||
				!matchesLink(p.Locators[0], moves[step].To) || !matchesLink(p.Locators[1], current) {
				return fmt.Errorf("unexpected seeded offer at %d", ordinal)
			}
			active = true
		} else if active {
			move := moves[step]
			if link == move.To && move.DelayMS > 0 {
				if len(events) == 0 {
					return fmt.Errorf("missing delay at %d", ordinal)
				}
				e := events[0]
				events = events[1:]
				if err := checkInterval(e, ip, ordinal, "delay", previous, time.Duration(move.DelayMS)*time.Millisecond); err != nil {
					return err
				}
				previous = e.OutputNS
			}
			if p.Operation == 1 {
				if link != move.To || len(p.Locators) != 1 || !matchesLink(p.Locators[0], link) {
					return fmt.Errorf("unexpected seeded withdrawal at %d", ordinal)
				}
				current, active, step = link, false, step+1
			}
		}
		ip[7] = 0
		return nil
	})
	if err != nil {
		return Evidence{}, err
	}
	if step != len(moves) || len(events) != 0 {
		return Evidence{}, fmt.Errorf("missing move or unused delay")
	}
	if err := checkServerOrder(server, listeners, expected); err != nil {
		return Evidence{}, err
	}
	got, err := VerifyPorts(server, access, want, size, initial, ports)
	if err != nil {
		return Evidence{}, err
	}
	if got.Flows != len(ports) || got.Exchanges != 8 || got.Markers != 54*len(ports) {
		return Evidence{}, fmt.Errorf("unexpected seeded totals")
	}
	return got, nil
}

func checkInterval(e QueueEvent, ip []byte, ordinal int, action string, previous int64, minimum time.Duration) error {
	if e.Action != action || e.Ingress != "rs" || e.Ordinal != ordinal || e.Delivered != ordinal ||
		!bytes.Equal(ip, e.Packet) {
		return fmt.Errorf("wrong condition packet at %d", ordinal)
	}
	if e.InputNS <= previous || e.OutputNS <= e.InputNS || time.Duration(e.OutputNS-e.InputNS) < minimum {
		return fmt.Errorf("short or overlapping condition at %d", ordinal)
	}
	return nil
}

func matchesLink(l Locator, link int) bool {
	return link >= 0 && link <= 3 && l.Prefix == basePrefix+uint64(link)
}
