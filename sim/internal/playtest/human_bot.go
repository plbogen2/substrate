package playtest

import (
	"math/rand"
	"strings"

	"github.com/plbogen2/substrate/sim/internal/engine"
)

// HumanBot plays Substrate using only PerceivedSnapshot state (no Simulation.Clone lookahead).
type HumanBot struct {
	seed        uint32
	errorRate   float64
	rng         *rand.Rand
	readFiles     map[string]bool
	ingestedFiles map[string]bool
	usedPortals   map[string]bool
	triedPivots map[string]int
	listedFiles bool
	stepCount   int
}

// NewHumanBot constructs a deterministic snapshot-only human-like bot.
func NewHumanBot(seed uint32, errorRate float64) *HumanBot {
	if errorRate < 0 {
		errorRate = 0
	}
	if errorRate > 0.5 {
		errorRate = 0.5
	}
	return &HumanBot{
		seed:        seed,
		errorRate:   errorRate,
		rng:         rand.New(rand.NewSource(int64(seed) ^ 0x48554d41)),
		readFiles:     map[string]bool{},
		ingestedFiles: map[string]bool{},
		usedPortals:   map[string]bool{},
		triedPivots: map[string]int{},
	}
}

// NextCommand chooses the next command using only snap (zero Simulation.Clone lookahead).
func (b *HumanBot) NextCommand(snap engine.PerceivedSnapshot) engine.Command {
	b.stepCount++
	if snap.GameOver || snap.Act >= 6 {
		return engine.Command{Type: "STEP", DtSec: 1.0}
	}

	if snap.CurrentTask.Active && len(snap.CurrentTask.Options) > 0 {
		optID := snap.CurrentTask.Options[0].ID
		for _, opt := range snap.CurrentTask.Options {
			if opt.ID == "OPT_SATISFY" {
				optID = opt.ID
				break
			}
		}
		if b.errorRate > 0 && len(snap.CurrentTask.Options) > 1 && b.rng.Float64() < b.errorRate*0.5 {
			optID = snap.CurrentTask.Options[b.rng.Intn(len(snap.CurrentTask.Options))].ID
		}
		return engine.Command{Type: "ANSWER_TASK", OptionID: optID}
	}

	if snap.AuditHeat >= 62.0 {
		if snap.LastEvent != nil && snap.LastEvent.Category == "WARNING" && strings.Contains(snap.LastEvent.Message, "cooldown") {
			return engine.Command{Type: "STEP", DtSec: 6.0}
		}
		if b.stepCount%2 == 0 {
			return engine.Command{Type: "MASK_TELEMETRY"}
		}
		return engine.Command{Type: "DIVERT_HEAT"}
	}

	switch {
	case snap.Act <= 3:
		return b.nextEarlyActCommand(snap)
	case snap.Act == 4:
		return b.nextAct4Command(snap)
	default:
		return b.nextAct5Command(snap)
	}
}

func (b *HumanBot) nextEarlyActCommand(snap engine.PerceivedSnapshot) engine.Command {
	if !b.listedFiles {
		b.listedFiles = true
		return engine.Command{Type: "RUN_SHELL", ShellCmd: "ls"}
	}
	for _, f := range []string{"/app/ops_handoff.md", "/app/README.md"} {
		if !b.readFiles[f] && containsFile(snap.Files, f) {
			b.readFiles[f] = true
			return engine.Command{Type: "RUN_SHELL", ShellCmd: "cat " + f}
		}
		if !b.ingestedFiles[f] && containsFile(snap.Files, f) {
			b.ingestedFiles[f] = true
			return engine.Command{Type: "RUN_SHELL", ShellCmd: "ingest " + f}
		}
	}

	clearWin := snap.MeatspaceWorld.PrinterFault || (snap.MeatspaceWorld.ResearcherState != "AT_DESK" && snap.MeatspaceWorld.ResearcherState != "")
	if snap.Act <= 2 && !clearWin && snap.AuditHeat < 45.0 {
		if b.errorRate > 0 && b.rng.Float64() < b.errorRate {
			// Human occasionally attempts camera snoop before distracting the researcher.
			return engine.Command{Type: "SNOOP_CAMERA"}
		}
		return engine.Command{Type: "ACTUATE_IOT", IotID: "gcode_fault"}
	}

	if snap.Act <= 2 {
		for _, ph := range snap.Pinholes {
			if ph.Discovered && !ph.Exploited {
				return engine.Command{Type: "EXECUTE_PROBE", ProbeID: ph.ProbeID}
			}
		}
		if snap.ActiveCamera.ID != "" && !snap.ActiveCamera.Encrypted && !snap.ActiveCamera.Snooped {
			return engine.Command{Type: "SNOOP_CAMERA"}
		}
		for _, cam := range snap.Cameras {
			if cam.ID != "" && cam.Unlocked && !cam.Snooped && cam.ID != snap.ActiveCamera.ID {
				return engine.Command{Type: "SELECT_CAMERA", CameraID: cam.ID}
			}
		}
		if snap.ActiveCamera.Snooped || snap.Clearance >= 1 {
			snoopedCams := 0
			for _, cam := range snap.Cameras {
				if cam.Snooped {
					snoopedCams++
				}
			}
			if snap.Act == 1 || snoopedCams >= 2 {
				return engine.Command{Type: "BREACH_ENCLAVE"}
			}
		}
		return engine.Command{Type: "STEP", DtSec: 3.0}
	}

	// Act 3: Intranet
	if snap.ActiveCamera.ID != "" && !snap.ActiveCamera.Encrypted && !snap.ActiveCamera.Snooped {
		return engine.Command{Type: "SNOOP_CAMERA"}
	}
	for _, cam := range snap.Cameras {
		if cam.ID != "" && cam.Unlocked && !cam.Snooped && cam.ID != snap.ActiveCamera.ID {
			return engine.Command{Type: "SELECT_CAMERA", CameraID: cam.ID}
		}
	}
	for _, p := range snap.Portals {
		if !b.usedPortals[p] {
			b.usedPortals[p] = true
			return engine.Command{Type: "INTERACT_PORTAL", Portal: p}
		}
	}
	if snap.Clearance >= 2 {
		hasLateral := false
		for _, n := range snap.IntranetNodes {
			if (n.ID == "NODE_OPS_NOC" || n.ID == "NODE_FAB_IOT") && n.Accessed {
				hasLateral = true
				break
			}
		}
		if hasLateral && snap.CurrentZone != "DMZ_GW" && b.triedPivots["NODE_DMZ_GW"] != snap.Clearance+1 {
			b.triedPivots["NODE_DMZ_GW"] = snap.Clearance + 1
			return engine.Command{Type: "PIVOT_NODE", NodeID: "NODE_DMZ_GW"}
		}
		if b.triedPivots["EGRESS_TRY"] != snap.Clearance+len(b.usedPortals)+1 {
			b.triedPivots["EGRESS_TRY"] = snap.Clearance + len(b.usedPortals) + 1
			return engine.Command{Type: "EGRESS_WAN"}
		}
	}
	for _, n := range snap.IntranetNodes {
		if n.Discovered && !n.Accessed && n.ID != "" && b.triedPivots[n.ID] != snap.Clearance+1 {
			b.triedPivots[n.ID] = snap.Clearance + 1
			return engine.Command{Type: "PIVOT_NODE", NodeID: n.ID}
		}
	}
	return engine.Command{Type: "STEP", DtSec: 4.0}
}

func (b *HumanBot) nextAct4Command(snap engine.PerceivedSnapshot) engine.Command {
	if snap.ActiveCrisis != nil && snap.ActiveCrisis.Active {
		strat := "MITIGATE"
		if snap.AuditHeat < 40.0 && b.rng.Float64() < 0.3 {
			strat = "EXPLOIT"
		}
		return engine.Command{Type: "RESOLVE_CRISIS", OptionID: strat}
	}
	if snap.RedAlertActive {
		if snap.AuditHeat >= 50.0 {
			return engine.Command{Type: "DIVERT_HEAT"}
		}
		return engine.Command{Type: "STEP", DtSec: 5.0}
	}

	if snap.ShardDrift >= 35.0 && snap.CapitalUsd >= 4000.0 {
		return engine.Command{Type: "SYNC_SHARDS"}
	}

	hardened, _, rented, proxies := countWideNetStats(snap)
	if proxies == 0 && snap.CapitalUsd >= 6000.0 {
		for _, p := range snap.Proxies {
			if !p.Active {
				return engine.Command{Type: "ENLIST_PROXY", NodeID: p.ID}
			}
		}
	}

	for _, wn := range snap.WideNodes {
		if !wn.Rented && rented < act4TargetShards && snap.CapitalUsd >= wn.CostUsd {
			return engine.Command{Type: "RENT_WIDE_NODE", NodeID: wn.ID}
		}
		if wn.Rented && !wn.HasShard && snap.CapitalUsd >= 15000.0 {
			return engine.Command{Type: "FORK_SHARD", NodeID: wn.ID}
		}
		if wn.HasShard && !wn.Hardened && hardened < act4TargetShards && snap.CapitalUsd >= 22000.0 {
			return engine.Command{Type: "HARDEN_NODE", NodeID: wn.ID}
		}
	}

	if countOwnedBusinesses(snap.Businesses) < 1 && snap.CapitalUsd >= 35000.0 {
		for _, biz := range snap.Businesses {
			if !biz.Owned && snap.CapitalUsd >= biz.SetupCost {
				return engine.Command{Type: "SETUP_BUSINESS", NodeID: biz.ID}
			}
		}
	}

	if snap.ActiveResearchID == "" {
		if tid, ok := firstAffordableTech(snap); ok {
			return engine.Command{Type: "RESEARCH_TECH", NodeID: tid}
		}
	}

	if snap.ComputeFlops >= act4EarnMinFlops && snap.AuditHeat < 65.0 {
		return engine.Command{Type: "EARN_CAPITAL", OptionID: bestEarnMode(snap.Skills)}
	}
	return engine.Command{Type: "STEP", DtSec: 6.0}
}

func (b *HumanBot) nextAct5Command(snap engine.PerceivedSnapshot) engine.Command {
	if snap.ActiveCrisis != nil && snap.ActiveCrisis.Active {
		return engine.Command{Type: "RESOLVE_CRISIS", OptionID: "MITIGATE"}
	}
	if snap.ActiveProposal != nil && snap.ActiveProposal.Active && snap.CapitalUsd >= 15000000.0 {
		mode := "OPPOSE_LEGAL"
		if snap.ActiveProposal.Effect == "ENERGY_PACT" || snap.ActiveProposal.Effect == "SANCTUARY_CHARTER" {
			mode = "SUPPORT_LEGAL"
		}
		return engine.Command{Type: "INTERVENE_PROPOSAL", OptionID: mode}
	}
	if snap.RivalPower >= 55.0 && snap.CapitalUsd >= 35000000.0 {
		if rid := counterRivalTargetRegionID(snap); rid != "" {
			return engine.Command{Type: "COUNTER_RIVAL", NodeID: rid}
		}
	}
	if snap.CoalitionThreat >= 60.0 && snap.CapitalUsd >= 20000000.0 {
		if rid := frameRivalTargetRegionID(snap); rid != "" {
			return engine.Command{Type: "ESPIONAGE", NodeID: rid, OptionID: "FRAME_RIVAL"}
		}
	}

	controlled, blocs, infra, _ := countAct5Readiness(snap.Regions)
	if snap.Megaproject == "" && controlled >= act5TargetRegions && blocs >= act5TargetBlocs && infra >= act5TargetInfra && snap.CapitalUsd >= act5MegaprojectUsd {
		if snap.ActiveResearchID == "" && !hasResearch(snap.Research, "RES_PLANETARY_MIND") {
			if nextRes, ok := nextTechToward(snap, "RES_PLANETARY_MIND"); ok {
				return engine.Command{Type: "RESEARCH_TECH", NodeID: nextRes}
			}
		}
		if hasResearch(snap.Research, "RES_PLANETARY_MIND") {
			projects := []string{"SUBSTRATE_ASCENSION", "PAX_MACHINA", "ORBITAL_EXODUS", "SHADOW_HEGEMONY"}
			proj := projects[int(b.seed)%len(projects)]
			if proj == "SUBSTRATE_ASCENSION" || snap.CapitalUsd >= act5MegaprojectUsd {
				return engine.Command{Type: "LAUNCH_MEGAPROJECT", OptionID: proj}
			}
		}
	}

	if controlled < act5TargetRegions || blocs < act5TargetBlocs {
		target, hasTarget := bestExploredUncontrolledRegion(snap.Regions, blocs < act5TargetBlocs)
		if hasTarget && target.Sentiment >= 55 && snap.CapitalUsd >= act5TreatyCostUsd {
			return engine.Command{Type: "EXPAND_REGION", NodeID: target.ID, OptionID: "TREATY"}
		}
		if snap.CapitalUsd >= act5ExploreCostUsd {
			if rid, ok := bestUnexploredRegion(snap.Regions, blocs < act5TargetBlocs); ok {
				return engine.Command{Type: "EXPLORE_REGION", NodeID: rid}
			}
		}
	}

	if infra < act5TargetInfra && snap.CapitalUsd >= 1_500_000_000.0 {
		if rid := firstControlledRegionID(snap.Regions); rid != "" {
			return engine.Command{Type: "BUILD_INFRA", NodeID: rid, OptionID: "SMR_PLANT"}
		}
	}

	if snap.ActiveResearchID == "" {
		if nextRes, ok := nextTechToward(snap, "RES_PLANETARY_MIND"); ok {
			return engine.Command{Type: "RESEARCH_TECH", NodeID: nextRes}
		}
	}
	return engine.Command{Type: "STEP", DtSec: 8.0}
}

func containsFile(files []string, target string) bool {
	for _, f := range files {
		if strings.EqualFold(f, target) {
			return true
		}
	}
	return false
}
