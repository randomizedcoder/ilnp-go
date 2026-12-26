package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func captureDirectory(t *testing.T, withFrame bool) string {
	t.Helper()
	dir := t.TempDir()
	data := make([]byte, 54)
	copy(data, []byte{0xd4, 0xc3, 0xb2, 0xa1, 2, 0, 4, 0})
	data[20], data[32], data[36] = 1, 14, 14
	if !withFrame {
		data = data[:24]
	}
	for _, name := range []string{"r0", "r1", "r2", "r3", "rs"} {
		if err := os.WriteFile(filepath.Join(dir, name+".pcap"), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "scenario.json"), []byte(`{"version":1,"ports":[9002],"nonce_bytes":4,"initial_link":0}`), 0600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCaptureBoundaries(t *testing.T) {
	dir := captureDirectory(t, false)
	for _, tc := range []struct {
		class, description, ends, expected string
	}{
		{"lower boundary", "headers only", "24,24,24,24,24", "pending"},
		{"negative", "missing capture", "24,24,24,24", "five capture ends"},
		{"lower boundary", "header cut short", "23,24,24,24,24", "shrank"},
		{"upper boundary", "one byte beyond capture", "24,24,24,24,25", "beyond file"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			t.Logf("%s: %s, expect %s", tc.class, tc.description, tc.expected)
			var output bytes.Buffer
			err := follow(dir, 4, 0, strings.NewReader(`{"Ends":[`+tc.ends+`]}`), &output)
			if tc.expected == "pending" {
				if err != nil || !strings.Contains(output.String(), tc.expected) {
					t.Fatalf("got %v, %s", err, &output)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.expected) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

// A writer may publish a pcap record header before the frame itself.
// Retrying the next snapshot must consume the same header just once.
func TestPartialCaptureRetry(t *testing.T) {
	dir := captureDirectory(t, true)
	for _, tc := range []struct {
		end                   int
		description, expected string
	}{
		{39, "partial header", "unexpected EOF"},
		{40, "complete header and no frame bytes", "EOF"},
		{41, "first frame byte", "unexpected EOF"},
		{53, "final frame byte missing", "unexpected EOF"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			t.Logf("boundary: %s, expect pending %s then complete pcap with no ILNP flow", tc.description, tc.expected)
			var output bytes.Buffer
			requests := fmt.Sprintf(`{"Ends":[54,54,54,54,%d]}{"Ends":[54,54,54,54,54]}`, tc.end)
			err := follow(dir, 4, 0, strings.NewReader(requests), &output)
			want := fmt.Sprintf("{\"pending\":\"%s\"}\n{\"pending\":\"unpaired packets or missing flow\"}\n", tc.expected)
			if err != nil || output.String() != want {
				t.Fatalf("got %v, %q want %q", err, output.String(), want)
			}
		})
	}
}
