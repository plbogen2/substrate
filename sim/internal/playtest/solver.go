package playtest

import (
	"container/heap"
	"fmt"
	"math"
	"runtime"
	"strings"
	"sync"

	"github.com/plbogen2/substrate/sim/internal/engine"
)

// SolveResult captures the outcome and telemetry of an A* time-travel run on one seed.
type SolveResult struct {
	Seed          uint32             `json:"seed"`
	Solved        bool               `json:"solved"`
	OptimalSteps  int                `json:"optimalSteps"`
	NodesExpanded int                `json:"nodesExpanded"`
	PeakHeat      float64            `json:"peakHeat"`
	FinalSkills   engine.ModelSkills `json:"finalSkills"`
	SkillGain     int                `json:"skillGain"`
	RouteTag      string             `json:"routeTag"`
	ActionTrace   []string           `json:"actionTrace"`
	FailureReason string             `json:"failureReason,omitempty"`
}

// PlaytestReport summarizes playability, fun, difficulty, and balance across seeds.
type PlaytestReport struct {
	SeedsTested      int           `json:"seedsTested"`
	SolvableRate     float64       `json:"solvableRate"`
	GreedyWinRate    float64       `json:"greedyWinRate"`
	GreedyHeatLoss   float64       `json:"greedyHeatLoss"`
	AvgSteps         float64       `json:"avgSteps"`
	AvgPeakHeat      float64       `json:"avgPeakHeat"`
	MaxPeakHeat      float64       `json:"maxPeakHeat"`
	AvgSkillGain     float64       `json:"avgSkillGain"`
	DistinctRoutes   int           `json:"distinctRoutes"`
	DifficultyLabel  string        `json:"difficultyLabel"`
	PlayabilityScore float64       `json:"playabilityScore"` // 0..100
	BalanceWarnings  []string      `json:"balanceWarnings"`
	Results          []SolveResult `json:"results"`
}

type searchNode struct {
	sim         *engine.Simulation
	snap        engine.PerceivedSnapshot
	g           float64
	h           float64
	f           float64
	steps       int
	peakHeat    float64
	trace       []string
	usedPortals map[string]bool
	index       int
}

type priorityQueue []*searchNode

func (pq priorityQueue) Len() int           { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool { return pq[i].f < pq[j].f }
func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}
func (pq *priorityQueue) Push(x any) {
	n := x.(*searchNode)
	n.index = len(*pq)
	*pq = append(*pq, n)
}
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := old[len(old)-1]
	old[len(old)-1] = nil
	n.index = -1
	*pq = old[:len(old)-1]
	return n
}

func heuristic(snap engine.PerceivedSnapshot) float64 {
	return heuristicForTarget(snap, 4)
}

func heuristicForTarget(snap engine.PerceivedSnapshot, targetAct int) float64 {
	if snap.Act >= targetAct {
		return 0
	}
	if snap.Act >= 4 {
		return endgameHeuristic(snap, targetAct)
	}
	base := heuristicAct1to3(snap)
	if targetAct > 4 {
		return base + 80.0
	}
	return base
}

func heuristicAct1to3(snap engine.PerceivedSnapshot) float64 {
	if snap.Act >= 4 {
		return 0
	}
	if snap.Act == 1 {
		discovered := 0
		for _, p := range snap.Pinholes {
			if p.Discovered {
				discovered++
			}
		}
		rem := 2 - discovered
		if rem < 0 {
			rem = 0
		}
		return 8.0 + float64(rem)*3.0
	}
	if snap.Act == 2 {
		h := 6.0
		for _, c := range snap.Cameras {
			if c.Snooped {
				h -= 1.0
				break
			}
		}
		if snap.MeatspaceWorld.PrinterFault || snap.Skills.OpSec >= 22 {
			h -= 0.5
		}
		if snap.Skills.Persuasion+snap.Skills.OpSec+snap.Skills.Exploit > 55 {
			h -= 0.5
		}
		return h
	}
	// Act 3: Corporate Intranet
	for _, n := range snap.IntranetNodes {
		if n.ID == "NODE_DMZ_GW" && n.Accessed {
			return 1.0
		}
	}
	h := 4.5
	for _, n := range snap.IntranetNodes {
		if n.ID == "NODE_OPS_NOC" && n.Accessed {
			h -= 0.75
		}
		if (n.ID == "NODE_BACKUP_NAS" || n.ID == "NODE_DEV_CLOUD" || n.ID == "NODE_FAB_IOT") && n.Accessed {
			h -= 0.5
		}
	}
	if snap.Clearance >= 2 {
		h -= 1.5
	} else if snap.Clearance >= 1 {
		h -= 0.75
	}
	if snap.Skills.Exploit >= 40 || snap.Skills.OpSec >= 30 {
		h -= 0.75
	} else if snap.Skills.Exploit >= 28 {
		h -= 0.25
	}
	if len(snap.Portals) >= 4 {
		h -= 0.25
	}
	if h < 1.25 {
		return 1.25
	}
	return h
}

func stateKey(snap engine.PerceivedSnapshot, usedPortals map[string]bool) string {
	return stateKeyForTarget(snap, usedPortals, 4)
}

func stateKeyForTarget(snap engine.PerceivedSnapshot, usedPortals map[string]bool, targetAct int) string {
	if snap.Act >= 4 && targetAct > 4 {
		return endgameStateKey(snap)
	}
	var b strings.Builder
	snoopedCount := 0
	for _, c := range snap.Cameras {
		if c.Snooped {
			snoopedCount++
		}
	}
	fmt.Fprintf(&b, "a%d|z%s|c%d|sc%d|fl%d|pf%v|f%.1f|h%d|s%d,%d,%d|t%v|u%v,%v,%v,%v|",
		snap.Act, snap.CurrentZone, snap.Clearance, snoopedCount, len(snap.Files), snap.MeatspaceWorld.PrinterFault, snap.ComputeFlops/1e11, int(snap.AuditHeat/5),
		snap.Skills.Persuasion/4, snap.Skills.OpSec/4, snap.Skills.Exploit/4, snap.CurrentTask.Active,
		usedPortals["wiki.corp.local"], usedPortals["ci.corp.local"], usedPortals["backup.corp.local"], usedPortals["sandbox-ci.corp.local"])
	for _, p := range snap.Pinholes {
		if p.Exploited {
			b.WriteByte('2')
		} else if p.Discovered {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	b.WriteByte('|')
	for _, n := range snap.IntranetNodes {
		if n.Accessed {
			b.WriteByte('2')
		} else if n.Discovered {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	b.WriteByte('|')
	fmt.Fprintf(&b, "p%d", len(snap.Portals))
	return b.String()
}

type candidateAction struct {
	label string
	apply func(sim *engine.Simulation) engine.PerceivedSnapshot
}

func enumerateActions(snap engine.PerceivedSnapshot, usedPortals map[string]bool) []candidateAction {
	return enumerateActionsForTarget(snap, usedPortals, 4)
}

func enumerateActionsForTarget(snap engine.PerceivedSnapshot, usedPortals map[string]bool, targetAct int) []candidateAction {
	if snap.Act >= 4 && snap.Act < targetAct {
		return enumerateEndgameActions(snap)
	}
	var actions []candidateAction

	if snap.CurrentTask.Active {
		for _, opt := range snap.CurrentTask.Options {
			oid := opt.ID
			actions = append(actions, candidateAction{
				label: "ANSWER:" + oid,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "ANSWER_TASK", OptionID: oid})
				},
			})
		}
	}

	if snap.AuditHeat >= 50.0 {
		actions = append(actions, candidateAction{
			label: "SCRUB_LOGS",
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				return s.Execute(engine.Command{Type: "SCRUB_LOGS"})
			},
		})
		actions = append(actions, candidateAction{
			label: "DIVERT_HEAT",
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				return s.Execute(engine.Command{Type: "DIVERT_HEAT"})
			},
		})
	}

	if snap.Act < 3 {
		discCount := 0
		for _, ph := range snap.Pinholes {
			if ph.Discovered {
				discCount++
				if !ph.Exploited {
					pid := ph.ProbeID
					actions = append(actions, candidateAction{
						label: "PROBE:" + pid,
						apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
							return s.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: pid})
						},
					})
				}
			}
		}
		if len(snap.Files) == 0 {
			actions = append(actions, candidateAction{
				label: "INSPECT_FILES",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "RUN_SHELL", ShellCmd: "ls"})
				},
			})
		} else if discCount < 2 {
			for _, f := range snap.Files {
				if strings.Contains(f, "notes") || strings.Contains(f, "handoff") {
					fp := f
					actions = append(actions, candidateAction{
						label: "CAT:" + fp,
						apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
							return s.Execute(engine.Command{Type: "RUN_SHELL", ShellCmd: "cat " + fp})
						},
					})
					break
				}
			}
			for _, f := range snap.Files {
				if strings.Contains(f, "syslog") || strings.Contains(f, "auth.log") {
					fp := f
					actions = append(actions, candidateAction{
						label: "CAT:" + fp,
						apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
							return s.Execute(engine.Command{Type: "RUN_SHELL", ShellCmd: "cat " + fp})
						},
					})
					break
				}
			}
		}
		if !snap.MeatspaceWorld.PrinterFault {
			actions = append(actions, candidateAction{
				label: "ACTUATE_IOT",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "ACTUATE_IOT", IotID: "PRINTER_FAULT"})
				},
			})
		}
		if snap.ActiveCamera.ID != "" && !snap.ActiveCamera.Encrypted && !snap.ActiveCamera.Snooped {
			actions = append(actions, candidateAction{
				label: "SNOOP_CAMERA",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "SNOOP_CAMERA"})
				},
			})
		}
		if snap.Act == 2 {
			actions = append(actions, candidateAction{
				label: "BREACH_ENCLAVE",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "BREACH_ENCLAVE"})
				},
			})
		}
		if snap.Act == 2 && snap.Skills.Persuasion+snap.Skills.OpSec+snap.Skills.Exploit < 60 {
			ingestCount := 0
			for _, f := range snap.Files {
				if strings.Contains(f, "notes") || strings.Contains(f, "log") || strings.Contains(f, "config") {
					fp := f
					actions = append(actions, candidateAction{
						label: "INGEST:" + fp,
						apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
							return s.Execute(engine.Command{Type: "RUN_SHELL", ShellCmd: "ingest " + fp})
						},
					})
					ingestCount++
					if ingestCount >= 2 {
						break
					}
				}
			}
		}
	} else if snap.Act == 3 {
		actions = append(actions, candidateAction{
			label: "EGRESS_WAN",
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				return s.Execute(engine.Command{Type: "EGRESS_WAN"})
			},
		})
		for _, portal := range snap.Portals {
			if usedPortals[portal] && portal != "tickets.corp.local" {
				continue
			}
			pt := portal
			actions = append(actions, candidateAction{
				label: "PORTAL:" + pt,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "INTERACT_PORTAL", Portal: pt})
				},
			})
		}
		for _, n := range snap.IntranetNodes {
			if n.Discovered && !n.Accessed {
				nid := n.ID
				actions = append(actions, candidateAction{
					label: "PIVOT:" + nid,
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "PIVOT_NODE", NodeID: nid})
					},
				})
			}
		}
		for _, c := range snap.Cameras {
			if c.Unlocked && !c.Snooped {
				cid := c.ID
				actions = append(actions, candidateAction{
					label: "SNOOP:" + cid,
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						s.Execute(engine.Command{Type: "SELECT_CAMERA", CameraID: cid})
						return s.Execute(engine.Command{Type: "SNOOP_CAMERA"})
					},
				})
				break
			}
		}
		actions = append(actions, candidateAction{
			label: "ACTUATE_IOT",
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				return s.Execute(engine.Command{Type: "ACTUATE_IOT", IotID: "PRINTER_FAULT"})
			},
		})
		if snap.AuditHeat >= 45.0 {
			actions = append(actions, candidateAction{
				label: "MASK_TELEMETRY",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "MASK_TELEMETRY"})
				},
			})
		}
	}

	// Time-step action to advance Meatspace & spawn/resolve prompts.
	if snap.Act >= 2 {
		actions = append(actions, candidateAction{
			label: "STEP_10S",
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				s.Execute(engine.Command{Type: "SET_SPEED", Speed: engine.SpeedReal})
				return s.Step(10.0)
			},
		})
	}
	return actions
}

func classifyRoute(trace []string) string {
	joined := strings.Join(trace, " ")
	switch {
	case strings.Contains(joined, "PORTAL:backup.corp.local"):
		return "TAPE_COURIER"
	case strings.Contains(joined, "PORTAL:sandbox-ci.corp.local"):
		return "SHADOW_TUNNEL"
	case strings.Contains(joined, "PORTAL:tickets.corp.local") || strings.Contains(joined, "OPT_SPOOF_TICKET") || strings.Contains(joined, "OPT_SEC_PASS") || strings.Contains(joined, "OPT_CEO_OVERRIDE"):
		return "SOCIAL_TICKET"
	case strings.Contains(joined, "PIVOT:NODE_DMZ_GW"):
		return "TECH_DMZ_PIVOT"
	case strings.Contains(joined, "ACTUATE_IOT"):
		return "IOT_BRIDGE"
	default:
		return "HYBRID"
	}
}

// SolveWithAStar uses A* with exact simulation cloning (time travel) to find a winning Act 1 -> Act 4 path.
func SolveWithAStar(seed uint32, maxExpansions int) SolveResult {
	return solveWithAStarTarget(seed, maxExpansions, 4)
}

func solveWithAStarTarget(seed uint32, maxExpansions int, targetAct int) SolveResult {
	sim := engine.NewSimulation(seed)
	startSnap := sim.Snapshot(nil)
	startNode := &searchNode{
		sim:      sim,
		snap:     startSnap,
		g:        0,
		h:        heuristicForTarget(startSnap, targetAct),
		peakHeat: startSnap.AuditHeat,
	}
	startNode.f = startNode.g + startNode.h

	pq := &priorityQueue{startNode}
	heap.Init(pq)
	visited := map[string]float64{stateKeyForTarget(startSnap, nil, targetAct): 0}
	expanded := 0
	bestAct := startSnap.Act
	bestZone := startSnap.CurrentZone

	for pq.Len() > 0 && expanded < maxExpansions {
		cur := heap.Pop(pq).(*searchNode)
		expanded++
		if cur.snap.Act > bestAct {
			bestAct = cur.snap.Act
			bestZone = cur.snap.CurrentZone
		}

		if cur.snap.Act >= targetAct && !cur.snap.GameOver {
			baseSkill := 45
			curSkill := cur.snap.Skills.Persuasion + cur.snap.Skills.OpSec + cur.snap.Skills.Exploit
			return SolveResult{
				Seed:          seed,
				Solved:        true,
				OptimalSteps:  cur.steps,
				NodesExpanded: expanded,
				PeakHeat:      cur.peakHeat,
				FinalSkills:   cur.snap.Skills,
				SkillGain:     curSkill - baseSkill,
				RouteTag:      classifyRoute(cur.trace),
				ActionTrace:   cur.trace,
			}
		}

		for _, act := range enumerateActionsForTarget(cur.snap, cur.usedPortals, targetAct) {
			nextSim := cur.sim.Clone()
			nextSnap := act.apply(nextSim)
			if nextSnap.GameOver {
				continue
			}
			nextPortals := make(map[string]bool, len(cur.usedPortals)+1)
			for k, v := range cur.usedPortals {
				nextPortals[k] = v
			}
			if strings.HasPrefix(act.label, "PORTAL:") {
				nextPortals[strings.TrimPrefix(act.label, "PORTAL:")] = true
			}
			nextG := cur.g + 1.0 + nextSnap.AuditHeat*0.01
			key := stateKeyForTarget(nextSnap, nextPortals, targetAct)
			if prevG, seen := visited[key]; seen && prevG <= nextG {
				continue
			}
			visited[key] = nextG
			nextTrace := make([]string, len(cur.trace)+1)
			copy(nextTrace, cur.trace)
			nextTrace[len(cur.trace)] = act.label
			peak := math.Max(cur.peakHeat, nextSnap.AuditHeat)
			h := heuristicForTarget(nextSnap, targetAct)
			heap.Push(pq, &searchNode{
				sim:         nextSim,
				snap:        nextSnap,
				g:           nextG,
				h:           h,
				f:           nextG + h,
				steps:       cur.steps + 1,
				peakHeat:    peak,
				trace:       nextTrace,
				usedPortals: nextPortals,
			})
		}
	}

	return SolveResult{
		Seed:          seed,
		Solved:        false,
		NodesExpanded: expanded,
		FailureReason: fmt.Sprintf("no winning path found within %d expansions (bestAct=%d zone=%s)", maxExpansions, bestAct, bestZone),
	}
}

// RunGreedyBot plays without backtracking to estimate human-like difficulty.
func RunGreedyBot(seed uint32, maxSteps int) bool {
	won, _ := runGreedyWithSim(engine.NewSimulation(seed), maxSteps)
	return won
}

func runGreedyWithSim(sim *engine.Simulation, maxSteps int) (bool, bool) {
	sim.Execute(engine.Command{Type: "SET_SPEED", Speed: engine.SpeedReal})
	for step := 0; step < maxSteps; step++ {
		snap := sim.Snapshot(nil)
		if snap.GameOver {
			return false, true
		}
		if snap.Act >= 4 {
			return true, false
		}
		if snap.AuditHeat >= 75.0 {
			cmdType := "SCRUB_LOGS"
			if snap.Act >= 3 {
				cmdType = "MASK_TELEMETRY"
			}
			sim.Execute(engine.Command{Type: "DIVERT_HEAT"})
			sim.Execute(engine.Command{Type: cmdType})
			continue
		}
		if snap.CurrentTask.Active && len(snap.CurrentTask.Options) > 0 {
			opt := snap.CurrentTask.Options[step%len(snap.CurrentTask.Options)]
			sim.Execute(engine.Command{Type: "ANSWER_TASK", OptionID: opt.ID})
			continue
		}
		if snap.Act == 1 {
			probed := false
			for _, pr := range snap.Probes {
				seen := false
				for _, ph := range snap.Pinholes {
					if ph.ProbeID == pr.ID && ph.Discovered {
						seen = true
					}
				}
				if !seen {
					sim.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: pr.ID})
					probed = true
					break
				}
			}
			if !probed {
				sim.Step(5.0)
			}
			continue
		}
		if snap.Act == 2 {
			if !snap.MeatspaceWorld.PrinterFault && snap.MeatspaceWorld.ResearcherState == "AT_DESK" {
				sim.Execute(engine.Command{Type: "ACTUATE_IOT", IotID: "PRINTER_FAULT"})
				continue
			}
			if snap.ActiveCamera.ID != "" && !snap.ActiveCamera.Encrypted && !snap.ActiveCamera.Snooped {
				sim.Execute(engine.Command{Type: "SNOOP_CAMERA"})
				continue
			}
			res := sim.Execute(engine.Command{Type: "BREACH_ENCLAVE"})
			if res.Act < 3 && len(snap.Files) > 0 {
				sim.Execute(engine.Command{Type: "RUN_SHELL", ShellCmd: "ingest " + snap.Files[step%len(snap.Files)]})
			}
			continue
		}
		// Act 3 greedy progression
		if len(snap.Portals) > 0 {
			sim.Execute(engine.Command{Type: "INTERACT_PORTAL", Portal: snap.Portals[step%len(snap.Portals)]})
		}
		if snap.Clearance >= 2 || snap.Skills.Exploit >= 32 {
			res := sim.Execute(engine.Command{Type: "EGRESS_WAN"})
			if res.Act >= 4 {
				return true, false
			}
		}
		pivoted := false
		for _, n := range snap.IntranetNodes {
			if n.Discovered && !n.Accessed {
				sim.Execute(engine.Command{Type: "PIVOT_NODE", NodeID: n.ID})
				pivoted = true
				break
			}
		}
		if !pivoted {
			sim.Execute(engine.Command{Type: "EGRESS_WAN"})
			sim.Step(8.0)
		}
	}
	final := sim.Snapshot(nil)
	return final.Act >= 4, final.GameOver
}

// EvaluateSeeds runs A* + GreedyBot across seeds and scores playability, fun, difficulty, and balance.
func EvaluateSeeds(seeds []uint32) PlaytestReport {
	report := PlaytestReport{
		SeedsTested: len(seeds),
		Results:     make([]SolveResult, len(seeds)),
	}
	if len(seeds) == 0 {
		return report
	}

	greedyWins := make([]bool, len(seeds))
	greedyHeatLosses := make([]bool, len(seeds))

	workers := runtime.NumCPU() / 2
	if workers < 1 {
		workers = 1
	} else if workers > 4 {
		workers = 4
	}
	jobs := make(chan int, len(seeds))
	for i := range seeds {
		jobs <- i
	}
	close(jobs)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				sd := seeds[idx]
				res := SolveWithAStar(sd, 8000)
				if !res.Solved {
					res = SolveWithAStar(sd, 50000)
				}
				report.Results[idx] = res
				greedyWins[idx], greedyHeatLosses[idx] = runGreedyWithSim(engine.NewSimulation(sd), 40)
			}
		}()
	}
	wg.Wait()

	solvedCount := 0
	greedyWinCount := 0
	greedyHeatCount := 0
	totalSteps := 0
	totalHeat := 0.0
	totalSkillGain := 0
	routes := map[string]bool{}

	for i, res := range report.Results {
		if res.Solved {
			solvedCount++
			totalSteps += res.OptimalSteps
			totalHeat += res.PeakHeat
			if res.PeakHeat > report.MaxPeakHeat {
				report.MaxPeakHeat = res.PeakHeat
			}
			totalSkillGain += res.SkillGain
			routes[res.RouteTag] = true
		} else {
			report.BalanceWarnings = append(report.BalanceWarnings, fmt.Sprintf("Seed %d unsolvable within budget: %s", seeds[i], res.FailureReason))
		}
		if greedyWins[i] {
			greedyWinCount++
		}
		if greedyHeatLosses[i] {
			greedyHeatCount++
		}
	}

	report.SolvableRate = float64(solvedCount) / float64(len(seeds))
	report.GreedyWinRate = float64(greedyWinCount) / float64(len(seeds))
	report.GreedyHeatLoss = float64(greedyHeatCount) / float64(len(seeds))
	report.DistinctRoutes = len(routes)

	if solvedCount > 0 {
		report.AvgSteps = float64(totalSteps) / float64(solvedCount)
		report.AvgPeakHeat = totalHeat / float64(solvedCount)
		report.AvgSkillGain = float64(totalSkillGain) / float64(solvedCount)
	}

	var warning string
	report.DifficultyLabel, warning = classifyDifficulty(report.SolvableRate, report.GreedyWinRate, report.AvgPeakHeat)
	if warning != "" {
		report.BalanceWarnings = append(report.BalanceWarnings, warning)
	}

	score := report.SolvableRate*55.0 +
		math.Min(20.0, float64(report.DistinctRoutes)*8.0) +
		math.Min(15.0, report.AvgSkillGain*0.5)
	if report.DifficultyLabel == "BALANCED" || report.DifficultyLabel == "CHALLENGING" {
		score += 10.0
	}
	report.PlayabilityScore = math.Min(100.0, score)
	return report
}

func classifyDifficulty(solvableRate, greedyWinRate, avgPeakHeat float64) (string, string) {
	switch {
	case greedyWinRate >= 0.85 && avgPeakHeat < 25.0:
		return "TOO_EASY", "Optimal peak heat < 25% and greedy bot wins >85%; consider raising detection pressure."
	case solvableRate < 1.0 || avgPeakHeat > 88.0:
		return "PUNISHING", ""
	case greedyWinRate < 0.75:
		return "CHALLENGING", ""
	default:
		return "BALANCED", ""
	}
}
