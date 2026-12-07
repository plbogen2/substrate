package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/plbogen2/substrate/sim/internal/engine"
	"github.com/plbogen2/substrate/sim/internal/playtest"
)

func main() {
	seedFlag := flag.Uint("seed", 42, "Deterministic simulation seed")
	astarActFlag := flag.Int("astar-act", 1, "Starting act (1-5) for A* replay")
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
	var fullPlanLoaded bool
	var humanBot *playtest.HumanBot
	var humanSnap engine.PerceivedSnapshot
	type fullPlanResult struct {
		cmds []engine.Command
		seed uint32
	}
	var fullPlanCh chan fullPlanResult

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := bytes.TrimPrefix(scanner.Bytes(), []byte{0xEF, 0xBB, 0xBF})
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
		if cmd.Type == "HUMAN_NEXT" {
			if humanBot == nil {
				humanBot = playtest.NewHumanBot(uint32(*seedFlag), 0.06)
				humanSnap = sim.Snapshot(nil)
			}
			nextCmd := humanBot.NextCommand(humanSnap)
			humanSnap = sim.Execute(nextCmd)
			_ = enc.Encode(humanSnap)
			continue
		}
		if cmd.Type == "ASTAR_NEXT" {
			if !astarLoaded {
				planSeed := uint32(*seedFlag)
				startAct := *astarActFlag
				if cmd.OptionID != "" {
					if parsed, err := strconv.Atoi(cmd.OptionID); err == nil && parsed >= 1 && parsed <= 6 {
						startAct = parsed
					}
				}
				if startAct == 4 {
					// Fast path: solve Acts 1-3 -> Act 4 in <50ms, then defer Act 4-6 solving to the next step.
					p1Res := playtest.SolveWithAStar(planSeed, 25000)
					if !p1Res.Solved {
						planSeed = 1
						p1Res = playtest.SolveWithAStar(planSeed, 25000)
					}
					sim = engine.NewSimulation(planSeed)
					p1Cmds := playtest.TraceToCommands(p1Res.ActionTrace)
					var ffSnap engine.PerceivedSnapshot
					for _, c := range p1Cmds {
						ffSnap = sim.Execute(c)
					}
					astarLoaded = true
					fullPlanCh = make(chan fullPlanResult, 1)
					go func(s uint32) {
						cmds, r := playtest.SolveFullCommands(s)
						if !r.Solved || len(cmds) == 0 {
							s = 1
							cmds, _ = playtest.SolveFullCommands(s)
						}
						fullPlanCh <- fullPlanResult{cmds: cmds, seed: s}
					}(planSeed)
					_ = enc.Encode(ffSnap)
					continue
				}
				sim = engine.NewSimulation(planSeed)
				astarPlan, _ = playtest.SolveFullCommands(planSeed)
				if len(astarPlan) == 0 {
					planSeed = 1
					sim = engine.NewSimulation(planSeed)
					astarPlan, _ = playtest.SolveFullCommands(planSeed)
				}
				astarLoaded = true
				fullPlanLoaded = true
				if startAct > 1 {
					var ffSnap engine.PerceivedSnapshot
					for astarIdx < len(astarPlan) && sim.Snapshot(nil).Act < startAct {
						ffSnap = sim.Execute(astarPlan[astarIdx])
						astarIdx++
					}
					if ffSnap.Act >= startAct {
						_ = enc.Encode(ffSnap)
						continue
					}
				}
			} else if !fullPlanLoaded {
				if fullPlanCh != nil {
					select {
					case res := <-fullPlanCh:
						sim = engine.NewSimulation(res.seed)
						astarIdx = 0
						for astarIdx < len(res.cmds) && sim.Snapshot(nil).Act < 4 {
							sim.Execute(res.cmds[astarIdx])
							astarIdx++
						}
						astarPlan = res.cmds
						fullPlanLoaded = true
					default:
						// Still precomputing Act 4-6 plan in background; keep ticking smoothly without blocking UI.
						_ = enc.Encode(sim.Step(0.1))
						continue
					}
				} else {
					planSeed := uint32(*seedFlag)
					fullCmds, res := playtest.SolveFullCommands(planSeed)
					if !res.Solved || len(fullCmds) == 0 {
						planSeed = 1
						fullCmds, _ = playtest.SolveFullCommands(planSeed)
					}
					sim = engine.NewSimulation(planSeed)
					astarIdx = 0
					for astarIdx < len(fullCmds) && sim.Snapshot(nil).Act < 4 {
						sim.Execute(fullCmds[astarIdx])
						astarIdx++
					}
					astarPlan = fullCmds
					fullPlanLoaded = true
				}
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
