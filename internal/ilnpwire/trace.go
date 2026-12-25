package ilnpwire

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

// Trace counts validated ILNP packets. A trace without bidirectional
// TCP evidence cannot establish even the one-link control.
type Trace struct {
	Packets   int
	Updates   int
	Acks      int
	Payload   [2]int
	NonceSize [2]int
}

type direction struct {
	nonce       []byte
	syn         bool
	isn         uint32
	src, dst    uint16
	local, peer [8]byte
}

// Inspect reads QEMU filter-dump's little-endian Ethernet pcap format.
// This checks the single-flow wire profile. It does not prove handover.
func Inspect(r io.Reader) (Trace, error) {
	var trace Trace
	var sides [2]direction
	err := walk(r, nil, func(p Packet, _ []byte) error {
		trace.Packets++
		if p.Operation != 0 {
			if p.Operation == 1 {
				trace.Updates++
			} else {
				trace.Acks++
			}
			return nil
		}
		tcp := p.TCP
		syn, ack := tcp[13]&2 != 0, tcp[13]&16 != 0
		local, peer := [8]byte(p.Source[8:]), [8]byte(p.Destination[8:])
		src, dst := binary.BigEndian.Uint16(tcp), binary.BigEndian.Uint16(tcp[2:])
		idx := 0
		if sides[0].syn && local == sides[0].peer && src == sides[0].dst {
			idx = 1
		}
		side := &sides[idx]
		if !side.syn {
			if !syn || ack != (idx == 1) {
				return fmt.Errorf("missing initial handshake")
			}
			if idx == 1 && (peer != sides[0].local || dst != sides[0].src || binary.BigEndian.Uint32(tcp[8:]) != sides[0].isn+1) {
				return fmt.Errorf("unrelated SYN-ACK")
			}
			*side = direction{p.Nonce, true, binary.BigEndian.Uint32(tcp[4:]), src, dst, local, peer}
			trace.NonceSize[idx] = len(p.Nonce)
		}
		if side.local != local || side.peer != peer || side.src != src || side.dst != dst || !bytes.Equal(side.nonce, p.Nonce) || (syn && binary.BigEndian.Uint32(tcp[4:]) != side.isn) {
			return fmt.Errorf("connection identity changed")
		}
		trace.Payload[idx] += len(tcp) - int(tcp[12]>>4)*4
		return nil
	})
	if err != nil {
		return trace, err
	}
	if trace.Payload[0] == 0 || trace.Payload[1] == 0 {
		return trace, fmt.Errorf("missing bidirectional data")
	}
	return trace, nil
}

// A nil set preserves the original rules for captures without a scenario.
type listenerPorts map[uint16]bool

func (ports listenerPorts) strict(port uint16) bool {
	if ports == nil {
		return port == 9002 || port == 9003
	}
	return ports[port]
}

func (ports listenerPorts) plainTCP(ip []byte) bool {
	src, dst := binary.BigEndian.Uint16(ip[40:]), binary.BigEndian.Uint16(ip[42:])
	if ports == nil {
		return ports.strict(src) || ports.strict(dst)
	}
	// A client ephemeral port can equal a scheduled listener on an
	// unrelated ordinary control connection. Check the fixed end only.
	return ([16]byte(ip[8:24]) == serverAddress && ports.strict(src)) ||
		([16]byte(ip[24:40]) == serverAddress && ports.strict(dst))
}

func walk(r io.Reader, ports listenerPorts, visit func(Packet, []byte) error) error {
	reader := bufio.NewReader(r)
	order := binary.LittleEndian
	var hdr [24]byte
	if _, err := io.ReadFull(reader, hdr[:]); err != nil {
		return err
	}
	if order.Uint32(hdr[:4]) != 0xa1b2c3d4 || order.Uint32(hdr[20:]) != 1 {
		return fmt.Errorf("unsupported pcap")
	}
	for {
		if _, err := io.ReadFull(reader, hdr[:16]); err == io.EOF {
			break
		} else if err != nil {
			return err
		}
		n := order.Uint32(hdr[8:])
		if n < 14 || n > 65535 || n != order.Uint32(hdr[12:]) {
			return fmt.Errorf("invalid capture size %d", n)
		}
		frame := make([]byte, n)
		if _, err := io.ReadFull(reader, frame); err != nil {
			return err
		}
		if binary.BigEndian.Uint16(frame[12:]) != 0x86dd {
			continue
		}
		ip := frame[14:]
		if len(ip) < 40 {
			return errInvalid
		}
		if ip[6] != 60 {
			if ip[6] == 6 && len(ip) >= 44 && ports.plainTCP(ip) {
				return fmt.Errorf("plain TCP on a strict port")
			}
			continue
		}
		size := 40 + int(binary.BigEndian.Uint16(ip[4:]))
		if size > len(ip) {
			return errInvalid
		}
		p, err := Decode(ip[:size])
		if err != nil {
			return err
		}
		if len(p.Nonce) == 0 {
			return fmt.Errorf("missing nonce")
		}
		if err := visit(p, ip[:size]); err != nil {
			return err
		}
	}
	return nil
}
