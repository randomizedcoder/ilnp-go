// Command ilnp-trace checks a QEMU capture on stdin or a handover directory.
package main

import (
	"encoding/json"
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
	return ilnpwire.VerifyFrom(fixed, access, want, size, initialLink)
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
