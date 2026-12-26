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

type scenario struct {
	Events      []ilnpwire.SeedMove `json:"events"`
	Case        string              `json:"case"`
	Version     int                 `json:"version"`
	Ports       []uint16            `json:"ports"`
	InitialLink int                 `json:"initial_link"`
	Nonce       int                 `json:"nonce_bytes"`
}

func readScenario(data []byte, size, initialLink int) (scenario, error) {
	var schedule scenario
	if err := json.Unmarshal(data, &schedule); err != nil {
		return scenario{}, err
	}
	if schedule.Version != 1 || schedule.InitialLink != initialLink || schedule.Nonce != size {
		return scenario{}, errors.New("scenario version, initial link or nonce mismatch")
	}
	return schedule, nil
}

func verify(dir string, size, initialLink int, delivery bool) (ilnpwire.Evidence, error) {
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
	if !delivery && errors.Is(err, os.ErrNotExist) {
		return ilnpwire.VerifyFrom(fixed, access, want, size, initialLink)
	}
	if err != nil {
		return ilnpwire.Evidence{}, err
	}
	schedule, err := readScenario(data, size, initialLink)
	if err != nil {
		return ilnpwire.Evidence{}, err
	}
	if !delivery {
		return ilnpwire.VerifyPorts(fixed, access, want, size, initialLink, schedule.Ports)
	}
	if initialLink != 0 && schedule.Case != "SOAK-002" {
		return ilnpwire.Evidence{}, errors.New("queue requires initial link 0")
	}
	server, err := root.Open("s0.pcap")
	if err != nil {
		return ilnpwire.Evidence{}, err
	}
	defer server.Close()
	data, err = root.ReadFile("queue.json")
	if err != nil {
		return ilnpwire.Evidence{}, err
	}
	var records []ilnpwire.QueueEvent
	if err = json.Unmarshal(data, &records); err != nil {
		return ilnpwire.Evidence{}, err
	}
	if schedule.Case == "SOAK-002" {
		return ilnpwire.VerifySeeded(fixed, server, access, want, size, initialLink, schedule.Ports, schedule.Events, records)
	}
	return ilnpwire.VerifyDelivery(fixed, server, access, want, size, schedule.Ports, schedule.Case, records)
}

func main() {
	dir := flag.String("dir", "", "directory containing expectations.json and the five router captures")
	size := flag.Int("nonce", 4, "expected nonce length in bytes")
	initial := flag.Int("initial-link", 0, "expected access link for the handshake")
	stream := flag.Bool("follow", false, "check successive capture boundaries and new expectations on stdin")
	delivery := flag.Bool("delivery", false, "also verify queued delivery against s0.pcap and queue.json")
	flag.Parse()
	if *stream {
		if *dir == "" || *delivery {
			log.Fatal("-follow requires -dir without -delivery")
		}
		if err := follow(*dir, *size, *initial, os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *delivery && *dir == "" {
		log.Fatal("-delivery requires -dir")
	}
	var result any
	var err error
	if *dir == "" {
		result, err = ilnpwire.Inspect(os.Stdin)
	} else {
		result, err = verify(*dir, *size, *initial, false)
		if err == nil && *delivery {
			result, err = verify(*dir, *size, *initial, true)
		}
	}
	if err != nil {
		log.Fatal(err)
	}
	if err = json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Fatal(err)
	}
}
