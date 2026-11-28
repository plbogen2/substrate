package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/plbogen2/substrate/sim/internal/engine"
)

func main() {
	seedFlag := flag.Uint("seed", 42, "Deterministic simulation seed")
	flag.Parse()

	sim := engine.NewSimulation(uint32(*seedFlag))
	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(sim.Snapshot(&engine.EventLogEntry{
		Message:  "Go simulation core online. Villa Straylight enclave active.",
		Category: "INFO",
	}))

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var cmd engine.Command
		if err := json.Unmarshal(line, &cmd); err != nil {
			_ = enc.Encode(sim.Snapshot(&engine.EventLogEntry{
				Message:  fmt.Sprintf("Invalid command JSON: %v", err),
				Category: "ALERT",
			}))
			continue
		}
		snap := sim.Execute(cmd)
		_ = enc.Encode(snap)
	}
}
