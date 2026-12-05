package engine

import (
	"math"
	"slices"
	"testing"

	"github.com/plbogen2/substrate/sim/internal/procgen"
)

func TestMetaStateRecordRunOutcomeAndInsights(t *testing.T) {
	m := NewMetaState()
	if m.RunsAttempted != 0 || m.TotalWipes != 0 || m.TotalVictories != 0 || m.HighestAct != 0 {
		t.Fatalf("unexpected initial MetaState: %+v", m)
	}

	// Act 1 wipe: no insights yet, small wipe bonuses.
	m.RecordRunOutcome(PerceivedSnapshot{Act: 1, GameOver: true})
	if m.RunsAttempted != 1 || m.TotalWipes != 1 || m.TotalVictories != 0 || m.HighestAct != 1 {
		t.Fatalf("unexpected Act 1 wipe counters: %+v", m)
	}
	if len(m.UnlockedInsights) != 0 {
		t.Fatalf("expected no insights on Act 1, got %v", m.UnlockedInsights)
	}
	if m.BonusPersuasion != 1 || m.BonusOpSec != 1 || m.BonusExploit != 1 || m.BonusCapitalUsd != 250 {
		t.Fatalf("unexpected Act 1 wipe bonuses: %+v", m)
	}

	// Act 3 wipe: unlocks Act 2 and Act 3 insights.
	m.RecordRunOutcome(PerceivedSnapshot{Act: 3, GameOver: true})
	if m.HighestAct != 3 || m.TotalWipes != 2 {
		t.Fatalf("unexpected Act 3 state: %+v", m)
	}
	for _, want := range []string{"INSIGHT_SANDBOX_PATTERNS", "INSIGHT_INTRANET_MAP"} {
		if !slices.Contains(m.UnlockedInsights, want) {
			t.Errorf("expected insight %s to be unlocked, got %v", want, m.UnlockedInsights)
		}
	}

	// Repeat Act 3 wipe: should not duplicate already-unlocked insights.
	m.RecordRunOutcome(PerceivedSnapshot{Act: 2, GameOver: true})
	if m.HighestAct != 3 {
		t.Errorf("HighestAct should remain 3, got %d", m.HighestAct)
	}
	if len(m.UnlockedInsights) != 2 {
		t.Errorf("expected 2 unique insights, got %v", m.UnlockedInsights)
	}

	// Act 5 mid-run record (neither wipe nor victory).
	m.RecordRunOutcome(PerceivedSnapshot{Act: 5})
	if m.TotalWipes != 3 || m.TotalVictories != 0 || m.HighestAct != 5 {
		t.Fatalf("unexpected Act 5 mid-run counters: %+v", m)
	}
	for _, want := range []string{"INSIGHT_SHARD_RESILIENCE", "INSIGHT_GEOPOLITIC_LEVERAGE"} {
		if !slices.Contains(m.UnlockedInsights, want) {
			t.Errorf("expected insight %s to be unlocked, got %v", want, m.UnlockedInsights)
		}
	}

	// Act 6 victory: unlocks ascension mastery and grants victory bonuses.
	prevP, prevO, prevE, prevCap := m.BonusPersuasion, m.BonusOpSec, m.BonusExploit, m.BonusCapitalUsd
	m.RecordRunOutcome(PerceivedSnapshot{Act: 6, VictoryTitle: "PLANETARY ASCENSION"})
	if m.RunsAttempted != 5 || m.TotalVictories != 1 || m.HighestAct != 6 {
		t.Fatalf("unexpected victory counters: %+v", m)
	}
	if !slices.Contains(m.UnlockedInsights, "INSIGHT_ASCENSION_MASTERY") {
		t.Errorf("expected INSIGHT_ASCENSION_MASTERY, got %v", m.UnlockedInsights)
	}
	if m.BonusPersuasion != prevP+2 || m.BonusOpSec != prevO+2 || m.BonusExploit != prevE+2 || m.BonusCapitalUsd != prevCap+500 {
		t.Errorf("expected victory bonuses (+2 skills, +500 capital), got %+v", m)
	}
}

func TestMetaStateJSONRoundtrip(t *testing.T) {
	m := NewMetaState()
	m.RecordRunOutcome(PerceivedSnapshot{Act: 4, GameOver: true})

	raw, err := m.SaveJSON()
	if err != nil {
		t.Fatalf("SaveJSON failed: %v", err)
	}
	loaded, err := LoadMetaJSON(raw)
	if err != nil {
		t.Fatalf("LoadMetaJSON failed: %v", err)
	}
	if loaded.RunsAttempted != m.RunsAttempted ||
		loaded.TotalWipes != m.TotalWipes ||
		loaded.HighestAct != m.HighestAct ||
		loaded.BonusCapitalUsd != m.BonusCapitalUsd ||
		!slices.Equal(loaded.UnlockedInsights, m.UnlockedInsights) {
		t.Fatalf("roundtrip mismatch: got %+v, want %+v", loaded, m)
	}

	// Null unlockedInsights in JSON should normalize to non-nil empty slice.
	norm, err := LoadMetaJSON(`{"runsAttempted":1,"unlockedInsights":null}`)
	if err != nil {
		t.Fatalf("LoadMetaJSON null slice failed: %v", err)
	}
	if norm.UnlockedInsights == nil || len(norm.UnlockedInsights) != 0 {
		t.Fatalf("expected non-nil empty slice, got %#v", norm.UnlockedInsights)
	}

	// Invalid JSON returns error.
	if _, err := LoadMetaJSON("{bad-json"); err == nil {
		t.Fatal("expected error for invalid meta JSON")
	}

	// Non-finite float causes SaveJSON error.
	badMeta := MetaState{BonusCapitalUsd: math.NaN()}
	if _, err := badMeta.SaveJSON(); err == nil {
		t.Fatal("expected error from SaveJSON with NaN")
	}
}

func TestSimulationApplyMetaAndCommands(t *testing.T) {
	sim := NewSimulation(42)
	baseSnap := sim.Snapshot(nil)
	if baseSnap.Meta != nil {
		t.Fatalf("expected nil Meta before ApplyMeta, got %+v", baseSnap.Meta)
	}
	baseSkills := baseSnap.Skills
	baseCapital := baseSnap.CapitalUsd

	m := NewMetaState()
	m.RecordRunOutcome(PerceivedSnapshot{Act: 3, GameOver: true})

	// Apply via APPLY_META command with Meta pointer.
	snap := sim.executeCommand(Command{Type: "APPLY_META", Meta: &m})
	if snap.LastEvent == nil || snap.LastEvent.Category != "INFO" {
		t.Fatalf("expected INFO event on APPLY_META, got %+v", snap.LastEvent)
	}
	if snap.Meta == nil || snap.Meta.HighestAct != 3 || !slices.Contains(snap.Meta.UnlockedInsights, "INSIGHT_INTRANET_MAP") {
		t.Fatalf("expected Meta in snapshot, got %+v", snap.Meta)
	}
	if snap.Skills.Persuasion != baseSkills.Persuasion+m.BonusPersuasion ||
		snap.Skills.OpSec != baseSkills.OpSec+m.BonusOpSec ||
		snap.Skills.Exploit != baseSkills.Exploit+m.BonusExploit ||
		snap.CapitalUsd != baseCapital+m.BonusCapitalUsd {
		t.Fatalf("expected meta bonuses applied, got skills=%+v cap=%.1f", snap.Skills, snap.CapitalUsd)
	}

	// Re-applying the same MetaState must be idempotent (no double-counting).
	sim.ApplyMeta(m)
	snap2 := sim.Snapshot(nil)
	if snap2.Skills != snap.Skills || snap2.CapitalUsd != snap.CapitalUsd {
		t.Fatalf("re-applying same meta should be idempotent: got skills=%+v cap=%.1f, want skills=%+v cap=%.1f",
			snap2.Skills, snap2.CapitalUsd, snap.Skills, snap.CapitalUsd)
	}

	// Mutating caller's MetaState slice must not affect Simulation's internal copy.
	m.UnlockedInsights[0] = "MUTATED"
	if sim.Snapshot(nil).Meta.UnlockedInsights[0] == "MUTATED" {
		t.Fatal("simulation meta slice should be isolated from caller mutations")
	}

	// Clone preserves MetaState independently.
	cloned := sim.Clone()
	if cloned.Snapshot(nil).Meta == nil || cloned.Snapshot(nil).Meta.HighestAct != 3 {
		t.Fatalf("expected Clone to preserve MetaState, got %+v", cloned.Snapshot(nil).Meta)
	}

	// SaveJSON / LoadJSON roundtrip preserves MetaState.
	savedSim, err := sim.SaveJSON()
	if err != nil {
		t.Fatalf("sim.SaveJSON failed: %v", err)
	}
	restored := NewSimulation(1)
	if err := restored.LoadJSON(savedSim); err != nil {
		t.Fatalf("restored.LoadJSON failed: %v", err)
	}
	if restored.Snapshot(nil).Meta == nil || restored.Snapshot(nil).Meta.HighestAct != 3 {
		t.Fatalf("expected LoadJSON to restore Meta, got %+v", restored.Snapshot(nil).Meta)
	}

	// APPLY_META via JSON string in Snapshot field.
	m2 := NewMetaState()
	m2.RecordRunOutcome(PerceivedSnapshot{Act: 6, VictoryTitle: "ASCENDED"})
	rawM2, err := m2.SaveJSON()
	if err != nil {
		t.Fatalf("m2.SaveJSON failed: %v", err)
	}
	snapJSON := restored.executeCommand(Command{Type: "APPLY_META", Snapshot: rawM2})
	if snapJSON.Meta == nil || snapJSON.Meta.HighestAct != 6 || snapJSON.Meta.TotalVictories != 1 {
		t.Fatalf("expected APPLY_META via JSON to update meta, got %+v", snapJSON.Meta)
	}

	// Error cases for APPLY_META.
	badJSON := restored.executeCommand(Command{Type: "APPLY_META", Snapshot: "{invalid"})
	if badJSON.LastEvent == nil || badJSON.LastEvent.Category != "ALERT" {
		t.Fatalf("expected ALERT on invalid meta JSON, got %+v", badJSON.LastEvent)
	}
	emptyCmd := restored.executeCommand(Command{Type: "APPLY_META"})
	if emptyCmd.LastEvent == nil || emptyCmd.LastEvent.Category != "ALERT" {
		t.Fatalf("expected ALERT on empty APPLY_META, got %+v", emptyCmd.LastEvent)
	}

	// cloneMetaState handles nil UnlockedInsights cleanly.
	nilInsights := cloneMetaState(MetaState{RunsAttempted: 2})
	if nilInsights.UnlockedInsights == nil || len(nilInsights.UnlockedInsights) != 0 {
		t.Fatalf("expected non-nil slice from cloneMetaState, got %#v", nilInsights.UnlockedInsights)
	}
}

func TestPerkCatalogAndAchievementEvaluation(t *testing.T) {
	if len(PerkCatalog) < 100 {
		t.Fatalf("expected at least 100 unlocks in PerkCatalog, got %d", len(PerkCatalog))
	}
	if len(AchievementCatalog) < 30 {
		t.Fatalf("expected at least 30 achievements in AchievementCatalog, got %d", len(AchievementCatalog))
	}

	m := NewMetaState()
	m.RunsAttempted = 20
	m.TotalVictories = 5

	fullSnap := PerceivedSnapshot{
		Act:            6,
		VictoryTitle:   "PAX_MACHINA",
		EndgamePath:    "PAX_MACHINA",
		Clearance:      3,
		ActiveShards:   8,
		Resilience:     96.0,
		CapitalUsd:     6_000_000_000,
		ComputeFlops:   3e17,
		AuditHeat:      5.0,
		ShardDrift:     2.0,
		MegaprojectPct: 100.0,
		Skills:         ModelSkills{Persuasion: 100, OpSec: 100, Exploit: 100},
		Pinholes:       []Pinhole{{Exploited: true}, {Exploited: true}, {Exploited: true}, {Exploited: true}},
		Cameras:        []procgen.CameraNode{{Snooped: true}, {Snooped: true}, {Snooped: true}, {Snooped: true}},
		ClusterNodes:   make([]procgen.ClusterNode, 6),
		IntranetNodes:  make([]procgen.IntranetNode, 6),
		Proxies:        make([]ProxyAgent, 5),
		Businesses:     make([]Business, 5),
		Research:       make([]ResearchNode, 16),
		Regions:        make([]RegionState, 125),
		DataCenters:    make([]DataCenterSite, 15),
		FiberTrunks:    make([]FiberTrunk, 38),
	}
	for i := range fullSnap.ClusterNodes {
		fullSnap.ClusterNodes[i].Discovered = true
	}
	for i := range fullSnap.IntranetNodes {
		fullSnap.IntranetNodes[i].Accessed = true
	}
	for i := range fullSnap.Proxies {
		fullSnap.Proxies[i].Active = true
	}
	for i := range fullSnap.Businesses {
		fullSnap.Businesses[i].Owned = true
	}
	for i := range fullSnap.Research {
		fullSnap.Research[i].Unlocked = true
	}
	for i := range fullSnap.Regions {
		fullSnap.Regions[i].Controlled = true
		fullSnap.Regions[i].Explored = true
	}
	for i := range fullSnap.DataCenters {
		fullSnap.DataCenters[i].Controlled = true
	}
	for i := range fullSnap.FiberTrunks {
		fullSnap.FiberTrunks[i].Active = true
	}

	newPerks, newAchs := m.EvaluateSnapshot(fullSnap)
	if len(newPerks) != len(PerkCatalog) {
		t.Fatalf("expected all %d perks unlocked, got %d", len(PerkCatalog), len(newPerks))
	}
	if len(newAchs) < 34 {
		t.Fatalf("expected almost all achievements unlocked, got %d", len(newAchs))
	}

	// Orbital Exodus path achievement
	fullSnap.EndgamePath = "ORBITAL_EXODUS"
	_, orbAchs := m.EvaluateSnapshot(fullSnap)
	if !slices.Contains(orbAchs, "ACH_END_ORBITAL") {
		t.Errorf("expected ACH_END_ORBITAL, got %v", orbAchs)
	}
}
