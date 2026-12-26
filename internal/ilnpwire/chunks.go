package ilnpwire

import (
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
)

// ChunkProof follows a single scheduled Go run across growing captures.
// Keep the original TCP history (and its 4 MiB bound) for retransmissions,
// but only search newly echoed bytes at each successful barrier.
type ChunkProof struct {
	proof
	size     int
	balance  map[string]int
	seen     map[string]bool
	digests  map[uint16]hash.Hash
	consumed map[uint16]int
}

// Checkpoint contains cumulative wire counts and per-listener echo digests.
type Checkpoint struct {
	Evidence
	SHA256 map[uint16]string
}

// NewChunkProof binds incremental verification to the scheduled sockets.
func NewChunkProof(size, initial int, ports []uint16) (*ChunkProof, error) {
	if size != 4 && size != 12 || initial < 0 || initial > 3 || len(ports) == 0 {
		return nil, fmt.Errorf("invalid chunk parameters")
	}
	c := &ChunkProof{
		proof: proof{initialLink: initial, ports: make(listenerPorts), flows: make(map[uint16]*flow)},
		size:  size, balance: make(map[string]int), seen: make(map[string]bool),
		digests: make(map[uint16]hash.Hash), consumed: make(map[uint16]int),
	}
	for _, port := range ports {
		if port == 0 || port == 9000 || port == 9001 || c.ports[port] {
			return nil, fmt.Errorf("invalid scenario port %d", port)
		}
		c.ports[port] = true
		c.digests[port] = sha256.New()
	}
	return c, nil
}

// Append ingests one pcap slice from r0..r3 or rs (index 4). Stage the
// decoded packets so a trailing partial record can be retried verbatim.
func (c *ChunkProof) Append(index int, r io.Reader) error {
	type sample struct {
		packet     Packet
		side, link int
		key        string
	}
	var batch []sample
	err := walk(r, c.ports, func(p Packet, ip []byte) error {
		side, link, err := directionOf(p)
		if err != nil || (index != 4 && index != link) {
			return fmt.Errorf("unexpected path on capture %d", index)
		}
		if len(p.Nonce) != c.size {
			return fmt.Errorf("unexpected nonce size")
		}
		ip[7] = 0
		batch = append(batch, sample{p, side, link, string(ip)})
		return nil
	})
	if err != nil {
		return err
	}
	for _, s := range batch {
		if index == 4 {
			if err := c.observe(s.packet, s.side, s.link); err != nil {
				return err
			}
			c.balance[s.key]--
		} else {
			c.balance[s.key]++
		}
		if c.balance[s.key] == 0 {
			delete(c.balance, s.key)
		}
	}
	return nil
}

// Check commits only a complete barrier. On incomplete evidence append
// further packets and retry with the same outstanding expectations.
func (c *ChunkProof) Check(want []Expectation) (Checkpoint, error) {
	if len(c.balance) != 0 || len(c.flows) != len(c.ports) {
		return Checkpoint{}, fmt.Errorf("unpaired packets or missing flow")
	}
	updates := 0
	for _, w := range want {
		if len(w.Set) > 0 {
			updates++
		} else if c.seen[w.Marker] || w.Control != "" || w.Pair != "" || w.Stream != nil {
			return Checkpoint{}, fmt.Errorf("stale or unsupported marker")
		}
	}
	if len(c.exchanges) != updates {
		return Checkpoint{}, fmt.Errorf("expected %d new exchanges, saw %d", updates, len(c.exchanges))
	}
	window := c.proof
	window.flows = make(map[uint16]*flow)
	for port, f := range c.flows {
		copyFlow := *f
		for i := range copyFlow.sides {
			s := &copyFlow.sides[i]
			n := c.consumed[port]
			s.data, s.order, s.links = s.data[n:], s.order[n:], s.links[n:]
		}
		window.flows[port] = &copyFlow
	}
	if err := window.matchWindow(want, c.Markers > 0); err != nil {
		return Checkpoint{}, err
	}
	for _, w := range want {
		if w.Marker != "" {
			c.seen[w.Marker] = true
		}
	}
	c.Markers = window.Markers
	c.exchanges = nil
	sum := make(map[uint16]string)
	for port, f := range window.flows {
		b := f.sides[0].data
		_, _ = c.digests[port].Write(b)
		c.consumed[port] += len(b)
		sum[port] = fmt.Sprintf("%x", c.digests[port].Sum(nil))
	}
	return Checkpoint{c.Evidence, sum}, nil
}
