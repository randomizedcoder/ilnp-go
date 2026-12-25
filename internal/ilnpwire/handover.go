package ilnpwire

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net/netip"
	"slices"
)

// Expectation describes an ordered observation on the fixed segment and
// one access link. Set is the complete, preference-ordered list of links.
type Expectation struct {
	Link   int
	Set    []int
	Marker string
	Port   uint16
}

// Evidence reports independently verified traffic on the five router ports.
type Evidence struct {
	Flows, Packets, Exchanges, Markers int
}

type stream struct {
	syn   bool
	isn   uint32
	data  []byte
	links []int
	order []int
}

func (s *stream) add(tcp []byte, link int, packet int) error {
	seq := binary.BigEndian.Uint32(tcp[4:])
	if tcp[13]&5 != 0 {
		return fmt.Errorf("connection terminated")
	}
	if tcp[13]&2 != 0 {
		if s.syn && (seq != s.isn || len(s.data) > 0) {
			return fmt.Errorf("new handshake")
		}
		s.syn, s.isn = true, seq
		return nil
	}
	if !s.syn {
		return fmt.Errorf("missing handshake")
	}
	data := tcp[int(tcp[12]>>4)*4:]
	if len(data) == 0 {
		return nil
	}
	off := int(seq - s.isn - 1)
	if off+len(data) > 4<<20 {
		return fmt.Errorf("sequence range outside lab budget")
	}
	for len(s.data) < off+len(data) {
		s.data = append(s.data, 0)
		s.links = append(s.links, 0)
		s.order = append(s.order, 0)
	}
	for i, v := range data {
		j := off + i
		if s.order[j] != 0 {
			if s.data[j] != v {
				return fmt.Errorf("conflicting retransmission")
			}
			continue
		}
		s.data[j], s.links[j], s.order[j] = v, link, packet
	}
	return nil
}

type flow struct {
	client uint16
	sides  [2]stream
}

type exchange struct {
	link, sent, ack int
	locators        []Locator
}

type proof struct {
	Evidence
	initialLink int
	ports       listenerPorts
	nonces      [2][]byte
	flows       map[uint16]*flow
	exchanges   []exchange
}

const basePrefix uint64 = 0x20010db800100000

var serverAddress = netip.MustParseAddr("2001:db8:1140:1000:14:4fff:ff20:ee64").As16()

func directionOf(p Packet) (int, int, error) {
	client, fixed, side := p.Source, p.Destination, 0
	if p.Source == serverAddress {
		client, fixed, side = p.Destination, p.Source, 1
	}
	prefix := binary.BigEndian.Uint64(client[:])
	if fixed != serverAddress || binary.BigEndian.Uint64(client[8:]) != 0x00144fffff20ee65 || prefix < basePrefix || prefix > basePrefix+3 {
		return 0, 0, fmt.Errorf("unexpected ILNP addresses")
	}
	return side, int(prefix - basePrefix), nil
}

func (v *proof) observe(p Packet, side, link int) error {
	v.Packets++
	if v.nonces[side] == nil && p.Operation == 0 && p.TCP[13]&2 != 0 {
		v.nonces[side] = p.Nonce
	}
	if !bytes.Equal(v.nonces[side], p.Nonce) {
		return fmt.Errorf("nonce mismatch")
	}
	if p.Operation != 0 {
		if int(p.Operation) != side+1 {
			return fmt.Errorf("wrong update direction")
		}
		if side == 0 {
			v.exchanges = append(v.exchanges, exchange{link, v.Packets, 0, p.Locators})
			return nil
		}
		for i := len(v.exchanges) - 1; i >= 0; i-- {
			e := &v.exchanges[i]
			if e.link == link && slices.Equal(e.locators, p.Locators) {
				if e.ack == 0 {
					e.ack = v.Packets
					v.Exchanges++
				}
				return nil
			}
		}
		return fmt.Errorf("unmatched update acknowledgement")
	}
	tcp := p.TCP
	client, port := binary.BigEndian.Uint16(tcp), binary.BigEndian.Uint16(tcp[2:])
	if side == 1 {
		client, port = port, client
	}
	if !v.ports.strict(port) {
		return fmt.Errorf("unexpected port %d", port)
	}
	f := v.flows[port]
	if f == nil {
		if side != 0 || tcp[13]&18 != 2 || link != v.initialLink {
			return fmt.Errorf("missing client SYN")
		}
		f = &flow{client: client}
		v.flows[port] = f
		v.Flows++
	}
	if client != f.client {
		return fmt.Errorf("changed client port")
	}
	if tcp[13]&2 != 0 && (link != v.initialLink || (tcp[13]&16 != 0) != (side == 1) ||
		(side == 1 && binary.BigEndian.Uint32(tcp[8:]) != f.sides[0].isn+1)) {
		return fmt.Errorf("unexpected handshake")
	}
	return f.sides[side].add(tcp, link, v.Packets)
}

func (v *proof) match(want []Expectation) error {
	after := 0
	seen := map[string]bool{}
	for _, w := range want {
		if w.Link < 0 || w.Link > 3 {
			return fmt.Errorf("invalid link")
		}
		if len(w.Set) > 0 {
			matched := false
			for _, e := range v.exchanges {
				if e.sent <= after || e.ack == 0 || e.link != w.Link || len(e.locators) != len(w.Set) {
					continue
				}
				matched = true
				for i, l := range e.locators {
					if w.Set[i] < 0 || w.Set[i] > 3 || l.Prefix-basePrefix != uint64(w.Set[i]) || l.Lifetime != 60 ||
						(i > 0 && l.Preference <= e.locators[i-1].Preference) {
						matched = false
						break
					}
				}
				if matched {
					after = e.ack
					break
				}
			}
			if !matched {
				return fmt.Errorf("missing update and acknowledgement for %v via r%d", w.Set, w.Link)
			}
			continue
		}
		f := v.flows[w.Port]
		if f == nil || len(w.Marker) != 32 || seen[w.Marker] {
			return fmt.Errorf("unknown flow or stale marker")
		}
		seen[w.Marker] = true
		pos := bytes.Index(f.sides[0].data, []byte(w.Marker))
		if pos < 0 {
			return fmt.Errorf("marker missing")
		}
		for _, s := range f.sides {
			if bytes.Index(s.data, []byte(w.Marker)) != pos || bytes.Count(s.data, []byte(w.Marker)) != 1 {
				return fmt.Errorf("echo mismatch")
			}
			end := pos + len(w.Marker)
			if slices.Min(s.order[pos:end]) <= after || slices.Min(s.links[pos:end]) != w.Link || slices.Max(s.links[pos:end]) != w.Link {
				return fmt.Errorf("marker out of order or on wrong link")
			}
			after = slices.Max(s.order[pos:end])
		}
		v.Markers++
	}
	for _, f := range v.flows {
		if len(f.sides[0].data) == 0 || !bytes.Equal(f.sides[0].data, f.sides[1].data) || slices.Contains(f.sides[0].order, 0) || slices.Contains(f.sides[1].order, 0) {
			return fmt.Errorf("incomplete TCP stream")
		}
	}
	if v.Markers == 0 {
		return fmt.Errorf("missing marker evidence")
	}
	return nil
}

// Verify compares complete Ethernet captures. Only the hop limit changes
// during forwarding. Packet multiplicity includes retransmissions.
func Verify(fixed io.Reader, access [4]io.Reader, want []Expectation, nonceSize int) (Evidence, error) {
	return VerifyFrom(fixed, access, want, nonceSize, 0)
}

// VerifyFrom requires both directions of every handshake on the declared
// initial link. The input schedule supplies it independently of the captures.
func VerifyFrom(fixed io.Reader, access [4]io.Reader, want []Expectation, nonceSize, initialLink int) (Evidence, error) {
	v := proof{initialLink: initialLink, flows: make(map[uint16]*flow)}
	err := v.verify(fixed, access, want, nonceSize, nil)
	return v.Evidence, err
}

// VerifyPorts binds a scheduled run to its declared listeners independently
// of both the marker journal and the packets. Every listener must echo.
func VerifyPorts(fixed io.Reader, access [4]io.Reader, want []Expectation, nonceSize, initialLink int, ports []uint16) (Evidence, error) {
	if len(ports) == 0 {
		return Evidence{}, fmt.Errorf("missing scenario ports")
	}
	v := proof{initialLink: initialLink, flows: make(map[uint16]*flow), ports: make(listenerPorts)}
	for _, p := range ports {
		if p == 0 || p == 9000 || p == 9001 || v.ports[p] {
			return Evidence{}, fmt.Errorf("invalid or duplicate scenario port %d", p)
		}
		v.ports[p] = true
	}
	for _, p := range ports {
		if !slices.ContainsFunc(want, func(w Expectation) bool { return w.Port == p && len(w.Set) == 0 }) {
			return Evidence{}, fmt.Errorf("missing marker for port %d", p)
		}
	}
	err := v.verify(fixed, access, want, nonceSize, nil)
	return v.Evidence, err
}

func (v *proof) verify(fixed io.Reader, access [4]io.Reader, want []Expectation, nonceSize int, journal *dropJournal) error {
	if v.initialLink < 0 || v.initialLink >= len(access) {
		return fmt.Errorf("invalid initial link %d", v.initialLink)
	}
	counts := make(map[string]int)
	for i, r := range access {
		err := walk(r, v.ports, func(p Packet, ip []byte) error {
			side, link, err := directionOf(p)
			if err != nil || link != i {
				return fmt.Errorf("unexpected path on r%d", i)
			}
			if journal != nil && side == 0 {
				if dropped, err := journal.consume(i, ip); err != nil || dropped {
					return err
				}
			}
			ip[7] = 0
			counts[string(ip)]++
			return nil
		})
		if err != nil {
			return err
		}
	}
	err := walk(fixed, v.ports, func(p Packet, ip []byte) error {
		side, link, err := directionOf(p)
		if err != nil {
			return err
		}
		if len(p.Nonce) != nonceSize {
			return fmt.Errorf("unexpected nonce size")
		}
		if journal != nil && side == 1 {
			if dropped, err := journal.consume(len(access), ip); err != nil || dropped {
				return err
			}
		}
		ip[7] = 0
		if counts[string(ip)] == 0 {
			return fmt.Errorf("missing access packet")
		}
		counts[string(ip)]--
		return v.observe(p, side, link)
	})
	if err != nil {
		return err
	}
	if journal != nil {
		for _, pending := range journal.pending {
			if len(pending) != 0 {
				return fmt.Errorf("unused event %q", pending[0].ID)
			}
		}
	}
	for _, count := range counts {
		if count != 0 {
			return fmt.Errorf("missing fixed packet")
		}
	}
	return v.match(want)
}
