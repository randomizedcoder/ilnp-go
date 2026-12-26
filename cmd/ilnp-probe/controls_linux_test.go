package main

import (
	"bufio"
	"encoding/binary"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCommandFrames(t *testing.T) {
	second := strings.Repeat("9", 32)
	for _, tc := range []struct {
		description string
		command     string
		count       int
		flag        byte
	}{
		{"single frame", marker, 1, 0},
		{"two consecutive frames", "pair " + marker + " " + second, 2, 0},
		{"idle barrier", "idle " + marker, 1, idleRecord},
		{"bulk barrier", "bulk " + marker, 1, bulkRecord},
		{"missing bulk marker", "bulk ", 0, 0},
		{"half-close after move", "half-close " + marker, 1, halfCloseRecord},
		{"half-close missing marker", "half-close", 0, 0},
		{"close barrier", "close " + marker, 1, closeRecord},
		{"identical pair", "pair " + marker + " " + marker, 0, 0},
		{"missing second frame", "pair " + marker, 0, 0},
		{"short second marker", "pair " + marker + " " + second[:31], 0, 0},
		{"long idle marker", "idle " + marker + "0", 0, 0},
		{"resume while active", "resume " + marker, 0, 0},
	} {
		t.Run(tc.description, func(t *testing.T) {
			frames, err := commandFrames(tc.command, 41)
			if (err == nil) != (tc.count > 0) || len(frames) != tc.count {
				t.Fatalf("got %d frames and %v, want %d frames", len(frames), err, tc.count)
			}
			for i, f := range frames {
				if binary.BigEndian.Uint64(f[:]) != 41+uint64(i) || f[63] != tc.flag ||
					string(f[8:40]) != []string{marker, second}[i] {
					t.Fatalf("unexpected frame %d: %x", i, f)
				}
			}
		})
	}
}

func TestControlledExchange(t *testing.T) {
	client, server := loopback(t)
	defer client.Close()
	defer server.Close()
	type peer struct {
		commands chan string
		lines    chan string
		done     chan error
		seq      []uint64
	}
	start := func(role string) *peer {
		p := &peer{commands: make(chan string), lines: make(chan string, 8), done: make(chan error, 1)}
		r, w := io.Pipe()
		go func() {
			scan := bufio.NewScanner(r)
			for scan.Scan() {
				p.lines <- scan.Text()
			}
			close(p.lines)
			_ = r.Close()
		}()
		conn := client
		if role == "server" {
			conn = server
		}
		go func() {
			defer w.Close()
			p.done <- exchange(conn, role, p.commands, w, time.Hour, func(seq uint64) error {
				p.seq = append(p.seq, seq)
				return nil
			})
		}()
		t.Cleanup(func() { close(p.commands) })
		return p
	}
	c, s := start("client"), start("server")
	pair := "pair " + marker + " " + strings.Repeat("a", 32)
	for _, step := range []struct {
		target            *peer
		command, expected string
	}{
		{c, pair, pair},
		{c, "hold", "held"},
		{c, "release", "released"},
		{c, "idle " + marker, "idle 3"},
		{s, "query", "idle 3"},
		{c, "query", "idle 3"},
		{s, "resume", "resumed 3"},
		{c, "resume " + marker, marker},
		{c, "close " + marker, "closed 5"},
	} {
		select {
		case step.target.commands <- step.command:
		case <-time.After(3 * time.Second):
			t.Fatalf("blocked on %q", step.command)
		}
		select {
		case line := <-step.target.lines:
			if line != step.expected {
				t.Fatalf("%q returned %q, want %q", step.command, line, step.expected)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("no response to %q", step.command)
		}
	}
	for _, p := range []*peer{c, s} {
		if err := <-p.done; err != nil || !slices.Equal(p.seq, []uint64{1, 2, 3, 3, 4, 5}) {
			t.Fatalf("sequence %v, error %v", p.seq, err)
		}
	}
}

func TestBulkExchange(t *testing.T) {
	client, server := loopback(t)
	defer client.Close()
	defer server.Close()
	c, s := make(chan string, 2), make(chan string)
	c <- "bulk " + marker
	c <- "close " + marker
	done := make(chan error, 1)
	var clientOut, serverOut strings.Builder
	var clientSeq, serverSeq []uint64
	go func() {
		done <- exchange(server, "server", s, &serverOut, time.Hour, func(seq uint64) error {
			serverSeq = append(serverSeq, seq)
			return nil
		})
	}()
	err := exchange(client, "client", c, &clientOut, time.Hour, func(seq uint64) error {
		clientSeq = append(clientSeq, seq)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(clientSeq, []uint64{64, 65}) || !slices.Equal(clientSeq, serverSeq) ||
		!strings.HasPrefix(clientOut.String(), "bulk 1 ") || !strings.HasPrefix(serverOut.String(), "bulk 1 ") ||
		!strings.HasSuffix(clientOut.String(), "closed 65\n") {
		t.Fatalf("client %v %q, server %v %q", clientSeq, clientOut.String(), serverSeq, serverOut.String())
	}
}

func TestHalfClose(t *testing.T) {
	for _, tc := range []struct {
		class, description string
		length             int
		change             bool
		expected           string
	}{
		{"positive", "drain and reply after EOF", 4096, false, ""},
		{"boundary", "last byte missing", 4095, false, "unexpected EOF"},
		{"boundary", "one byte past final record", 4097, false, "unexpected data"},
		{"corner", "duplicate final record", 4160, false, "unexpected data"},
		{"negative", "altered last byte", 4096, true, "bulk record mismatch"},
	} {
		t.Run(tc.class+"/"+tc.description, func(t *testing.T) {
			client, server := loopback(t)
			defer client.Close()
			defer server.Close()
			if err := server.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
				t.Fatal(err)
			}
			commands := make(chan string, 1)
			commands <- "half-close " + marker
			done := make(chan error, 1)
			var out strings.Builder
			go func() {
				done <- exchange(client, "client", commands, &out, time.Hour, func(seq uint64) error {
					if seq != 1 {
						t.Errorf("unexpected sequence %d", seq)
					}
					return nil
				})
			}()
			// A read to EOF must finish before the peer sends any data.
			data, err := io.ReadAll(io.LimitReader(server, 4097))
			if err != nil || len(data) != 4096 || data[63] != halfCloseRecord ||
				string(data[8:40]) != marker || binary.BigEndian.Uint64(data[4032:]) != 64 {
				t.Fatalf("received %d bytes, error %v", len(data), err)
			}
			if tc.change {
				data[4095]++
			}
			data = append(data, data[4032:]...)
			if _, err = server.Write(data[:tc.length]); err != nil {
				t.Fatal(err)
			}
			if err = server.(*net.TCPConn).CloseWrite(); err != nil {
				t.Fatal(err)
			}
			err = <-done
			if tc.expected == "" {
				if err != nil || out.String() != "closed 64\n" {
					t.Fatalf("got %q, %v", out.String(), err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.expected) || out.Len() != 0 {
				t.Fatalf("got %q, %v, expected %s", out.String(), err, tc.expected)
			}
		})
	}
}
