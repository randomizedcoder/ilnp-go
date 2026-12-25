package main

import (
	"bufio"
	"encoding/binary"
	"io"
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
