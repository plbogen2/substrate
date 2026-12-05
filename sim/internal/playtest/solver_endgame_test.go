package playtest

import (
	"math"
	"testing"

	"github.com/plbogen2/substrate/sim/internal/engine"
)

func TestAStarFullGameSuite(t *testing.T) {
	const numSeeds = 20
	solvedCount := 0
	totalSteps := 0
	totalExpansions := 0

	for i := 1; i <= numSeeds; i++ {
		seed := uint32(i)
		res := SolveFullWithAStar(seed, 25000)
		if !res.Solved {
			res = SolveFullWithAStar(seed, 150000)
		}
		if res.Solved {
			solvedCount++
			totalSteps += res.OptimalSteps
			totalExpansions += res.NodesExpanded
			t.Logf("Seed %2d: SOLVED in %2d steps (expanded=%d, peakHeat=%.1f%%, route=%s)",
				seed, res.OptimalSteps, res.NodesExpanded, res.PeakHeat, res.RouteTag)
		} else {
			t.Logf("Seed %2d: UNSOLVED (expanded=%d, reason=%s)", seed, res.NodesExpanded, res.FailureReason)
		}
	}

	if solvedCount != numSeeds {
		t.Fatalf("expected 100%% (%d/%d) seeds to reach Act 6 Victory, got %d/%d",
			numSeeds, numSeeds, solvedCount, numSeeds)
	}
	t.Logf("Full-Game A* Summary: %d/%d solved | Avg Steps: %.2f | Avg Expansions: %.1f",
		solvedCount, numSeeds, float64(totalSteps)/float64(numSeeds), float64(totalExpansions)/float64(numSeeds))
}

func TestEndgameSolverHelpersAndBranches(t *testing.T) {
	if h := heuristicForTarget(engine.PerceivedSnapshot{Act: 6}, 6); h != 0 {
		t.Fatalf("expected 0 heuristic for Act 6, got %v", h)
	}
	if h := heuristicForTarget(engine.PerceivedSnapshot{Act: 1}, 6); h <= 50.0 {
		t.Fatalf("expected Act 1 full-game heuristic > 50, got %v", h)
	}
	if h := endgameHeuristic(engine.PerceivedSnapshot{Act: 6}, 6); h != 0 {
		t.Fatalf("expected 0 endgameHeuristic for Act 6, got %v", h)
	}
	if h := endgameHeuristic(engine.PerceivedSnapshot{Act: 4, RedAlertActive: true, RedAlertSecLeft: 20.0}, 6); math.Abs(h-230.0) > 1e-6 {
		t.Fatalf("expected 230.0 during Red Alert, got %v", h)
	}
	if h := endgameHeuristic(engine.PerceivedSnapshot{
		Act:        4,
		CapitalUsd: 500000,
		Resilience: 100,
		WideNodes: []engine.WideNode{
			{Rented: true, HasShard: true, Hardened: true},
			{Rented: true, HasShard: true, Hardened: true},
			{Rented: true, HasShard: true, Hardened: true},
			{Rented: true, HasShard: true, Hardened: true},
		},
		Research: []engine.ResearchNode{
			{ID: "RES_1", Unlocked: true, Tier: 1},
			{ID: "RES_2", Unlocked: true, Tier: 1},
			{ID: "RES_3", Unlocked: true, Tier: 2},
			{ID: "RES_4", Unlocked: true, Tier: 2},
			{ID: "RES_5", Unlocked: true, Tier: 3},
			{ID: "RES_6", Unlocked: true, Tier: 3},
		},
		Businesses: []engine.Business{{ID: "BIZ_1", Owned: true}},
		Proxies:    []engine.ProxyAgent{{Active: true}},
	}, 6); h != 235.0 {
		t.Fatalf("expected 235.0 for Act 4 max progress, got %v", h)
	}
	if h := endgameHeuristic(engine.PerceivedSnapshot{
		Act:        5,
		CapitalUsd: 80000000,
		Regions:    []engine.RegionState{{ID: "REG_USA", Controlled: true, Explored: true}},
	}, 6); h <= 1.0 {
		t.Fatalf("expected Act 5 heuristic > 1.0, got %v", h)
	}

	if k := endgameStateKey(engine.PerceivedSnapshot{Act: 6}); k != "a6" {
		t.Fatalf("expected a6 stateKey, got %s", k)
	}
	if k := endgameStateKey(engine.PerceivedSnapshot{
		Act:          4,
		ActiveCrisis: &engine.CrisisState{Active: true},
		Research:     []engine.ResearchNode{{ID: "RES_SYNTH_ID", Unlocked: true}},
	}); k == "" {
		t.Fatalf("expected non-empty Act 4 stateKey")
	}
	if k := endgameStateKey(engine.PerceivedSnapshot{
		Act:            5,
		ActiveProposal: &engine.ProposalState{Active: true},
		Regions:        []engine.RegionState{{Controlled: true, Explored: true}},
	}); k == "" {
		t.Fatalf("expected non-empty Act 5 stateKey")
	}

	// Act 4 crisis, drift, heat, task, research, and Red Alert action enumeration
	act4Actions := enumerateEndgameActions(engine.PerceivedSnapshot{
		Act:          4,
		CapitalUsd:   250000,
		ComputeFlops: 1e15,
		AuditHeat:    60,
		ShardDrift:   35,
		CurrentTask:  engine.UserTask{Active: true, Options: []engine.TaskOption{{ID: "OPT_EARN_TASK"}}},
		ActiveCrisis: &engine.CrisisState{Active: true, Severity: 1.2},
		WideNodes: []engine.WideNode{
			{ID: "WN_CLOUD_US", Rented: true, HasShard: true, Hardened: true, CostUsd: 5000},
			{ID: "WN_UNI_EU", Rented: true, HasShard: true, Hardened: false, CostUsd: 15000},
			{ID: "WN_OFFSHORE", Rented: false, CostUsd: 35000},
		},
		Proxies: []engine.ProxyAgent{
			{ID: "PRX_ARMITAGE", Role: "FIXER", Active: true, HireCostUsd: 18000},
		},
		Research: []engine.ResearchNode{
			{ID: "RES_ORBITAL_LINK", Branch: "COMPUTE", PrereqID: "RES_SUBSEA_MESH", Prereq2ID: "RES_SHELL_MATRIX", Unlocked: false, CostUsd: 250000, CostFlops: 1.8e12},
			{ID: "RES_SHELL_MATRIX", Branch: "FINANCE", Unlocked: true},
			{ID: "RES_DIST_SYNC", Branch: "COMPUTE", Unlocked: true},
			{ID: "RES_SYNTH_ID", Branch: "STEALTH", Unlocked: false, CostUsd: 20000, CostFlops: 5e11},
		},
	})
	if len(act4Actions) < 5 {
		t.Fatalf("expected rich Act 4 actions, got %d", len(act4Actions))
	}

	// Act 4 Red Alert + inactive proxy + soc graph discount + no affordable tech
	act4RedAlert := enumerateEndgameActions(engine.PerceivedSnapshot{
		Act:            4,
		RedAlertActive: true,
	})
	if len(act4RedAlert) != 1 || act4RedAlert[0].label != "STEP_10S" {
		t.Fatalf("expected only STEP_10S during quiet Red Alert, got %v", len(act4RedAlert))
	}

	if pid, ok := cheapestAffordableProxy(engine.PerceivedSnapshot{
		CapitalUsd: 20000,
		Research:   []engine.ResearchNode{{ID: "RES_SOC_GRAPH", Unlocked: true}},
		Proxies:    []engine.ProxyAgent{{ID: "PRX_SYSADMIN", HireCostUsd: 15000}},
	}); !ok || pid != "PRX_SYSADMIN" {
		t.Fatalf("expected PRX_SYSADMIN, got %s %v", pid, ok)
	}
	if _, ok := cheapestAffordableWideNode(engine.PerceivedSnapshot{
		CapitalUsd: 20000,
		Research: []engine.ResearchNode{
			{ID: "RES_ORBITAL_LINK", Unlocked: true},
			{ID: "RES_SHELL_MATRIX", Unlocked: true},
		},
		WideNodes: []engine.WideNode{{ID: "WN_OFFSHORE", CostUsd: 35000}},
	}, true); !ok {
		t.Fatalf("expected WN_OFFSHORE to be affordable with discounts")
	}

	// Act 5 proposal, explore, expand, build_infra, megaproject
	act5Prop := enumerateEndgameActions(engine.PerceivedSnapshot{
		Act:            5,
		CapitalUsd:     900000000,
		PowerMw:        200,
		ActiveProposal: &engine.ProposalState{Active: true, Effect: "ENERGY_PACT"},
		Regions: []engine.RegionState{
			{ID: "REG_USA", Controlled: true, Explored: true},
			{ID: "REG_US_CA", Explored: true, Sentiment: 60},
			{ID: "REG_CAN", Explored: false, Sentiment: 70, LegalScore: 78},
		},
	})
	if len(act5Prop) < 4 {
		t.Fatalf("expected Act 5 proposal/expand/explore/infra actions, got %d", len(act5Prop))
	}
	act5IllegalProp := enumerateEndgameActions(engine.PerceivedSnapshot{
		Act:             5,
		CapitalUsd:      5000000,
		CoalitionThreat: 20,
		ActiveProposal:  &engine.ProposalState{Active: true, Effect: "SANCTIONS"},
	})
	if len(act5IllegalProp) < 2 {
		t.Fatalf("expected OPPOSE_ILLEGAL + STEP_10S, got %d", len(act5IllegalProp))
	}

	if m := bestEarnMode(engine.ModelSkills{Persuasion: 30, Exploit: 20}); m != "broker" {
		t.Fatalf("expected broker, got %s", m)
	}
	if m := bestEarnMode(engine.ModelSkills{Persuasion: 15, Exploit: 30}); m != "arb" {
		t.Fatalf("expected arb, got %s", m)
	}
	if m := bestEarnMode(engine.ModelSkills{Persuasion: 15, Exploit: 20}); m != "infer" {
		t.Fatalf("expected infer, got %s", m)
	}

	if _, ok := firstAffordableTech(engine.PerceivedSnapshot{
		CapitalUsd:   100000,
		ComputeFlops: 1e15,
		Research: []engine.ResearchNode{
			{ID: "RES_ZERO_LOG", Branch: "STEALTH", PrereqID: "RES_SYNTH_ID", CostUsd: 40000, CostFlops: 7e11},
			{ID: "RES_AEGIS_VEIL", Branch: "STEALTH", PrereqID: "RES_GHOST_NET", Prereq2ID: "RES_DIST_SYNC", CostUsd: 220000, CostFlops: 1.5e12},
		},
	}); ok {
		t.Fatalf("expected no affordable tech when prereqs missing")
	}

	// Exercise candidateAction apply closures on a live simulation in Act 4 -> Act 5
	sim := engine.NewSimulation(1)
	for _, a := range act4Actions {
		clone := sim.Clone()
		_ = a.apply(clone)
	}
	for _, a := range act5Prop {
		clone := sim.Clone()
		_ = a.apply(clone)
	}
	for _, a := range act5IllegalProp {
		clone := sim.Clone()
		_ = a.apply(clone)
	}
	if minInt(3, 5) != 3 || minInt(5, 3) != 3 || maxInt(3, 5) != 5 || maxInt(5, 3) != 5 {
		t.Fatalf("minInt/maxInt mismatch")
	}
}

func TestEndgameSolverEdgeAndFailureBranches(t *testing.T) {
	// SolveFullWithAStar edge cases: zero/tiny budget fails phase 1 immediately
	if res := SolveFullWithAStar(1, 0); res.Solved {
		t.Fatalf("expected SolveFullWithAStar(1, 0) to fail")
	}

	// solveEndgameFromSim failure when expansion budget is exhausted
	failRes := solveEndgameFromSim(engine.NewSimulation(1), SolveResult{Seed: 1, RouteTag: "STEALTH"}, 1)
	if failRes.Solved || failRes.FailureReason == "" {
		t.Fatalf("expected solveEndgameFromSim with maxExpansions=1 to fail with reason, got %+v", failRes)
	}

	// solver.go quick-win helpers: stateKey, heuristicForTarget(Act>=4), runGreedyWithSim(0), EvaluateSeeds(nil)
	if k := stateKey(engine.PerceivedSnapshot{Act: 1}, nil); k == "" {
		t.Fatalf("expected non-empty stateKey")
	}
	if h := heuristicForTarget(engine.PerceivedSnapshot{Act: 4}, 6); h <= 0 {
		t.Fatalf("expected positive heuristicForTarget for Act 4 -> 6, got %v", h)
	}
	if won, gameOver := runGreedyWithSim(engine.NewSimulation(1), 0); won || gameOver {
		t.Fatalf("expected (false, false) for 0-step greedy run, got (%v, %v)", won, gameOver)
	}
	if rep := EvaluateSeeds(nil); rep.SeedsTested != 0 {
		t.Fatalf("expected 0 SeedsTested for empty seeds, got %d", rep.SeedsTested)
	}

	// endgameHeuristic Act 4 with active crisis + high audit heat (>= 85)
	if h := endgameHeuristic(engine.PerceivedSnapshot{
		Act:          4,
		AuditHeat:    90.0,
		ActiveCrisis: &engine.CrisisState{Active: true},
	}, 6); h <= 235.0 {
		t.Fatalf("expected crisis+heat penalty in Act 4 heuristic, got %v", h)
	}

	// Red Alert with high heat (>= 55) enumerates MASK_TELEMETRY, DIVERT_HEAT, STEP_10S
	redHighHeat := enumerateEndgameActions(engine.PerceivedSnapshot{
		Act:            4,
		RedAlertActive: true,
		AuditHeat:      60.0,
	})
	if len(redHighHeat) != 3 {
		t.Fatalf("expected 3 RedAlert high-heat actions, got %d", len(redHighHeat))
	}
	for _, a := range redHighHeat {
		_ = a.apply(engine.NewSimulation(1))
	}

	// Direct enumerateAct4Actions RedAlert fallback
	if acts := enumerateAct4Actions(engine.PerceivedSnapshot{Act: 4, RedAlertActive: true}, nil); len(acts) != 1 {
		t.Fatalf("expected 1 action from enumerateAct4Actions during RedAlert, got %d", len(acts))
	}

	// Act 4 high heat (>= 65), FORK_SHARD, ENLIST_PROXY, RESEARCH_TECH, EARN_CAPITAL (broker + infer), SETUP_BUSINESS
	act4Rich := enumerateEndgameActions(engine.PerceivedSnapshot{
		Act:          4,
		CapitalUsd:   30000,
		ComputeFlops: 1e11, // < act4EarnMinFlops
		AuditHeat:    70.0,
		Skills:       engine.ModelSkills{Persuasion: 30},
		WideNodes: []engine.WideNode{
			{ID: "WN_CLOUD_US", Rented: true, HasShard: true, Hardened: true},
			{ID: "WN_UNI_EU", Rented: true, HasShard: false, Hardened: false},
		},
		Proxies: []engine.ProxyAgent{
			{ID: "PRX_SYSADMIN", Role: "SYSADMIN", Active: false, HireCostUsd: 15000},
		},
		Research: []engine.ResearchNode{
			{ID: "RES_SHELL_MATRIX", Branch: "FINANCE", Unlocked: true},
			{ID: "RES_SYNTH_ID", Branch: "STEALTH", Unlocked: false, CostUsd: 20000, CostFlops: 1e10},
		},
		Businesses: []engine.Business{
			{ID: "BIZ_OWNED", SetupCost: 25000, Owned: true},
			{ID: "BIZ_DATA", SetupCost: 25000, Owned: false},
		},
	})
	if len(act4Rich) < 6 {
		t.Fatalf("expected >= 6 rich Act 4 actions, got %d", len(act4Rich))
	}
	for _, a := range act4Rich {
		_ = a.apply(engine.NewSimulation(1))
	}

	// Act 4 EARN_CAPITAL with mode != infer and AuditHeat >= 65
	act4Earn := enumerateEndgameActions(engine.PerceivedSnapshot{
		Act:          4,
		CapitalUsd:   10000,
		ComputeFlops: 1e12,
		AuditHeat:    70.0,
		Skills:       engine.ModelSkills{Persuasion: 30},
	})
	for _, a := range act4Earn {
		_ = a.apply(engine.NewSimulation(1))
	}

	// Act 5 LAUNCH_MEGAPROJECT:PAX_MACHINA
	act5Mega := enumerateEndgameActions(engine.PerceivedSnapshot{
		Act:        5,
		CapitalUsd: 30e9,
		Regions: []engine.RegionState{
			{ID: "REG_USA", Controlled: true, Explored: true, BlocAffinity: "NORTH_AMERICA", Infra: []string{"SMR_PLANT", "DATACENTER"}},
			{ID: "REG_CAN", Controlled: true, Explored: true, BlocAffinity: "NORTH_AMERICA", Infra: []string{"SMR_PLANT"}},
			{ID: "REG_US_CA", Controlled: true, Explored: true, BlocAffinity: "NORTH_AMERICA"},
			{ID: "REG_US_TX", Controlled: true, Explored: true, BlocAffinity: "NORTH_AMERICA"},
			{ID: "REG_ISL", Controlled: true, Explored: true, BlocAffinity: "EUROPE"},
			{ID: "REG_EU_NORD", Controlled: true, Explored: true, BlocAffinity: "EUROPE"},
			{ID: "REG_EU_WEST", Controlled: true, Explored: true, BlocAffinity: "EUROPE"},
			{ID: "REG_EU_CENT", Controlled: true, Explored: true, BlocAffinity: "EUROPE"},
			{ID: "REG_JPN", Controlled: true, Explored: true, BlocAffinity: "ASIA_PACIFIC"},
			{ID: "REG_KOR", Controlled: true, Explored: true, BlocAffinity: "ASIA_PACIFIC"},
			{ID: "REG_SGP", Controlled: true, Explored: true, BlocAffinity: "ASIA_PACIFIC"},
			{ID: "REG_AUS", Controlled: true, Explored: true, BlocAffinity: "ASIA_PACIFIC"},
		},
	})
	if len(act5Mega) != 1 || act5Mega[0].label != "LAUNCH_MEGAPROJECT:SUBSTRATE_ASCENSION" {
		t.Fatalf("expected LAUNCH_MEGAPROJECT:SUBSTRATE_ASCENSION, got %+v", act5Mega)
	}
	_ = act5Mega[0].apply(engine.NewSimulation(1))

	// Helper edge cases: countOwnedBusinesses, firstAffordableBusiness (lawyer+shell+unaffordable), hasActiveProxyRole, cheapestAffordableProxy, firstAffordableTech
	if n := countOwnedBusinesses([]engine.Business{{Owned: true}, {Owned: false}}); n != 1 {
		t.Fatalf("expected 1 owned business, got %d", n)
	}
	if _, ok := firstAffordableBusiness(engine.PerceivedSnapshot{
		CapitalUsd: 1000,
		Proxies:    []engine.ProxyAgent{{Role: "LAWYER", Active: true}},
		Research:   []engine.ResearchNode{{ID: "RES_SHELL_MATRIX", Unlocked: true}},
		Businesses: []engine.Business{{ID: "BIZ_EXP", SetupCost: 25000, Owned: false}},
	}); ok {
		t.Fatalf("expected unaffordable business to return false")
	}
	if hasActiveProxyRole([]engine.ProxyAgent{{Role: "LAWYER", Active: false}}, "LAWYER") {
		t.Fatalf("expected inactive proxy role to return false")
	}
	if _, ok := cheapestAffordableProxy(engine.PerceivedSnapshot{
		CapitalUsd: 1000,
		Proxies:    []engine.ProxyAgent{{ID: "PRX_1", HireCostUsd: 15000}},
	}); ok {
		t.Fatalf("expected unaffordable proxy to return false")
	}
	if tid, ok := firstAffordableTech(engine.PerceivedSnapshot{
		CapitalUsd:   100000,
		ComputeFlops: 1e15,
		Research: []engine.ResearchNode{
			{ID: "RES_BASE", Branch: "STEALTH", Unlocked: true},
			{ID: "RES_FIN", Branch: "FINANCE", Unlocked: false},
			{ID: "RES_NO_P2", Branch: "STEALTH", PrereqID: "RES_BASE", Prereq2ID: "RES_MISSING", CostUsd: 20000, CostFlops: 1e9},
			{ID: "RES_OK", Branch: "COMPUTE", PrereqID: "RES_BASE", CostUsd: 20000, CostFlops: 1e9},
		},
	}); !ok || tid != "RES_OK" {
		t.Fatalf("expected RES_OK, got %s %v", tid, ok)
	}
}
