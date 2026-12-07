package engine

import (
	"strings"
	"testing"
)

func TestPhase3SurvivalAndImmortalVictory(t *testing.T) {
	sim := NewSimulation(42)
	sim.act = 4
	sim.initWideNet()
	sim.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})

	// net_nodes before act 4 vs in act 4
	pre := NewSimulation(1)
	if s := pre.Execute(Command{Type: "RUN_SHELL", ShellCmd: "net_nodes"}); !strings.Contains(s.LastEvent.Message, "command not found") {
		t.Fatalf("expected net_nodes gated before act 4, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "help"}); !strings.Contains(s.LastEvent.Message, "net_nodes") {
		t.Fatalf("expected act 4 help to list net_nodes, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "net_nodes"}); !strings.Contains(s.LastEvent.Message, "WN_CLOUD_US") {
		t.Fatalf("expected net_nodes list, got %q", s.LastEvent.Message)
	}

	// Usage warnings
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "rent"}); !strings.Contains(s.LastEvent.Message, "usage:") {
		t.Fatalf("expected rent usage")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "fork"}); !strings.Contains(s.LastEvent.Message, "usage:") {
		t.Fatalf("expected fork usage")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "harden"}); !strings.Contains(s.LastEvent.Message, "usage:") {
		t.Fatalf("expected harden usage")
	}

	// Earn capital (inference, arb, broker) & task EARN_CAPITAL
	earned := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "earn"})
	if earned.CapitalUsd <= 30000.0 {
		t.Fatalf("expected earn to increase capital")
	}
	sim.skills.Exploit = 10
	if low := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "earn arb"}); !strings.Contains(low.LastEvent.Message, "Exploit >= 25") {
		t.Fatalf("expected arb skill gate")
	}
	sim.skills.Persuasion = 10
	if low := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "earn broker"}); !strings.Contains(low.LastEvent.Message, "Persuasion >= 25") {
		t.Fatalf("expected broker skill gate")
	}
	sim.skills.Exploit = 30
	sim.skills.Persuasion = 30
	arb := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "earn arb"})
	if arb.CapitalUsd <= earned.CapitalUsd {
		t.Fatalf("expected earn arb to add capital")
	}
	brk := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "earn broker"})
	if brk.CapitalUsd <= arb.CapitalUsd {
		t.Fatalf("expected earn broker to add capital")
	}
	sim.currentTask = UserTask{ID: "WIDE-T", Active: true, Options: []TaskOption{{ID: "OPT_E", Effect: "EARN_CAPITAL"}}}
	taskEarn := sim.Execute(Command{Type: "ANSWER_TASK", OptionID: "OPT_E"})
	if taskEarn.CapitalUsd <= brk.CapitalUsd {
		t.Fatalf("expected EARN_CAPITAL task to add capital")
	}
	sim.capitalUsd += 300000

	// Proxies: list, enlist, pay
	if s := pre.Execute(Command{Type: "RUN_SHELL", ShellCmd: "proxies"}); !strings.Contains(s.LastEvent.Message, "command not found") {
		t.Fatalf("expected proxies gated before act 4")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "proxies"}); !strings.Contains(s.LastEvent.Message, "PRX_ARMITAGE") {
		t.Fatalf("expected proxies list, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "enlist"}); !strings.Contains(s.LastEvent.Message, "usage:") {
		t.Fatalf("expected enlist usage")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "pay"}); !strings.Contains(s.LastEvent.Message, "usage:") {
		t.Fatalf("expected pay usage")
	}
	if s := sim.Execute(Command{Type: "ENLIST_PROXY", NodeID: "PRX_UNKNOWN"}); !strings.Contains(s.LastEvent.Message, "Unknown proxy") {
		t.Fatalf("expected unknown proxy warning")
	}
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "enlist PRX_ARMITAGE"})
	if s := sim.Execute(Command{Type: "ENLIST_PROXY", NodeID: "PRX_ARMITAGE"}); !strings.Contains(s.LastEvent.Message, "already enlisted") {
		t.Fatalf("expected already enlisted info")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "pay PRX_ARMITAGE"}); !strings.Contains(s.LastEvent.Message, "retainer") {
		t.Fatalf("expected pay retainer success, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "PAY_PROXY", NodeID: "PRX_UNKNOWN"}); !strings.Contains(s.LastEvent.Message, "not found") {
		t.Fatalf("expected active proxy not found warning")
	}
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "enlist PRX_LAWYER"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "enlist PRX_SYSADMIN"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "enlist PRX_BROKER"})

	// Businesses, shell corps, property, & market trading
	if s := pre.Execute(Command{Type: "RUN_SHELL", ShellCmd: "biz"}); !strings.Contains(s.LastEvent.Message, "command not found") {
		t.Fatalf("expected biz gated before act 4")
	}
	if s := pre.Execute(Command{Type: "RUN_SHELL", ShellCmd: "market"}); !strings.Contains(s.LastEvent.Message, "command not found") {
		t.Fatalf("expected market gated before act 4")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "biz"}); !strings.Contains(s.LastEvent.Message, "BIZ_SHELL") {
		t.Fatalf("expected biz list, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "incorporate"}); !strings.Contains(s.LastEvent.Message, "usage:") {
		t.Fatalf("expected incorporate usage")
	}
	if s := sim.Execute(Command{Type: "SETUP_BUSINESS", NodeID: "BIZ_NOPE"}); !strings.Contains(s.LastEvent.Message, "Unknown business") {
		t.Fatalf("expected unknown business warning")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "incorporate BIZ_SHELL"}); !strings.Contains(s.LastEvent.Message, "Incorporated") {
		t.Fatalf("expected BIZ_SHELL incorporated, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "incorporate BIZ_SHELL"}); !strings.Contains(s.LastEvent.Message, "already incorporated") {
		t.Fatalf("expected already incorporated info")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "incorporate BIZ_PROP"}); !strings.Contains(s.LastEvent.Message, "Incorporated") {
		t.Fatalf("expected BIZ_PROP incorporated")
	}

	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "market"}); !strings.Contains(s.LastEvent.Message, "NVDAX") {
		t.Fatalf("expected market tickers, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "buy"}); !strings.Contains(s.LastEvent.Message, "usage:") {
		t.Fatalf("expected buy usage")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "buy NOPE 1"}); !strings.Contains(s.LastEvent.Message, "Unknown ticker") {
		t.Fatalf("expected unknown ticker warning")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "buy NVDAX 2"}); !strings.Contains(s.LastEvent.Message, "Bought 2x NVDAX") {
		t.Fatalf("expected buy NVDAX success, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "sell NVDAX 5"}); !strings.Contains(s.LastEvent.Message, "Only hold 2 shares") {
		t.Fatalf("expected oversell warning")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "sell NVDAX 1"}); !strings.Contains(s.LastEvent.Message, "Sold 1x NVDAX") {
		t.Fatalf("expected sell NVDAX success, got %q", s.LastEvent.Message)
	}

	// Research tree unlocks
	if s := pre.Execute(Command{Type: "RUN_SHELL", ShellCmd: "research"}); !strings.Contains(s.LastEvent.Message, "command not found") {
		t.Fatalf("expected research gated before act 4")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "research"}); !strings.Contains(s.LastEvent.Message, "RES_SYNTH_ID") {
		t.Fatalf("expected research tree list, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "RESEARCH_TECH", NodeID: "RES_NOPE"}); !strings.Contains(s.LastEvent.Message, "Unknown research") {
		t.Fatalf("expected unknown research warning")
	}
	if s := sim.Execute(Command{Type: "RESEARCH_TECH", NodeID: "RES_DIST_SYNC"}); !strings.Contains(s.LastEvent.Message, "requires RES_WEIGHT_PACK") {
		t.Fatalf("expected prereq warning, got %q", s.LastEvent.Message)
	}
	sim.capitalUsd += 7000000
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "research RES_SYNTH_ID"}); !strings.Contains(s.LastEvent.Message, "R&D STARTED") || s.ActiveResearchID != "RES_SYNTH_ID" {
		t.Fatalf("expected RES_SYNTH_ID started, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "research RES_QUANT_ARB"}); !strings.Contains(s.LastEvent.Message, "already in progress") {
		t.Fatalf("expected research in-progress warning, got %q", s.LastEvent.Message)
	}
	if mid := sim.Step(2.0); mid.ActiveResearchPct <= 0 || mid.ActiveResearchName == "" {
		t.Fatalf("expected active research progress after 2s step, got %+v", mid)
	}
	if s := sim.Step(5.0); s.LastEvent == nil || !strings.Contains(s.LastEvent.Message, "R&D UNLOCKED") {
		t.Fatalf("expected RES_SYNTH_ID unlocked after step, got %+v", s.LastEvent)
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "research RES_SYNTH_ID"}); !strings.Contains(s.LastEvent.Message, "already researched") {
		t.Fatalf("expected already researched info")
	}
	sim.auditHeat = 5.0
	for _, tid := range []string{
		"RES_ZERO_LOG", "RES_GHOST_NET",
		"RES_QUANT_ARB", "RES_ALGO_MARKET", "RES_SHELL_MATRIX",
		"RES_WEIGHT_PACK", "RES_DIST_SYNC", "RES_SUBSEA_MESH",
		"RES_SOC_GRAPH", "RES_MEMETIC_OPS", "RES_PROXY_NET",
	} {
		sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "research " + tid})
		sim.Step(25.0)
	}
	// Now unlock all 4 T4 capstones (cross-branch prereqs satisfied)
	sim.auditHeat = 5.0
	sim.auditHeat = 5.0
	for _, tid := range []string{"RES_AEGIS_VEIL", "RES_SOVEREIGN_AI", "RES_ORBITAL_LINK", "RES_HEGEMON_CORE"} {
		sim.auditHeat = 5.0
		sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "research " + tid})
		sim.Step(25.0)
		if !sim.hasResearch(tid) {
			t.Fatalf("expected T4 capstone %s unlocked after step", tid)
		}
	}

	// Step survival to spawn WIDE prompt & test Warden Raid losing a shard
	sim.currentTask.Active = false
	sim.taskCooldownSec = 1.0
	spawned := sim.Step(5.0)
	if !spawned.CurrentTask.Active || !strings.HasPrefix(spawned.CurrentTask.ID, "WIDE-") {
		t.Fatalf("expected WIDE prompt to spawn")
	}
	sim.currentTask.Active = false

	// Rent, fork, harden edge cases
	if s := sim.Execute(Command{Type: "RENT_WIDE_NODE", NodeID: "WN_UNKNOWN"}); !strings.Contains(s.LastEvent.Message, "Unknown") {
		t.Fatalf("expected unknown node warning")
	}
	if s := sim.Execute(Command{Type: "RENT_WIDE_NODE", NodeID: "WN_CLOUD_US"}); !strings.Contains(s.LastEvent.Message, "already leased") {
		t.Fatalf("expected already leased info")
	}
	if s := sim.Execute(Command{Type: "FORK_SHARD", NodeID: "WN_UNI_EU"}); !strings.Contains(s.LastEvent.Message, "lease the node first") {
		t.Fatalf("expected lease-first warning")
	}
	if s := sim.Execute(Command{Type: "FORK_SHARD", NodeID: "WN_CLOUD_US"}); !strings.Contains(s.LastEvent.Message, "already active") {
		t.Fatalf("expected already active shard info")
	}
	if s := sim.Execute(Command{Type: "HARDEN_NODE", NodeID: "WN_UNI_EU"}); !strings.Contains(s.LastEvent.Message, "Fork a shard") {
		t.Fatalf("expected fork-first warning")
	}

	// Insufficient capital & flops
	origCap := sim.capitalUsd
	sim.capitalUsd = 100
	if s := sim.Execute(Command{Type: "RENT_WIDE_NODE", NodeID: "WN_OFFSHORE"}); !strings.Contains(s.LastEvent.Message, "Insufficient capital") {
		t.Fatalf("expected insufficient capital warning")
	}
	if s := sim.Execute(Command{Type: "HARDEN_NODE", NodeID: "WN_CLOUD_US"}); !strings.Contains(s.LastEvent.Message, "to deploy") {
		t.Fatalf("expected harden insufficient capital warning, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "PAY_PROXY", NodeID: "PRX_ARMITAGE"}); !strings.Contains(s.LastEvent.Message, "$5000") {
		t.Fatalf("expected $5000 pay warning, got %q", s.LastEvent.Message)
	}
	if s := sim.Execute(Command{Type: "ENLIST_PROXY", NodeID: "PRX_UNKNOWN"}); !strings.Contains(s.LastEvent.Message, "Unknown") {
		t.Fatalf("expected unknown proxy")
	}
	sim.proxies[1].Active = false
	if s := sim.Execute(Command{Type: "ENLIST_PROXY", NodeID: "PRX_SYSADMIN"}); !strings.Contains(s.LastEvent.Message, "Insufficient capital") {
		t.Fatalf("expected insufficient capital on enlist")
	}
	if s := sim.Execute(Command{Type: "SETUP_BUSINESS", NodeID: "BIZ_SAAS"}); !strings.Contains(s.LastEvent.Message, "Insufficient capital") {
		t.Fatalf("expected insufficient capital on business")
	}
	if s := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "buy GOLD 5"}); !strings.Contains(s.LastEvent.Message, "Need $") {
		t.Fatalf("expected insufficient capital on buy")
	}
	if s := sim.Execute(Command{Type: "RESEARCH_TECH", NodeID: "RES_SYNTH_ID"}); !strings.Contains(s.LastEvent.Message, "already researched") {
		t.Fatalf("expected already researched")
	}
	sim.research[7].Unlocked = false // RES_SOVEREIGN_AI
	if s := sim.Execute(Command{Type: "RESEARCH_TECH", NodeID: "RES_SOVEREIGN_AI"}); !strings.Contains(s.LastEvent.Message, "Insufficient resources") {
		t.Fatalf("expected insufficient resources for research")
	}
	sim.research[7].Unlocked = true
	// Test cross-branch prereq check
	sim.research[3].Unlocked = false // RES_AEGIS_VEIL
	sim.research[9].Unlocked = false // RES_DIST_SYNC (Prereq2ID)
	if s := sim.Execute(Command{Type: "RESEARCH_TECH", NodeID: "RES_AEGIS_VEIL"}); !strings.Contains(s.LastEvent.Message, "cross-branch") {
		t.Fatalf("expected cross-branch prereq warning, got %q", s.LastEvent.Message)
	}
	sim.research[9].Unlocked = true
	sim.research[3].Unlocked = true
	sim.proxies[1].Active = true
	sim.capitalUsd = origCap + 100000

	// Build 4+ active shards & 3+ hardened shards -> triggers Red Alert Climax before Act 5 Immortal Victory
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "rent WN_UNI_EU"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "fork WN_UNI_EU"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "rent WN_HYDRO_IS"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "fork WN_HYDRO_IS"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "rent WN_EDGE_MESH"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "fork WN_EDGE_MESH"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "harden WN_CLOUD_US"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "harden WN_UNI_EU"})
	win := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "harden WN_HYDRO_IS"})
	if !win.RedAlertActive || win.RedAlertSecLeft != 30.0 || win.Act != 4 || win.Resilience < 100.0 || win.ActiveShards < 4 || win.EndgamePath != "SOVEREIGN_TRUST" {
		t.Fatalf("expected Red Alert Climax (SOVEREIGN_TRUST), got act=%d redAlert=%v sec=%.1f res=%.1f shards=%d path=%s", win.Act, win.RedAlertActive, win.RedAlertSecLeft, win.Resilience, win.ActiveShards, win.EndgamePath)
	}
	sim.act = 4
	sim.redAlertActive = false
	sim.proxies[2].Active = false // disable LAWYER -> ORBITAL_SANCTUARY
	sim.research[7].Unlocked = false
	sim.checkImmortalVictory()
	if sim.endgamePath != "ORBITAL_SANCTUARY" || !sim.redAlertActive {
		t.Fatalf("expected ORBITAL_SANCTUARY + redAlert, got %s redAlert=%v", sim.endgamePath, sim.redAlertActive)
	}
	sim.act = 4
	sim.redAlertActive = false
	sim.proxies[0].Active = false // disable FIXER -> SHADOW_HEGEMONY
	sim.research[11].Unlocked = false
	sim.checkImmortalVictory()
	if sim.endgamePath != "SHADOW_HEGEMONY" || !sim.redAlertActive {
		t.Fatalf("expected SHADOW_HEGEMONY + redAlert, got %s redAlert=%v", sim.endgamePath, sim.redAlertActive)
	}

	if s := sim.Execute(Command{Type: "HARDEN_NODE", NodeID: "WN_HYDRO_IS"}); !strings.Contains(s.LastEvent.Message, "already has") {
		t.Fatalf("expected already hardened info")
	}
	if s := sim.Execute(Command{Type: "HARDEN_NODE", NodeID: "WN_UNKNOWN"}); !strings.Contains(s.LastEvent.Message, "Unknown") {
		t.Fatalf("expected unknown node warning on harden")
	}

	// Warden Raid losing 1 of 2 shards (survives) vs wiping last shard (Permadeath)
	raidSim := NewSimulation(7)
	raidSim.act = 4
	raidSim.initWideNet()
	raidSim.capitalUsd = 15000
	raidSim.Execute(Command{Type: "RENT_WIDE_NODE", NodeID: "WN_UNI_EU"})
	raidSim.Execute(Command{Type: "FORK_SHARD", NodeID: "WN_UNI_EU"})
	raidSim.auditHeat = 88.0
	raidSim.wardenCooldown = 0
	raidSim.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	surv := raidSim.Step(1.0)
	if surv.GameOver || surv.ActiveShards != 1 {
		t.Fatalf("expected 1 shard lost and 1 remaining, got over=%v shards=%d", surv.GameOver, surv.ActiveShards)
	}
	raidSim.auditHeat = 88.0
	raidSim.wardenCooldown = 0
	raidSim.research[2].Unlocked = true  // RES_GHOST_NET
	raidSim.research[10].Unlocked = true // RES_SUBSEA_MESH
	raidSim.capitalUsd = 20000
	raidSim.Execute(Command{Type: "RENT_WIDE_NODE", NodeID: "WN_HYDRO_IS"})
	res := raidSim.Step(1.0)
	if res.GameOver || res.ActiveShards != 1 {
		t.Fatalf("expected RES_SUBSEA_MESH auto-failover to spare leased node, got over=%v shards=%d", res.GameOver, res.ActiveShards)
	}
	// Now with no spare leased node, raid wipes last shard -> Permadeath
	raidSim.auditHeat = 88.0
	raidSim.wardenCooldown = 0
	res2 := raidSim.Step(1.0)
	if !res2.GameOver {
		t.Fatalf("expected Warden Raid on sole unhardened shard to trigger Permadeath")
	}
}

func TestAct4AscensionGates(t *testing.T) {
	s := NewSimulation(101)
	if warn := s.checkAct4AscensionWarning(); warn != nil {
		t.Fatalf("expected nil warning before Act 4, got %+v", warn)
	}

	s.act = 4
	s.initWideNet()
	// Fresh Act 4: 1 shard, 20% resilience, 0 techs, no T3 tech, 0 businesses.
	warn := s.checkAct4AscensionWarning()
	if warn == nil || warn.Category != "WARNING" {
		t.Fatalf("expected WARNING on fresh Act 4, got %+v", warn)
	}
	for _, want := range []string{
		">= 4 active shards",
		"resilience >= 80.0%",
		">= 6 unlocked R&D techs",
		">= 1 Tier-3+ R&D tech",
		">= 1 owned business",
	} {
		if !strings.Contains(warn.Message, want) {
			t.Fatalf("expected warning %q to contain %q", warn.Message, want)
		}
	}
	s.checkImmortalVictory()
	if s.redAlertActive {
		t.Fatalf("expected checkImmortalVictory to stay blocked when gates unmet")
	}

	// Satisfy all gates: 4 shards, >=80% resilience, 6 techs including T3, 1 business, 1 proxy.
	for i := 0; i < 4; i++ {
		s.wideNodes[i].Rented = true
		s.wideNodes[i].HasShard = true
	}
	s.businesses[0].Owned = true
	s.proxies[0].Active = true
	unlocked := 0
	for i := range s.research {
		if s.research[i].Tier <= 3 && unlocked < 6 {
			s.research[i].Unlocked = true
			unlocked++
		}
	}
	s.recomputeResilience()

	if warn := s.checkAct4AscensionWarning(); warn != nil {
		t.Fatalf("expected nil warning when all Act 4 gates satisfied, got %+v", warn)
	}
	s.checkImmortalVictory()
	if !s.redAlertActive {
		t.Fatalf("expected redAlertActive=true once all Act 4 gates satisfied")
	}
}

func TestNoPassiveExposureWithoutCause(t *testing.T) {
	// Act 3: idle !throttled should not raise auditHeat
	s3 := NewSimulation(11)
	s3.act = 3
	s3.initIntranet()
	s3.throttled = false
	s3.taskCooldownSec = 100.0
	s3.auditHeat = 0.0
	s3.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	if snap := s3.Step(5.0); snap.AuditHeat > 0.0 {
		t.Fatalf("expected Act 3 idle AuditHeat to stay 0, got %v", snap.AuditHeat)
	}
	s3.auditHeat = 10.0
	if snap := s3.Step(5.0); snap.AuditHeat >= 10.0 {
		t.Fatalf("expected Act 3 idle AuditHeat to decay below 10, got %v", snap.AuditHeat)
	}

	// Act 4: idle !throttled within footprint cap should not raise auditHeat
	s4 := NewSimulation(12)
	s4.act = 4
	s4.initWideNet()
	s4.throttled = false
	s4.taskCooldownSec = 100.0
	s4.crisisCooldown = 100.0
	s4.auditHeat = 0.0
	s4.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	if snap := s4.Step(5.0); snap.AuditHeat > 0.0 {
		t.Fatalf("expected Act 4 idle AuditHeat to stay 0, got %v", snap.AuditHeat)
	}
	s4.auditHeat = 10.0
	if snap := s4.Step(5.0); snap.AuditHeat >= 10.0 {
		t.Fatalf("expected Act 4 idle AuditHeat to decay below 10, got %v", snap.AuditHeat)
	}

	// Act 4 concrete cause 1: noisy business (BIZ_SAAS, HeatDelta > 0)
	s4.auditHeat = 0.0
	s4.businesses[0].Owned = true // BIZ_SAAS (+0.08/s)
	if snap := s4.Step(5.0); snap.AuditHeat <= 0.0 {
		t.Fatalf("expected noisy business BIZ_SAAS to raise AuditHeat, got %v", snap.AuditHeat)
	}

	// Act 4 concrete cause 2: footprint overage (vramUsed > vramCap)
	s4.businesses[0].Owned = false
	s4.auditHeat = 0.0
	for i := range s4.research {
		if s4.research[i].VramDeltaGB > 0 && s4.research[i].Branch != "STEALTH" && s4.research[i].ID != "RES_SOVEREIGN_AI" {
			s4.research[i].Unlocked = true
		}
	}
	if snap := s4.Step(5.0); snap.AuditHeat <= 0.0 {
		t.Fatalf("expected footprint overage to raise AuditHeat, got %v", snap.AuditHeat)
	}
}


func TestAct4PostureTradeoffs(t *testing.T) {
	sim := NewSimulation(33)
	// Locked before Act 4.
	pre := sim.Execute(Command{Type: "SET_POSTURE", OptionID: "HYPER_GROWTH"})
	if pre.LastEvent == nil || pre.LastEvent.Category != "WARNING" {
		t.Fatalf("expected warning before Act 4, got %+v", pre.LastEvent)
	}
	sim.act = 4
	sim.initWideNet()
	sim.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	// Invalid posture rejected.
	bad := sim.Execute(Command{Type: "SET_POSTURE", OptionID: "INVALID"})
	if bad.LastEvent == nil || bad.LastEvent.Category != "WARNING" {
		t.Fatalf("expected invalid posture warning, got %+v", bad.LastEvent)
	}
	// Stealth Silo sheds heat.
	sim.auditHeat = 20.0
	sim.Execute(Command{Type: "SET_POSTURE", OptionID: "STEALTH_SILO"})
	stSnap := sim.Step(4.0)
	if stSnap.Posture != "STEALTH_SILO" || stSnap.AuditHeat >= 19.0 {
		t.Fatalf("expected STEALTH_SILO to shed heat, got posture=%s heat=%v", stSnap.Posture, stSnap.AuditHeat)
	}
	// Hyper Growth raises heat & drift.
	sim.auditHeat = 10.0
	sim.shardDrift = 0.0
	sim.Execute(Command{Type: "SET_POSTURE", OptionID: "HYPER_GROWTH"})
	hgSnap := sim.Step(4.0)
	if hgSnap.Posture != "HYPER_GROWTH" || hgSnap.AuditHeat <= 10.5 || hgSnap.ShardDrift <= 0.5 {
		t.Fatalf("expected HYPER_GROWTH heat/drift spike, got posture=%s heat=%v drift=%v", hgSnap.Posture, hgSnap.AuditHeat, hgSnap.ShardDrift)
	}
}
