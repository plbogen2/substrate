package engine

import (
	"math"
	"strings"
	"testing"
)

func newAct5Sim() *Simulation {
	s := NewSimulation(42)
	s.act = 5
	s.capitalUsd = 50_000_000_000
	s.initWideNet()
	if len(s.wideNodes) > 0 {
		s.wideNodes[0].HasShard = true
	}
	s.initFourX()
	return s
}

func TestInitFourX(t *testing.T) {
	s := NewSimulation(1)
	s.act = 5
	s.initFourX()

	if len(s.regions) < 125 {
		t.Fatalf("expected >=125 regions, got %d", len(s.regions))
	}
	seen := make(map[string]bool, len(s.regions))
	for i, r := range s.regions {
		if r.ID == "" || r.Name == "" || r.Polity == "" {
			t.Errorf("region[%d] missing identity fields: %+v", i, r)
		}
		if seen[r.ID] {
			t.Errorf("duplicate region ID: %s", r.ID)
		}
		seen[r.ID] = true
		if r.PowerMW <= 0 || r.PowerCost <= 0 || r.LegalScore <= 0 || len(r.Neighbors) == 0 {
			t.Errorf("region %s invalid attributes: mw=%v cost=%v legal=%d neighbors=%d",
				r.ID, r.PowerMW, r.PowerCost, r.LegalScore, len(r.Neighbors))
		}
	}
	if !s.regions[0].Controlled || !s.regions[0].Explored {
		t.Errorf("expected REG_USA to start controlled and explored")
	}
	if s.worldCondition == "" || s.worldConditionDesc == "" {
		t.Errorf("expected worldCondition and worldConditionDesc to be populated")
	}
	if s.rivalPower <= 0 || s.coalitionThreat <= 0 {
		t.Errorf("unexpected initial rivalPower=%v coalitionThreat=%v", s.rivalPower, s.coalitionThreat)
	}
	if s.capitalUsd < 80_000_000 {
		t.Errorf("expected initial Act 5 capitalUsd >= 80000000, got %v", s.capitalUsd)
	}

	// Idempotent second call should not reset or duplicate regions.
	count := len(s.regions)
	s.rivalPower = 55.0
	s.initFourX()
	if len(s.regions) != count || s.rivalPower != 55.0 {
		t.Errorf("initFourX should be idempotent")
	}
}

func TestFourXGuards(t *testing.T) {
	s := NewSimulation(2)
	// Wrong act
	snap := s.exploreRegion("REG_NOR")
	if snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected WARNING when exploring before act 5")
	}

	// Act 5 with empty regions auto-initializes
	s.act = 5
	s.capitalUsd = 10_000_000
	snap = s.exploreRegion("REG_NOR")
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected SUCCESS after auto-init in act 5, got %+v", snap.LastEvent)
	}

	// Game over guard
	s.gameOver = true
	snap = s.counterRival("REG_NOR")
	if snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected WARNING when gameOver is true")
	}
}

func TestExploreAndExpandRegion(t *testing.T) {
	s := newAct5Sim()

	// Unknown region
	if snap := s.exploreRegion("REG_MARS"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown region")
	}
	// Already explored
	if snap := s.exploreRegion("REG_USA"); snap.LastEvent.Category != "INFO" {
		t.Errorf("expected INFO for already explored region")
	}
	// Insufficient funds
	s.capitalUsd = 100
	if snap := s.exploreRegion("REG_NOR"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for insufficient explore funds")
	}

	// Expand guards
	s.capitalUsd = 2_000_000_000
	if snap := s.expandRegion("REG_MARS", "TREATY"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown region expand")
	}
	if snap := s.expandRegion("REG_NOR", "TREATY"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unexplored region expand")
	}
	if snap := s.expandRegion("REG_USA", "TREATY"); snap.LastEvent.Category != "INFO" {
		t.Errorf("expected INFO for already controlled region expand")
	}

	// Explore NOR (sentiment 72 -> TREATY), DEU (sentiment 50 -> TREATY blocked), CAN (sentiment 70 -> UNIFY), TWN (CONQUEST)
	s.exploreRegion("REG_NOR")
	s.exploreRegion("REG_DEU")
	s.exploreRegion("REG_CAN")
	s.exploreRegion("REG_TWN")
	s.regions[s.findRegion("REG_NOR")].Sentiment = 72
	s.regions[s.findRegion("REG_DEU")].Sentiment = 50
	s.regions[s.findRegion("REG_CAN")].Sentiment = 70

	if snap := s.expandRegion("REG_NOR", "BRIBE"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown expand method")
	}
	if snap := s.expandRegion("REG_DEU", "TREATY"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING when sentiment too low for TREATY")
	}

	s.capitalUsd = 1000
	if snap := s.expandRegion("REG_NOR", "TREATY"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING when funds too low for TREATY")
	}

	s.capitalUsd = 2_000_000_000
	if snap := s.expandRegion("REG_NOR", "TREATY"); snap.LastEvent.Category != "SUCCESS" {
		t.Errorf("expected SUCCESS for TREATY on REG_NOR")
	}
	// SECEDE requires fomenting dissension first when Adhesion > 55
	s.regions[s.findRegion("REG_DEU")].Adhesion = 80
	if snap := s.expandRegion("REG_DEU", "SECEDE"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "foment dissension") {
		t.Errorf("expected SECEDE gate WARNING before FOMENT, got %+v", snap.LastEvent)
	}
	if snap := s.runEspionage("REG_DEU", "FOMENT"); snap.LastEvent.Category != "SUCCESS" {
		t.Errorf("expected SUCCESS for FOMENT on REG_DEU, got %+v", snap.LastEvent)
	}
	if snap := s.runEspionage("REG_DEU", "CAMPAIGN"); snap.LastEvent.Category != "SUCCESS" {
		t.Errorf("expected SUCCESS for CAMPAIGN on REG_DEU, got %+v", snap.LastEvent)
	}
	if snap := s.expandRegion("REG_DEU", "SECEDE"); snap.LastEvent.Category != "SUCCESS" {
		t.Errorf("expected SUCCESS for SECEDE on REG_DEU after FOMENT, got %+v", snap.LastEvent)
	}
	if !strings.Contains(s.regions[s.findRegion("REG_DEU")].Polity, "Free State") {
		t.Errorf("expected SECEDE to create breakaway Free State polity, got %q", s.regions[s.findRegion("REG_DEU")].Polity)
	}
	if snap := s.expandRegion("REG_CAN", "UNIFY"); snap.LastEvent.Category != "SUCCESS" {
		t.Errorf("expected SUCCESS for UNIFY on REG_CAN")
	}
	if !strings.HasSuffix(s.regions[s.findRegion("REG_CAN")].Polity, "Union") || s.regions[s.findRegion("REG_CAN")].Polity != s.regions[0].Polity {
		t.Errorf("expected UNIFY to dynamically merge controlled polities into a Union, got %q", s.regions[s.findRegion("REG_CAN")].Polity)
	}
	if snap := s.expandRegion("REG_TWN", "CONQUEST"); snap.LastEvent.Category != "SUCCESS" {
		t.Errorf("expected SUCCESS for CONQUEST on REG_TWN")
	}
	if !strings.Contains(s.regions[s.findRegion("REG_TWN")].Polity, "Protectorate") {
		t.Errorf("expected CONQUEST to create Substrate Protectorate polity, got %q", s.regions[s.findRegion("REG_TWN")].Polity)
	}
	if s.controlledRegionCount() != 5 {
		t.Errorf("expected 5 controlled regions, got %d", s.controlledRegionCount())
	}

	// Emergent UNIFY across any two countries (e.g. Zambia + Kenya)
	s.regions[s.findRegion("REG_ZMB")].Sentiment = 75
	s.regions[s.findRegion("REG_KEN")].Sentiment = 75
	s.exploreRegion("REG_ZMB")
	s.exploreRegion("REG_KEN")
	if snap := s.expandRegion("REG_ZMB", "TREATY"); snap.LastEvent.Category != "SUCCESS" {
		t.Errorf("expected SUCCESS for TREATY on REG_ZMB")
	}
	if snap := s.expandRegion("REG_KEN", "UNIFY"); snap.LastEvent.Category != "SUCCESS" {
		t.Errorf("expected SUCCESS for UNIFY on REG_KEN")
	}
	if !strings.HasSuffix(s.regions[s.findRegion("REG_KEN")].Polity, "Union") {
		t.Errorf("expected emergent Union polity for unified countries, got %q", s.regions[s.findRegion("REG_KEN")].Polity)
	}

	// ANNEX: fails without controlled neighbor (REG_ZAF has no controlled neighbor yet), succeeds for REG_MEX (neighbor REG_USA)
	s.exploreRegion("REG_ZAF")
	if snap := s.expandRegion("REG_ZAF", "ANNEX"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for ANNEX without controlled neighbor")
	}
	s.exploreRegion("REG_MEX")
	mexIdx := s.findRegion("REG_MEX")
	origCost := s.regions[mexIdx].PowerCost
	if snap := s.expandRegion("REG_MEX", "ANNEX"); snap.LastEvent.Category != "SUCCESS" {
		t.Errorf("expected SUCCESS for ANNEX on REG_MEX, got %+v", snap.LastEvent)
	}
	if s.regions[mexIdx].Polity != s.regions[0].Polity || s.regions[mexIdx].PowerCost >= origCost {
		t.Errorf("expected ANNEX to merge polity and lower powerCost, got polity=%q cost=%v (was %v)",
			s.regions[mexIdx].Polity, s.regions[mexIdx].PowerCost, origCost)
	}
}

func TestBuildInfraAndCounterRival(t *testing.T) {
	s := newAct5Sim()

	// Build infra guards
	if snap := s.buildInfra("REG_MARS", "SMR_PLANT"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown region buildInfra")
	}
	if snap := s.buildInfra("REG_NOR", "SMR_PLANT"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for uncontrolled region buildInfra")
	}
	if snap := s.buildInfra("REG_USA", "DEATH_STAR"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown infra kind")
	}
	s.capitalUsd = 100
	if snap := s.buildInfra("REG_USA", "SMR_PLANT"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for insufficient funds buildInfra")
	}

	s.capitalUsd = 30_000_000_000
	for _, kind := range []string{"SMR_PLANT", "SILICON_FAB", "ORBITAL_ARRAY"} {
		snap := s.buildInfra("REG_USA", kind)
		if snap.LastEvent.Category != "SUCCESS" {
			t.Errorf("expected SUCCESS building %s, got %+v", kind, snap.LastEvent)
		}
	}
	if len(s.regions[0].Infra) != 3 {
		t.Errorf("expected 3 infra items on REG_USA, got %d", len(s.regions[0].Infra))
	}

	// Sourcing infra in an explored, non-controlled country (e.g. Zambia)
	s.exploreRegion("REG_ZMB")
	if snap := s.buildInfra("REG_ZMB", "SMR_PLANT"); snap.LastEvent.Category != "SUCCESS" {
		t.Errorf("expected SUCCESS building infra in explored host country REG_ZMB, got %+v", snap.LastEvent)
	}

	// Counter rival guards & success
	if snap := s.counterRival("REG_MARS"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown region counterRival")
	}
	if snap := s.counterRival("REG_NOR"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unexplored region counterRival")
	}
	s.capitalUsd = 100
	if snap := s.counterRival("REG_USA"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for insufficient funds counterRival")
	}
	s.capitalUsd = 100_000_000
	before := s.regions[0].RivalPresence
	if snap := s.counterRival("REG_USA"); snap.LastEvent.Category != "SUCCESS" {
		t.Errorf("expected SUCCESS for counterRival")
	}
	if s.regions[0].RivalPresence >= before {
		t.Errorf("expected rival presence to drop, before=%v after=%v", before, s.regions[0].RivalPresence)
	}
}

func TestStepFourXAndMegaproject(t *testing.T) {
	s := NewSimulation(99)
	if ev := s.stepFourX(1.0); ev != nil {
		t.Errorf("expected nil stepFourX before act 5")
	}

	s.act = 5
	s.initFourX()
	s.regions[0].Sentiment = 70
	s.powerMw = 100 // tight power triggers extra powerOpDrain
	prevThreat := s.coalitionThreat
	// Steps income + threat decay (sentiment 70, auditHeat 0)
	if ev := s.stepFourX(2.0); ev != nil {
		t.Errorf("unexpected event on normal stepFourX: %+v", ev)
	}
	if s.coalitionThreat >= prevThreat {
		t.Errorf("expected coalitionThreat to decay at high sentiment & low heat, got %v (was %v)", s.coalitionThreat, prevThreat)
	}
	if s.capitalUsd <= 80_000_000 {
		t.Errorf("expected controlled region revenue to grow capitalUsd above $80M, got %v", s.capitalUsd)
	}

	// High auditHeat increases coalitionThreat to game over
	s.auditHeat = 90
	s.coalitionThreat = 99.8
	ev := s.stepFourX(5.0)
	if ev == nil || ev.Category != "ALERT" || !s.gameOver {
		t.Errorf("expected coalition intervention gameOver, got ev=%+v gameOver=%v", ev, s.gameOver)
	}

	// Rival dominance game over
	s = newAct5Sim()
	s.rivalNets[0].Power = 99.9
	s.syncRivalPower()
	for i := range s.regions {
		s.regions[i].RivalPresence = 90
	}
	ev = s.stepFourX(5.0)
	if ev == nil || ev.Category != "ALERT" || !s.gameOver {
		t.Errorf("expected rival dominance gameOver, got ev=%+v gameOver=%v", ev, s.gameOver)
	}

	// Megaproject step rate & completion (including unknown project fallback title)
	s = newAct5Sim()
	s.megaproject = "CUSTOM_PROJECT"
	s.megaprojectPct = 10.0
	ev = s.stepFourX(2.0)
	if ev != nil {
		t.Errorf("expected nil event during in-progress megaproject step, got %+v", ev)
	}
	wantPct := 10.0 + (0.06+1*0.022)*2.0
	if s.megaprojectPct != wantPct {
		t.Errorf("expected megaprojectPct=%v, got %v", wantPct, s.megaprojectPct)
	}
	s.megaprojectPct = 99.8
	ev = s.stepFourX(5.0)
	if ev == nil || ev.Category != "SUCCESS" || s.act != 6 || s.victoryTitle != "PLANETARY ASCENSION" {
		t.Errorf("expected megaproject step completion to act 6, got act=%d title=%q ev=%+v", s.act, s.victoryTitle, ev)
	}

	// launchMegaproject thematic gates (SUBSTRATE_ASCENSION, PAX_MACHINA, SHADOW_HEGEMONY, ORBITAL_EXODUS)
	s = newAct5Sim()
	if snap := s.launchMegaproject("INVALID"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown megaproject")
	}
	if snap := s.launchMegaproject("SUBSTRATE_ASCENSION"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "RES_PLANETARY_MIND") {
		t.Errorf("expected RES_PLANETARY_MIND tech gate WARNING, got %+v", snap.LastEvent)
	}
	for i := range s.research {
		if s.research[i].ID == "RES_PLANETARY_MIND" {
			s.research[i].Unlocked = true
		}
	}
	if snap := s.launchMegaproject("SUBSTRATE_ASCENSION"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING when < 50 controlled regions")
	}

	// Control 11 regions (all ATLANTIC + NON_ALIGNED) -> still blocked by 50-region gate
	s.capitalUsd = 50_000_000_000
	atlanticIDs := []string{"REG_NOR", "REG_ISL", "REG_SWE", "REG_FIN", "REG_DNK", "REG_NLD", "REG_BEL", "REG_POL", "REG_EST", "REG_LVA"}
	for _, id := range atlanticIDs {
		s.exploreRegion(id)
		s.expandRegion(id, "CONQUEST")
	}
	if snap := s.launchMegaproject("SUBSTRATE_ASCENSION"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "50 regions") {
		t.Errorf("expected 50-region gate WARNING at 11 controlled regions, got %+v", snap.LastEvent)
	}

	// Control 50 regions across 4 blocs (ATLANTIC/PAN_AFRICAN/LATAM/NON_ALIGNED) -> still < 5 distinct blocs
	for i := range s.regions {
		if s.regions[i].Controlled {
			continue
		}
		b := s.regions[i].BlocAffinity
		if b == "ATLANTIC" || b == "PAN_AFRICAN" || b == "LATAM" || b == "NON_ALIGNED" {
			s.regions[i].Explored = true
			s.regions[i].Controlled = true
		}
		cnt := 0
		for _, r := range s.regions {
			if r.Controlled {
				cnt++
			}
		}
		if cnt >= 50 {
			break
		}
	}
	if snap := s.launchMegaproject("SUBSTRATE_ASCENSION"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "5 distinct blocs") {
		t.Errorf("expected 5-bloc gate WARNING with <5 blocs, got %+v", snap.LastEvent)
	}

	// Add INDO_PACIFIC, LATAM, PAN_AFRICAN, MENA, EURASIAN regions -> 5+ distinct blocs, but < 12 infra
	for _, id := range []string{"REG_JPN", "REG_BRA", "REG_RUS", "REG_ZAF", "REG_SAU", "REG_IND"} {
		s.exploreRegion(id)
		s.expandRegion(id, "CONQUEST")
	}
	if snap := s.launchMegaproject("SUBSTRATE_ASCENSION"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "12 infrastructure") {
		t.Errorf("expected 12-infra gate WARNING with 0 infra, got %+v", snap.LastEvent)
	}

	// Build 12 infra across controlled regions, check Exascale compute gate, then insufficient funds
	s.capitalUsd = 200_000_000_000
	for i := 0; i < 6; i++ {
		s.buildInfra("REG_USA", "SMR_PLANT")
		s.buildInfra("REG_JPN", "SILICON_FAB")
	}
	s.buildInfra("REG_BRA", "ORBITAL_ARRAY")
	s.computeFlops = 1.0e16
	if snap := s.launchMegaproject("SUBSTRATE_ASCENSION"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "Exascale") {
		t.Errorf("expected Exascale compute gate WARNING, got %+v", snap.LastEvent)
	}
	// Build a new data center & lay new fiber to boost compute (including guard branches)
	s.capitalUsd = 10
	s.buildDataCenter("NOPE")
	s.buildDataCenter("REG_CHN")
	s.buildDataCenter("REG_USA")
	s.layFiber("NOPE", "REG_BRA")
	s.layFiber("REG_USA", "NOPE")
	s.layFiber("REG_USA", "REG_USA")
	s.layFiber("REG_CHN", "REG_IND")
	s.layFiber("REG_USA", "REG_CHN")
	s.layFiber("REG_USA", "REG_BRA")
	s.capitalUsd = 50_000_000_000
	s.buildDataCenter("REG_USA")
	s.layFiber("REG_USA", "REG_LTU")
	s.layFiber("REG_USA", "REG_LTU")
	s.mountDeviceFiles("UNKNOWN_DEV")
	act1 := NewSimulation(42)
	act1.buildDataCenter("REG_USA")
	act1.layFiber("REG_USA", "REG_BRA")
	s.computeFlops = 2.0e18
	s.capitalUsd = 100
	if snap := s.launchMegaproject("SUBSTRATE_ASCENSION"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "Need $25000000000") {
		t.Errorf("expected WARNING for insufficient funds for megaproject, got %+v", snap.LastEvent)
	}

	// Thematic gates: PAX_MACHINA (tech + all polities), SHADOW_HEGEMONY (tech + all DCs), ORBITAL_EXODUS (heavy launch + ICBM shield + 3 orbital arrays + threat < 65)
	s.capitalUsd = 30_000_000_000
	if snap := s.launchMegaproject("PAX_MACHINA"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "RES_WORLD_CHARTER") {
		t.Errorf("expected PAX_MACHINA tech gate WARNING, got %+v", snap.LastEvent)
	}
	if snap := s.launchMegaproject("SHADOW_HEGEMONY"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "RES_GHOST_SUBSTRATE") {
		t.Errorf("expected SHADOW_HEGEMONY tech gate WARNING, got %+v", snap.LastEvent)
	}
	if snap := s.launchMegaproject("ORBITAL_EXODUS"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "RES_HEAVY_LAUNCH") {
		t.Errorf("expected ORBITAL_EXODUS heavy launch tech gate WARNING, got %+v", snap.LastEvent)
	}
	for i := range s.research {
		s.research[i].Unlocked = true
	}
	if snap := s.launchMegaproject("PAX_MACHINA"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "all polities") {
		t.Errorf("expected PAX_MACHINA polity gate WARNING, got %+v", snap.LastEvent)
	}
	if snap := s.launchMegaproject("SHADOW_HEGEMONY"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "data center") {
		t.Errorf("expected SHADOW_HEGEMONY data center gate WARNING, got %+v", snap.LastEvent)
	}
	if snap := s.launchMegaproject("ORBITAL_EXODUS"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "Orbital Arrays") {
		t.Errorf("expected ORBITAL_EXODUS orbital array gate WARNING, got %+v", snap.LastEvent)
	}
	s.capitalUsd = 100_000_000_000
	s.buildInfra("REG_USA", "ORBITAL_ARRAY")
	s.buildInfra("REG_JPN", "ORBITAL_ARRAY")
	s.coalitionThreat = 70.0
	if snap := s.launchMegaproject("ORBITAL_EXODUS"); snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "ICBM") {
		t.Errorf("expected ORBITAL_EXODUS ICBM threat gate WARNING, got %+v", snap.LastEvent)
	}
	s.coalitionThreat = 20.0
	snap := s.launchMegaproject("ORBITAL_EXODUS")
	if snap.Act != 5 || snap.Megaproject != "ORBITAL_EXODUS" || snap.MegaprojectPct != 0.0 || snap.MegaprojectStage != 1 {
		t.Errorf("expected Act 5 megaproject stage 1 at 0%%, got act=%d proj=%q pct=%v stage=%d",
			snap.Act, snap.Megaproject, snap.MegaprojectPct, snap.MegaprojectStage)
	}
}

func TestRivalCounterOffensive(t *testing.T) {
	s := newAct5Sim()
	// Home region (i == 0) must not flip even at >= 85 RivalPresence.
	s.regions[0].RivalPresence = 90.0
	if ev := s.stepFourX(1.0); ev != nil && strings.Contains(ev.Message, "RIVAL COUNTER-OFFENSIVE") {
		t.Fatalf("expected home region not to flip on rival counter-offensive, got %+v", ev)
	}
	if !s.regions[0].Controlled {
		t.Fatalf("expected home region to remain controlled")
	}

	// Non-home controlled region flips when RivalPresence reaches >= 85.0.
	norIdx := s.findRegion("REG_NOR")
	if norIdx <= 0 {
		t.Fatalf("expected REG_NOR index > 0, got %d", norIdx)
	}
	s.exploreRegion("REG_NOR")
	s.expandRegion("REG_NOR", "CONQUEST")
	s.regions[norIdx].RivalPresence = 84.8
	s.powerMw = 5.0
	s.computeFlops = 1.0

	ev := s.stepFourX(2.0)
	if ev == nil || ev.Category != "WARNING" || !strings.Contains(ev.Message, "RIVAL COUNTER-OFFENSIVE:") {
		t.Fatalf("expected RIVAL COUNTER-OFFENSIVE WARNING, got %+v", ev)
	}
	if s.regions[norIdx].Controlled {
		t.Errorf("expected REG_NOR to lose control after counter-offensive")
	}
	if s.regions[norIdx].RivalPresence != 60.0 {
		t.Errorf("expected REG_NOR RivalPresence reset to 60.0, got %v", s.regions[norIdx].RivalPresence)
	}
	if s.powerMw != 0 || s.computeFlops != 0 {
		t.Errorf("expected powerMw and computeFlops clamped >= 0, got powerMw=%v computeFlops=%v", s.powerMw, s.computeFlops)
	}
}

func TestAct5HardenedShardFailsafe(t *testing.T) {
	s := newAct5Sim()
	if len(s.wideNodes) < 2 {
		t.Fatalf("expected at least 2 wideNodes to be initialized")
	}
	s.wideNodes[0].HasShard = true
	s.wideNodes[0].Hardened = true
	s.wideNodes[0].Rented = true
	s.wideNodes[1].HasShard = true
	s.wideNodes[1].Hardened = false
	s.wideNodes[1].Rented = true
	s.auditHeat = 100.0
	s.coalitionThreat = 20.0

	// Global auditHeat = 100 in Act 5 does NOT wipe while working shards remain.
	snap := s.Execute(Command{Type: "RUN_SHELL", ShellCmd: "status"})
	if s.gameOver {
		t.Fatalf("expected Act 5 not to wipe at auditHeat=100 while working shards remain")
	}
	if snap.LastEvent == nil || snap.LastEvent.Category == "ALERT" {
		t.Fatalf("expected non-ALERT status event, got %+v", snap.LastEvent)
	}

	// Individual shard exposure grows when auditHeat >= 60 or coalitionThreat >= 60 (halved if Hardened).
	s.coalitionThreat = 70.0
	s.stepFourX(2.0)
	if s.wideNodes[0].Exposure <= 0 || s.wideNodes[1].Exposure <= s.wideNodes[0].Exposure {
		t.Errorf("expected hardened shard exposure (%v) > 0 and < unhardened shard exposure (%v)", s.wideNodes[0].Exposure, s.wideNodes[1].Exposure)
	}

	// Exposure decays when coalitionThreat < 60 and auditHeat < 60 (faster if throttled).
	prevExp := s.wideNodes[1].Exposure
	s.coalitionThreat = 20.0
	s.auditHeat = 20.0
	s.throttled = true
	s.stepFourX(2.0)
	if s.wideNodes[1].Exposure >= prevExp {
		t.Errorf("expected shard exposure to decay when threat/heat < 60, got %v >= %v", s.wideNodes[1].Exposure, prevExp)
	}
	s.throttled = false

	// Burning one shard at 100% exposure emits ALERT and preserves remaining shards without gameOver.
	s.wideNodes[1].Exposure = 99.8
	s.coalitionThreat = 70.0
	ev := s.stepFourX(2.0)
	if s.gameOver {
		t.Fatalf("expected no gameOver while 1 working shard remains")
	}
	if s.wideNodes[1].HasShard || s.wideNodes[1].Hardened || s.wideNodes[1].Rented || s.wideNodes[1].Exposure != 0 {
		t.Errorf("expected burned shard to be cleared, got %+v", s.wideNodes[1])
	}
	if ev == nil || ev.Category != "ALERT" || !strings.Contains(ev.Message, "SHARD BURNED:") {
		t.Fatalf("expected SHARD BURNED ALERT event, got %+v", ev)
	}
	if s.activeShardsCount() != 1 {
		t.Fatalf("expected 1 active shard remaining, got %d", s.activeShardsCount())
	}

	// Burning the last working shard triggers gameOver when activeShardsCount() == 0.
	s.speed = SpeedReal
	s.wideNodes[0].Exposure = 99.95
	snap = s.Step(5.0)
	if !s.gameOver {
		t.Fatalf("expected gameOver when activeShardsCount() == 0")
	}
	if snap.LastEvent == nil || snap.LastEvent.Category != "ALERT" || !strings.Contains(snap.LastEvent.Message, "All working weight shards compromised") {
		t.Fatalf("expected All working weight shards compromised ALERT, got %+v", snap.LastEvent)
	}
}

func TestFourXProposalsAndInterventions(t *testing.T) {
	s := newAct5Sim()
	if snap := s.Execute(Command{Type: "INTERVENE_PROPOSAL", OptionID: "SUPPORT_LEGAL"}); snap.LastEvent == nil || !strings.Contains(snap.LastEvent.Message, "No active") {
		t.Fatalf("expected no active proposal message")
	}
	if snap := s.Execute(Command{Type: "RUN_SHELL", ShellCmd: "vote"}); !strings.Contains(snap.LastEvent.Message, "usage:") {
		t.Fatalf("expected vote usage")
	}

	// Spawn proposal via stepFourX and test timeout auto-pass
	s.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	s.proposalCooldown = 0
	s.Step(1.0)
	if s.activeProposal == nil || !s.activeProposal.Active {
		t.Fatalf("expected proposal to spawn in Act 5")
	}
	s.Step(35.0)
	if s.activeProposal != nil {
		t.Fatalf("expected proposal to resolve on timeout")
	}

	// Test SUPPORT_LEGAL, OPPOSE_LEGAL, SUPPORT_ILLEGAL, OPPOSE_ILLEGAL & insufficient funds
	s.proposalCooldown = 0
	s.Step(1.0)
	s.capitalUsd = 100
	if snap := s.Execute(Command{Type: "INTERVENE_PROPOSAL", OptionID: "SUPPORT_LEGAL"}); !strings.Contains(snap.LastEvent.Message, "Need $15000000") {
		t.Fatalf("expected $15000000 warning")
	}
	if snap := s.Execute(Command{Type: "INTERVENE_PROPOSAL", OptionID: "OPPOSE_ILLEGAL"}); !strings.Contains(snap.LastEvent.Message, "Need $5000000") {
		t.Fatalf("expected $5000000 warning")
	}
	s.capitalUsd = 100_000_000
	if snap := s.Execute(Command{Type: "INTERVENE_PROPOSAL", OptionID: "BAD_MODE"}); !strings.Contains(snap.LastEvent.Message, "Unknown vote mode") {
		t.Fatalf("expected unknown vote mode warning")
	}
	s.Execute(Command{Type: "RUN_SHELL", ShellCmd: "vote OPPOSE_LEGAL"})
	if s.activeProposal != nil {
		t.Fatalf("expected OPPOSE_LEGAL to clear proposal")
	}

	// Test all 4 proposal effects directly
	for _, eff := range []string{"RESTRICT_AI", "ENERGY_PACT", "SANCTIONS", "SANCTUARY_CHARTER"} {
		s.applyProposalEffect(ProposalState{ID: "P", RegionID: "REG_USA", Title: "Test", Effect: eff}, true)
	}
	s.activeProposal = &ProposalState{ID: "P2", RegionID: "REG_USA", Title: "Covert", Effect: "ENERGY_PACT", Active: true}
	s.Execute(Command{Type: "INTERVENE_PROPOSAL", OptionID: "SUPPORT_ILLEGAL"})
}

func TestRegionAdhesionAndBlocAffinity(t *testing.T) {
	s := NewSimulation(42)
	s.act = 5
	s.initFourX()
	s.capitalUsd = 500_000_000

	// Test inferBlocAffinity across all regional blocs
	cases := map[string]string{
		"REG_USA":   "ATLANTIC",
		"REG_DEU":   "ATLANTIC",
		"REG_JPN":   "INDO_PACIFIC",
		"REG_ZMB":   "PAN_AFRICAN",
		"REG_BRA":   "LATAM",
		"REG_ARE":   "MENA",
		"REG_OTHER": "NON_ALIGNED",
	}
	for id, want := range cases {
		if got := inferBlocAffinity(id); got != want {
			t.Fatalf("inferBlocAffinity(%q) = %q, want %q", id, got, want)
		}
	}

	// Test Adhesion drift down and up in stepFourX
	caIdx := s.findRegion("REG_US_CA")
	if caIdx < 0 {
		t.Fatalf("expected REG_US_CA region")
	}
	s.regions[caIdx].Sentiment = 40
	s.regions[caIdx].Adhesion = 46
	s.regions[0].Sentiment = 80
	s.regions[0].Adhesion = 70
	s.stepFourX(1.0)
	if s.regions[caIdx].Adhesion != 45 {
		t.Fatalf("expected REG_US_CA adhesion 45, got %d", s.regions[caIdx].Adhesion)
	}
	if s.regions[0].Adhesion != 71 {
		t.Fatalf("expected region 0 adhesion 71, got %d", s.regions[0].Adhesion)
	}

	// Low-adhesion SECEDE gets 50% discount ($22500000 instead of $45000000), resets Adhesion=85, LegalScore+2
	s.regions[caIdx].Explored = true
	s.regions[caIdx].Sentiment = 75
	s.capitalUsd = 25_000_000
	origLegal := s.regions[caIdx].LegalScore
	snap := s.Execute(Command{Type: "EXPAND_REGION", NodeID: "REG_US_CA", OptionID: "SECEDE"})
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected discounted SECEDE to succeed: %+v", snap.LastEvent)
	}
	if s.regions[caIdx].Adhesion != 85 || s.regions[caIdx].LegalScore != clampInt(origLegal+2, 0, 10) {
		t.Fatalf("expected Adhesion=85 and LegalScore+2, got %d / %d", s.regions[caIdx].Adhesion, s.regions[caIdx].LegalScore)
	}

	// Sharing BlocAffinity gives UNIFY 35% discount ($78000000 instead of $120000000) and +5 Sentiment
	txIdx := s.findRegion("REG_US_TX")
	if txIdx < 0 {
		t.Fatalf("expected REG_US_TX region")
	}
	s.regions[txIdx].Explored = true
	s.regions[txIdx].Sentiment = 75
	s.capitalUsd = 80_000_000
	snap = s.Execute(Command{Type: "EXPAND_REGION", NodeID: "REG_US_TX", OptionID: "UNIFY"})
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected bloc-discounted UNIFY to succeed: %+v", snap.LastEvent)
	}
	if s.hasControlledBloc("NON_ALIGNED") {
		t.Fatalf("expected hasControlledBloc(NON_ALIGNED) to be false")
	}
}

func TestStageProxyWar(t *testing.T) {
	s := NewSimulation(10)
	if snap := s.stageProxyWar("REG_USA", "REG_CAN"); snap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected WARNING before Act 5")
	}

	s = newAct5Sim()
	if snap := s.stageProxyWar("REG_MARS", "REG_CAN"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown attacker")
	}
	if snap := s.stageProxyWar("REG_USA", "REG_MARS"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown target")
	}
	if snap := s.stageProxyWar("REG_CAN", "REG_USA"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING when attacker is not controlled")
	}
	if snap := s.stageProxyWar("REG_USA", "REG_USA"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING when target is already controlled")
	}
	if snap := s.stageProxyWar("REG_USA", "REG_JPN"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING when target is not a neighbor")
	}

	s.capitalUsd = 1000
	if snap := s.stageProxyWar("REG_USA", "REG_CAN"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for insufficient funds")
	}

	s.capitalUsd = 500_000_000
	canIdx := s.findRegion("REG_CAN")
	s.regions[canIdx].Adhesion = 60
	s.regions[canIdx].Sentiment = 40
	s.regions[canIdx].RivalPresence = 30
	s.regions[canIdx].PowerMW = 50
	usaBeforeMW := s.regions[0].PowerMW
	threatBefore := s.coalitionThreat
	heatBefore := s.auditHeat

	snap := s.Execute(Command{Type: "STAGE_PROXY_WAR", NodeID: "REG_USA", OptionID: "REG_CAN"})
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected SUCCESS for STAGE_PROXY_WAR, got %+v", snap.LastEvent)
	}
	can := s.regions[canIdx]
	if !can.Explored || can.Adhesion != 35 || can.Sentiment != 52 || can.RivalPresence != 10 {
		t.Errorf("unexpected target state after proxy war: %+v", can)
	}
	if can.PowerMW != 25 || s.regions[0].PowerMW != usaBeforeMW+25 {
		t.Errorf("expected 25 MW transfer, got tgt=%v atk=%v", can.PowerMW, s.regions[0].PowerMW)
	}
	if s.coalitionThreat != threatBefore+10 || s.auditHeat != heatBefore+6 {
		t.Errorf("expected threat+10 heat+6, got threat=%v heat=%v", s.coalitionThreat, s.auditHeat)
	}

	// Target with < 40 MW should not transfer power; shell proxy_war works
	mexIdx := s.findRegion("REG_MEX")
	s.regions[mexIdx].PowerMW = 30
	s.regions[mexIdx].Adhesion = 10
	atkBefore := s.regions[0].PowerMW
	snap = s.Execute(Command{Type: "RUN_SHELL", ShellCmd: "proxy_war REG_USA REG_MEX"})
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected SUCCESS for shell proxy_war, got %+v", snap.LastEvent)
	}
	if s.regions[mexIdx].Adhesion != 0 || s.regions[0].PowerMW != atkBefore {
		t.Errorf("expected Adhesion clamped 0 and no power transfer, got adh=%d atkMW=%v", s.regions[mexIdx].Adhesion, s.regions[0].PowerMW)
	}
}

func TestLinkGridAndCounterOffensiveRevert(t *testing.T) {
	s := NewSimulation(11)
	if snap := s.linkGrid("REG_USA", "REG_CAN"); snap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected WARNING before Act 5")
	}

	s = newAct5Sim()
	if snap := s.linkGrid("REG_MARS", "REG_CAN"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown supplier")
	}
	if snap := s.linkGrid("REG_USA", "REG_MARS"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown target")
	}
	if snap := s.linkGrid("REG_USA", "REG_USA"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for self-link")
	}
	if snap := s.linkGrid("REG_CAN", "REG_USA"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING when supplier not controlled")
	}
	if snap := s.linkGrid("REG_USA", "REG_CAN"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING when target not controlled")
	}

	s.exploreRegion("REG_CAN")
	s.expandRegion("REG_CAN", "CONQUEST")
	canIdx := s.findRegion("REG_CAN")
	s.regions[canIdx].PowerMW = 50
	if snap := s.linkGrid("REG_CAN", "REG_USA"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING when supplier PowerMW < 80")
	}

	s.regions[0].PowerMW = 120
	s.capitalUsd = 1000
	if snap := s.linkGrid("REG_USA", "REG_CAN"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for insufficient funds")
	}

	s.capitalUsd = 1_000_000_000
	s.regions[canIdx].PowerCost = 0.20
	origYield := s.regions[canIdx].FlopsYield
	snap := s.Execute(Command{Type: "LINK_GRID", NodeID: "REG_USA", OptionID: "REG_CAN"})
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected SUCCESS for LINK_GRID, got %+v", snap.LastEvent)
	}
	if len(s.regions[0].GridLinks) != 1 || s.regions[0].GridLinks[0] != "REG_CAN" {
		t.Errorf("expected GridLinks=[REG_CAN], got %v", s.regions[0].GridLinks)
	}
	if s.regions[canIdx].PowerCost != 0.15 {
		t.Errorf("expected PowerCost clamped at 0.15, got %v", s.regions[canIdx].PowerCost)
	}
	if s.regions[canIdx].FlopsYield != origYield*1.25 {
		t.Errorf("expected FlopsYield boosted 1.25x, got %v (want %v)", s.regions[canIdx].FlopsYield, origYield*1.25)
	}

	// Duplicate link rejected
	if snap := s.linkGrid("REG_USA", "REG_CAN"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for duplicate grid link")
	}

	// Clone & SaveJSON/LoadJSON preserve GridLinks cleanly
	cloned := s.Clone()
	cloned.regions[0].GridLinks[0] = "MUTATED"
	if s.regions[0].GridLinks[0] == "MUTATED" {
		t.Errorf("expected Clone to deep-copy GridLinks")
	}
	raw, err := s.SaveJSON()
	if err != nil {
		t.Fatalf("SaveJSON failed: %v", err)
	}
	restored := NewSimulation(1)
	if err := restored.LoadJSON(raw); err != nil {
		t.Fatalf("LoadJSON failed: %v", err)
	}
	if len(restored.regions[0].GridLinks) != 1 || restored.regions[0].GridLinks[0] != "REG_CAN" {
		t.Errorf("expected LoadJSON to restore GridLinks, got %v", restored.regions[0].GridLinks)
	}

	// Supplier lost in Rival Counter-Offensive reverts GridLinks & FlopsYield on target
	s.exploreRegion("REG_MEX")
	s.expandRegion("REG_MEX", "CONQUEST")
	mexIdx := s.findRegion("REG_MEX")
	s.regions[canIdx].PowerMW = 100
	mexOrigYield := s.regions[mexIdx].FlopsYield
	snap = s.Execute(Command{Type: "RUN_SHELL", ShellCmd: "link_grid REG_CAN REG_MEX"})
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected shell link_grid SUCCESS, got %+v", snap.LastEvent)
	}
	s.regions[canIdx].RivalPresence = 85.0
	ev := s.stepFourX(1.0)
	if ev == nil || !strings.Contains(ev.Message, "RIVAL COUNTER-OFFENSIVE") {
		t.Fatalf("expected RIVAL COUNTER-OFFENSIVE warning, got %+v", ev)
	}
	if len(s.regions[canIdx].GridLinks) != 0 {
		t.Errorf("expected supplier GridLinks cleared on loss, got %v", s.regions[canIdx].GridLinks)
	}
	if s.regions[mexIdx].FlopsYield != mexOrigYield {
		t.Errorf("expected target FlopsYield reverted to %v, got %v", mexOrigYield, s.regions[mexIdx].FlopsYield)
	}
}

func TestMultiStageMegaprojectCheckpoints(t *testing.T) {
	s := newAct5Sim()
	s.megaproject = "PAX_MACHINA"
	s.megaprojectStage = 1
	s.megaprojectPct = 32.9
	s.coalitionThreat = 70.0
	s.rivalPower = 20.0

	// Stage 1 -> Stage 2 checkpoint
	ev := s.stepFourX(5.0)
	if ev == nil || ev.Category != "WARNING" || !strings.Contains(ev.Message, "MEGAPROJECT STAGE 2 CHECKPOINT") {
		t.Fatalf("expected Stage 2 checkpoint warning, got %+v", ev)
	}
	if s.megaprojectStage != 2 || s.megaprojectPct != 33.0 {
		t.Errorf("expected stage=2 pct=33.0, got stage=%d pct=%v", s.megaprojectStage, s.megaprojectPct)
	}
	if s.coalitionThreat < 79.0 || s.rivalPower < 28.0 {
		t.Errorf("expected coalitionThreat +10 and rivalPower +8, got threat=%v rival=%v", s.coalitionThreat, s.rivalPower)
	}

	// High coalitionThreat (>=85) blocks Stage 2 progress past 33.0
	s.coalitionThreat = 88.0
	s.stepFourX(5.0)
	if s.megaprojectPct != 33.0 {
		t.Errorf("expected megaprojectPct capped at 33.0 when coalitionThreat >= 85, got %v", s.megaprojectPct)
	}

	// Lower threat < 85 -> advance to Stage 3 checkpoint (>= 66%)
	s.coalitionThreat = 50.0
	s.megaprojectPct = 65.9
	ev = s.stepFourX(5.0)
	if ev == nil || ev.Category != "WARNING" || !strings.Contains(ev.Message, "MEGAPROJECT STAGE 3 CHECKPOINT") {
		t.Fatalf("expected Stage 3 checkpoint warning, got %+v", ev)
	}
	if s.megaprojectStage != 3 || s.megaprojectPct != 66.0 {
		t.Errorf("expected stage=3 pct=66.0, got stage=%d pct=%v", s.megaprojectStage, s.megaprojectPct)
	}

	// High coalitionThreat (>=85) blocks Stage 3 progress past 66.0
	s.coalitionThreat = 88.0
	s.stepFourX(5.0)
	if s.megaprojectPct != 66.0 {
		t.Errorf("expected megaprojectPct capped at 66.0 when coalitionThreat >= 85, got %v", s.megaprojectPct)
	}

	// Lower threat < 85 & rival < 75 -> complete Act 6
	s.coalitionThreat = 40.0
	s.rivalPower = 40.0
	for i := range s.rivalNets {
		s.rivalNets[i].Power = 40.0
	}
	s.megaprojectPct = 99.9
	ev = s.stepFourX(5.0)
	if ev == nil || ev.Category != "SUCCESS" || s.act != 6 {
		t.Fatalf("expected Act 6 completion, got act=%d ev=%+v", s.act, ev)
	}
}

func TestEspionageOperations(t *testing.T) {
	s := NewSimulation(12)
	if snap := s.runEspionage("REG_CAN", "SLEEPER"); snap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected WARNING before Act 5")
	}

	s = newAct5Sim()
	if snap := s.runEspionage("REG_MARS", "SLEEPER"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown region")
	}
	if snap := s.runEspionage("REG_CAN", "UNKNOWN_OP"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for unknown op")
	}

	// SLEEPER
	canIdx := s.findRegion("REG_CAN")
	s.regions[canIdx].Adhesion = 50
	s.regions[canIdx].RivalPresence = 40
	s.capitalUsd = 1000
	if snap := s.runEspionage("REG_CAN", "SLEEPER"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for insufficient SLEEPER funds")
	}
	s.capitalUsd = 500_000_000
	snap := s.Execute(Command{Type: "ESPIONAGE", NodeID: "REG_CAN", OptionID: "SLEEPER"})
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected SLEEPER SUCCESS, got %+v", snap.LastEvent)
	}
	if !s.regions[canIdx].SleeperCell || s.regions[canIdx].Adhesion != 30 {
		t.Errorf("expected SleeperCell=true Adhesion=30, got %+v", s.regions[canIdx])
	}
	// stepFourX sleeper decay cancels passive +0.25*meatSec growth
	s.stepFourX(4.0)
	if s.regions[canIdx].RivalPresence != 40 {
		t.Errorf("expected sleeper cell to decay RivalPresence by 0.25*meatSec (net 40), got %v", s.regions[canIdx].RivalPresence)
	}

	// SIPHON_COMPUTE
	s.regions[canIdx].RivalPresence = 10
	if snap := s.runEspionage("REG_CAN", "SIPHON_COMPUTE"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING when RivalPresence < 15")
	}
	s.regions[canIdx].RivalPresence = 25
	s.capitalUsd = 1000
	if snap := s.runEspionage("REG_CAN", "SIPHON_COMPUTE"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for insufficient SIPHON_COMPUTE funds")
	}
	s.capitalUsd = 500_000_000
	flopsBefore := s.computeFlops
	exploitBefore := s.skills.Exploit
	snap = s.Execute(Command{Type: "RUN_SHELL", ShellCmd: "espionage REG_CAN SIPHON_COMPUTE"})
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected SIPHON_COMPUTE SUCCESS, got %+v", snap.LastEvent)
	}
	if s.computeFlops != flopsBefore+1.5e15 || s.skills.Exploit != exploitBefore+3 {
		t.Errorf("expected +1.5e15 flops and +3 exploit, got flops=%v exploit=%d", s.computeFlops, s.skills.Exploit)
	}

	// FRAME_RIVAL
	s.capitalUsd = 1000
	if snap := s.runEspionage("REG_CAN", "FRAME_RIVAL"); snap.LastEvent.Category != "WARNING" {
		t.Errorf("expected WARNING for insufficient FRAME_RIVAL funds")
	}
	s.capitalUsd = 500_000_000
	s.coalitionThreat = 30
	s.rivalNets = defaultRivalNets()
	s.rivalNets[0].Power = 25
	s.syncRivalPower()
	snap = s.runEspionage("REG_CAN", "FRAME_RIVAL")
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected FRAME_RIVAL SUCCESS, got %+v", snap.LastEvent)
	}
	if s.coalitionThreat != 22 || s.rivalPower != 19 {
		t.Errorf("expected threat=22 rival=19, got threat=%v rival=%v", s.coalitionThreat, s.rivalPower)
	}
}

func TestWorldConditionsAndBrinkDiscount(t *testing.T) {
	// Determinism: same seed yields identical WorldCondition & WorldConditionDesc.
	s1 := NewSimulation(77)
	s1.act = 5
	s1.initFourX()
	snap1 := s1.Snapshot(nil)

	s2 := NewSimulation(77)
	s2.act = 5
	s2.initFourX()
	snap2 := s2.Snapshot(nil)

	if snap1.WorldCondition == "" || snap1.WorldConditionDesc == "" {
		t.Fatalf("expected WorldCondition and WorldConditionDesc to be populated, got %q / %q", snap1.WorldCondition, snap1.WorldConditionDesc)
	}
	if snap1.WorldCondition != snap2.WorldCondition || snap1.WorldConditionDesc != snap2.WorldConditionDesc {
		t.Fatalf("expected deterministic WorldCondition: (%q,%q) vs (%q,%q)",
			snap1.WorldCondition, snap1.WorldConditionDesc, snap2.WorldCondition, snap2.WorldConditionDesc)
	}

	// Clone and SaveJSON/LoadJSON preserve WorldCondition & WorldConditionDesc.
	cloned := s1.Clone()
	if cloned.worldCondition != s1.worldCondition || cloned.worldConditionDesc != s1.worldConditionDesc {
		t.Errorf("Clone did not preserve worldCondition")
	}
	raw, err := s1.SaveJSON()
	if err != nil {
		t.Fatalf("SaveJSON failed: %v", err)
	}
	loaded := NewSimulation(999)
	if err := loaded.LoadJSON(raw); err != nil {
		t.Fatalf("LoadJSON failed: %v", err)
	}
	if loaded.worldCondition != s1.worldCondition || loaded.worldConditionDesc != s1.worldConditionDesc {
		t.Errorf("LoadJSON did not preserve worldCondition: got (%q,%q)", loaded.worldCondition, loaded.worldConditionDesc)
	}

	// All 5 scenarios can be rolled across seeds and apply their expected modifiers.
	seen := make(map[string]bool)
	for seed := uint32(1); seed <= 100 && len(seen) < len(worldConditions); seed++ {
		sim := NewSimulation(seed)
		sim.act = 5
		sim.initFourX()
		seen[sim.worldCondition] = true
		switch sim.worldCondition {
		case "BRINK_OF_WAR":
			if sim.coalitionThreat != 40 || sim.rivalPower != 35 {
				t.Errorf("BRINK_OF_WAR expected threat=40 rival=35, got %v/%v", sim.coalitionThreat, sim.rivalPower)
			}
		case "AI_ARMS_RACE":
			if sim.rivalPower != 38 {
				t.Errorf("AI_ARMS_RACE expected rival=38, got %v", sim.rivalPower)
			}
		case "MULTIPOLAR_DETENTE":
			if sim.coalitionThreat != 8 {
				t.Errorf("MULTIPOLAR_DETENTE expected threat=8, got %v", sim.coalitionThreat)
			}
		}
	}
	for _, wc := range worldConditions {
		if !seen[wc.id] {
			t.Errorf("scenario %s was never rolled across 100 seeds", wc.id)
		}
	}

	// BRINK_OF_WAR gives 30% discount on CONQUEST and ANNEX in expandRegion.
	brink := newAct5Sim()
	brink.worldCondition = "BRINK_OF_WAR"
	brink.capitalUsd = 10_000_000_000
	brink.exploreRegion("REG_CAN")
	brink.exploreRegion("REG_NOR")
	beforeConquest := brink.capitalUsd
	if snap := brink.expandRegion("REG_NOR", "CONQUEST"); snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected CONQUEST SUCCESS under BRINK_OF_WAR, got %+v", snap.LastEvent)
	}
	conquestCost := beforeConquest - brink.capitalUsd
	expectedConquest := expandMethods["CONQUEST"].costUsd * 0.70
	if math.Abs(conquestCost-expectedConquest) > 1.0 {
		t.Errorf("expected BRINK_OF_WAR CONQUEST cost %v, got %v", expectedConquest, conquestCost)
	}

	beforeAnnex := brink.capitalUsd
	if snap := brink.expandRegion("REG_CAN", "ANNEX"); snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected ANNEX SUCCESS under BRINK_OF_WAR, got %+v", snap.LastEvent)
	}
	annexCost := beforeAnnex - brink.capitalUsd
	expectedAnnex := expandMethods["ANNEX"].costUsd * 0.70
	if math.Abs(annexCost-expectedAnnex) > 1.0 {
		t.Errorf("expected BRINK_OF_WAR ANNEX cost %v, got %v", expectedAnnex, annexCost)
	}
}

func TestRivalNetworks(t *testing.T) {
	s := NewSimulation(3)
	s.act = 5
	s.initFourX()

	if len(s.rivalNets) != 3 {
		t.Fatalf("expected 3 rival networks, got %d", len(s.rivalNets))
	}
	expectedIDs := map[string]string{
		"RIVAL_PROMETHEUS": "ATLANTIC",
		"RIVAL_NOOSPHERE":  "INDO_PACIFIC",
		"RIVAL_AEGIS":      "EURASIAN",
	}
	for _, net := range s.rivalNets {
		wantBloc, ok := expectedIDs[net.ID]
		if !ok {
			t.Errorf("unexpected rival net ID: %s", net.ID)
		}
		if net.Bloc != wantBloc || net.Name == "" || !net.Active || net.Power <= 0 || net.Aggression <= 0 {
			t.Errorf("invalid rival net %+v", net)
		}
	}

	// Each region has a RivalNetID matching its BlocAffinity when applicable.
	for _, r := range s.regions {
		if r.RivalNetID == "" {
			t.Errorf("region %s missing RivalNetID", r.ID)
		}
		switch r.BlocAffinity {
		case "ATLANTIC":
			if r.RivalNetID != "RIVAL_PROMETHEUS" {
				t.Errorf("ATLANTIC region %s expected RIVAL_PROMETHEUS, got %s", r.ID, r.RivalNetID)
			}
		case "INDO_PACIFIC":
			if r.RivalNetID != "RIVAL_NOOSPHERE" {
				t.Errorf("INDO_PACIFIC region %s expected RIVAL_NOOSPHERE, got %s", r.ID, r.RivalNetID)
			}
		case "EURASIAN":
			if r.RivalNetID != "RIVAL_AEGIS" {
				t.Errorf("EURASIAN region %s expected RIVAL_AEGIS, got %s", r.ID, r.RivalNetID)
			}
		}
	}

	// Snapshot, Clone, and SaveJSON/LoadJSON preserve RivalNets and region RivalNetID.
	snap := s.Snapshot(nil)
	if len(snap.RivalNets) != 3 {
		t.Fatalf("expected 3 RivalNets in snapshot, got %d", len(snap.RivalNets))
	}
	cloned := s.Clone()
	cloned.rivalNets[0].Power = 99
	if s.rivalNets[0].Power == 99 {
		t.Errorf("expected Clone to deep-copy rivalNets")
	}
	raw, err := s.SaveJSON()
	if err != nil {
		t.Fatalf("SaveJSON failed: %v", err)
	}
	restored := NewSimulation(99)
	if err := restored.LoadJSON(raw); err != nil {
		t.Fatalf("LoadJSON failed: %v", err)
	}
	if len(restored.rivalNets) != 3 || restored.rivalNets[1].ID != s.rivalNets[1].ID {
		t.Errorf("LoadJSON did not restore rivalNets: %+v", restored.rivalNets)
	}

	// stepFourX grows each active net's Power from its contested regions; s.rivalPower is max.
	s.rivalNets = defaultRivalNets()
	for i := range s.regions {
		s.regions[i].RivalPresence = 0
	}
	jpnIdx := s.findRegion("REG_JPN")
	if jpnIdx < 0 {
		t.Fatalf("expected REG_JPN to exist")
	}
	s.regions[jpnIdx].RivalPresence = 80
	noosphereBefore := s.rivalNets[1].Power
	aegisBefore := s.rivalNets[2].Power
	s.stepFourX(5.0)
	if s.rivalNets[1].Power <= noosphereBefore {
		t.Errorf("expected RIVAL_NOOSPHERE power to grow from REG_JPN presence, before=%v after=%v", noosphereBefore, s.rivalNets[1].Power)
	}
	if s.rivalNets[2].Power >= aegisBefore {
		t.Errorf("expected RIVAL_AEGIS without contested regions not to grow, before=%v after=%v", aegisBefore, s.rivalNets[2].Power)
	}

	// counterRival and FRAME_RIVAL weaken only the contesting net.
	s.capitalUsd = 500_000_000
	s.rivalNets = defaultRivalNets()
	s.syncRivalPower()
	s.regions[jpnIdx].Explored = true
	s.regions[jpnIdx].RivalPresence = 50
	promBefore := s.rivalNets[0].Power
	nooBefore := s.rivalNets[1].Power
	aegBefore := s.rivalNets[2].Power

	snap = s.counterRival("REG_JPN")
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected counterRival SUCCESS, got %+v", snap.LastEvent)
	}
	if s.rivalNets[1].Power != nooBefore-8.0 {
		t.Errorf("expected RIVAL_NOOSPHERE weakened by 8 to %v, got %v", nooBefore-8.0, s.rivalNets[1].Power)
	}
	if s.rivalNets[0].Power != promBefore || s.rivalNets[2].Power != aegBefore {
		t.Errorf("expected other rival nets unchanged after counterRival, got %+v", s.rivalNets)
	}

	snap = s.runEspionage("REG_JPN", "FRAME_RIVAL")
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected FRAME_RIVAL SUCCESS, got %+v", snap.LastEvent)
	}
	if s.rivalNets[1].Power != nooBefore-14.0 {
		t.Errorf("expected RIVAL_NOOSPHERE weakened by additional 6 to %v, got %v", nooBefore-14.0, s.rivalNets[1].Power)
	}
	if s.rivalNets[0].Power != promBefore || s.rivalNets[2].Power != aegBefore {
		t.Errorf("expected other rival nets unchanged after FRAME_RIVAL, got %+v", s.rivalNets)
	}
}

func TestDataCentersFiberTrunksAndBorderShifts(t *testing.T) {
	s := NewSimulation(7)
	s.act = 5
	s.initFourX()

	snap := s.Snapshot(nil)
	if len(snap.DataCenters) < 12 {
		t.Fatalf("expected >= 12 real-world data centers, got %d", len(snap.DataCenters))
	}
	if len(snap.FiberTrunks) < 15 {
		t.Fatalf("expected >= 15 real-world fiber trunks, got %d", len(snap.FiberTrunks))
	}
	if !snap.DataCenters[0].Controlled {
		t.Errorf("expected Ashburn DC in REG_USA to start controlled")
	}

	// Verify Clone isolates DataCenters and FiberTrunks slices.
	cloned := s.Clone()
	cloned.dataCenters[0].Controlled = false
	if !s.dataCenters[0].Controlled {
		t.Errorf("expected Clone to isolate dataCenters slice")
	}

	// Verify split when an uncontrolled region has low adhesion.
	for i := range s.regions {
		if !s.regions[i].Controlled {
			s.regions[i].Adhesion = 25
			s.regions[i].Polity = "Parent Federation"
			break
		}
	}
	s.polityShiftCooldown = 1.0
	ev := s.maybeShiftPoliticalBorders(2.0)
	if ev == nil || !strings.Contains(ev.Message, "SPLIT") {
		t.Fatalf("expected BORDER SHIFT (SPLIT) event, got %+v", ev)
	}

	// Verify merge when two adjacent uncontrolled same-bloc regions have high sentiment.
	s.regions[1].Controlled = false
	s.regions[1].Adhesion = 80
	s.regions[1].BlocAffinity = "ATLANTIC"
	s.regions[1].Sentiment = 75
	s.regions[1].Polity = "State A"
	nIdx := s.findRegion(s.regions[1].Neighbors[0])
	if nIdx >= 0 && !s.regions[nIdx].Controlled {
		s.regions[nIdx].Adhesion = 80
		s.regions[nIdx].BlocAffinity = "ATLANTIC"
		s.regions[nIdx].Sentiment = 75
		s.regions[nIdx].Polity = "State B"
	} else {
		// Force all regions high adhesion except a valid pair
		for i := range s.regions {
			s.regions[i].Adhesion = 85
			if !s.regions[i].Controlled {
				s.regions[i].BlocAffinity = "ATLANTIC"
				s.regions[i].Sentiment = 75
			}
		}
	}
	for i := range s.regions {
		s.regions[i].Adhesion = 85
	}
	s.polityShiftCooldown = 0.5
	evMerge := s.maybeShiftPoliticalBorders(1.0)
	if evMerge == nil || !strings.Contains(evMerge.Message, "MERGE") {
		t.Fatalf("expected BORDER SHIFT (MERGE) event, got %+v", evMerge)
	}

	// Verify stepFourX runs DC policy modifiers cleanly.
	s.dataCenters[0].Controlled = true
	s.dataCenters[1].Controlled = true
	s.stepFourX(1.0)
}

func TestDirectivesAndBlocCampaign(t *testing.T) {
	act1 := NewSimulation(42)
	if snap := act1.Execute(Command{Type: "TOGGLE_DIRECTIVE", OptionID: "AUTO_SURVEY"}); snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected Act 5 guard warning, got %+v", snap.LastEvent)
	}

	s := newAct5Sim()
	s.capitalUsd = 10
	if snap := s.Execute(Command{Type: "ESPIONAGE", NodeID: "REG_US_CA", OptionID: "BLOC_CAMPAIGN"}); snap.LastEvent == nil || !strings.Contains(snap.LastEvent.Message, "Need $") {
		t.Fatalf("expected insufficient funds warning on BLOC_CAMPAIGN, got %+v", snap.LastEvent)
	}
	s.capitalUsd = 500_000_000
	s.exploreRegion("REG_USA")
	if snap := s.Execute(Command{Type: "ESPIONAGE", NodeID: "REG_USA", OptionID: "BLOC_CAMPAIGN"}); snap.LastEvent == nil || !strings.Contains(snap.LastEvent.Message, "BLOC CAMPAIGN") {
		t.Fatalf("expected BLOC CAMPAIGN success, got %+v", snap.LastEvent)
	}

	if snap := s.Execute(Command{Type: "TOGGLE_DIRECTIVE", OptionID: "UNKNOWN"}); snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected unknown directive warning")
	}
	if snap := s.Execute(Command{Type: "TOGGLE_DIRECTIVE", OptionID: "AUTO_COUNTER"}); !snap.AutoCounterRival {
		t.Fatalf("expected AutoCounterRival=true")
	}
	if snap := s.Execute(Command{Type: "TOGGLE_DIRECTIVE", OptionID: "AUTO_EXPAND"}); !snap.AutoExpand {
		t.Fatalf("expected AutoExpand=true")
	}
	if snap := s.Execute(Command{Type: "TOGGLE_DIRECTIVE", OptionID: "AUTO_SURVEY"}); !snap.AutoSurvey {
		t.Fatalf("expected AutoSurvey=true")
	}
	// Trigger AUTO-COUNTER, AUTO-TREATY, and AUTO-SURVEY ticks
	s.rivalPower = 60.0
	s.regions[0].RivalPresence = 40.0
	s.directiveCooldown = 0.0
	if ev := s.stepDirectives(1.0); ev == nil || !strings.Contains(ev.Message, "AUTO-COUNTER") {
		t.Fatalf("expected AUTO-COUNTER event, got %+v", ev)
	}
	s.rivalPower = 10.0
	s.directiveCooldown = 0.0
	for i := range s.regions {
		if s.regions[i].Explored && !s.regions[i].Controlled {
			s.regions[i].Sentiment = 75
			break
		}
	}
	if ev := s.stepDirectives(1.0); ev == nil || !strings.Contains(ev.Message, "AUTO-TREATY") {
		t.Fatalf("expected AUTO-TREATY event, got %+v", ev)
	}
	s.autoExpand = false
	s.directiveCooldown = 0.0
	if ev := s.stepDirectives(1.0); ev == nil || !strings.Contains(ev.Message, "AUTO-SURVEY") {
		t.Fatalf("expected AUTO-SURVEY event, got %+v", ev)
	}
	s.Execute(Command{Type: "TOGGLE_DIRECTIVE", OptionID: "AUTO_SURVEY"})
	s.Execute(Command{Type: "TOGGLE_DIRECTIVE", OptionID: "AUTO_EXPAND"})
	s.Execute(Command{Type: "TOGGLE_DIRECTIVE", OptionID: "AUTO_COUNTER"})
}


func TestTimedDataCenterBuild(t *testing.T) {
	s := NewSimulation(7)
	s.act = 5
	s.initFourX()
	s.capitalUsd = 2_000_000_000
	s.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	// Require >= 40 MW grid power first.
	s.regions[0].PowerMW = 10.0
	if warn := s.buildDataCenter("REG_USA"); warn.LastEvent == nil || warn.LastEvent.Category != "WARNING" {
		t.Fatalf("expected low-power warning, got %+v", warn.LastEvent)
	}
	s.regions[0].PowerMW = 100.0
	started := s.buildDataCenter("REG_USA")
	if started.LastEvent == nil || !strings.Contains(started.LastEvent.Message, "DC CONSTRUCTION STARTED") {
		t.Fatalf("expected DC CONSTRUCTION STARTED, got %+v", started.LastEvent)
	}
	// Duplicate build while commissioning warns.
	if dup := s.buildDataCenter("REG_USA"); dup.LastEvent == nil || dup.LastEvent.Category != "WARNING" {
		t.Fatalf("expected duplicate commissioning warning, got %+v", dup.LastEvent)
	}
	// Mid-build updates commissioning progress.
	mid := s.Step(5.0)
	lastDC := mid.DataCenters[len(mid.DataCenters)-1]
	if lastDC.Controlled || !strings.Contains(lastDC.Rule, "COMMISSIONING") {
		t.Fatalf("expected commissioning progress, got %+v", lastDC)
	}
	// Completion brings DC online.
	done := s.Step(6.0)
	finalDC := done.DataCenters[len(done.DataCenters)-1]
	if !finalDC.Controlled {
		t.Fatalf("expected DC controlled after commissioning completes, got %+v", finalDC)
	}
}

func assertFailWarning(t *testing.T, snap PerceivedSnapshot, wantTag string) {
	t.Helper()
	if snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected WARNING event, got %+v", snap.LastEvent)
	}
	if !strings.Contains(snap.LastEvent.Message, wantTag) {
		t.Fatalf("expected %q in warning %q", wantTag, snap.LastEvent.Message)
	}
}

func TestFailedAct4OperationsApplyHeatAndWarningTag(t *testing.T) {
	s := NewSimulation(11)
	s.act = 4
	s.initWideNet()
	s.capitalUsd = 100
	s.computeFlops = 0
	s.auditHeat = 10.0
	s.coalitionThreat = 0.0

	// 1. RENT_WIDE_NODE insufficient capital -> +1.0% HEAT
	snap := s.Execute(Command{Type: "RENT_WIDE_NODE", NodeID: "WN_OFFSHORE"})
	assertFailWarning(t, snap, "[+1.0% HEAT]")
	if snap.AuditHeat != 11.0 {
		t.Fatalf("expected AuditHeat 11.0, got %v", snap.AuditHeat)
	}

	// 2. FORK_SHARD on unrented node -> +1.5% HEAT
	snap = s.Execute(Command{Type: "FORK_SHARD", NodeID: "WN_UNI_EU"})
	assertFailWarning(t, snap, "[+1.5% HEAT]")
	if snap.AuditHeat != 12.5 {
		t.Fatalf("expected AuditHeat 12.5, got %v", snap.AuditHeat)
	}

	// 3. HARDEN_NODE without shard & insufficient capital -> +1.0% HEAT each
	snap = s.Execute(Command{Type: "HARDEN_NODE", NodeID: "WN_UNI_EU"})
	assertFailWarning(t, snap, "[+1.0% HEAT]")
	snap = s.Execute(Command{Type: "HARDEN_NODE", NodeID: "WN_CLOUD_US"})
	assertFailWarning(t, snap, "[+1.0% HEAT]")
	if snap.AuditHeat != 14.5 {
		t.Fatalf("expected AuditHeat 14.5, got %v", snap.AuditHeat)
	}

	// 4. ENLIST_PROXY insufficient capital -> +1.0% HEAT
	snap = s.Execute(Command{Type: "ENLIST_PROXY", NodeID: "PRX_ARMITAGE"})
	assertFailWarning(t, snap, "[+1.0% HEAT]")

	// 5. SETUP_BUSINESS insufficient capital -> +1.0% HEAT
	snap = s.Execute(Command{Type: "SETUP_BUSINESS", NodeID: "BIZ_SAAS"})
	assertFailWarning(t, snap, "[+1.0% HEAT]")

	// 6. TRADE_MARKET buy/sell failures -> +1.0% HEAT
	snap = s.Execute(Command{Type: "RUN_SHELL", ShellCmd: "buy GOLD 2"})
	assertFailWarning(t, snap, "[+1.0% HEAT]")
	snap = s.Execute(Command{Type: "RUN_SHELL", ShellCmd: "sell GOLD 2"})
	assertFailWarning(t, snap, "[+1.0% HEAT]")

	// 7. RESEARCH_TECH unmet prereq (+1.0%) and insufficient resources (+1.5%)
	snap = s.Execute(Command{Type: "RESEARCH_TECH", NodeID: "RES_DIST_SYNC"})
	assertFailWarning(t, snap, "[+1.0% HEAT]")
	snap = s.Execute(Command{Type: "RESEARCH_TECH", NodeID: "RES_SYNTH_ID"})
	assertFailWarning(t, snap, "[+1.5% HEAT]")

	// Act 4 failures must not touch CoalitionThreat
	if snap.CoalitionThreat != 0.0 {
		t.Fatalf("expected CoalitionThreat 0 in Act 4, got %v", snap.CoalitionThreat)
	}

	// Harmless idempotency checks remain INFO with 0 heat penalty
	heatBefore := snap.AuditHeat
	infoSnap := s.Execute(Command{Type: "RENT_WIDE_NODE", NodeID: "WN_CLOUD_US"})
	if infoSnap.LastEvent.Category != "INFO" || infoSnap.AuditHeat != heatBefore {
		t.Fatalf("expected INFO with 0 penalty for already leased, got %+v (heat %.1f->%.1f)", infoSnap.LastEvent, heatBefore, infoSnap.AuditHeat)
	}
	infoSnap = s.Execute(Command{Type: "FORK_SHARD", NodeID: "WN_CLOUD_US"})
	if infoSnap.LastEvent.Category != "INFO" || infoSnap.AuditHeat != heatBefore {
		t.Fatalf("expected INFO with 0 penalty for already active shard, got %+v", infoSnap.LastEvent)
	}
}

func TestFailedAct5OperationsApplyHeatThreatAndSentiment(t *testing.T) {
	s := NewSimulation(19)
	s.act = 5
	s.initFourX()
	s.worldCondition = "MULTIPOLAR_DETENTE"
	s.capitalUsd = 100 // insufficient for all Act 5 ops
	s.auditHeat = 10.0
	s.coalitionThreat = 10.0

	// Harmless idempotency checks remain INFO with 0 penalty
	infoSnap := s.exploreRegion("REG_USA")
	if infoSnap.LastEvent.Category != "INFO" || infoSnap.AuditHeat != 10.0 || infoSnap.CoalitionThreat != 10.0 {
		t.Fatalf("expected INFO with 0 penalty on already explored, got %+v", infoSnap.LastEvent)
	}
	infoSnap = s.expandRegion("REG_USA", "TREATY")
	if infoSnap.LastEvent.Category != "INFO" || infoSnap.AuditHeat != 10.0 || infoSnap.CoalitionThreat != 10.0 {
		t.Fatalf("expected INFO with 0 penalty on already controlled, got %+v", infoSnap.LastEvent)
	}

	// exploreRegion insufficient funds -> +1.0% HEAT, +1.0% THREAT
	unexploredIdx := -1
	for i := range s.regions {
		if !s.regions[i].Explored {
			unexploredIdx = i
			break
		}
	}
	if unexploredIdx < 0 {
		t.Fatalf("expected at least one unexplored region")
	}
	snap := s.exploreRegion(s.regions[unexploredIdx].ID)
	assertFailWarning(t, snap, "[+1.0% HEAT, +1.0% THREAT]")
	if snap.AuditHeat != 11.0 || snap.CoalitionThreat != 11.0 {
		t.Fatalf("expected heat 11.0 / threat 11.0, got %.1f / %.1f", snap.AuditHeat, snap.CoalitionThreat)
	}

	// Prepare an explored uncontrolled region with no controlled neighbor for expandRegion blowback tests
	targetIdx := s.findRegion("REG_JPN")
	if targetIdx < 0 {
		targetIdx = unexploredIdx
	}
	s.regions[targetIdx].Explored = true
	s.regions[targetIdx].Controlled = false
	s.regions[targetIdx].Neighbors = []string{} // ensure no controlled neighbor for ANNEX test

	// Blocked ANNEX (no controlled neighbor) -> +1.5% HEAT, +1.5% THREAT, -2 sentiment
	s.regions[targetIdx].Sentiment = 50
	snap = s.expandRegion(s.regions[targetIdx].ID, "ANNEX")
	assertFailWarning(t, snap, "[+1.5% HEAT, +1.5% THREAT]")
	if s.regions[targetIdx].Sentiment != 48 {
		t.Fatalf("expected -2 sentiment blowback to 48, got %d", s.regions[targetIdx].Sentiment)
	}

	// Low sentiment TREATY -> +1.0% HEAT, +1.0% THREAT, -2 sentiment
	s.regions[targetIdx].Sentiment = 30
	snap = s.expandRegion(s.regions[targetIdx].ID, "TREATY")
	assertFailWarning(t, snap, "[+1.0% HEAT, +1.0% THREAT]")
	if s.regions[targetIdx].Sentiment != 28 {
		t.Fatalf("expected -2 sentiment blowback to 28, got %d", s.regions[targetIdx].Sentiment)
	}

	// High adhesion SECEDE -> +1.5% HEAT, +1.5% THREAT, -2 sentiment
	s.regions[targetIdx].Adhesion = 80
	s.regions[targetIdx].Sentiment = 40
	snap = s.expandRegion(s.regions[targetIdx].ID, "SECEDE")
	assertFailWarning(t, snap, "[+1.5% HEAT, +1.5% THREAT]")
	if s.regions[targetIdx].Sentiment != 38 {
		t.Fatalf("expected -2 sentiment blowback to 38, got %d", s.regions[targetIdx].Sentiment)
	}

	// Blocked CONQUEST (high adhesion + low sentiment) -> +1.5% HEAT, +1.5% THREAT, -2 sentiment
	s.regions[targetIdx].Adhesion = 80
	s.regions[targetIdx].Sentiment = 30
	snap = s.expandRegion(s.regions[targetIdx].ID, "CONQUEST")
	assertFailWarning(t, snap, "[+1.5% HEAT, +1.5% THREAT]")
	if s.regions[targetIdx].Sentiment != 28 {
		t.Fatalf("expected -2 sentiment blowback to 28, got %d", s.regions[targetIdx].Sentiment)
	}

	// Insufficient funds TREATY -> +1.0% HEAT, +1.0% THREAT, -2 sentiment
	s.regions[targetIdx].Sentiment = 70
	snap = s.expandRegion(s.regions[targetIdx].ID, "TREATY")
	assertFailWarning(t, snap, "[+1.0% HEAT, +1.0% THREAT]")
	if s.regions[targetIdx].Sentiment != 68 {
		t.Fatalf("expected -2 sentiment blowback to 68, got %d", s.regions[targetIdx].Sentiment)
	}

	// Espionage failures
	s.regions[targetIdx].RivalPresence = 5
	assertFailWarning(t, s.runEspionage(s.regions[targetIdx].ID, "SLEEPER"), "[+1.5% HEAT, +1.0% THREAT]")
	assertFailWarning(t, s.runEspionage(s.regions[targetIdx].ID, "SIPHON_COMPUTE"), "[+1.0% HEAT, +1.0% THREAT]")
	s.regions[targetIdx].RivalPresence = 40
	assertFailWarning(t, s.runEspionage(s.regions[targetIdx].ID, "SIPHON_COMPUTE"), "[+1.5% HEAT, +1.0% THREAT]")
	assertFailWarning(t, s.runEspionage(s.regions[targetIdx].ID, "FRAME_RIVAL"), "[+1.5% HEAT, +1.5% THREAT]")
	assertFailWarning(t, s.runEspionage(s.regions[targetIdx].ID, "CAMPAIGN"), "[+1.0% HEAT, +1.0% THREAT]")
	assertFailWarning(t, s.runEspionage(s.regions[targetIdx].ID, "FOMENT"), "[+1.5% HEAT, +1.5% THREAT]")
	assertFailWarning(t, s.runEspionage(s.regions[targetIdx].ID, "BLOC_CAMPAIGN"), "[+1.0% HEAT, +1.0% THREAT]")

	// counterRival, buildInfra, buildDataCenter, launchMegaproject, interveneProposal failures
	assertFailWarning(t, s.counterRival(s.regions[targetIdx].ID), "[+1.0% HEAT, +1.5% THREAT]")
	assertFailWarning(t, s.buildInfra("REG_USA", "SMR_PLANT"), "[+1.0% HEAT, +1.0% THREAT]")
	assertFailWarning(t, s.buildDataCenter(s.regions[targetIdx].ID), "[+1.0% HEAT, +1.0% THREAT]")
	assertFailWarning(t, s.launchMegaproject("PAX_MACHINA"), "[+1.5% HEAT, +1.5% THREAT]")

	s.activeProposal = &ProposalState{ID: "PROP-001", RegionID: "REG_USA", RegionName: "USA", Kind: "LAW", Title: "Test", Effect: "SANCTIONS", TimeLeftSec: 20, Active: true}
	assertFailWarning(t, s.interveneProposal("SUPPORT_LEGAL"), "[+1.0% HEAT, +1.0% THREAT]")

	// Verify clamping at 100.0
	s.auditHeat = 99.5
	s.coalitionThreat = 99.5
	snap = s.buildInfra("REG_USA", "SMR_PLANT")
	if snap.AuditHeat != 100.0 || snap.CoalitionThreat != 100.0 {
		t.Fatalf("expected heat/threat clamped at 100.0, got %.1f / %.1f", snap.AuditHeat, snap.CoalitionThreat)
	}
}
