// Command ilnp-trace checks a QEMU capture on stdin or a handover directory.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"os"
	"strconv"

	"github.com/randomizedcoder/ilnp-go/internal/ilnpwire"
)

func verify(dir string, size, initialLink int) (ilnpwire.Evidence, error) {
	var want []ilnpwire.Expectation
	root, err := os.OpenRoot(dir)
	if err != nil {
		return ilnpwire.Evidence{}, err
	}
	defer root.Close()
	data, err := root.ReadFile("expectations.json")
	if err != nil {
		return ilnpwire.Evidence{}, err
	}
	if err = json.Unmarshal(data, &want); err != nil {
		return ilnpwire.Evidence{}, err
	}
	var access [4]io.Reader
	for i := range access {
		f, err := root.Open("r" + strconv.Itoa(i) + ".pcap")
		if err != nil {
			return ilnpwire.Evidence{}, err
		}
		defer f.Close()
		access[i] = f
	}
	fixed, err := root.Open("rs.pcap")
	if err != nil {
		return ilnpwire.Evidence{}, err
	}
	defer fixed.Close()
	data, err = root.ReadFile("scenario.json")
	if errors.Is(err, os.ErrNotExist) {
		return ilnpwire.VerifyFrom(fixed, access, want, size, initialLink)
	}
	if err != nil {
		return ilnpwire.Evidence{}, err
	}
	var schedule struct {
		Version     int      `json:"version"`
		Ports       []uint16 `json:"ports"`
		InitialLink int      `json:"initial_link"`
		Nonce       int      `json:"nonce_bytes"`
	}
	if err := json.Unmarshal(data, &schedule); err != nil {
		return ilnpwire.Evidence{}, err
	}
	if schedule.Version != 1 || schedule.InitialLink != initialLink || schedule.Nonce != size {
		return ilnpwire.Evidence{}, errors.New("scenario version, initial link or nonce mismatch")
	}
	return ilnpwire.VerifyPorts(fixed, access, want, size, initialLink, schedule.Ports)
}

func main() {
	dir := flag.String("dir", "", "directory containing expectations.json and the five router captures")
	size := flag.Int("nonce", 4, "expected nonce length in bytes")
	initial := flag.Int("initial-link", 0, "expected access link for the handshake")
	flag.Parse()
	var result any
	var err error
	if *dir == "" {
		result, err = ilnpwire.Inspect(os.Stdin)
	} else {
		result, err = verify(*dir, *size, *initial)
	}
	if err != nil {
		log.Fatal(err)
	}
	if err = json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Fatal(err)
	}
}
