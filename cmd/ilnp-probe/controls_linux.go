package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// The final byte is reserved for a synchronized transition after the echo.
// Plain markers and periodic ticks retain the original zero padding.
const (
	idleRecord  = 1
	closeRecord = 2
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
	var b [1]byte
	n, err := tcp.Read(b[:])
	if n != 0 || err == nil {
		return fmt.Errorf("unexpected data after final frame")
	}
	if !errors.Is(err, io.EOF) {
		return fmt.Errorf("expected EOF after final frame: %w", err)
	}
	if role == "server" {
		return tcp.CloseWrite()
	}
	return nil
}
