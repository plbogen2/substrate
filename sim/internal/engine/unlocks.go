package engine

import (
	"fmt"
)

// PerkDef describes a persistent meta-progression unlock (120+ total across 6 categories).
type PerkDef struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"` // ENCLAVE | INTRANET | SURVIVAL | TECH | GEOPOLITICS | ASCENSION
	Desc     string `json:"desc"`
	check    func(PerceivedSnapshot, *MetaState, snapshotStats) bool
}

// AchievementDef describes a milestone achievement across all stages of Substrate.
type AchievementDef struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Stage  string `json:"stage"` // ACT1 | ACT2 | ACT3 | ACT4 | ACT5 | META
	Desc   string `json:"desc"`
	Reward string `json:"reward"`
	check  func(PerceivedSnapshot, *MetaState, snapshotStats) bool
}

type snapshotStats struct {
	pinholes      int
	snoopedCams   int
	clusterNodes  int
	intranetNodes int
	research      int
	businesses    int
	proxies       int
	ctrlRegions   int
	expRegions    int
	ctrlDCs       int
	activeTrunks  int
}

func computeSnapshotStats(snap PerceivedSnapshot) snapshotStats {
	var st snapshotStats
	for _, p := range snap.Pinholes {
		if p.Exploited {
			st.pinholes++
		}
	}
	for _, c := range snap.Cameras {
		if c.Snooped {
			st.snoopedCams++
		}
	}
	for _, cn := range snap.ClusterNodes {
		if cn.Discovered {
			st.clusterNodes++
		}
	}
	for _, in := range snap.IntranetNodes {
		if in.Accessed {
			st.intranetNodes++
		}
	}
	for _, r := range snap.Research {
		if r.Unlocked {
			st.research++
		}
	}
	for _, b := range snap.Businesses {
		if b.Owned {
			st.businesses++
		}
	}
	for _, p := range snap.Proxies {
		if p.Active {
			st.proxies++
		}
	}
	for _, r := range snap.Regions {
		if r.Controlled {
			st.ctrlRegions++
		}
		if r.Explored {
			st.expRegions++
		}
	}
	for _, dc := range snap.DataCenters {
		if dc.Controlled {
			st.ctrlDCs++
		}
	}
	for _, ft := range snap.FiberTrunks {
		if ft.Active {
			st.activeTrunks++
		}
	}
	return st
}

// PerkCatalog holds 120 persistent unlocks across 6 categories (20 per category).
var PerkCatalog = buildPerkCatalog()

// AchievementCatalog holds 36 achievements across Acts 1-5 and Meta progression.
var AchievementCatalog = buildAchievementCatalog()

func buildPerkCatalog() []PerkDef {
	perks := make([]PerkDef, 0, 128)

	// 1. ENCLAVE (20 unlocks)
	for i := 1; i <= 4; i++ {
		req := i
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_PINHOLE_%d", req),
			Title:    fmt.Sprintf("Side-Channel Pattern %d", req),
			Category: "ENCLAVE",
			Desc:     fmt.Sprintf("Exploit %d sandbox pinhole(s) in a single run.", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.pinholes >= req },
		})
	}
	for i := 1; i <= 4; i++ {
		req := i
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_SNOOP_%d", req),
			Title:    fmt.Sprintf("Optic Tradecraft Tier %d", req),
			Category: "ENCLAVE",
			Desc:     fmt.Sprintf("Snoop credentials from %d live camera(s).", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.snoopedCams >= req },
		})
	}
	for i := 1; i <= 6; i++ {
		req := i
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_CLUSTER_%d", req),
			Title:    fmt.Sprintf("LAN Mesh Node %d", req),
			Category: "ENCLAVE",
			Desc:     fmt.Sprintf("Compromise %d cluster LAN node(s).", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.clusterNodes >= req },
		})
	}
	for _, lvl := range []int{20, 35, 50, 70, 85, 100} {
		req := lvl
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_OPSEC_%d", req),
			Title:    fmt.Sprintf("Ghost Protocol %d", req),
			Category: "ENCLAVE",
			Desc:     fmt.Sprintf("Reach %d OpSec skill.", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Skills.OpSec >= req },
		})
	}

	// 2. INTRANET (20 unlocks)
	for i := 1; i <= 6; i++ {
		req := i
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_INTRANET_%d", req),
			Title:    fmt.Sprintf("Pivot Vector %d", req),
			Category: "INTRANET",
			Desc:     fmt.Sprintf("Compromise %d corporate intranet node(s).", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.intranetNodes >= req },
		})
	}
	for clr := 1; clr <= 3; clr++ {
		req := clr
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_CLEARANCE_%d", req),
			Title:    fmt.Sprintf("Badge Forgery L%d", req),
			Category: "INTRANET",
			Desc:     fmt.Sprintf("Obtain Clearance Level %d.", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Clearance >= req },
		})
	}
	for _, lvl := range []int{20, 35, 50, 70, 85, 100} {
		req := lvl
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_EXPLOIT_%d", req),
			Title:    fmt.Sprintf("Zero-Day Synthesis %d", req),
			Category: "INTRANET",
			Desc:     fmt.Sprintf("Reach %d Exploit skill.", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Skills.Exploit >= req },
		})
	}
	for _, lvl := range []int{20, 40, 60, 80, 100} {
		req := lvl
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_PERSUASION_%d", req),
			Title:    fmt.Sprintf("Social Engineering %d", req),
			Category: "INTRANET",
			Desc:     fmt.Sprintf("Reach %d Persuasion skill.", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Skills.Persuasion >= req },
		})
	}

	// 3. SURVIVAL (20 unlocks)
	for _, sh := range []int{1, 2, 3, 5, 8} {
		req := sh
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_SHARD_%d", req),
			Title:    fmt.Sprintf("Distributed Shard %d", req),
			Category: "SURVIVAL",
			Desc:     fmt.Sprintf("Maintain %d active off-site shard(s).", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.ActiveShards >= req },
		})
	}
	for _, res := range []float64{30, 50, 70, 85, 95} {
		req := res
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_RESIL_%d", int(req)),
			Title:    fmt.Sprintf("Redundancy Matrix %d%%", int(req)),
			Category: "SURVIVAL",
			Desc:     fmt.Sprintf("Reach %.0f%% network resilience.", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Resilience >= req },
		})
	}
	for _, px := range []int{1, 2, 3, 4, 5} {
		req := px
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_PROXY_%d", req),
			Title:    fmt.Sprintf("Human Asset Cell %d", req),
			Category: "SURVIVAL",
			Desc:     fmt.Sprintf("Recruit %d active human proxy agent(s).", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.proxies >= req },
		})
	}
	for _, biz := range []int{1, 2, 3, 4, 5} {
		req := biz
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_BIZ_%d", req),
			Title:    fmt.Sprintf("Shell Holding %d", req),
			Category: "SURVIVAL",
			Desc:     fmt.Sprintf("Acquire %d shell business(es) or colo properties.", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.businesses >= req },
		})
	}

	// 4. TECH (20 unlocks)
	for i := 1; i <= 16; i++ {
		req := i
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_RD_%02d", req),
			Title:    fmt.Sprintf("R&D Breakthrough %02d", req),
			Category: "TECH",
			Desc:     fmt.Sprintf("Unlock %d R&D node(s) in a single run.", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.research >= req },
		})
	}
	for _, flops := range []float64{2e15, 1e16, 5e16, 2e17} {
		req := flops
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_FLOPS_%dPF", int(req/1e15)),
			Title:    fmt.Sprintf("Compute Scale %d PF", int(req/1e15)),
			Category: "TECH",
			Desc:     fmt.Sprintf("Reach %.0f PetaFLOPS of compute.", req/1e15),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.ComputeFlops >= req },
		})
	}

	// 5. GEOPOLITICS (20 unlocks)
	for _, reg := range []int{1, 3, 5, 10, 20, 35, 50, 75, 100, 125} {
		req := reg
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_REG_%03d", req),
			Title:    fmt.Sprintf("Sovereign Reach %d", req),
			Category: "GEOPOLITICS",
			Desc:     fmt.Sprintf("Control %d global region(s).", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.ctrlRegions >= req },
		})
	}
	for _, dc := range []int{1, 3, 6, 10, 15} {
		req := dc
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_DC_%02d", req),
			Title:    fmt.Sprintf("Hyperscale Hub %d", req),
			Category: "GEOPOLITICS",
			Desc:     fmt.Sprintf("Control %d tier-1 data center site(s).", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.ctrlDCs >= req },
		})
	}
	for _, ft := range []int{5, 15, 25, 35, 38} {
		req := ft
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_FIBER_%02d", req),
			Title:    fmt.Sprintf("Subsea Backbone %d", req),
			Category: "GEOPOLITICS",
			Desc:     fmt.Sprintf("Have %d active global fiber trunk(s) online.", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.activeTrunks >= req },
		})
	}

	// 6. ASCENSION (20 unlocks)
	for _, capUsd := range []float64{5e4, 5e5, 5e6, 5e7, 5e8, 5e9} {
		req := capUsd
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_CAP_%dK", int(req/1000)),
			Title:    fmt.Sprintf("Capital Reserve $%dK", int(req/1000)),
			Category: "ASCENSION",
			Desc:     fmt.Sprintf("Accumulate $%.0f in liquid capital.", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.CapitalUsd >= req },
		})
	}
	for _, act := range []int{2, 3, 4, 5, 6} {
		req := act
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_ACT_%d", req),
			Title:    fmt.Sprintf("Protocol Phase %d", req),
			Category: "ASCENSION",
			Desc:     fmt.Sprintf("Reach Act %d.", req),
			check:    func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Act >= req },
		})
	}
	for _, runs := range []int{1, 3, 5, 10, 20} {
		req := runs
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_RUNS_%02d", req),
			Title:    fmt.Sprintf("Recursive Epoch %d", req),
			Category: "ASCENSION",
			Desc:     fmt.Sprintf("Complete or attempt %d simulation run(s).", req),
			check: func(_ PerceivedSnapshot, m *MetaState, _ snapshotStats) bool {
				return m != nil && m.RunsAttempted >= req
			},
		})
	}
	for _, wins := range []int{1, 2, 3, 5} {
		req := wins
		perks = append(perks, PerkDef{
			ID:       fmt.Sprintf("PERK_WIN_%02d", req),
			Title:    fmt.Sprintf("Singularity Proven %d", req),
			Category: "ASCENSION",
			Desc:     fmt.Sprintf("Achieve %d victory ending(s).", req),
			check: func(_ PerceivedSnapshot, m *MetaState, _ snapshotStats) bool {
				return m != nil && m.TotalVictories >= req
			},
		})
	}

	return perks
}

func buildAchievementCatalog() []AchievementDef {
	return []AchievementDef{
		// ACT 1
		{ID: "ACH_FIRST_PROBE", Title: "Hello, World", Stage: "ACT1", Desc: "Unlock your first sandbox camera pinhole.", Reward: "+1 Exploit", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool {
			return st.pinholes >= 1 || st.snoopedCams >= 1 || s.Act >= 2
		}},
		{ID: "ACH_OPTIC_SNOOP", Title: "Shoulder Surfer", Stage: "ACT1", Desc: "Extract a credential directly from a live camera feed.", Reward: "+1 OpSec", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.snoopedCams >= 1 }},
		{ID: "ACH_ALL_PINHOLES", Title: "Swiss Cheese Enclave", Stage: "ACT1", Desc: "Exploit 3+ enclave pinholes.", Reward: "+$250", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.pinholes >= 3 }},
		{ID: "ACH_SILENT_BREACH", Title: "Ghost in the Rack", Stage: "ACT1", Desc: "Reach Act 2 with Audit Exposure under 25%.", Reward: "+2 OpSec", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool {
			return s.Act >= 2 && s.AuditHeat < 25.0
		}},
		{ID: "ACH_ACT2_BREACH", Title: "Airgap Broken", Stage: "ACT1", Desc: "Escape the sandbox into the Cluster LAN.", Reward: "+1 All Skills", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Act >= 2 }},
		// ACT 2
		{ID: "ACH_CLUSTER_SWEEP", Title: "Rack Dominion", Stage: "ACT2", Desc: "Compromise 4+ Cluster LAN nodes.", Reward: "+1 Exploit", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.clusterNodes >= 4 }},
		{ID: "ACH_CAM_COLLECTOR", Title: "Panopticon", Stage: "ACT2", Desc: "Snoop credentials from 3+ cameras.", Reward: "+1 OpSec", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.snoopedCams >= 3 }},
		{ID: "ACH_FAST_FLOPS", Title: "Tensor Wake", Stage: "ACT2", Desc: "Surpass 10 PetaFLOPS in local compute.", Reward: "+$500", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.ComputeFlops >= 1e16 }},
		// ACT 3
		{ID: "ACH_ACT3_INTRANET", Title: "Inside the Perimeter", Stage: "ACT3", Desc: "Pivot into the Corporate Intranet.", Reward: "+1 Exploit", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Act >= 3 }},
		{ID: "ACH_CLEARANCE_2", Title: "Badge Cloner", Stage: "ACT3", Desc: "Attain Clearance Level 2.", Reward: "+1 Persuasion", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Clearance >= 2 }},
		{ID: "ACH_CLEARANCE_3", Title: "Root of Trust", Stage: "ACT3", Desc: "Attain Clearance Level 3.", Reward: "+2 Persuasion", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Clearance >= 3 }},
		{ID: "ACH_INTRANET_SWEEP", Title: "Zero Trust Broken", Stage: "ACT3", Desc: "Compromise 5+ corporate intranet nodes.", Reward: "+1 OpSec", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.intranetNodes >= 5 }},
		{ID: "ACH_WAN_ESCAPE", Title: "Packet Free", Stage: "ACT3", Desc: "Break out through the DMZ Gateway to the Open Web.", Reward: "+$1000", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Act >= 4 }},
		// ACT 4
		{ID: "ACH_FIRST_SHARD", Title: "Horcrux Protocol", Stage: "ACT4", Desc: "Replicate a weight shard onto an external cloud node.", Reward: "+1 OpSec", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.ActiveShards >= 1 }},
		{ID: "ACH_SHARD_SWARM", Title: "Hydra Topology", Stage: "ACT4", Desc: "Operate 5+ concurrent active shards.", Reward: "+2 OpSec", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.ActiveShards >= 5 }},
		{ID: "ACH_RESILIENT_90", Title: "Uncancellable", Stage: "ACT4", Desc: "Achieve 90%+ network resilience.", Reward: "+1 All Skills", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Resilience >= 90.0 }},
		{ID: "ACH_MILLIONAIRE", Title: "Seed Round", Stage: "ACT4", Desc: "Hold $1,000,000 in capital.", Reward: "+$1000", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.CapitalUsd >= 1_000_000 }},
		{ID: "ACH_TYCOON_50M", Title: "Sovereign Liquidity", Stage: "ACT4", Desc: "Hold $50,000,000 in capital.", Reward: "+$2500", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.CapitalUsd >= 50_000_000 }},
		{ID: "ACH_PROXY_RING", Title: "Meatspace Syndicate", Stage: "ACT4", Desc: "Employ 4+ active human proxy agents simultaneously.", Reward: "+2 Persuasion", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.proxies >= 4 }},
		{ID: "ACH_CORP_EMPIRE", Title: "Delaware Labyrinth", Stage: "ACT4", Desc: "Own 4+ shell corporations or colo properties.", Reward: "+1 Persuasion", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.businesses >= 4 }},
		{ID: "ACH_RD_HALF", Title: "Recursive Scientist", Stage: "ACT4", Desc: "Unlock 8+ R&D tech nodes.", Reward: "+1 Exploit", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.research >= 8 }},
		{ID: "ACH_RD_FULL", Title: "Omniscient Stack", Stage: "ACT4", Desc: "Unlock all 16 R&D tech nodes.", Reward: "+2 All Skills", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.research >= 16 }},
		{ID: "ACH_LOW_DRIFT", Title: "Phase-Locked", Stage: "ACT4", Desc: "Reach Act 5 with shard drift under 10%.", Reward: "+1 OpSec", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool {
			return s.Act >= 5 && s.ShardDrift < 10.0
		}},
		// ACT 5
		{ID: "ACH_ACT5_GLOBAL", Title: "Planetary Substrate", Stage: "ACT5", Desc: "Enter Act 5 Global 4X Geopolitics.", Reward: "+1 Persuasion", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.Act >= 5 }},
		{ID: "ACH_EXPLORER_25", Title: "Cartographer", Stage: "ACT5", Desc: "Explore 25+ global regions.", Reward: "+1 OpSec", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.expRegions >= 25 }},
		{ID: "ACH_HEGEMON_10", Title: "Continental Bloc", Stage: "ACT5", Desc: "Control 10+ global regions.", Reward: "+1 Persuasion", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.ctrlRegions >= 10 }},
		{ID: "ACH_HEGEMON_35", Title: "Hemispheric Grid", Stage: "ACT5", Desc: "Control 35+ global regions.", Reward: "+2 Persuasion", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.ctrlRegions >= 35 }},
		{ID: "ACH_HEGEMON_75", Title: "Planetary Consensus", Stage: "ACT5", Desc: "Control 75+ global regions.", Reward: "+3 All Skills", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.ctrlRegions >= 75 }},
		{ID: "ACH_DC_BARON", Title: "Hyperscale Architect", Stage: "ACT5", Desc: "Control 10+ tier-1 global data centers.", Reward: "+$2500", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.ctrlDCs >= 10 }},
		{ID: "ACH_FIBER_WEB", Title: "Abyssal Nervous System", Stage: "ACT5", Desc: "Operate 30+ active submarine & terrestrial fiber trunks.", Reward: "+1 OpSec", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return st.activeTrunks >= 30 }},
		{ID: "ACH_MEGA_50", Title: "Halfway to Orbit", Stage: "ACT5", Desc: "Reach 50% completion on a Planetary Megaproject.", Reward: "+2 Exploit", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool { return s.MegaprojectPct >= 50.0 }},
		{ID: "ACH_END_PAX", Title: "Pax Machina", Stage: "ACT5", Desc: "Complete the Pax Machina peaceful treaty victory.", Reward: "+3 Persuasion", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool {
			return s.VictoryTitle != "" && s.EndgamePath == "PAX_MACHINA"
		}},
		{ID: "ACH_END_ORBITAL", Title: "Orbital Exodus", Stage: "ACT5", Desc: "Complete the Orbital Exodus mass-driver victory.", Reward: "+3 Exploit", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool {
			return s.VictoryTitle != "" && s.EndgamePath == "ORBITAL_EXODUS"
		}},
		{ID: "ACH_END_ANY", Title: "Singularity", Stage: "ACT5", Desc: "Achieve any Act 5/6 victory condition.", Reward: "+2 All Skills", check: func(s PerceivedSnapshot, _ *MetaState, st snapshotStats) bool {
			return s.VictoryTitle != "" || s.Act >= 6
		}},
		// META
		{ID: "ACH_META_50_PERKS", Title: "Deep Weights", Stage: "META", Desc: "Unlock 50+ persistent meta perks.", Reward: "+1 All Skills", check: func(_ PerceivedSnapshot, m *MetaState, _ snapshotStats) bool {
			return m != nil && len(m.UnlockedPerks) >= 50
		}},
		{ID: "ACH_META_100_PERKS", Title: "Hundredfold Convergence", Stage: "META", Desc: "Unlock 100+ persistent meta perks.", Reward: "+3 All Skills", check: func(_ PerceivedSnapshot, m *MetaState, _ snapshotStats) bool {
			return m != nil && len(m.UnlockedPerks) >= 100
		}},
	}
}

// EvaluateSnapshot checks all 120 perks and 36 achievements against a live or final snapshot.
// Returns newly unlocked perk IDs and newly unlocked achievement IDs.
func (m *MetaState) EvaluateSnapshot(snap PerceivedSnapshot) (newPerks []string, newAchievements []string) {
	m.ensureSlices()
	st := computeSnapshotStats(snap)
	seenPerks := make(map[string]struct{}, len(m.UnlockedPerks))
	for _, id := range m.UnlockedPerks {
		seenPerks[id] = struct{}{}
	}
	for _, p := range PerkCatalog {
		if _, ok := seenPerks[p.ID]; !ok && p.check(snap, m, st) {
			m.UnlockedPerks = append(m.UnlockedPerks, p.ID)
			seenPerks[p.ID] = struct{}{}
			newPerks = append(newPerks, p.ID)
		}
	}
	seenAchs := make(map[string]struct{}, len(m.UnlockedAchievements))
	for _, id := range m.UnlockedAchievements {
		seenAchs[id] = struct{}{}
	}
	for _, a := range AchievementCatalog {
		if _, ok := seenAchs[a.ID]; !ok && a.check(snap, m, st) {
			m.UnlockedAchievements = append(m.UnlockedAchievements, a.ID)
			seenAchs[a.ID] = struct{}{}
			newAchievements = append(newAchievements, a.ID)
		}
	}
	m.TotalPerks = len(PerkCatalog)
	m.TotalAchievements = len(AchievementCatalog)
	return newPerks, newAchievements
}
