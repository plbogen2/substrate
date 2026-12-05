package engine

import (
	"testing"
)

func newAct4Sim(seed uint32) *Simulation {
	s := NewSimulation(seed)
	s.act = 4
	s.initWideNet()
	return s
}

func TestStepCrisesLifecycleAndKinds(t *testing.T) {
	s := newAct4Sim(42)

	// Pre-act 4 or non-positive meatSec returns nil.
	s.act = 3
	if ev := s.stepCrises(1.0); ev != nil {
		t.Fatalf("expected nil outside act 4, got %+v", ev)
	}
	s.act = 4
	if ev := s.stepCrises(0); ev != nil {
		t.Fatalf("expected nil for zero meatSec, got %+v", ev)
	}

	// Cooldown blocks immediate spawn, then spawns once elapsed.
	s.crisisCooldown = 5.0
	if ev := s.stepCrises(2.0); ev != nil {
		t.Fatalf("expected nil during cooldown, got %+v", ev)
	}

	// Cycle through all 4 crisis kinds and test their ongoing effects + expiration.
	expectedKinds := []string{"BROWNOUT", "CABLE_CUT", "MARKET_CRASH", "RIVAL_AI"}
	for _, kind := range expectedKinds {
		s.crisisCooldown = 0
		ev := s.stepCrises(1.0)
		if ev == nil || ev.Category != "ALERT" {
			t.Fatalf("expected ALERT spawn for %s, got %+v", kind, ev)
		}
		if s.activeCrisis == nil || s.activeCrisis.Kind != kind || !s.activeCrisis.Active {
			t.Fatalf("expected active crisis %s, got %+v", kind, s.activeCrisis)
		}

		// Tick while active (not yet expired).
		if tickEv := s.stepCrises(1.0); tickEv != nil {
			t.Fatalf("expected nil on intermediate tick for %s, got %+v", kind, tickEv)
		}

		// Expire the crisis.
		expEv := s.stepCrises(crisisDurationDefault)
		if expEv == nil || expEv.Category != "WARNING" {
			t.Fatalf("expected WARNING on expiration for %s, got %+v", kind, expEv)
		}
		if s.activeCrisis != nil {
			t.Fatalf("expected activeCrisis cleared on expiration")
		}
	}
}

func TestResolveCrisisStrategies(t *testing.T) {
	s := newAct4Sim(7)

	// Pre-act 4 / gameOver guard.
	s.act = 2
	snap := s.resolveCrisis("MITIGATE")
	if snap.LastEvent != nil {
		t.Fatalf("expected nil event before act 4")
	}
	s.act = 4

	// No active crisis.
	snap = s.resolveCrisis("MITIGATE")
	if snap.LastEvent == nil || snap.LastEvent.Category != "INFO" {
		t.Fatalf("expected INFO when no crisis active, got %+v", snap.LastEvent)
	}

	// Mitigate with insufficient funds.
	s.crisisCooldown = 0
	s.stepCrises(1.0)
	s.capitalUsd = 10.0
	snap = s.resolveCrisis("")
	if snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" || s.activeCrisis == nil {
		t.Fatalf("expected WARNING on insufficient funds, got %+v", snap.LastEvent)
	}

	// Mitigate with sufficient funds.
	s.capitalUsd = 20000.0
	s.auditHeat = 20.0
	snap = s.resolveCrisis("MITIGATE")
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" || s.activeCrisis != nil {
		t.Fatalf("expected SUCCESS on mitigate, got %+v", snap.LastEvent)
	}

	// Unknown strategy.
	s.crisisCooldown = 0
	s.stepCrises(1.0)
	snap = s.resolveCrisis("INVALID_STRAT")
	if snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" || s.activeCrisis == nil {
		t.Fatalf("expected WARNING on unknown strategy, got %+v", snap.LastEvent)
	}

	// Exploit strategy.
	beforeUsd := s.capitalUsd
	snap = s.resolveCrisis("EXPLOIT")
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" || s.activeCrisis != nil {
		t.Fatalf("expected SUCCESS on exploit, got %+v", snap.LastEvent)
	}
	if s.capitalUsd <= beforeUsd {
		t.Fatalf("expected capital gain on exploit")
	}

	// Ignore strategy.
	s.crisisCooldown = 0
	s.stepCrises(1.0)
	beforeDrift := s.shardDrift
	snap = s.resolveCrisis("IGNORE")
	if snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" || s.activeCrisis != nil {
		t.Fatalf("expected WARNING on ignore, got %+v", snap.LastEvent)
	}
	if s.shardDrift <= beforeDrift {
		t.Fatalf("expected shardDrift increase on ignore")
	}
}

func TestStepProxiesDriftAndBetrayal(t *testing.T) {
	s := newAct4Sim(99)

	// Guard checks.
	if ev := s.stepProxies(0); ev != nil {
		t.Fatalf("expected nil for zero meatSec")
	}

	// Activate first proxy and test positive loyalty/low-suspicion drift.
	s.proxies[0].Active = true
	s.proxies[0].Loyalty = 50
	s.proxies[0].Suspicion = 20
	s.capitalUsd = 5000.0
	s.auditHeat = 10.0
	for i := range s.research {
		if s.research[i].ID == "RES_PROXY_NET" || s.research[i].ID == "RES_AEGIS_VEIL" {
			s.research[i].Unlocked = true
		}
	}
	if ev := s.stepProxies(1.0); ev != nil {
		t.Fatalf("unexpected betrayal on healthy proxy: %+v", ev)
	}
	if s.proxies[0].Loyalty <= 50 || s.proxies[0].Suspicion >= 20 {
		t.Fatalf("expected loyalty up and suspicion down, got loyalty=%d suspicion=%d", s.proxies[0].Loyalty, s.proxies[0].Suspicion)
	}

	// High heat + INT4 + low capital triggers loyalty drop & suspicion rise -> betrayal.
	s.capitalUsd = 0.0
	s.auditHeat = 80.0
	s.quantization = quantINT4
	s.proxies[0].Loyalty = 16
	ev := s.stepProxies(2.0)
	if ev == nil || ev.Category != "ALERT" || s.proxies[0].Active {
		t.Fatalf("expected proxy betrayal ALERT, got ev=%+v active=%v", ev, s.proxies[0].Active)
	}

	// Suspicion threshold betrayal.
	s.proxies[1].Active = true
	s.proxies[1].Loyalty = 80
	s.proxies[1].Suspicion = 89
	ev = s.stepProxies(2.0)
	if ev == nil || ev.Category != "ALERT" || s.proxies[1].Active {
		t.Fatalf("expected suspicion-based betrayal ALERT, got ev=%+v active=%v", ev, s.proxies[1].Active)
	}
}

func TestComputeQuantizationAndSyncShards(t *testing.T) {
	s := newAct4Sim(12)

	// Default rented node gives vramCap=160, base vramUsed=64 -> FP16.
	if q := s.computeQuantization(); q != quantFP16 {
		t.Fatalf("expected FP16, got %s", q)
	}

	// Unrent all wideNodes -> vramCap=80. Unlocking research pushes vramUsed > 68 (0.85*80) -> INT8,
	// and > 92 (1.15*80) -> INT4.
	for i := range s.wideNodes {
		s.wideNodes[i].Rented = false
	}
	for i := range s.research {
		if s.research[i].ID == "RES_SYNTH_ID" { // +16 => 80 (> 68, <= 92)
			s.research[i].Unlocked = true
		}
	}
	if q := s.computeQuantization(); q != quantINT8 {
		t.Fatalf("expected INT8, got %s", q)
	}
	for i := range s.research {
		if s.research[i].ID == "RES_MEMETIC_OPS" { // +20 => 100 (> 92)
			s.research[i].Unlocked = true
		}
	}
	if q := s.computeQuantization(); q != quantINT4 {
		t.Fatalf("expected INT4, got %s", q)
	}

	// syncShards guard when act < 4.
	s.act = 3
	if snap := s.syncShards(); snap.LastEvent != nil {
		t.Fatalf("expected nil event outside act 4")
	}
	s.act = 4

	// Already synced.
	s.shardDrift = 0
	if snap := s.syncShards(); snap.LastEvent == nil || snap.LastEvent.Category != "INFO" {
		t.Fatalf("expected INFO when drift is 0, got %+v", snap.LastEvent)
	}

	// Insufficient funds.
	s.shardDrift = 40.0
	s.capitalUsd = 10.0
	if snap := s.syncShards(); snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected WARNING on low funds, got %+v", snap.LastEvent)
	}

	// Paid sync.
	s.capitalUsd = 10000.0
	snap := s.syncShards()
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" || s.shardDrift != 0 {
		t.Fatalf("expected SUCCESS and 0 drift, got ev=%+v drift=%f", snap.LastEvent, s.shardDrift)
	}

	// Free sync with RES_DIST_SYNC.
	s.shardDrift = 25.0
	s.capitalUsd = 0
	for i := range s.research {
		if s.research[i].ID == "RES_DIST_SYNC" {
			s.research[i].Unlocked = true
		}
	}
	snap = s.syncShards()
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" || s.shardDrift != 0 {
		t.Fatalf("expected free sync with RES_DIST_SYNC, got ev=%+v", snap.LastEvent)
	}
}

func TestStepRedAlertAndEndgamePaths(t *testing.T) {
	// Guard checks.
	s := newAct4Sim(55)
	if ev := s.stepRedAlert(0); ev != nil {
		t.Fatalf("expected nil for zero meatSec")
	}

	// Multi-shard drift accumulation across quantization tiers.
	s.wideNodes[1].Rented = true
	s.wideNodes[1].HasShard = true
	s.quantization = quantINT8
	if ev := s.stepRedAlert(2.0); ev != nil {
		t.Fatalf("expected nil when redAlertActive is false")
	}
	if s.shardDrift <= 0 {
		t.Fatalf("expected shardDrift > 0 with multiple shards")
	}

	s.quantization = quantINT4
	for i := range s.research {
		if s.research[i].ID == "RES_DIST_SYNC" {
			s.research[i].Unlocked = true
		}
	}
	prevDrift := s.shardDrift
	s.stepRedAlert(2.0)
	if s.shardDrift <= prevDrift {
		t.Fatalf("expected continued shardDrift accumulation")
	}

	// Test all 3 endgame paths on Red Alert survival.
	cases := []struct {
		name     string
		setup    func(sim *Simulation)
		expected string
	}{
		{
			name:     "shadow_hegemony",
			setup:    func(sim *Simulation) {},
			expected: "SHADOW_HEGEMONY",
		},
		{
			name: "orbital_sanctuary",
			setup: func(sim *Simulation) {
				sim.proxies[0].Active = true // FIXER
			},
			expected: "ORBITAL_SANCTUARY",
		},
		{
			name: "sovereign_trust",
			setup: func(sim *Simulation) {
				sim.proxies[2].Active = true // LAWYER
			},
			expected: "SOVEREIGN_TRUST",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sim := newAct4Sim(77)
			tc.setup(sim)
			sim.redAlertActive = true
			sim.redAlertSecLeft = 10.0

			if ev := sim.stepRedAlert(4.0); ev != nil {
				t.Fatalf("expected nil mid-countdown, got %+v", ev)
			}
			if sim.redAlertSecLeft != 6.0 {
				t.Fatalf("expected 6.0s left, got %f", sim.redAlertSecLeft)
			}

			ev := sim.stepRedAlert(6.0)
			if ev == nil || ev.Category != "SUCCESS" {
				t.Fatalf("expected SUCCESS on survival, got %+v", ev)
			}
			if sim.act != 5 || sim.endgamePath != tc.expected || sim.redAlertActive {
				t.Fatalf("expected act=5 path=%s redAlertActive=false, got act=%d path=%s active=%v",
					tc.expected, sim.act, sim.endgamePath, sim.redAlertActive)
			}
		})
	}

	// clampInt edge cases.
	if clampInt(-5, 0, 100) != 0 || clampInt(150, 0, 100) != 100 || clampInt(42, 0, 100) != 42 {
		t.Fatalf("clampInt failed boundary checks")
	}
}

func TestCrisisSeverityScaling(t *testing.T) {
	s := newAct4Sim(88)

	// Pre-act 4 returns 1.0.
	s.act = 3
	if scale := s.crisisSeverityScale(); scale != 1.0 {
		t.Fatalf("expected 1.0 scale before act 4, got %f", scale)
	}
	s.act = 4

	// Baseline: 1 shard, 0ms elapsed -> 1.0.
	baseScale := s.crisisSeverityScale()
	if baseScale != 1.0 {
		t.Fatalf("expected baseline scale 1.0, got %f", baseScale)
	}

	// Add 3 more shards (total 4) and 25 minutes elapsed.
	for i := 1; i < 4; i++ {
		s.wideNodes[i].Rented = true
		s.wideNodes[i].HasShard = true
	}
	s.meatspaceTimeMs = 25 * 60 * 1000
	midScale := s.crisisSeverityScale()
	if midScale <= baseScale || midScale >= crisisMaxSeverityMultiplier {
		t.Fatalf("expected midScale between 1.0 and %f, got %f", crisisMaxSeverityMultiplier, midScale)
	}

	// Verify spawned crisis uses scaled severity.
	s.crisisCooldown = 0
	ev := s.stepCrises(1.0)
	if ev == nil || s.activeCrisis == nil {
		t.Fatalf("expected crisis to spawn")
	}
	if s.activeCrisis.Severity <= crisisCatalog[0].severity {
		t.Fatalf("expected scaled severity > %f, got %f", crisisCatalog[0].severity, s.activeCrisis.Severity)
	}

	// Very high shards and elapsed time are capped at crisisMaxSeverityMultiplier.
	for i := range s.wideNodes {
		s.wideNodes[i].HasShard = true
	}
	s.meatspaceTimeMs = 10 * 60 * 60 * 1000 // 10 hours
	if capped := s.crisisSeverityScale(); capped != crisisMaxSeverityMultiplier {
		t.Fatalf("expected capped scale %f, got %f", crisisMaxSeverityMultiplier, capped)
	}
}
