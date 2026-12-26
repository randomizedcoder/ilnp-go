package ilnpwire

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"slices"
)

// Linux can append an aligned SACK (including a duplicate SACK) to a
// timestamped data segment. Only complete eight-byte blocks fit here.
func timestampOptions(options []byte) bool {
	if len(options) < 12 || !bytes.Equal(options[:4], []byte{1, 1, 8, 10}) {
		return false
	}
	tail := options[12:]
	if len(tail) == 0 {
		return true
	}
	return len(tail) >= 12 && len(tail) <= 28 && (len(tail)-4)%8 == 0 &&
		bytes.Equal(tail[:3], []byte{1, 1, 5}) && int(tail[3]) == len(tail)-2
}

// A queued half-close can put FIN on the final data segment. FIN occupies
// the next sequence number after its payload, even across a wrap.
func (s *stream) finish(tcp []byte, link, packet int, queued bool) error {
	payload := len(tcp) - int(tcp[12]>>4)*4
	if !s.syn || tcp[13]&0x17 != 0x11 || (!queued && payload != 0) {
		return fmt.Errorf("invalid FIN")
	}
	if err := s.addPayload(tcp, link, packet); err != nil {
		return err
	}
	if int(binary.BigEndian.Uint32(tcp[4:])-s.isn-1)+payload != len(s.data) {
		return fmt.Errorf("invalid FIN")
	}
	if s.fin == 0 {
		s.fin, s.finLink = packet, link
	}
	return nil
}

func (f *flow) checkControl(w Expectation, pos, after int, idle map[uint16]uint64) (int, error) {
	data := f.sides[0].data
	start := pos - 8
	end := start + 64
	if start < 0 || start%64 != 0 || end > len(data) || w.Sequence != uint64(start/64+1) ||
		binary.BigEndian.Uint64(data[start:]) != w.Sequence {
		return 0, fmt.Errorf("unexpected control sequence")
	}
	if idle[w.Port] != 0 && w.Control != "resume" {
		return 0, fmt.Errorf("marker while idle")
	}
	switch w.Control {
	case "bulk", "half-close":
		flag := byte(3)
		if w.Control == "half-close" {
			flag = 4
		}
		if data[end-1] != flag || start+4096 > len(data) {
			return 0, fmt.Errorf("missing bulk records")
		}
		for i := 1; i < 64; i++ {
			record := data[start+i*64 : start+(i+1)*64]
			if binary.BigEndian.Uint64(record) != w.Sequence+uint64(i) || !bytes.Equal(record[8:], make([]byte, 56)) {
				return 0, fmt.Errorf("bulk record sequence mismatch")
			}
		}
		end = start + 4096
		for _, s := range f.sides {
			if end > len(s.data) || slices.Min(s.links[start:end]) != w.Link || slices.Max(s.links[start:end]) != w.Link {
				return 0, fmt.Errorf("missing bulk data on r%d", w.Link)
			}
		}
		if slices.Max(f.sides[0].order[start:end]) >= slices.Min(f.sides[1].order[start:end]) {
			return 0, fmt.Errorf("premature bulk echo")
		}
		after = slices.Max(f.sides[1].order[start:end])
		if w.Control == "half-close" {
			client, server := &f.sides[0], &f.sides[1]
			if end != len(data) || end != len(server.data) || client.finLink != w.Link || server.finLink != w.Link ||
				client.fin < slices.Max(client.order) || client.fin >= slices.Min(server.order[start:end]) ||
				server.fin < after {
				return 0, fmt.Errorf("invalid half-close order or length")
			}
			after = server.fin
		}
	case "idle":
		if data[end-1] != 1 {
			return 0, fmt.Errorf("missing idle flag")
		}
		idle[w.Port] = w.Sequence
	case "resume":
		if idle[w.Port] == 0 || w.Sequence != idle[w.Port]+1 || data[end-1] != 0 {
			return 0, fmt.Errorf("unexpected resume")
		}
		delete(idle, w.Port)
	case "close":
		if data[end-1] != 2 || end != len(data) {
			return 0, fmt.Errorf("unexpected final record")
		}
		for _, s := range f.sides {
			if s.fin <= after || s.finLink != w.Link || s.fin <= slices.Max(s.order) {
				return 0, fmt.Errorf("missing or premature FIN")
			}
			after = s.fin
		}
	default:
		return 0, fmt.Errorf("unknown stream control")
	}
	return after, nil
}

// checkPair requires two consecutive numbered records in distinct client
// segments. The echo may combine them. Either marker must be unique.
func (f *flow) checkPair(w Expectation, pos, after int) (int, error) {
	start := pos - 8
	mid, end := start+64, start+128
	if start < 0 || start%64 != 0 {
		return 0, fmt.Errorf("misaligned pipeline")
	}
	for side, s := range f.sides {
		if end > len(s.data) || bytes.Index(s.data, []byte(w.Marker)) != pos ||
			bytes.Index(s.data, []byte(w.Pair)) != pos+64 || bytes.Count(s.data, []byte(w.Marker)) != 1 ||
			bytes.Count(s.data, []byte(w.Pair)) != 1 || binary.BigEndian.Uint64(s.data[start:]) != uint64(start/64+1) ||
			binary.BigEndian.Uint64(s.data[mid:]) != uint64(start/64+2) {
			return 0, fmt.Errorf("unexpected pipeline records")
		}
		if slices.Min(s.links[start:end]) != w.Link || slices.Max(s.links[start:end]) != w.Link ||
			slices.Min(s.order[start:end]) <= after {
			return 0, fmt.Errorf("unexpected pipeline path or order")
		}
		if side == 0 {
			first, second := s.order[start:mid], s.order[mid:end]
			if slices.Min(first) != slices.Max(first) || slices.Min(second) != slices.Max(second) || first[0] == second[0] {
				return 0, fmt.Errorf("expected two distinct data segments")
			}
		}
		after = slices.Max(s.order[start:end])
	}
	return after, nil
}
