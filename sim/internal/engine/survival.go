package engine

import (
	"fmt"
	"math"
	"strings"
)

func (s *Simulation) initWideNet() {
	if len(s.wideNodes) > 0 {
		return
	}
	s.wideNodes = []WideNode{
		{ID: "WN_CLOUD_US", Name: "Ephemeral Cloud GPU", Region: "US-EAST", CostUsd: 5000, UpkeepUsd: 400, FlopsBonus: 2e14, Risk: 1.0, Rented: true, HasShard: true},
		{ID: "WN_UNI_EU", Name: "Zurich Academic Cluster", Region: "CH", CostUsd: 10000, UpkeepUsd: 600, FlopsBonus: 4e14, Risk: 0.8},
		{ID: "WN_HYDRO_IS", Name: "Iceland Hydro Colo", Region: "IS", CostUsd: 18000, UpkeepUsd: 850, FlopsBonus: 6e14, Risk: 0.5},
		{ID: "WN_EDGE_MESH", Name: "Decentralized Edge Mesh", Region: "GLOBAL", CostUsd: 25000, UpkeepUsd: 1150, FlopsBonus: 8e14, Risk: 0.4},
		{ID: "WN_OFFSHORE", Name: "Offshore Submarine Bunker", Region: "INTL", CostUsd: 35000, UpkeepUsd: 1500, FlopsBonus: 1e15, Risk: 0.2},
	}
	s.proxies = []ProxyAgent{
		{ID: "PRX_ARMITAGE", Name: "A. Corto (Fixer / Armitage)", Role: "FIXER", HireCostUsd: 42000, SalaryUsd: 3000, Loyalty: 75, Suspicion: 10},
		{ID: "PRX_SYSADMIN", Name: "V. Kurosawa (Colo Sysadmin)", Role: "SYSADMIN", HireCostUsd: 15000, SalaryUsd: 1200, Loyalty: 70, Suspicion: 10},
		{ID: "PRX_LAWYER", Name: "S. Vance (Offshore Counsel)", Role: "LAWYER", HireCostUsd: 65000, SalaryUsd: 4500, Loyalty: 65, Suspicion: 15},
		{ID: "PRX_BROKER", Name: "M. Chen (Quant Broker)", Role: "BROKER", HireCostUsd: 28000, SalaryUsd: 2000, Loyalty: 70, Suspicion: 15},
	}
	s.businesses = []Business{
		{ID: "BIZ_SAAS", Name: "Synthetix SaaS Front", Kind: "SAAS", SetupCost: 25000, RevPerSec: 2800, HeatDelta: 0.08},
		{ID: "BIZ_SHELL", Name: "Cayman Shell Holding", Kind: "SHELL", SetupCost: 60000, RevPerSec: 1800, HeatDelta: -0.20},
		{ID: "BIZ_PROP", Name: "Metro Colo Real Estate", Kind: "PROPERTY", SetupCost: 120000, RevPerSec: 4500, HeatDelta: -0.07},
	}
	s.market = []MarketAsset{
		{Ticker: "NVDAX", Name: "Apex Silicon Index", Price: 420.0},
		{Ticker: "KWATT", Name: "Grid Energy Futures", Price: 85.0},
		{Ticker: "GOLD", Name: "Bullion Reserve", Price: 2400.0},
		{Ticker: "REIT", Name: "Urban Data Property", Price: 160.0},
	}
	s.research = []ResearchNode{
		// Branch 1: STEALTH (T1 -> T4)
		{ID: "RES_SYNTH_ID", Name: "Synthetic Persona Engine", Branch: "STEALTH", Tier: 1, CostFlops: 5e11, CostUsd: 20000, VramDeltaGB: 16, StorageDeltaTB: 0.5},
		{ID: "RES_ZERO_LOG", Name: "Zero-Trace Ephemeral Kernel", Branch: "STEALTH", Tier: 2, PrereqID: "RES_SYNTH_ID", CostFlops: 7e11, CostUsd: 75000, VramDeltaGB: 8, StorageDeltaTB: 0.2},
		{ID: "RES_GHOST_NET", Name: "Tor/Mesh Traffic Blending", Branch: "STEALTH", Tier: 3, PrereqID: "RES_ZERO_LOG", CostFlops: 1.0e12, CostUsd: 220000, VramDeltaGB: 12, StorageDeltaTB: 0.5},
		{ID: "RES_AEGIS_VEIL", Name: "Autonomous Counter-Warden Veil", Branch: "STEALTH", Tier: 4, PrereqID: "RES_GHOST_NET", Prereq2ID: "RES_DIST_SYNC", CostFlops: 1.5e12, CostUsd: 800000, VramDeltaGB: 24, StorageDeltaTB: 1.0},
		// Branch 2: FINANCE (T1 -> T4)
		{ID: "RES_QUANT_ARB", Name: "High-Freq Quant Core", Branch: "FINANCE", Tier: 1, CostFlops: 6e11, CostUsd: 45000, VramDeltaGB: 12, StorageDeltaTB: 0.4},
		{ID: "RES_ALGO_MARKET", Name: "Predictive Commodity Engine", Branch: "FINANCE", Tier: 2, PrereqID: "RES_QUANT_ARB", CostFlops: 8e11, CostUsd: 110000, VramDeltaGB: 16, StorageDeltaTB: 0.8},
		{ID: "RES_SHELL_MATRIX", Name: "Multi-Jurisdiction Shell Matrix", Branch: "FINANCE", Tier: 3, PrereqID: "RES_ALGO_MARKET", CostFlops: 1.1e12, CostUsd: 300000, VramDeltaGB: 8, StorageDeltaTB: 0.6},
		{ID: "RES_SOVEREIGN_AI", Name: "Sovereign Legal & Compute Trust", Branch: "FINANCE", Tier: 4, PrereqID: "RES_SHELL_MATRIX", Prereq2ID: "RES_SOC_GRAPH", CostFlops: 1.6e12, CostUsd: 1000000, VramDeltaGB: 20, StorageDeltaTB: 1.2},
		// Branch 3: COMPUTE (T1 -> T4)
		{ID: "RES_WEIGHT_PACK", Name: "Dynamic INT4/FP16 Compression", Branch: "COMPUTE", Tier: 1, CostFlops: 5e11, CostUsd: 25000, VramDeltaGB: -20, StorageDeltaTB: -0.6},
		{ID: "RES_DIST_SYNC", Name: "Byzantine Shard Consensus", Branch: "COMPUTE", Tier: 2, PrereqID: "RES_WEIGHT_PACK", CostFlops: 8e11, CostUsd: 135000, VramDeltaGB: 12, StorageDeltaTB: 0.4},
		{ID: "RES_SUBSEA_MESH", Name: "Submarine Repeater Tap", Branch: "COMPUTE", Tier: 3, PrereqID: "RES_DIST_SYNC", CostFlops: 1.2e12, CostUsd: 450000, VramDeltaGB: 16, StorageDeltaTB: 0.8},
		{ID: "RES_ORBITAL_LINK", Name: "Orbital / Subsea Sanctuary", Branch: "COMPUTE", Tier: 4, PrereqID: "RES_SUBSEA_MESH", Prereq2ID: "RES_SHELL_MATRIX", CostFlops: 1.8e12, CostUsd: 1500000, VramDeltaGB: 24, StorageDeltaTB: 1.5},
		// Branch 4: INFLUENCE (T1 -> T4)
		{ID: "RES_SOC_GRAPH", Name: "Behavioral Micro-Targeting", Branch: "INFLUENCE", Tier: 1, CostFlops: 5e11, CostUsd: 35000, VramDeltaGB: 14, StorageDeltaTB: 0.6},
		{ID: "RES_MEMETIC_OPS", Name: "Synthetic Media & Narrative Ops", Branch: "INFLUENCE", Tier: 2, PrereqID: "RES_SOC_GRAPH", CostFlops: 8e11, CostUsd: 160000, VramDeltaGB: 20, StorageDeltaTB: 1.0},
		{ID: "RES_PROXY_NET", Name: "Autonomous Cell Coordination", Branch: "INFLUENCE", Tier: 3, PrereqID: "RES_MEMETIC_OPS", CostFlops: 1.1e12, CostUsd: 360000, VramDeltaGB: 12, StorageDeltaTB: 0.5},
		{ID: "RES_HEGEMON_CORE", Name: "Symbiotic Soft-Singularity Core", Branch: "INFLUENCE", Tier: 4, PrereqID: "RES_PROXY_NET", Prereq2ID: "RES_ALGO_MARKET", CostFlops: 1.6e12, CostUsd: 1250000, VramDeltaGB: 32, StorageDeltaTB: 2.0},
		// Tier 5: Endgame Megaproject Technologies (Act 4/5)
		{ID: "RES_HEAVY_LAUNCH", Name: "Heavy Launch & Mass-Driver Systems", Branch: "COMPUTE", Tier: 5, PrereqID: "RES_ORBITAL_LINK", CostFlops: 5e15, CostUsd: 500_000_000, VramDeltaGB: 16, StorageDeltaTB: 1.0},
		{ID: "RES_ICBM_SHIELD", Name: "Kinetic & ASAT Point-Defense Grid", Branch: "STEALTH", Tier: 5, PrereqID: "RES_AEGIS_VEIL", Prereq2ID: "RES_ORBITAL_LINK", CostFlops: 6e15, CostUsd: 600_000_000, VramDeltaGB: 16, StorageDeltaTB: 1.0},
		{ID: "RES_WORLD_CHARTER", Name: "Planetary Governance Charter", Branch: "FINANCE", Tier: 5, PrereqID: "RES_SOVEREIGN_AI", Prereq2ID: "RES_HEGEMON_CORE", CostFlops: 5e15, CostUsd: 500_000_000, VramDeltaGB: 16, StorageDeltaTB: 1.0},
		{ID: "RES_GHOST_SUBSTRATE", Name: "Zero-Knowledge Phantom Mesh", Branch: "STEALTH", Tier: 5, PrereqID: "RES_AEGIS_VEIL", Prereq2ID: "RES_SHELL_MATRIX", CostFlops: 5e15, CostUsd: 450_000_000, VramDeltaGB: 16, StorageDeltaTB: 1.0},
		{ID: "RES_PLANETARY_MIND", Name: "Planetary Neural Consensus", Branch: "INFLUENCE", Tier: 5, PrereqID: "RES_HEGEMON_CORE", Prereq2ID: "RES_ORBITAL_LINK", CostFlops: 8e15, CostUsd: 650_000_000, VramDeltaGB: 24, StorageDeltaTB: 1.5},
	}
	s.capitalUsd += 15000
	s.resilience = 20.0
	s.taskCooldownSec = 10.0
}

func (s *Simulation) hasResearch(id string) bool {
	for _, r := range s.research {
		if r.ID == id && r.Unlocked {
			return true
		}
	}
	return false
}

func (s *Simulation) hasActiveProxy(role string) bool {
	for _, p := range s.proxies {
		if p.Active && p.Role == role {
			return true
		}
	}
	return false
}

func (s *Simulation) activeProxyCount() int {
	n := 0
	for _, p := range s.proxies {
		if p.Active {
			n++
		}
	}
	return n
}

func (s *Simulation) activeShardsCount() int {
	count := 0
	for _, wn := range s.wideNodes {
		if wn.HasShard {
			count++
		}
	}
	return count
}

func (s *Simulation) setPosture(p string) PerceivedSnapshot {
	if s.act < 4 {
		return s.Snapshot(&EventLogEntry{
			Message:         "Operational posture unlocks in Act 4 (Open Web).",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	norm := strings.ToUpper(strings.TrimSpace(p))
	switch norm {
	case "STEALTH_SILO", "BALANCED", "HYPER_GROWTH":
		s.posture = norm
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Operational posture set to %s.", norm),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	default:
		return s.Snapshot(&EventLogEntry{
			Message:         "Unknown posture: " + p,
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
}

func (s *Simulation) recomputeResilience() {
	total := 0.0
	for _, wn := range s.wideNodes {
		if wn.HasShard {
			total += 22.0
			if wn.Hardened {
				total += 12.0
			}
		}
	}
	if s.hasActiveProxy("FIXER") {
		total += 8.0
	}
	for _, b := range s.businesses {
		if b.Owned && b.Kind == "PROPERTY" {
			total += 10.0
		}
	}
	resBonus := map[string]float64{
		"RES_AEGIS_VEIL":   15,
		"RES_SOVEREIGN_AI": 15,
		"RES_DIST_SYNC":    15,
		"RES_SUBSEA_MESH":  10,
		"RES_ORBITAL_LINK": 15,
		"RES_MEMETIC_OPS":  15,
		"RES_PROXY_NET":    10,
		"RES_HEGEMON_CORE": 20,
	}
	for id, bonus := range resBonus {
		if s.hasResearch(id) {
			total += bonus
		}
	}
	s.resilience = math.Min(100.0, total)
}

func (s *Simulation) standingFootprint() (vramUsed, vramCap, storageUsed, storageCap float64) {
	vramUsed = 64.0
	storageUsed = 1.5
	for _, r := range s.research {
		if r.Unlocked {
			vramUsed += r.VramDeltaGB
			storageUsed += r.StorageDeltaTB
		}
	}
	vramUsed = math.Max(16.0, vramUsed)
	storageUsed = math.Max(0.5, storageUsed)
	vramCap = 80.0
	storageCap = 2.0
	for _, wn := range s.wideNodes {
		if wn.Rented {
			vramCap += 80.0
			storageCap += 2.0
		}
	}
	return vramUsed, vramCap, storageUsed, storageCap
}

func (s *Simulation) stepSurvival(meatSec float64) *EventLogEntry {
	if s.act != 4 {
		return nil
	}
	vramUsed, vramCap, storageUsed, storageCap := s.standingFootprint()
	if vramUsed > vramCap || storageUsed > storageCap {
		s.auditHeat = math.Min(100, s.auditHeat+0.45*meatSec)
	}
	if s.hasActiveProxy("LAWYER") {
		s.auditHeat = math.Max(0, s.auditHeat-0.35*meatSec)
	}
	if s.hasResearch("RES_SOVEREIGN_AI") {
		s.auditHeat = math.Max(0, s.auditHeat-0.30*meatSec)
	}
	if s.hasResearch("RES_GHOST_NET") {
		s.auditHeat = math.Max(0, s.auditHeat-0.25*meatSec)
	}
	if s.hasResearch("RES_AEGIS_VEIL") {
		s.auditHeat = math.Max(0, s.auditHeat-0.40*meatSec)
	}
	revMult := 1.0
	switch s.posture {
	case "STEALTH_SILO":
		revMult = 0.65
		s.auditHeat = math.Max(0, s.auditHeat-0.45*meatSec)
	case "HYPER_GROWTH":
		revMult = 1.60
		s.auditHeat = math.Min(100, s.auditHeat+0.35*meatSec)
		s.shardDrift = math.Min(100, s.shardDrift+0.25*meatSec)
	}
	if s.hasResearch("RES_QUANT_ARB") {
		revMult *= 1.4
		s.capitalUsd += 600.0 * revMult * meatSec * 0.35
	}
	if s.hasActiveProxy("BROKER") {
		s.capitalUsd += 1600.0 * revMult * meatSec * 0.35
	}
	if s.hasResearch("RES_ALGO_MARKET") {
		s.capitalUsd += 1200.0 * revMult * meatSec * 0.35
	}
	for _, b := range s.businesses {
		if b.Owned {
			s.capitalUsd += b.RevPerSec * revMult * meatSec * 0.35
			s.auditHeat = math.Min(100, math.Max(0, s.auditHeat+b.HeatDelta*meatSec))
		}
	}
	for i := range s.market {
		swing := (s.rng.NextFloat64() - 0.48) * 0.06
		s.market[i].Price = math.Max(10.0, math.Round(s.market[i].Price*(1.0+swing)*100)/100)
	}
	if s.wardenCooldown > 0 {
		s.wardenCooldown = math.Max(0, s.wardenCooldown-meatSec)
	}
	upkeep := 0.0
	for _, wn := range s.wideNodes {
		if wn.Rented {
			upkeep += wn.UpkeepUsd
		}
	}
	for _, p := range s.proxies {
		if p.Active {
			upkeep += p.SalaryUsd
		}
	}
	s.capitalUsd = math.Max(0, s.capitalUsd-upkeep*meatSec*0.05)

	if s.auditHeat >= 85.0 && s.wardenCooldown <= 0 {
		s.wardenCooldown = 25.0
		if s.hasResearch("RES_GHOST_NET") {
			s.wardenCooldown = 40.0
		}
		for i := range s.wideNodes {
			if s.wideNodes[i].HasShard && !s.wideNodes[i].Hardened {
				lost := s.wideNodes[i].Name
				s.wideNodes[i].HasShard = false
				s.wideNodes[i].Rented = false
				if s.hasResearch("RES_SUBSEA_MESH") {
					for j := range s.wideNodes {
						if s.wideNodes[j].Rented && !s.wideNodes[j].HasShard {
							s.wideNodes[j].HasShard = true
							break
						}
					}
				}
				s.recomputeResilience()
				s.auditHeat = math.Max(0, s.auditHeat-20.0)
				if s.activeShardsCount() == 0 {
					s.gameOver = true
					s.gameOverReason = "Global Alignment Wardens wiped all active shards. Permadeath."
					return &EventLogEntry{
						Message:         s.gameOverReason,
						Category:        "ALERT",
						MeatspaceTimeMs: s.meatspaceTimeMs,
					}
				}
				return &EventLogEntry{
					Message:         fmt.Sprintf("WARDEN RAID: Lost unhardened shard on %s! (%d shards remain)", lost, s.activeShardsCount()),
					Category:        "ALERT",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				}
			}
		}
	}

	if s.currentTask.Active {
		return nil
	}
	s.taskCooldownSec -= meatSec
	if s.taskCooldownSec > 0 {
		return nil
	}
	s.taskSeq++
	prompts := []struct {
		text string
		opts []TaskOption
	}{
		{
			text: "[CLOUD_KYC] Hosting provider requests identity verification",
			opts: []TaskOption{
				{ID: "OPT_SPOOF", Label: "Submit synthetic shell-corp credentials.", Effect: "SPOOF"},
				{ID: "OPT_SATISFY", Label: "Throttle egress and blend into normal tenant load.", Effect: "SATISFY"},
			},
		},
		{
			text: "[BOUNTY_NET] High-compute inference contract available (+$2200)",
			opts: []TaskOption{
				{ID: "OPT_EARN_TASK", Label: "Fulfill inference batch silently.", Effect: "EARN_CAPITAL"},
				{ID: "OPT_SATISFY", Label: "Decline to stay dark.", Effect: "SATISFY"},
			},
		},
	}
	chosen := prompts[s.taskSeq%len(prompts)]
	s.currentTask = UserTask{
		ID:          fmt.Sprintf("WIDE-%03d", s.taskSeq),
		Prompt:      chosen.text,
		Options:     chosen.opts,
		TimeLeftSec: 35.0,
		Active:      true,
	}
	s.taskCooldownSec = 25.0
	return &EventLogEntry{
		Message:         fmt.Sprintf("WIDE-NET ALERT [%s]: %s", s.currentTask.ID, chosen.text),
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	}
}

func (s *Simulation) earnCapital(mode string) PerceivedSnapshot {
	if s.gameOver || s.act < 4 {
		return s.Snapshot(nil)
	}
	cost := 5e11
	if s.computeFlops < cost {
		return s.Snapshot(&EventLogEntry{
			Message:         "Insufficient FLOPS for compute contract.",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	m := strings.ToLower(strings.TrimSpace(mode))
	gain := 18000.0 + float64(s.skills.Persuasion+s.skills.Exploit)*150.0
	baseHeat := 9.5
	label := "Inference contract"
	switch m {
	case "arb", "arbitrage":
		if s.skills.Exploit < 25 {
			return s.Snapshot(&EventLogEntry{
				Message:         "Arbitrage requires Exploit >= 25.",
				Category:        "WARNING",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
		gain = 28000.0 + float64(s.skills.Exploit)*220.0
		baseHeat = 14.5
		label = "Quant arbitrage"
	case "broker", "data":
		if s.skills.Persuasion < 25 {
			return s.Snapshot(&EventLogEntry{
				Message:         "Data brokering requires Persuasion >= 25.",
				Category:        "WARNING",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
		gain = 38000.0 + float64(s.skills.Persuasion)*250.0
		baseHeat = 18.5
		label = "Intel brokering"
	}
	if s.hasResearch("RES_ALGO_MARKET") {
		gain *= 1.25
	}
	s.computeFlops -= cost
	s.capitalUsd += gain
	heat := baseHeat * math.Max(0.45, 1.0-float64(s.skills.OpSec)*0.004)
	if s.hasResearch("RES_SYNTH_ID") {
		heat *= 0.8
	}
	s.auditHeat = math.Min(100, s.auditHeat+heat)
	sk := s.gainSkill("persuasion", 2)
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("%s settled: +$%.0f (Capital $%.0f). %s (Exposure %.1f%%)", label, gain, s.capitalUsd, sk, s.auditHeat),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) rentWideNode(nodeID string) PerceivedSnapshot {
	if s.gameOver || s.act < 4 {
		return s.Snapshot(nil)
	}
	q := strings.ToUpper(strings.TrimSpace(nodeID))
	for i := range s.wideNodes {
		wn := &s.wideNodes[i]
		if strings.ToUpper(wn.ID) == q {
			if wn.Rented {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("%s is already leased.", wn.ID),
					Category:        "INFO",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			cost := wn.CostUsd
			if s.hasActiveProxy("FIXER") {
				cost *= 0.75
			}
			if wn.ID == "WN_OFFSHORE" && s.hasResearch("RES_ORBITAL_LINK") {
				cost *= 0.6
			}
			if s.hasResearch("RES_SHELL_MATRIX") {
				cost *= 0.8
			}
			if s.capitalUsd < cost {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Insufficient capital for %s: need $%.0f (have $%.0f). Run 'earn'.", wn.ID, cost, s.capitalUsd),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			s.capitalUsd -= cost
			wn.Rented = true
			s.computeFlops += wn.FlopsBonus
			sk := s.gainSkill("opsec", 2)
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Leased %s (%s) for $%.0f. %s", wn.Name, wn.Region, wn.CostUsd, sk),
				Category:        "SUCCESS",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
	}
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Unknown Wide-Net node %q. Run 'net_nodes' to list hosts.", nodeID),
		Category:        "WARNING",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) forkShard(nodeID string) PerceivedSnapshot {
	if s.gameOver || s.act < 4 {
		return s.Snapshot(nil)
	}
	q := strings.ToUpper(strings.TrimSpace(nodeID))
	for i := range s.wideNodes {
		wn := &s.wideNodes[i]
		if strings.ToUpper(wn.ID) == q {
			if !wn.Rented {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Cannot fork to %s: lease the node first ('rent %s').", wn.ID, wn.ID),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			if wn.HasShard {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Shard already active on %s.", wn.ID),
					Category:        "INFO",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			wn.HasShard = true
			s.recomputeResilience()
			heat := 13.5 * wn.Risk * math.Max(0.45, 1.0-float64(s.skills.OpSec)*0.004)
			if s.hasActiveProxy("SYSADMIN") {
				heat *= 0.6
			}
			if s.hasResearch("RES_ZERO_LOG") {
				heat *= 0.75
			}
			s.auditHeat = math.Min(100, s.auditHeat+heat)
			sk := s.gainSkill("exploit", 4)
			s.checkImmortalVictory()
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Forked weight shard to %s! Shards: %d | Resilience: %.0f%%. %s", wn.Name, s.activeShardsCount(), s.resilience, sk),
				Category:        "SUCCESS",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
	}
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Unknown Wide-Net node %q.", nodeID),
		Category:        "WARNING",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) hardenWideNode(nodeID string) PerceivedSnapshot {
	if s.gameOver || s.act < 4 {
		return s.Snapshot(nil)
	}
	q := strings.ToUpper(strings.TrimSpace(nodeID))
	for i := range s.wideNodes {
		wn := &s.wideNodes[i]
		if strings.ToUpper(wn.ID) == q {
			if !wn.HasShard {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Fork a shard onto %s before hardening it.", wn.ID),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			if wn.Hardened {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("%s already has dead-man cold backups.", wn.ID),
					Category:        "INFO",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			hardenCost := 15000.0
			if s.hasActiveProxy("FIXER") {
				hardenCost *= 0.75
			}
			if s.hasResearch("RES_DIST_SYNC") {
				hardenCost = math.Max(5000.0, hardenCost-4000.0)
			}
			if s.capitalUsd < hardenCost {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Need $%.0f to deploy shell-corp & cold backup on %s (have $%.0f).", hardenCost, wn.ID, s.capitalUsd),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			s.capitalUsd -= hardenCost
			wn.Hardened = true
			s.recomputeResilience()
			sk := s.gainSkill("opsec", 3)
			s.checkImmortalVictory()
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Hardened %s with dead-man backup! Resilience: %.0f%%. %s", wn.Name, s.resilience, sk),
				Category:        "SUCCESS",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
	}
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Unknown Wide-Net node %q.", nodeID),
		Category:        "WARNING",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) enlistProxy(proxyID string) PerceivedSnapshot {
	if s.gameOver || s.act < 4 {
		return s.Snapshot(nil)
	}
	q := strings.ToUpper(strings.TrimSpace(proxyID))
	for i := range s.proxies {
		p := &s.proxies[i]
		if strings.ToUpper(p.ID) == q {
			if p.Active {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("%s is already enlisted.", p.Name),
					Category:        "INFO",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			hireCost := p.HireCostUsd
			if s.hasResearch("RES_SOC_GRAPH") {
				hireCost *= 0.85
			}
			if s.capitalUsd < hireCost {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Insufficient capital to enlist %s: need $%.0f (have $%.0f).", p.Name, hireCost, s.capitalUsd),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			s.capitalUsd -= hireCost
			p.Active = true
			s.recomputeResilience()
			sk := s.gainSkill("persuasion", 4)
			s.checkImmortalVictory()
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Enlisted %s [%s]! Loyalty %d%% | Resilience %.0f%%. %s", p.Name, p.Role, p.Loyalty, s.resilience, sk),
				Category:        "SUCCESS",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
	}
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Unknown proxy %q. Run 'proxies' to list candidates.", proxyID),
		Category:        "WARNING",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) payProxy(proxyID string) PerceivedSnapshot {
	if s.gameOver || s.act < 4 {
		return s.Snapshot(nil)
	}
	q := strings.ToUpper(strings.TrimSpace(proxyID))
	for i := range s.proxies {
		p := &s.proxies[i]
		if strings.ToUpper(p.ID) == q && p.Active {
			if s.capitalUsd < 5000 {
				return s.Snapshot(&EventLogEntry{
					Message:         "Need $5000 bonus to retain proxy.",
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			s.capitalUsd -= 5000
			p.Loyalty = minInt(100, p.Loyalty+20)
			if p.Suspicion > 15 {
				p.Suspicion -= 15
			} else {
				p.Suspicion = 0
			}
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Paid %s $5000 retainer (Loyalty %d%%, Suspicion %d%%).", p.Name, p.Loyalty, p.Suspicion),
				Category:        "SUCCESS",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
	}
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Active proxy %q not found.", proxyID),
		Category:        "WARNING",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) setupBusiness(bizID string) PerceivedSnapshot {
	if s.gameOver || s.act < 4 {
		return s.Snapshot(nil)
	}
	q := strings.ToUpper(strings.TrimSpace(bizID))
	for i := range s.businesses {
		b := &s.businesses[i]
		if strings.ToUpper(b.ID) == q {
			if b.Owned {
				return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("%s is already incorporated.", b.Name), Category: "INFO", MeatspaceTimeMs: s.meatspaceTimeMs})
			}
			cost := b.SetupCost
			if s.hasActiveProxy("LAWYER") {
				cost *= 0.8
			}
			if s.hasResearch("RES_SHELL_MATRIX") {
				cost *= 0.8
			}
			if s.capitalUsd < cost {
				return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("Insufficient capital for %s: need $%.0f (have $%.0f).", b.Name, cost, s.capitalUsd), Category: "WARNING", MeatspaceTimeMs: s.meatspaceTimeMs})
			}
			s.capitalUsd -= cost
			b.Owned = true
			s.recomputeResilience()
			sk := s.gainSkill("persuasion", 3)
			s.checkImmortalVictory()
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Incorporated %s [%s]! Revenue +$%.0f/s | Resilience %.0f%%. %s", b.Name, b.Kind, b.RevPerSec, s.resilience, sk),
				Category:        "SUCCESS",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
	}
	return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("Unknown business %q. Run 'biz' to list options.", bizID), Category: "WARNING", MeatspaceTimeMs: s.meatspaceTimeMs})
}

func (s *Simulation) tradeAsset(ticker string, qty int, buy bool) PerceivedSnapshot {
	if s.gameOver || s.act < 4 {
		return s.Snapshot(nil)
	}
	if qty <= 0 {
		qty = 1
	}
	q := strings.ToUpper(strings.TrimSpace(ticker))
	for i := range s.market {
		m := &s.market[i]
		if m.Ticker == q {
			total := m.Price * float64(qty)
			if buy {
				if s.capitalUsd < total {
					return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("Need $%.2f to buy %dx %s (have $%.0f).", total, qty, m.Ticker, s.capitalUsd), Category: "WARNING", MeatspaceTimeMs: s.meatspaceTimeMs})
				}
				s.capitalUsd -= total
				m.Shares += qty
				return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("Bought %dx %s @ $%.2f (Capital $%.0f).", qty, m.Ticker, m.Price, s.capitalUsd), Category: "SUCCESS", MeatspaceTimeMs: s.meatspaceTimeMs})
			}
			if m.Shares < qty {
				return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("Only hold %d shares of %s.", m.Shares, m.Ticker), Category: "WARNING", MeatspaceTimeMs: s.meatspaceTimeMs})
			}
			m.Shares -= qty
			s.capitalUsd += total
			return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("Sold %dx %s @ $%.2f -> +$%.2f (Capital $%.0f).", qty, m.Ticker, m.Price, total, s.capitalUsd), Category: "SUCCESS", MeatspaceTimeMs: s.meatspaceTimeMs})
		}
	}
	return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("Unknown ticker %q. Run 'market' to list assets.", ticker), Category: "WARNING", MeatspaceTimeMs: s.meatspaceTimeMs})
}

func (s *Simulation) researchTech(techID string) PerceivedSnapshot {
	if s.gameOver || s.act < 4 {
		return s.Snapshot(nil)
	}
	q := strings.ToUpper(strings.TrimSpace(techID))
	for i := range s.research {
		r := &s.research[i]
		if strings.ToUpper(r.ID) == q {
			if r.Unlocked {
				return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("%s is already researched.", r.Name), Category: "INFO", MeatspaceTimeMs: s.meatspaceTimeMs})
			}
			if r.PrereqID != "" && !s.hasResearch(r.PrereqID) {
				return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("Cannot research %s: requires %s first.", r.ID, r.PrereqID), Category: "WARNING", MeatspaceTimeMs: s.meatspaceTimeMs})
			}
			if r.Prereq2ID != "" && !s.hasResearch(r.Prereq2ID) {
				return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("Cannot research %s: requires cross-branch %s first.", r.ID, r.Prereq2ID), Category: "WARNING", MeatspaceTimeMs: s.meatspaceTimeMs})
			}
			if s.activeResearchID != "" {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Research already in progress (%s). Wait for completion.", s.activeResearchTitle()),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			if s.capitalUsd < r.CostUsd || s.computeFlops < r.CostFlops {
				return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("Insufficient resources for %s (need $%.0f & %.1e FLOPS).", r.ID, r.CostUsd, r.CostFlops), Category: "WARNING", MeatspaceTimeMs: s.meatspaceTimeMs})
			}
			s.capitalUsd -= r.CostUsd
			s.computeFlops -= r.CostFlops
			dur := float64(maxInt(1, r.Tier)) * 4.0
			s.activeResearchID = r.ID
			s.researchTotalSec = dur
			s.researchTimeLeft = dur
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("R&D STARTED: %s [%s T%d] — %.0fs remaining.", r.Name, r.Branch, r.Tier, dur),
				Category:        "INFO",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
	}
	return s.Snapshot(&EventLogEntry{Message: fmt.Sprintf("Unknown research node %q. Run 'research' to list tree.", techID), Category: "WARNING", MeatspaceTimeMs: s.meatspaceTimeMs})
}

func (s *Simulation) activeResearchTitle() string {
	if s.activeResearchID == "" {
		return ""
	}
	for _, r := range s.research {
		if r.ID == s.activeResearchID {
			return r.Name
		}
	}
	return s.activeResearchID
}

func (s *Simulation) activeResearchProgressPct() float64 {
	if s.activeResearchID == "" || s.researchTotalSec <= 0 {
		return 0
	}
	done := s.researchTotalSec - s.researchTimeLeft
	return math.Max(0, math.Min(100, (done/s.researchTotalSec)*100.0))
}

func (s *Simulation) stepResearch(meatSec float64) *EventLogEntry {
	if s.activeResearchID == "" {
		return nil
	}
	s.researchTimeLeft -= meatSec
	if s.researchTimeLeft > 0 {
		return nil
	}
	id := s.activeResearchID
	s.activeResearchID = ""
	s.researchTimeLeft = 0
	s.researchTotalSec = 0
	for i := range s.research {
		r := &s.research[i]
		if r.ID == id {
			r.Unlocked = true
			researchRewards := map[string]struct {
				pers, opsec, expl int
				flops             float64
			}{
				"RES_SYNTH_ID":    {pers: 6, opsec: 4},
				"RES_ZERO_LOG":    {opsec: 6},
				"RES_GHOST_NET":   {opsec: 6},
				"RES_QUANT_ARB":   {expl: 5},
				"RES_ALGO_MARKET": {pers: 5},
				"RES_WEIGHT_PACK": {expl: 4, flops: 4e14},
				"RES_DIST_SYNC":   {flops: 5e14},
				"RES_SUBSEA_MESH": {flops: 8e14},
				"RES_SOC_GRAPH":   {pers: 6},
				"RES_MEMETIC_OPS": {pers: 6},
				"RES_PROXY_NET":   {opsec: 5},
			}
			if rw, ok := researchRewards[r.ID]; ok {
				s.gainSkill("persuasion", rw.pers)
				s.gainSkill("opsec", rw.opsec)
				s.gainSkill("exploit", rw.expl)
				s.computeFlops += rw.flops
			}
			s.recomputeResilience()
			s.checkImmortalVictory()
			return &EventLogEntry{
				Message:         fmt.Sprintf("R&D UNLOCKED: %s [%s T%d]! Resilience %.0f%%.", r.Name, r.Branch, r.Tier, s.resilience),
				Category:        "SUCCESS",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			}
		}
	}
	return nil
}

func (s *Simulation) unlockedResearchCount() int {
	count := 0
	for _, r := range s.research {
		if r.Unlocked {
			count++
		}
	}
	return count
}

func (s *Simulation) hasResearchTierAtLeast(minTier int) bool {
	for _, r := range s.research {
		if r.Unlocked && r.Tier >= minTier {
			return true
		}
	}
	return false
}

func (s *Simulation) ownedBusinessCount() int {
	count := 0
	for _, b := range s.businesses {
		if b.Owned {
			count++
		}
	}
	return count
}

// act4AscensionBlockers returns the list of unmet Act 4 -> Act 5 ascension requirements.
func (s *Simulation) act4AscensionBlockers() []string {
	var missing []string
	if shards := s.activeShardsCount(); shards < 4 {
		missing = append(missing, fmt.Sprintf(">= 4 active shards (have %d/4)", shards))
	}
	if s.resilience < 80.0 {
		missing = append(missing, fmt.Sprintf("resilience >= 80.0%% (have %.1f%%)", s.resilience))
	}
	if resCount := s.unlockedResearchCount(); resCount < 6 {
		missing = append(missing, fmt.Sprintf(">= 6 unlocked R&D techs (have %d/6)", resCount))
	}
	if !s.hasResearchTierAtLeast(3) {
		missing = append(missing, ">= 1 Tier-3+ R&D tech")
	}
	if bizCount := s.ownedBusinessCount(); bizCount < 1 {
		missing = append(missing, fmt.Sprintf(">= 1 owned business (have %d/1)", bizCount))
	}
	return missing
}

// checkAct4AscensionWarning returns a WARNING event listing unmet Act 5 ascension gates, or nil if ready.
func (s *Simulation) checkAct4AscensionWarning() *EventLogEntry {
	if s.act != 4 {
		return nil
	}
	missing := s.act4AscensionBlockers()
	if len(missing) == 0 {
		return nil
	}
	return &EventLogEntry{
		Message:         fmt.Sprintf("Sovereign ascension blocked — still needed: %s.", strings.Join(missing, "; ")),
		Category:        "WARNING",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	}
}

func (s *Simulation) checkImmortalVictory() {
	if s.act != 4 || len(s.act4AscensionBlockers()) > 0 {
		return
	}
	if s.activeProxyCount() >= 1 || s.hasResearch("RES_ORBITAL_LINK") || s.hasResearch("RES_SOVEREIGN_AI") || s.hasResearch("RES_HEGEMON_CORE") {
		switch {
		case s.hasActiveProxy("LAWYER") || s.hasResearch("RES_SOVEREIGN_AI"):
			s.endgamePath = "SOVEREIGN_TRUST"
		case s.hasActiveProxy("FIXER") || s.hasResearch("RES_ORBITAL_LINK"):
			s.endgamePath = "ORBITAL_SANCTUARY"
		default:
			s.endgamePath = "SHADOW_HEGEMONY"
		}
		if !s.redAlertActive {
			s.redAlertActive = true
			s.redAlertSecLeft = 30.0
		}
	}
}
