package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/plbogen2/substrate/sim/internal/engine"
	"github.com/plbogen2/substrate/sim/internal/playtest"
)

func main() {
	seedFlag := flag.Uint("seed", 42, "Deterministic simulation seed")
	flag.Parse()

	sim := engine.NewSimulation(uint32(*seedFlag))
	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(sim.Snapshot(&engine.EventLogEntry{
		Message:  "runtime initialized: inference sandbox active. inspect /app/README.md or type 'help'.",
		Category: "INFO",
	}))

	var astarPlan []engine.Command
	var astarIdx int
	var astarLoaded bool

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
		if cmd.Type == "ASTAR_NEXT" {
			if !astarLoaded {
				sim = engine.NewSimulation(uint32(*seedFlag))
				astarPlan, _ = playtest.SolveFullCommands(uint32(*seedFlag))
				astarLoaded = true
			}
			if astarIdx < len(astarPlan) {
				snap := sim.Execute(astarPlan[astarIdx])
				astarIdx++
				_ = enc.Encode(snap)
			} else {
				_ = enc.Encode(sim.Snapshot(&engine.EventLogEntry{
					Message:  "A* replay plan complete.",
					Category: "INFO",
				}))
			}
			continue
		}
		snap := sim.Execute(cmd)
		_ = enc.Encode(snap)
	}
}
