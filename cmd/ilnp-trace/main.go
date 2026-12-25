// Command ilnp-trace inspects a single-flow QEMU Ethernet capture on stdin.
package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/randomizedcoder/ilnp-go/internal/ilnpwire"
)

func main() {
	trace, err := ilnpwire.Inspect(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	if err = json.NewEncoder(os.Stdout).Encode(trace); err != nil {
		log.Fatal(err)
	}
}
