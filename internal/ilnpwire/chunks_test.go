package ilnpwire

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestChunkProof(t *testing.T) {
	const marker = "11112222333344445555666677778888"
	syn, reply := segment(false, 0, 2, ""), segment(true, 0, 18, "")
	first := segment(false, 1, 24, marker[:31])
	last := segment(false, 32, 24, marker[31:])
	echo := segment(true, 1, 24, marker)
	request := []Expectation{{Port: 9002, Marker: marker}}
	for _, tc := range []struct {
		class, description string
		parts              [][][]byte
		expected           string
	}{
		{"positive", "complete stream", [][][]byte{{syn, reply, first, last, echo}}, ""},
		{"lower boundary", "one byte remains", [][][]byte{{syn, reply, first}, {last, echo}}, ""},
		{"corner", "sequence wrap, out of order and repeated", [][][]byte{{syn}, {reply, last}, {first, last}, {echo}}, ""},
		{"negative", "conflicting retransmission", [][][]byte{{syn, reply, first}, {segment(false, 1, 24, "2"), last, echo}}, "conflicting retransmission"},
		{"negative", "wrong nonce after split", [][][]byte{{syn, reply, first}, {with(last, func(b []byte) { b[47]++ }), echo}}, "nonce mismatch"},
		{"negative", "missing final echo", [][][]byte{{syn, reply, first}, {last}}, "echo mismatch"},
		{"negative", "reconnect", [][][]byte{{syn, reply, first}, {syn, last, echo}}, "new handshake"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			t.Logf("%s: %s, expected error %q", tc.class, tc.description, tc.expected)
			c, err := NewChunkProof(4, 0, []uint16{9002})
			if err != nil {
				t.Fatal(err)
			}
			var all [][]byte
			var got Checkpoint
			for i, part := range tc.parts {
				all = append(all, part...)
				if err = c.Append(0, bytes.NewReader(capture(part...))); err != nil {
					t.Fatal(err)
				}
				if err = c.Append(4, bytes.NewReader(capture(part...))); err != nil {
					break
				}
				got, err = c.Check(request)
				if i < len(tc.parts)-1 && err == nil {
					t.Fatal("premature commit")
				}
			}
			var access [4]io.Reader
			for i := range access {
				access[i] = bytes.NewReader(capture())
			}
			access[0] = bytes.NewReader(capture(all...))
			full, original := Verify(bytes.NewReader(capture(all...)), access, request, 4)
			if tc.expected != "" {
				for _, e := range []error{err, original} {
					if e == nil || !strings.Contains(e.Error(), tc.expected) {
						t.Fatalf("error %v, want %s", e, tc.expected)
					}
				}
			} else if err != nil || original != nil || got.Evidence != full || got.SHA256[9002] != fmt.Sprintf("%x", sha256.Sum256([]byte(marker))) {
				t.Fatalf("chunks %+v %v, full %+v %v", got, err, full, original)
			}
		})
	}
}

func TestChunkBarriers(t *testing.T) {
	_, packets, want, _ := recoveryFixture(t, "MOVE-011/25ms")
	c, err := NewChunkProof(4, 0, []uint16{9002})
	if err != nil {
		t.Fatal(err)
	}
	var got Checkpoint
	var data string
	for i := 0; i < len(packets); i += 2 {
		for j, packet := range packets[i : i+2] {
			p, err := Decode(packet)
			if err != nil {
				t.Fatal(err)
			}
			_, link, err := directionOf(p)
			if err != nil {
				t.Fatal(err)
			}
			for _, index := range []int{link, 4} {
				if err := c.Append(index, bytes.NewReader(capture(packet))); err != nil {
					t.Fatal(err)
				}
			}
			if i == 0 {
				continue
			}
			entry := want[i/2-1]
			got, err = c.Check([]Expectation{entry})
			if j == 0 {
				if err == nil {
					t.Fatal("committed without echo or ACK")
				}
			} else {
				data += entry.Marker
				if err != nil || got.SHA256[9002] != fmt.Sprintf("%x", sha256.Sum256([]byte(data))) {
					t.Fatalf("barrier %d: %+v %v", i, got, err)
				}
			}
		}
	}
	original, err := Verify(bytes.NewReader(capture(packets...)), accessCaptures(t, packets), want, 4)
	if err != nil || got.Evidence != original {
		t.Fatalf("chunks %+v full %+v %v", got, original, err)
	}
	if _, err := c.Check(want[:1]); err == nil {
		t.Fatal("reused old marker")
	}
}
