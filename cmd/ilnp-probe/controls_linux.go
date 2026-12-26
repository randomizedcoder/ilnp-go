package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"syscall"
	"time"
)

// The final byte selects the exchange or shutdown operation.
// Plain markers and periodic ticks retain the original zero padding.
const (
	idleRecord      = 1
	closeRecord     = 2
	bulkRecord      = 3
	halfCloseRecord = 4
)

type probeFrame [64]byte

func commandFrames(command string, seq uint64) ([]probeFrame, error) {
	fields := strings.Split(command, " ")
	kind := byte(0)
	switch {
	case len(fields) == 1 && len(command) == 32:
		fields = []string{command}
	case len(fields) == 2 && fields[0] == "idle":
		fields, kind = fields[1:], idleRecord
	case len(fields) == 2 && fields[0] == "close":
		fields, kind = fields[1:], closeRecord
	case len(fields) == 2 && fields[0] == "bulk":
		fields, kind = fields[1:], bulkRecord
	case len(fields) == 2 && fields[0] == "half-close":
		fields, kind = fields[1:], halfCloseRecord
	case len(fields) == 3 && fields[0] == "pair" && fields[1] != fields[2]:
		fields = fields[1:]
	default:
		return nil, fmt.Errorf("invalid marker")
	}
	frames := make([]probeFrame, len(fields))
	for i, marker := range fields {
		if len(marker) != 32 {
			return nil, fmt.Errorf("invalid marker")
		}
		binary.BigEndian.PutUint64(frames[i][:], seq+uint64(i))
		copy(frames[i][8:], marker)
		frames[i][63] = kind
	}
	return frames, nil
}

// A marked record followed by 63 numbered ticks forces segmentation even
// on the largest access link. Echo the entire block in one write as well.
func bulkEcho(c net.Conn, role string, first probeFrame, out io.Writer, verify func(uint64) error) error {
	tcp, ok := c.(*net.TCPConn)
	if !ok {
		return fmt.Errorf("bulk requires TCP")
	}
	closing := first[63] == halfCloseRecord
	seq := binary.BigEndian.Uint64(first[:])
	// The preceding echo checked both endpoints in ESTABLISHED. By
	// the time the server reads this block it can be in CLOSE_WAIT,
	// where IPV6_ILNP_INFO no longer reports negotiation.
	if closing && role == "client" {
		if err := verify(seq); err != nil {
			return err
		}
	}
	var block, received [4096]byte
	copy(block[:], first[:])
	for i := 1; i < 64; i++ {
		binary.BigEndian.PutUint64(block[i*64:], seq+uint64(i))
	}
	offset := 0
	if role == "client" {
		if _, err := c.Write(block[:]); err != nil {
			return err
		}
		if closing {
			if err := tcp.CloseWrite(); err != nil {
				return err
			}
		}
	} else {
		copy(received[:], first[:])
		offset = len(first)
	}
	if _, err := io.ReadFull(c, received[offset:]); err != nil {
		return err
	}
	if received != block {
		return fmt.Errorf("bulk record mismatch")
	}
	if closing {
		// The server withholds every byte of the reverse block until
		// it has drained the client's entire write and observed EOF.
		if err := expectEOF(c); err != nil {
			return err
		}
	}
	if role == "server" {
		if _, err := c.Write(received[:]); err != nil {
			return err
		}
	}
	if closing {
		if role == "server" {
			return tcp.CloseWrite()
		}
		_, err := fmt.Fprintf(out, "closed %d\n", seq+63)
		return err
	}
	if err := verify(seq + 63); err != nil {
		return err
	}
	raw, err := tcp.SyscallConn()
	if err != nil {
		return err
	}
	var mss int
	if e := raw.Control(func(fd uintptr) {
		mss, err = syscall.GetsockoptInt(int(fd), syscall.IPPROTO_TCP, syscall.TCP_MAXSEG)
	}); e != nil {
		return e
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "bulk %d %d\n", seq, mss)
	return err
}

// An idle socket still answers explicit endpoint queries over the serial
// control channel. Neither peer waits for TCP data until told to resume.
func waitIdle(c net.Conn, role string, commands <-chan string, out io.Writer, seq uint64, verify func(uint64) error) (string, error) {
	if err := c.SetDeadline(time.Time{}); err != nil {
		return "", err
	}
	if role == "client" {
		fmt.Fprintf(out, "idle %d\n", seq)
	}
	for command := range commands {
		switch {
		case command == "query":
			if err := verify(seq); err != nil {
				return "", err
			}
			fmt.Fprintf(out, "idle %d\n", seq)
		case role == "server" && command == "resume":
			fmt.Fprintf(out, "resumed %d\n", seq)
			return "", nil
		case role == "client" && strings.HasPrefix(command, "resume ") && len(command) == len("resume ")+32:
			return strings.TrimPrefix(command, "resume "), nil
		default:
			return "", fmt.Errorf("invalid idle command")
		}
	}
	return "", io.ErrUnexpectedEOF
}

// The client sends FIN first. Both endpoints require EOF immediately after
// the last numbered record, within the active exchange deadline.
func finishStream(c net.Conn, role string) error {
	tcp, ok := c.(*net.TCPConn)
	if !ok {
		return fmt.Errorf("close requires TCP")
	}
	if role == "client" {
		if err := tcp.CloseWrite(); err != nil {
			return err
		}
	}
	if err := expectEOF(c); err != nil {
		return err
	}
	if role == "server" {
		return tcp.CloseWrite()
	}
	return nil
}

func expectEOF(c net.Conn) error {
	var b [1]byte
	n, err := c.Read(b[:])
	if n != 0 || err == nil {
		return fmt.Errorf("unexpected data after final frame")
	}
	if !errors.Is(err, io.EOF) {
		return fmt.Errorf("expected EOF after final frame: %w", err)
	}
	return nil
}
