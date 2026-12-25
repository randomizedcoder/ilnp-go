package ilnpwire

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func capture(segments ...[]byte) []byte {
	b := make([]byte, 24)
	binary.LittleEndian.PutUint32(b, 0xa1b2c3d4)
	binary.LittleEndian.PutUint32(b[20:], 1)
	for _, ip := range segments {
		header := make([]byte, 30)
		binary.LittleEndian.PutUint32(header[8:], uint32(len(ip)+14))
		binary.LittleEndian.PutUint32(header[12:], uint32(len(ip)+14))
		header[12+16] = 0x86
		header[13+16] = 0xdd
		b = append(b, header...)
		b = append(b, ip...)
	}
	return b
}

func TestInspect(t *testing.T) {
	first := fixture(t, syn)
	// The identifiers are unchanged. These fixtures use sequence 5 for the
	// peer and one byte of data per direction.
	reverse := func(b []byte) []byte {
		r := bytes.Clone(b)
		copy(r[8:], b[24:40])
		copy(r[24:], b[8:24])
		copy(r[48:], b[50:52])
		copy(r[50:], b[48:50])
		r[47] = 5
		return r
	}
	response := reverse(first)
	response[55] = 5
	response[59] = 2
	response[61] = 0x12
	binary.BigEndian.PutUint16(response[64:], 0xde47)
	data := append(bytes.Clone(first), 0x41)
	data[5]++
	data[55] = 2
	data[59] = 6
	data[61] = 0x18
	binary.BigEndian.PutUint16(data[64:], 0x9d3f)
	echo := reverse(data)
	echo[55] = 6
	echo[59] = 3
	binary.BigEndian.PutUint16(echo[64:], 0x9d3e)
	valid := capture(first, response, data, echo)
	if trace, err := Inspect(bytes.NewReader(valid)); err != nil || trace.Payload != [2]int{1, 1} {
		t.Fatalf("%+v: %v", trace, err)
	}
	changed := bytes.Clone(echo)
	changed[47]++
	for _, bad := range [][]byte{valid[:len(valid)-1], capture(first), capture(first, response, data, changed), capture(response, first, data, echo)} {
		if _, err := Inspect(bytes.NewReader(bad)); err == nil {
			t.Fatal("accepted incomplete or inconsistent stream")
		}
	}
}
