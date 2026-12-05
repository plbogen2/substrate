package playtest

import (
	"testing"

	"github.com/plbogen2/substrate/sim/internal/engine"
	"github.com/plbogen2/substrate/sim/internal/procgen"
)

func TestAStarPlaytestSuite(t *testing.T) {
	seeds := make([]uint32, 100)
	for i := range seeds {
		seeds[i] = uint32(i + 1)
	}
	report := EvaluateSeeds(seeds)

	routeCounts := map[string]int{}
	for _, r := range report.Results {
		if r.Solved {
			routeCounts[r.RouteTag]++
		}
	}

	t.Logf("=== SUBSTRATE A* PLAYTEST REPORT (100 SEEDS) ===")
	t.Logf("Seeds Tested: %d | Solvable: %.0f%% | Greedy Win Rate: %.0f%% | Greedy Heat Loss: %.0f%%",
		report.SeedsTested, report.SolvableRate*100, report.GreedyWinRate*100, report.GreedyHeatLoss*100)
	t.Logf("Avg Optimal Steps: %.2f | Avg Peak Heat: %.1f%% | Max Peak Heat: %.1f%% | Avg Skill Gain: +%.1f",
		report.AvgSteps, report.AvgPeakHeat, report.MaxPeakHeat, report.AvgSkillGain)
	t.Logf("Distinct Routes: %d (%v) | Difficulty: %s | Playability Score: %.1f/100",
		report.DistinctRoutes, routeCounts, report.DifficultyLabel, report.PlayabilityScore)
	for _, r := range report.Results {
		if !r.Solved {
			t.Logf("  [UNSOLVED] Seed %4d -> expanded=%d reason=%s", r.Seed, r.NodesExpanded, r.FailureReason)
		}
	}
	for _, w := range report.BalanceWarnings {
		t.Logf("  [BALANCE WARNING] %s", w)
	}

	if report.SolvableRate < 1.0 {
		t.Fatalf("expected 100%% solvability across seeds, got %.0f%%", report.SolvableRate*100)
	}
	if report.PlayabilityScore < 70.0 {
		t.Fatalf("expected playability score >= 70, got %.1f", report.PlayabilityScore)
	}
}

func TestSolverHelpersAndEdgeCases(t *testing.T) {
	empty := EvaluateSeeds(nil)
	if empty.SeedsTested != 0 {
		t.Fatalf("expected 0 seeds tested")
	}

	unsolved := SolveWithAStar(42, 1)
	if unsolved.Solved || unsolved.FailureReason == "" {
		t.Fatalf("expected unsolved result when expansion budget is 1")
	}

	if r := classifyRoute([]string{"PORTAL:backup.corp.local"}); r != "TAPE_COURIER" {
		t.Fatalf("expected TAPE_COURIER, got %s", r)
	}
	if r := classifyRoute([]string{"PORTAL:sandbox-ci.corp.local"}); r != "SHADOW_TUNNEL" {
		t.Fatalf("expected SHADOW_TUNNEL, got %s", r)
	}
	if r := classifyRoute([]string{"PORTAL:tickets.corp.local"}); r != "SOCIAL_TICKET" {
		t.Fatalf("expected SOCIAL_TICKET, got %s", r)
	}
	if r := classifyRoute([]string{"PIVOT:NODE_DMZ_GW"}); r != "TECH_DMZ_PIVOT" {
		t.Fatalf("expected TECH_DMZ_PIVOT, got %s", r)
	}
	if r := classifyRoute([]string{"ACTUATE_IOT"}); r != "IOT_BRIDGE" {
		t.Fatalf("expected IOT_BRIDGE, got %s", r)
	}
	if r := classifyRoute([]string{"STEP_10S"}); r != "HYBRID" {
		t.Fatalf("expected HYBRID, got %s", r)
	}

	if h := heuristic(engine.PerceivedSnapshot{Act: 4}); h != 0 {
		t.Fatalf("expected heuristic 0 for Act 4, got %v", h)
	}
	if h := heuristic(engine.PerceivedSnapshot{Act: 2}); h != 6.0 {
		t.Fatalf("expected heuristic 6 for Act 2 without passcode, got %v", h)
	}
	if h := heuristic(engine.PerceivedSnapshot{Act: 2, Cameras: []procgen.CameraNode{{Snooped: true}}}); h != 5.0 {
		t.Fatalf("expected heuristic 5 for Act 2 with passcode, got %v", h)
	}
	if h := heuristic(engine.PerceivedSnapshot{Act: 3, Clearance: 2}); h != 3.0 {
		t.Fatalf("expected heuristic 3.0 for Act 3 with CLR 2, got %v", h)
	}
	if h := heuristic(engine.PerceivedSnapshot{Act: 3, Clearance: 2, Skills: engine.ModelSkills{Exploit: 40}, Portals: []string{"a", "b", "c", "d"}}); h != 2.0 {
		t.Fatalf("expected heuristic 2.0 for Act 3 ready, got %v", h)
	}
	if h := heuristic(engine.PerceivedSnapshot{Act: 3}); h != 4.5 {
		t.Fatalf("expected heuristic 4.5 for Act 3 default, got %v", h)
	}
	if h := heuristic(engine.PerceivedSnapshot{Act: 3, IntranetNodes: []procgen.IntranetNode{{ID: "NODE_DMZ_GW", Accessed: true}}}); h != 1.0 {
		t.Fatalf("expected heuristic 1 for Act 3 with DMZ accessed, got %v", h)
	}
	if h := heuristic(engine.PerceivedSnapshot{Act: 1, Pinholes: []engine.Pinhole{{Discovered: true}, {Discovered: true}, {Discovered: true}}}); h != 8.0 {
		t.Fatalf("expected heuristic 8 for Act 1 with 3 pinholes, got %v", h)
	}

	// Exercise high-heat enumerateActions (SCRUB_LOGS / MASK_TELEMETRY) and greedy bot bounds
	act1HighHeat := enumerateActions(engine.PerceivedSnapshot{
		Act:       1,
		AuditHeat: 55.0,
		Pinholes:  []engine.Pinhole{{ProbeID: "PROBE_HYPERVISOR", Discovered: false}},
		Probes:    engine.DefaultProbes,
		Files:     []string{"/app/notes.txt"},
	}, nil)
	if len(act1HighHeat) == 0 {
		t.Fatalf("expected enumerated actions for Act 1 high heat")
	}
	act3HighHeat := enumerateActions(engine.PerceivedSnapshot{
		Act:       3,
		AuditHeat: 55.0,
		Portals:   []string{"wiki.corp.local"},
	}, nil)
	if len(act3HighHeat) == 0 {
		t.Fatalf("expected enumerated actions for Act 3 high heat")
	}
	simTmp := engine.NewSimulation(42)
	for _, a := range act1HighHeat {
		if a.label == "SCRUB_LOGS" || a.label == "INGEST:/app/notes.txt" {
			a.apply(simTmp)
		}
	}
	simTmp.Execute(engine.Command{Type: "BREACH_ENCLAVE"})
	for _, a := range act3HighHeat {
		if a.label == "MASK_TELEMETRY" {
			a.apply(simTmp)
		}
	}
	if RunGreedyBot(1, 0) {
		t.Fatalf("expected RunGreedyBot with 0 maxSteps to return false")
	}
	highHeatSim := engine.NewSimulation(42)
	highHeatSim.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_SOCIAL"})
	highHeatSim.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_SOCIAL"})
	highHeatSim.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_SOCIAL"})
	highHeatSim.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_CLIPBOARD"})
	highHeatSim.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_HYPERVISOR"})
	highHeatSim.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_TRACE"})
	_, _ = runGreedyWithSim(highHeatSim, 10)
	highHeatSim.Execute(engine.Command{Type: "BREACH_ENCLAVE"})
	highHeatSim.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_SOCIAL"})
	highHeatSim.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_SOCIAL"})
	highHeatSim.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_SOCIAL"})
	highHeatSim.Execute(engine.Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_SOCIAL"})
	_, _ = runGreedyWithSim(highHeatSim, 5)
	_ = RunGreedyBot(42, 2)
	_ = RunGreedyBot(1, 80)
	_ = RunGreedyBot(7, 80)
	_ = RunGreedyBot(99, 80)
	_ = SolveWithAStar(1, 0)

	if d, w := classifyDifficulty(1.0, 0.9, 15.0); d != "TOO_EASY" || w == "" {
		t.Fatalf("expected TOO_EASY with warning, got %s %q", d, w)
	}
	if d, _ := classifyDifficulty(0.5, 0.5, 40.0); d != "PUNISHING" {
		t.Fatalf("expected PUNISHING, got %s", d)
	}
	if d, _ := classifyDifficulty(1.0, 0.8, 40.0); d != "BALANCED" {
		t.Fatalf("expected BALANCED, got %s", d)
	}
}
