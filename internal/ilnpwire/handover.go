package ilnpwire

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"io"
	"net/netip"
	"slices"
)

// Expectation describes an ordered observation on the fixed segment and
// one access link. Set is the complete, preference-ordered list of links.
type Expectation struct {
	Link     int
	Set      []int
	Marker   string
	Port     uint16
	Stream   *StreamSummary `json:",omitempty"`
	Control  string         `json:",omitempty"`
	Sequence uint64         `json:",omitempty"`
	Pair     string         `json:",omitempty"`
}

// StreamSummary is the final observation agreed by both C endpoints.
// The last marker for a listener carries it, including any later ticks.
type StreamSummary struct {
	ClientPort uint16
	Records    uint64
	FNV64      string
}

// Evidence reports independently verified traffic on the five router ports.
type Evidence struct {
	Flows, Packets, Exchanges, Markers int
	// IPv6 lengths by access link and direction for routed MTU scenarios.
	DataLengths *[4][2][]int `json:",omitempty"`
}

type stream struct {
	syn     bool
	isn     uint32
	data    []byte
	links   []int
	order   []int
	fin     int
	finLink int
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
	return s.addPayload(tcp, link, packet)
}

func (s *stream) addPayload(tcp []byte, link int, packet int) error {
	data := tcp[int(tcp[12]>>4)*4:]
	if len(data) == 0 {
		return nil
	}
	off := int(binary.BigEndian.Uint32(tcp[4:]) - s.isn - 1)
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

// checkRecords runs after reassembly and byte-for-byte echo verification.
// Retransmissions must contribute exactly once, even for split records.
func (f *flow) checkRecords(want StreamSummary) error {
	const size = 64
	data := f.sides[0].data
	if want.ClientPort == 0 || f.client != want.ClientPort {
		return fmt.Errorf("client port %d, expected %d", f.client, want.ClientPort)
	}
	if len(data)%size != 0 || want.Records == 0 || uint64(len(data)/size) != want.Records {
		return fmt.Errorf("got %d bytes, expected %d complete records", len(data), want.Records)
	}
	for i := 0; i < len(data); i += size {
		if got, seq := binary.BigEndian.Uint64(data[i:]), uint64(i/size+1); got != seq {
			return fmt.Errorf("record sequence %d, expected %d", got, seq)
		}
	}
	h := fnv.New64a()
	_, _ = h.Write(data)
	if got := fmt.Sprintf("%016x", h.Sum64()); got != want.FNV64 {
		return fmt.Errorf("stream digest %s, expected %s", got, want.FNV64)
	}
	return nil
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
	closing     map[uint16]string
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
	s := &f.sides[side]
	if tcp[13]&1 != 0 && v.closing[port] != "" {
		return s.finish(tcp, link, v.Packets, v.closing[port] == "half-close")
	}
	return s.add(tcp, link, v.Packets)
}

func (v *proof) match(want []Expectation) error {
	return v.matchWindow(want, false)
}

func (v *proof) matchWindow(want []Expectation, continuation bool) error {
	after := 0
	seen := map[string]bool{}
	summaries := map[uint16]*StreamSummary{}
	idle := map[uint16]uint64{}
	for _, w := range want {
		if w.Link < 0 || w.Link > 3 {
			return fmt.Errorf("invalid link")
		}
		if len(w.Set) > 0 {
			if w.Stream != nil || w.Control != "" || w.Pair != "" || w.Sequence != 0 {
				return fmt.Errorf("stream evidence on locator exchange")
			}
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
		if summaries[w.Port] != nil {
			return fmt.Errorf("marker after stream summary on port %d", w.Port)
		}
		if w.Stream != nil {
			summaries[w.Port] = w.Stream
		}
		seen[w.Marker] = true
		pos := bytes.Index(f.sides[0].data, []byte(w.Marker))
		if pos < 0 {
			return fmt.Errorf("marker missing")
		}
		if w.Pair != "" {
			if len(w.Pair) != 32 || seen[w.Pair] || w.Control != "" || w.Sequence != 0 || idle[w.Port] != 0 {
				return fmt.Errorf("invalid pipeline markers")
			}
			var err error
			after, err = f.checkPair(w, pos, after)
			if err != nil {
				return err
			}
			seen[w.Pair] = true
			v.Markers += 2
			continue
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
		if w.Control != "" || w.Sequence != 0 || idle[w.Port] != 0 {
			var err error
			after, err = f.checkControl(w, pos, after, idle)
			if err != nil {
				return err
			}
		}
		v.Markers++
	}
	if len(idle) != 0 {
		return fmt.Errorf("missing resume")
	}
	for port, f := range v.flows {
		if (!continuation && len(f.sides[0].data) == 0) || !bytes.Equal(f.sides[0].data, f.sides[1].data) || slices.Contains(f.sides[0].order, 0) || slices.Contains(f.sides[1].order, 0) {
			return fmt.Errorf("incomplete TCP stream")
		}
		if len(summaries) != 0 {
			if summaries[port] == nil {
				return fmt.Errorf("missing stream summary on port %d", port)
			}
			if err := f.checkRecords(*summaries[port]); err != nil {
				return fmt.Errorf("port %d: %w", port, err)
			}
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
	v.closing = make(map[uint16]string)
	for _, w := range want {
		if w.Control == "bulk" {
			v.DataLengths = new([4][2][]int)
		}
		if w.Control == "close" || w.Control == "half-close" {
			if v.closing[w.Port] != "" {
				return fmt.Errorf("duplicate close")
			}
			v.closing[w.Port] = w.Control
		}
	}
	counts := make(map[string]int)
	for i, r := range access {
		err := walk(r, v.ports, func(p Packet, ip []byte) error {
			side, link, err := directionOf(p)
			if err != nil || link != i {
				return fmt.Errorf("unexpected path on r%d", i)
			}
			if v.DataLengths != nil && p.Operation == 0 {
				header := int(p.TCP[12]>>4) * 4
				if len(p.TCP) > header {
					if !timestampOptions(p.TCP[20:header]) {
						return fmt.Errorf("unexpected data options on r%d", i)
					}
					v.DataLengths[i][side] = append(v.DataLengths[i][side], len(ip))
				}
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
