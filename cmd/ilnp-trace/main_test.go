package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScenarioReplay(t *testing.T) {
	// Empty captures let us distinguish a schedule rejection from the
	// ordinary evidence check without depending on a guest or a packet.
	header := make([]byte, 24)
	copy(header, []byte{0xd4, 0xc3, 0xb2, 0xa1, 2, 0, 4, 0})
	header[20] = 1
	for _, tc := range []struct {
		description, scenario, expected string
	}{
		{"legacy directory", "", "missing marker evidence"},
		{"malformed schedule", "{", "unexpected end of JSON input"},
		{"unknown version", `{"version":2,"nonce_bytes":4,"initial_link":0,"ports":[9002]}`, "scenario version"},
		{"wrong nonce", `{"version":1,"nonce_bytes":12,"initial_link":0,"ports":[9002]}`, "nonce mismatch"},
		{"wrong initial link", `{"version":1,"nonce_bytes":4,"initial_link":3,"ports":[9002]}`, "initial link"},
		{"no declared ports", `{"version":1,"nonce_bytes":4,"initial_link":0}`, "missing scenario ports"},
		{"custom listener needs a marker", `{"version":1,"nonce_bytes":4,"initial_link":0,"ports":[65535]}`, "missing marker for port 65535"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			dir := t.TempDir()
			write := func(name string, data []byte) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			for _, name := range []string{"rs", "r0", "r1", "r2", "r3"} {
				write(name+".pcap", header)
			}
			write("expectations.json", []byte("[]"))
			if tc.scenario != "" {
				write("scenario.json", []byte(tc.scenario))
			}
			if _, err := verify(dir, 4, 0, false); err == nil || !strings.Contains(err.Error(), tc.expected) {
				t.Fatalf("got %v, want %q", err, tc.expected)
			}
		})
	}
}
