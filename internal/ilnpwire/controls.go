package ilnpwire

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"slices"
)

// finish accepts a pure FIN at the end of a declared stream. The first
// occurrence supplies the barrier even if the FIN is retransmitted.
func (s *stream) finish(tcp []byte, link, packet int) error {
	if !s.syn || tcp[13]&0x17 != 0x11 || int(tcp[12]>>4)*4 != len(tcp) ||
		int(binary.BigEndian.Uint32(tcp[4:])-s.isn-1) != len(s.data) {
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
