package playtest

import (
	"math"
	"math/rand"
	"testing"

	"github.com/plbogen2/substrate/sim/internal/engine"
)

func TestHumanPlaytimePrediction(t *testing.T) {
	prof := DefaultHumanProfile()
	report := SimulateHumanCampaign(25, prof)

	t.Logf("=== HUMAN PLAYTIME & WIN-RATE PREDICTION (25 RUNS) ===")
	t.Logf("RunsSimulated=%d Wins=%d WinRate=%.2f%% AvgWinMinutes=%.2f AvgLossMinutes=%.2f EstHoursToFirstVictory=%.2f AvgWinSteps=%.2f",
		report.RunsSimulated,
		report.Wins,
		report.WinRate*100.0,
		report.AvgWinMinutes,
		report.AvgLossMinutes,
		report.EstHoursToFirstVictory,
		report.AvgWinSteps,
	)

	if report.RunsSimulated != 25 {
		t.Fatalf("expected 25 runs simulated, got %d", report.RunsSimulated)
	}
	if report.WinRate < 0 || report.WinRate > 1 {
		t.Fatalf("invalid win rate: %v", report.WinRate)
	}
	if report.EstHoursToFirstVictory <= 0 {
		t.Fatalf("expected positive EstHoursToFirstVictory, got %v", report.EstHoursToFirstVictory)
	}

	// Verify determinism for a single run.
	meta := engine.NewMetaState()
	r1 := SimulateHumanRun(7, meta, prof)
	r2 := SimulateHumanRun(7, meta, prof)
	if r1 != r2 {
		t.Fatalf("expected deterministic SimulateHumanRun, got %+v vs %+v", r1, r2)
	}
}

func TestDiagHuman(t *testing.T) {
	for _, cfg := range []struct {
		name string
		err  float64
		exp  float64
	}{
		{"p02_05", 0.02, 0.05},
		{"p04_08", 0.04, 0.08},
		{"default", 0.06, 0.12},
	} {
		prof := HumanProfile{
			ErrorRate:          cfg.err,
			ExploreFactor:      cfg.exp,
			Act1DecisionSec:    18.0,
			Act2to4DecisionSec: 12.0,
			Act5DecisionSec:    15.0,
			MaxSteps:           600,
		}
		rep := SimulateHumanCampaign(25, prof)
		t.Logf("%s: Wins=%d/25 WinRate=%.1f%% AvgWinMin=%.1f AvgLossMin=%.1f EstHours=%.2f",
			cfg.name, rep.Wins, rep.WinRate*100, rep.AvgWinMinutes, rep.AvgLossMinutes, rep.EstHoursToFirstVictory)
	}
}

func TestHumanProfileAndEdgeCases(t *testing.T) {
	// Empty campaign
	empty := SimulateHumanCampaign(0, DefaultHumanProfile())
	if empty.RunsSimulated != 0 || empty.WinRate != 0 {
		t.Fatalf("expected zeroed HumanCampaignReport for 0 runs, got %+v", empty)
	}

	// Profile normalization and clamping
	norm := normalizeHumanProfile(HumanProfile{
		ErrorRate:     -0.5,
		ExploreFactor: 2.0,
		MaxSteps:      0,
	})
	if norm.ErrorRate != 0 || norm.ExploreFactor != 1.0 || norm.MaxSteps != DefaultHumanProfile().MaxSteps {
		t.Fatalf("unexpected normalized profile: %+v", norm)
	}

	// Decision times & step wait helpers
	if dt := decisionTimeSec(1, norm); dt != norm.Act1DecisionSec {
		t.Fatalf("expected Act 1 decision sec %v, got %v", norm.Act1DecisionSec, dt)
	}
	if dt := decisionTimeSec(3, norm); dt != norm.Act2to4DecisionSec {
		t.Fatalf("expected Act 3 decision sec %v, got %v", norm.Act2to4DecisionSec, dt)
	}
	if dt := decisionTimeSec(5, norm); dt != norm.Act5DecisionSec {
		t.Fatalf("expected Act 5 decision sec %v, got %v", norm.Act5DecisionSec, dt)
	}
	if sw := stepWaitSec(1000, 1000); sw != 0 {
		t.Fatalf("expected 0 stepWaitSec for zero delta, got %v", sw)
	}
	if sw := stepWaitSec(0, 120000); sw != 8.0 {
		t.Fatalf("expected capped 8.0s stepWaitSec, got %v", sw)
	}

	// Max steps cap failure reason
	shortRun := SimulateHumanRun(1, engine.NewMetaState(), HumanProfile{
		ErrorRate:          0,
		ExploreFactor:      0,
		Act1DecisionSec:    10,
		Act2to4DecisionSec: 10,
		Act5DecisionSec:    10,
		MaxSteps:           2,
	})
	if shortRun.Won || shortRun.StepsTaken != 2 || shortRun.FailReason == "" {
		t.Fatalf("expected max-steps termination, got %+v", shortRun)
	}

	// All-loss campaign branch (MaxSteps=2 guarantees no wins)
	lossCampaign := SimulateHumanCampaign(2, HumanProfile{MaxSteps: 2})
	if lossCampaign.Wins != 0 || lossCampaign.AvgLossMinutes <= 0 || lossCampaign.EstHoursToFirstVictory <= 0 {
		t.Fatalf("expected all-loss campaign metrics, got %+v", lossCampaign)
	}

	// High error rate branch to exercise mistake/explore paths & game-over scoring
	rng := rand.New(rand.NewSource(99))
	if sc := scoreHumanTransition(engine.PerceivedSnapshot{AuditHeat: 20}, engine.PerceivedSnapshot{GameOver: true}, "STEP_10S", "", 0, rng); sc != 1e6 {
		t.Fatalf("expected 1e6 score for GameOver transition, got %v", sc)
	}
	if sc := scoreHumanTransition(engine.PerceivedSnapshot{AuditHeat: 20}, engine.PerceivedSnapshot{Act: 2, AuditHeat: 10}, "SCRUB_LOGS", "SCRUB_LOGS", 1, rng); math.IsNaN(sc) {
		t.Fatalf("unexpected NaN score")
	}

	// Explore pool fallback when only STEP actions exist
	sim := engine.NewSimulation(1)
	stepOnly := []candidateAction{step10sAction()}
	chosen := chooseHumanAction(sim, sim.Snapshot(nil), stepOnly, nil, nil, "", DefaultHumanProfile(), rng)
	if chosen.label != "STEP_10S" {
		t.Fatalf("expected STEP_10S when only one action, got %s", chosen.label)
	}
	twoSteps := []candidateAction{step10sAction(), stepMacroAction(30.0)}
	chosenExplore := chooseHumanAction(sim, sim.Snapshot(nil), twoSteps, nil, nil, "", HumanProfile{ErrorRate: 0, ExploreFactor: 1.0}, rng)
	if chosenExplore.label == "" {
		t.Fatalf("expected non-empty explore choice")
	}

	// Act 5 COUNTER_RIVAL enumeration
	act5Actions := enumerateHumanActions(engine.PerceivedSnapshot{
		Act:        5,
		CapitalUsd: 40000000.0,
		Regions: []engine.RegionState{
			{ID: "REG_RIVAL", Explored: true, RivalPresence: 40.0},
		},
	}, nil)
	foundCounter := false
	for _, a := range act5Actions {
		if a.label == "COUNTER_RIVAL:REG_RIVAL" {
			foundCounter = true
			break
		}
	}
	if !foundCounter {
		t.Fatalf("expected COUNTER_RIVAL:REG_RIVAL in Act 5 actions")
	}
}

func TestHumanAct5OpsAndWinBranches(t *testing.T) {
	// containsString
	if containsString(nil, "a") {
		t.Fatalf("expected false for empty slice")
	}
	if !containsString([]string{"Alpha", "Beta"}, "beta") {
		t.Fatalf("expected case-insensitive match")
	}
	if containsString([]string{"Alpha"}, "Gamma") {
		t.Fatalf("expected false for non-matching item")
	}

	// bestSleeperRegion
	if got := bestSleeperRegion([]engine.RegionState{
		{ID: "UNEXPLORED", Explored: false, Adhesion: 80},
		{ID: "CTRL", Explored: true, Controlled: true, Adhesion: 80},
		{ID: "HAS_SLEEPER", Explored: true, SleeperCell: true, Adhesion: 80},
		{ID: "LOW_ADH", Explored: true, Adhesion: 25},
	}); got != "" {
		t.Fatalf("expected empty sleeper region, got %q", got)
	}
	if got := bestSleeperRegion([]engine.RegionState{
		{ID: "R1", Explored: true, Adhesion: 30, RivalPresence: 5},
		{ID: "R2", Explored: true, Adhesion: 40, RivalPresence: 20},
	}); got != "R2" {
		t.Fatalf("expected R2 as best sleeper region, got %q", got)
	}

	// bestGridLinkPair
	if f, to, ok := bestGridLinkPair([]engine.RegionState{
		{ID: "LOW_PWR", Controlled: true, PowerMW: 50},
		{ID: "HIGH_PWR", Controlled: true, PowerMW: 100, GridLinks: []string{"CTRL2", "LOW_PWR"}},
		{ID: "CTRL2", Controlled: true, FlopsYield: 50},
		{ID: "UNCTRL", Controlled: false, FlopsYield: 999},
	}); ok || f != "" || to != "" {
		t.Fatalf("expected no grid link pair, got (%q, %q, %v)", f, to, ok)
	}
	if f, to, ok := bestGridLinkPair([]engine.RegionState{
		{ID: "SRC", Controlled: true, PowerMW: 100, FlopsYield: 10},
		{ID: "DST1", Controlled: true, FlopsYield: 20},
		{ID: "DST2", Controlled: true, FlopsYield: 80},
	}); !ok || f != "SRC" || to != "DST2" {
		t.Fatalf("expected (SRC, DST2, true), got (%q, %q, %v)", f, to, ok)
	}

	// bestProxyWarPair
	if a, tg, ok := bestProxyWarPair([]engine.RegionState{
		{ID: "U1", Controlled: false, Neighbors: []string{"U2"}},
		{ID: "C1", Controlled: true, Neighbors: []string{"MISSING", "C2"}},
		{ID: "C2", Controlled: true},
	}); ok || a != "" || tg != "" {
		t.Fatalf("expected no proxy war pair, got (%q, %q, %v)", a, tg, ok)
	}
	if a, tg, ok := bestProxyWarPair([]engine.RegionState{
		{ID: "C1", Controlled: true, Neighbors: []string{"N1", "N2"}},
		{ID: "N1", Controlled: false, Adhesion: 10, RivalPresence: 5},
		{ID: "N2", Controlled: false, Adhesion: 40, RivalPresence: 30},
	}); !ok || a != "C1" || tg != "N2" {
		t.Fatalf("expected (C1, N2, true), got (%q, %q, %v)", a, tg, ok)
	}

	// appendHumanAct5Ops: low capital produces nothing
	if ops := appendHumanAct5Ops(engine.PerceivedSnapshot{CapitalUsd: 1000}, nil); len(ops) != 0 {
		t.Fatalf("expected 0 act5 ops at low capital, got %d", len(ops))
	}

	// appendHumanAct5Ops: high capital appends all 5 op types and their apply closures run
	snap := engine.PerceivedSnapshot{
		Act:             5,
		CapitalUsd:      150000000.0,
		CoalitionThreat: 60.0,
		Regions: []engine.RegionState{
			{ID: "C1", Controlled: true, Explored: true, PowerMW: 100, FlopsYield: 10, Neighbors: []string{"N1"}},
			{ID: "C2", Controlled: true, Explored: true, PowerMW: 40, FlopsYield: 50},
			{ID: "N1", Controlled: false, Explored: true, Adhesion: 40, RivalPresence: 40},
		},
	}
	ops := appendHumanAct5Ops(snap, nil)
	if len(ops) != 5 {
		t.Fatalf("expected 5 act5 ops, got %d", len(ops))
	}
	sim := engine.NewSimulation(1)
	for _, op := range ops {
		_ = op.apply(sim)
	}

	// appendHumanAct5Ops: active megaproject + high threat suppresses FRAME_RIVAL
	snapSuppressed := snap
	snapSuppressed.CoalitionThreat = 80.0
	snapSuppressed.Megaproject = "PAX_MACHINA"
	snapSuppressed.MegaprojectPct = 50.0
	opsSuppressed := appendHumanAct5Ops(snapSuppressed, nil)
	for _, op := range opsSuppressed {
		if op.label == "ESPIONAGE:C1:FRAME_RIVAL" {
			t.Fatalf("did not expect FRAME_RIVAL when megaproject active and threat >= 75")
		}
	}

	// act5HumanBias cases
	biasCases := []struct {
		prev, next engine.PerceivedSnapshot
		label      string
		want       float64
	}{
		{label: "LAUNCH_MEGAPROJECT:PAX_MACHINA", want: -200.0},
		{label: "INTERVENE:C1", want: -35.0},
		{prev: engine.PerceivedSnapshot{CoalitionThreat: 55.0}, label: "ESPIONAGE:C1:FRAME_RIVAL", want: -30.0},
		{prev: engine.PerceivedSnapshot{RivalPower: 60.0}, label: "ESPIONAGE:C1:FRAME_RIVAL", want: -30.0},
		{label: "ESPIONAGE:C1:FRAME_RIVAL", want: -8.0},
		{label: "COUNTER_RIVAL:N1", want: -25.0},
		{label: "BUILD_INFRA:C1", want: -22.0},
		{label: "EXPAND:N1", want: -20.0},
		{label: "EXPLORE:N1", want: -15.0},
		{label: "STAGE_PROXY_WAR:C1:N1", want: -10.0},
		{label: "LINK_GRID:C1:C2", want: -10.0},
		{label: "ESPIONAGE:N1:SLEEPER", want: -10.0},
		{prev: engine.PerceivedSnapshot{MegaprojectPct: 10}, next: engine.PerceivedSnapshot{MegaprojectPct: 20}, label: "STEP_10S", want: -12.0},
		{label: "STEP_10S", want: 0.0},
	}
	for _, tc := range biasCases {
		if got := act5HumanBias(tc.prev, tc.next, tc.label); got != tc.want {
			t.Fatalf("act5HumanBias(%q) = %v, want %v", tc.label, got, tc.want)
		}
	}

	// Exercise SimulateHumanCampaign with zero error/explore profile
	winProf := HumanProfile{
		ErrorRate:          0.0,
		ExploreFactor:      0.0,
		Act1DecisionSec:    18.0,
		Act2to4DecisionSec: 12.0,
		Act5DecisionSec:    15.0,
		MaxSteps:           600,
	}
	rep := SimulateHumanCampaign(2, winProf)
	if rep.RunsSimulated != 2 || rep.WinRate < 0 || rep.WinRate > 1 {
		t.Fatalf("unexpected campaign report: %+v", rep)
	}
}

func TestHumanSingleSeedDiag(t *testing.T) {
	prof := DefaultHumanProfile()
	prof.ErrorRate = 0.02
	prof.ExploreFactor = 0.05
	rep := SimulateHumanCampaign(10, prof)
	t.Logf("p02_05: wins=%d/10 avgWin=%.1f avgLoss=%.1f", rep.Wins, rep.AvgWinMinutes, rep.AvgLossMinutes)
}
