package ilnpwire

import (
	"bytes"
	"fmt"
	"io"
	"time"
)

// QueueEvent records one action on the private fixed segment. Ordinal
// counts ILNP datagrams in the queued direction before the action.
// Delivered counts arrivals in that direction at the other end. Zero
// means no output. Times use the controller's monotonic clock.
type QueueEvent struct {
	Action, Ingress    string
	Ordinal, Delivered int
	Packet             []byte
	InputNS, OutputNS  int64
}

// VerifyDelivery checks the independent server capture after the ordinary
// five-capture proof. Data impairments queue traffic towards s0.
// The recovery cases queue locator replies in the opposite direction.
func VerifyDelivery(router io.Reader, server io.ReadSeeker, access [4]io.Reader, want []Expectation, nonceSize int,
	ports []uint16, scenario string, events []QueueEvent) (Evidence, error) {
	actions := []string{"hold", "pass"}
	markersRequired, exchanges := 23, 2
	switch scenario {
	case "T09-T01":
		actions = append(actions, "delay", "drop")
		markersRequired, exchanges = 24, 0
	case "MOVE-007", "MOVE-008", "MOVE-013":
		return verifyRecovery(router, server, access, want, nonceSize, ports, scenario, events)
	case "MOVE-011/25ms", "MOVE-011/100ms", "MOVE-014":
		return verifyConditions(router, server, access, want, nonceSize, ports, scenario, events)
	case "MOVE-012":
	default:
		return Evidence{}, fmt.Errorf("unsupported queue scenario %q", scenario)
	}
	if len(events) != len(actions) || len(want) != markersRequired-1+exchanges ||
		len(ports) != 1 || ports[0] == 0 || ports[0] == 9000 || ports[0] == 9001 {
		return Evidence{}, fmt.Errorf("incomplete queue schedule for %s", scenario)
	}
	markers := []string{want[10].Marker, want[10].Pair, want[11].Marker, want[12].Marker}
	var drops []Drop
	var last int
	var entered int64
	for i, e := range events {
		if e.Action != actions[i] || e.Ingress != "r0" || e.Ordinal <= last || e.InputNS <= entered {
			return Evidence{}, fmt.Errorf("unexpected queue event %d", i)
		}
		last, entered = e.Ordinal, e.InputNS
		p, err := Decode(e.Packet)
		if err != nil || p.Operation != 0 || len(markers[i]) != 32 {
			return Evidence{}, fmt.Errorf("invalid queue packet %d", i)
		}
		side, link, err := directionOf(p)
		data := p.TCP[4*int(p.TCP[12]>>4):]
		if err != nil || side != 0 || link != 0 || len(data) != 64 || string(data[8:40]) != markers[i] {
			return Evidence{}, fmt.Errorf("unexpected queue marker or direction %d", i)
		}
		if e.Action == "drop" {
			if e.OutputNS != 0 || e.Delivered != 0 {
				return Evidence{}, fmt.Errorf("drop has output")
			}
			drops = append(drops, Drop{"drop", e.Ingress, e.Ordinal, e.Packet})
			continue
		}
		if e.OutputNS < e.InputNS || e.Delivered <= 0 ||
			(e.Action == "delay" && time.Duration(e.OutputNS-e.InputNS) < 25*time.Millisecond) {
			return Evidence{}, fmt.Errorf("missing output or short delay at %d", i)
		}
	}
	if events[0].OutputNS < events[1].OutputNS || events[0].Delivered != events[1].Delivered+1 ||
		(len(events) == 4 && (events[2].InputNS < events[0].OutputNS || events[3].InputNS < events[2].OutputNS)) {
		return Evidence{}, fmt.Errorf("invalid release order")
	}
	listeners := listenerPorts{ports[0]: true}
	if err := checkQueueOrder(router, server, listeners, events, markers); err != nil {
		return Evidence{}, err
	}
	var planned []string
	if scenario == "T09-T01" {
		planned = []string{"drop"}
	}
	journal, err := indexDrops(planned, drops)
	if err != nil {
		return Evidence{}, err
	}
	v := proof{ports: listeners, flows: make(map[uint16]*flow)}
	if err = v.verify(server, access, want, nonceSize, journal); err != nil {
		return Evidence{}, err
	}
	if v.Markers != markersRequired || v.Exchanges != exchanges || v.Flows != 1 {
		return Evidence{}, fmt.Errorf("unexpected delivery counts")
	}
	return v.Evidence, nil
}

// Reconstruct the exact output order from the independent pre-queue
// capture. All other forward packets retain their relative positions.
// The subsequent full proof uses the server's actual delivery order.
func checkQueueOrder(router io.Reader, server io.ReadSeeker, ports listenerPorts, events []QueueEvent, markers []string) error {
	var expected [][]byte
	var held []byte
	ordinal, next := 0, 0
	err := walk(router, ports, func(p Packet, ip []byte) error {
		side, _, err := directionOf(p)
		if err != nil || side != 0 {
			return err
		}
		ordinal++
		ip[7] = 0
		if next < len(events) && ordinal < events[next].Ordinal && p.Operation == 0 {
			// A later retransmission cannot stand in for the original.
			if bytes.Contains(p.TCP[4*int(p.TCP[12]>>4):], []byte(markers[next])) {
				return fmt.Errorf("earlier occurrence of marked packet")
			}
		}
		if next == len(events) || ordinal != events[next].Ordinal {
			expected = append(expected, ip)
			return nil
		}
		e := events[next]
		next++
		if !bytes.Equal(ip[:7], e.Packet[:7]) || !bytes.Equal(ip[8:], e.Packet[8:]) {
			return fmt.Errorf("queue packet identity mismatch at %d", ordinal)
		}
		switch e.Action {
		case "hold":
			held = ip
		case "pass", "delay":
			if e.Delivered != len(expected)+1 {
				return fmt.Errorf("wrong delivery occurrence at %d", ordinal)
			}
			expected = append(expected, ip)
			if e.Action == "pass" {
				expected = append(expected, held)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if next != len(events) {
		return fmt.Errorf("unused queue event")
	}
	return checkServerOrder(server, ports, expected)
}

func checkServerOrder(server io.ReadSeeker, ports listenerPorts, expected [][]byte) error {
	err := walk(server, ports, func(p Packet, ip []byte) error {
		side, _, err := directionOf(p)
		if err != nil || side != 0 {
			return err
		}
		ip[7] = 0
		if len(expected) == 0 || !bytes.Equal(expected[0], ip) {
			return fmt.Errorf("unexpected server delivery order")
		}
		expected = expected[1:]
		return nil
	})
	if err != nil {
		return err
	}
	if len(expected) != 0 {
		return fmt.Errorf("missing server deliveries")
	}
	_, err = server.Seek(0, io.SeekStart)
	return err
}
