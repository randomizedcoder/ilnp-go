package ilnpwire

import (
	"bytes"
	"fmt"
	"io"
	"slices"
)

// Drop is one observed router drop. Ordinal counts ILNP packets entering
// this interface starting at one. Packets leaving it do not advance the
// counter. Packet is the entire IPv6 datagram, without the Ethernet header.
type Drop struct {
	ID      string
	Ingress string
	Ordinal int
	Packet  []byte
}

// ReplayEvidence counts delivered packets and unique reassembled TCP bytes
// in each direction. DropIDs is in journal order, independent of pcap order.
type ReplayEvidence struct {
	Evidence
	Bytes   [2]int
	DropIDs []string
}

type dropJournal struct {
	seen    [5]int
	pending [5][]Drop
}

var ingressNames = [5]string{"r0", "r1", "r2", "r3", "rs"}

func indexDrops(planned []string, records []Drop) (*dropJournal, error) {
	var j dropJournal
	ids := make(map[string]bool)
	for i, d := range records {
		if i >= len(planned) {
			return nil, fmt.Errorf("unused event %q", d.ID)
		}
		if d.ID == "" || d.ID != planned[i] || ids[d.ID] {
			return nil, fmt.Errorf("unexpected event %q at position %d", d.ID, i)
		}
		ids[d.ID] = true
		port := slices.Index(ingressNames[:], d.Ingress)
		if port < 0 || d.Ordinal <= 0 || len(d.Packet) < 40 {
			return nil, fmt.Errorf("invalid drop record %q", d.ID)
		}
		queue := j.pending[port]
		if len(queue) > 0 && d.Ordinal <= queue[len(queue)-1].Ordinal {
			return nil, fmt.Errorf("out-of-order drop %q on %s", d.ID, d.Ingress)
		}
		j.pending[port] = append(queue, d)
	}
	if len(records) < len(planned) {
		return nil, fmt.Errorf("unexplained packet loss: missing event %q", planned[len(records)])
	}
	return &j, nil
}

// consume runs only on ingress. A successfully matched event removes one
// copy from the forwarding proof. Any egress copy must still be accounted for.
func (j *dropJournal) consume(port int, ip []byte) (bool, error) {
	j.seen[port]++
	q := j.pending[port]
	if len(q) == 0 || q[0].Ordinal != j.seen[port] {
		return false, nil
	}
	d := q[0]
	if !bytes.Equal(ip[:7], d.Packet[:7]) || !bytes.Equal(ip[8:], d.Packet[8:]) {
		return false, fmt.Errorf("packet identity mismatch for %q on %s at %d", d.ID, d.Ingress, d.Ordinal)
	}
	j.pending[port] = q[1:]
	return true, nil
}

// ReplayDrops verifies offline drop-only fixtures. Schedule IDs are supplied
// independently of the journal. No delay or reordering is inferred. Only
// delivered packets can contribute to a marker or acknowledge an update.
func ReplayDrops(fixed io.Reader, access [4]io.Reader, want []Expectation, nonceSize, initialLink int,
	planned []string, records []Drop) (ReplayEvidence, error) {
	j, err := indexDrops(planned, records)
	if err != nil {
		return ReplayEvidence{}, err
	}
	v := proof{initialLink: initialLink, flows: make(map[uint16]*flow)}
	if err := v.verify(fixed, access, want, nonceSize, j); err != nil {
		return ReplayEvidence{}, err
	}
	result := ReplayEvidence{Evidence: v.Evidence}
	for _, f := range v.flows {
		for side := range f.sides {
			result.Bytes[side] += len(f.sides[side].data)
		}
	}
	for _, d := range records {
		result.DropIDs = append(result.DropIDs, d.ID)
	}
	return result, nil
}
