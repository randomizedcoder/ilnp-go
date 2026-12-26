package ilnpwire

import (
	"bytes"
	"fmt"
	"io"
	"slices"
)

// The reply queue sits between s0 and rs. All five downstream captures
// must still agree without exceptions, even when s0 emits five extra ACKs.
func verifyRecovery(router, server io.Reader, access [4]io.Reader, want []Expectation, size int,
	ports []uint16, scenario string, events []QueueEvent) (Evidence, error) {
	attempts, markers, exchanges, target := 1, 31, 3, 2
	switch scenario {
	case "MOVE-008":
		markers, exchanges, target = 22, 2, 1
	case "MOVE-013":
		attempts, exchanges = 5, 2
	}
	if len(events) != attempts || len(want) != markers+exchanges ||
		len(ports) != 1 || ports[0] == 0 || ports[0] == 9000 || ports[0] == 9001 {
		return Evidence{}, fmt.Errorf("incomplete queue schedule for %s", scenario)
	}
	v := proof{ports: listenerPorts{ports[0]: true}, flows: make(map[uint16]*flow)}
	var received bytes.Buffer
	if err := v.verify(io.TeeReader(router, &received), access, want, size, nil); err != nil {
		return Evidence{}, err
	}
	if v.Flows != 1 || v.Markers != markers || v.Exchanges != exchanges || len(v.exchanges) != attempts+2 {
		return Evidence{}, fmt.Errorf("unexpected recovery counts")
	}
	// A cancelled offer has an ACK on the wire but must never carry TCP.
	// The final two exchanges always overlap, then withdraw the old link.
	first := v.exchanges[0]
	for i, e := range v.exchanges[:attempts] {
		if e.link != 0 || len(e.locators) != 2 || e.locators[0].Prefix != basePrefix+1 ||
			e.locators[1].Prefix != basePrefix || e.locators[0].Preference >= e.locators[1].Preference ||
			e.locators[0].Lifetime != 60 || e.locators[1].Lifetime != 60 ||
			!slices.Equal(e.locators, first.locators) || (e.ack != 0) != (scenario == "MOVE-007") {
			return Evidence{}, fmt.Errorf("unexpected candidate offer %d", i)
		}
	}
	move := v.exchanges[attempts]
	if move.ack == 0 || (target == 1 && !slices.Equal(move.locators, first.locators)) ||
		!slices.Equal(want[len(want)-13].Set, []int{target, 0}) || !slices.Equal(want[len(want)-11].Set, []int{target}) {
		return Evidence{}, fmt.Errorf("unexpected recovery target")
	}
	f := v.flows[ports[0]]
	stay := want[10]
	if scenario == "MOVE-007" {
		stay = want[11]
	}
	start, end := bytes.Index(f.sides[0].data, []byte(stay.Marker)), bytes.Index(f.sides[1].data, []byte(stay.Marker))
	if len(stay.Marker) != 32 || start < 0 || end < 0 || f.sides[0].order[start] <= v.exchanges[attempts-1].sent ||
		f.sides[1].order[end+31] >= move.sent {
		return Evidence{}, fmt.Errorf("missing A echo between offers")
	}
	if err := v.checkReplies(server, &received, events, scenario, target, stay.Marker); err != nil {
		return Evidence{}, err
	}
	return v.Evidence, nil
}

// Match both directions independently. The clocks of two QEMU processes
// need not agree. Only a recorded [B,A] ACK may be removed or held.
func (v *proof) checkReplies(server, router io.Reader, events []QueueEvent, scenario string, target int, stay string) error {
	var expected [2][][]byte
	var held []byte
	offers, replies, ordinal := 0, 0, 0
	var entered int64
	err := walk(server, v.ports, func(p Packet, ip []byte) error {
		side, link, err := directionOf(p)
		if err != nil || !bytes.Equal(v.nonces[side], p.Nonce) {
			return fmt.Errorf("unexpected server packet identity")
		}
		if side == 1 {
			ordinal++
		}
		switch p.Operation {
		case 1:
			if offers != replies {
				return fmt.Errorf("missing server reply before next offer")
			}
			offers++
		case 2:
			if offers != replies+1 || replies >= len(v.exchanges) || link != v.exchanges[replies].link ||
				!slices.Equal(p.Locators, v.exchanges[replies].locators) {
				return fmt.Errorf("unexpected server reply")
			}
			replies++
			if replies <= len(events) {
				e := events[replies-1]
				if e.Ingress != "s0" || e.Ordinal != ordinal || e.InputNS <= entered || !bytes.Equal(ip, e.Packet) {
					return fmt.Errorf("wrong reply occurrence %d", replies)
				}
				entered = e.InputNS
				if scenario == "MOVE-007" {
					if e.Action != "hold" || e.OutputNS <= e.InputNS || e.Delivered < ordinal {
						return fmt.Errorf("invalid held reply")
					}
					held = ip
				} else if e.Action != "drop" || e.Delivered != 0 || e.OutputNS != 0 {
					return fmt.Errorf("invalid reply drop")
				}
				return nil
			}
		default:
			if side == 0 && bytes.Contains(p.TCP[4*int(p.TCP[12]>>4):], []byte(stay)) && replies != len(events) {
				return fmt.Errorf("link A marker outside recovery window")
			}
		}
		expected[side] = append(expected[side], ip)
		return nil
	})
	if err != nil {
		return err
	}
	if replies != len(v.exchanges) || offers != replies {
		return fmt.Errorf("incomplete server exchanges")
	}
	if held != nil {
		index := events[0].Delivered - 1
		if index > len(expected[1]) {
			return fmt.Errorf("missing release occurrence")
		}
		expected[1] = slices.Insert(expected[1], index, held)
	}
	packet := 0
	err = walk(router, v.ports, func(p Packet, ip []byte) error {
		packet++
		side, link, err := directionOf(p)
		if err != nil || len(expected[side]) == 0 || !bytes.Equal(ip, expected[side][0]) {
			return fmt.Errorf("unexpected fixed segment delivery order")
		}
		expected[side] = expected[side][1:]
		if p.Operation == 0 && link != 0 && (link != target || packet <= v.exchanges[len(events)].ack) {
			return fmt.Errorf("unexpected or premature TCP path")
		}
		return nil
	})
	if err == nil && len(expected[0])+len(expected[1]) != 0 {
		return fmt.Errorf("missing fixed segment delivery")
	}
	return err
}
