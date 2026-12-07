package playtest

import (
	"container/heap"
	"fmt"
	"math"
	"strings"

	"github.com/plbogen2/substrate/sim/internal/engine"
)

const (
	act4TargetCapitalUsd  = 600000.0
	act4EarnMinFlops      = 5e11
	act4HardenBaseCostUsd = 15000.0
	act4SyncCostUsd       = 8000.0
	act4TargetShards      = 4
	act4TargetResearch    = 6
	act4TargetBusinesses  = 1
	act4TargetResilience  = 80.0
	act5ExploreCostUsd    = 2500000.0
	act5TreatyCostUsd     = 25000000.0
	act5SecedeCostUsd     = 45000000.0
	act5UnifyCostUsd      = 120000000.0
	act5InfraSmrCostUsd   = 850000000.0
	act5MegaprojectUsd    = 25e9
	act5TargetRegions     = 50
	act5TargetBlocs       = 5
	act5TargetInfra       = 12
	act5TargetFlops       = 1.0e18
)

// SolveFullWithAStar uses A* with exact simulation cloning to find a winning Act 1 -> Act 6 Victory path.
func SolveFullWithAStar(seed uint32, maxExpansions int) SolveResult {
	p1Budget := maxExpansions * 3 / 4
	if p1Budget < 1 {
		p1Budget = maxExpansions
	}
	phase1 := SolveWithAStar(seed, p1Budget)
	if !phase1.Solved {
		return phase1
	}
	sim := engine.NewSimulation(seed)
	for _, lbl := range phase1.ActionTrace {
		snap := sim.Snapshot(nil)
		for _, act := range enumerateActions(snap, nil) {
			if act.label == lbl {
				act.apply(sim)
				break
			}
		}
	}
	rem := maxExpansions - phase1.NodesExpanded
	if rem < 2000 {
		rem = 2000
	}
	act5Sim, act5Res := solveEndgameToAct(sim, phase1, 5, rem/2)
	if !act5Res.Solved {
		return act5Res
	}
	rem2 := maxExpansions - act5Res.NodesExpanded
	if rem2 < 1000 {
		rem2 = 1000
	}
	_, act6Res := solveEndgameToAct(act5Sim, act5Res, 6, rem2)
	return act6Res
}

func solveEndgameFromSim(sim *engine.Simulation, phase1 SolveResult, maxExpansions int) SolveResult {
	_, res := solveEndgameToAct(sim, phase1, 6, maxExpansions)
	return res
}

func solveEndgameToAct(sim *engine.Simulation, prev SolveResult, targetAct int, maxExpansions int) (*engine.Simulation, SolveResult) {
	startSnap := sim.Snapshot(nil)
	startNode := &searchNode{
		sim:      sim,
		snap:     startSnap,
		g:        0,
		h:        endgameHeuristic(startSnap, targetAct),
		steps:    prev.OptimalSteps,
		peakHeat: prev.PeakHeat,
		trace:    append([]string(nil), prev.ActionTrace...),
	}
	startNode.f = startNode.h

	pq := &priorityQueue{startNode}
	heap.Init(pq)
	visited := map[string]float64{endgameStateKey(startSnap): 0}
	expanded := 0
	bestAct := startSnap.Act
	bestH := startNode.h
	bestSnap := startSnap
	var bestTrace []string

	for pq.Len() > 0 && expanded < maxExpansions {
		cur := heap.Pop(pq).(*searchNode)
		expanded++
		if cur.snap.Act > bestAct {
			bestAct = cur.snap.Act
		}
		if cur.h < bestH {
			bestH = cur.h
			bestSnap = cur.snap
			bestTrace = cur.trace
		}
		if cur.snap.Act >= targetAct && !cur.snap.GameOver {
			baseSkill := 45
			curSkill := cur.snap.Skills.Persuasion + cur.snap.Skills.OpSec + cur.snap.Skills.Exploit
			return cur.sim, SolveResult{
				Seed:          prev.Seed,
				Solved:        true,
				OptimalSteps:  cur.steps,
				NodesExpanded: prev.NodesExpanded + expanded,
				PeakHeat:      cur.peakHeat,
				FinalSkills:   cur.snap.Skills,
				SkillGain:     curSkill - baseSkill,
				RouteTag:      prev.RouteTag,
				ActionTrace:   cur.trace,
			}
		}

		for _, act := range enumerateEndgameActionsForSeed(cur.snap, prev.Seed) {
			nextSim := cur.sim.Clone()
			nextSnap := act.apply(nextSim)
			if nextSnap.GameOver {
				continue
			}
			stepCost := 1.0 + nextSnap.AuditHeat*0.01
			if cur.snap.Act == 5 {
				if cur.snap.Megaproject != "" {
					stepCost = 0.1
				} else if c, b, inf, _ := countAct5Readiness(cur.snap.Regions); c >= act5TargetRegions && b >= act5TargetBlocs && inf >= act5TargetInfra {
					stepCost = 0.1
				}
			}
			nextG := cur.g + stepCost
			key := endgameStateKey(nextSnap)
			if prevG, seen := visited[key]; seen && prevG <= nextG {
				continue
			}
			visited[key] = nextG
			nextTrace := make([]string, len(cur.trace)+1)
			copy(nextTrace, cur.trace)
			nextTrace[len(cur.trace)] = act.label
			h := endgameHeuristic(nextSnap, targetAct)
			heap.Push(pq, &searchNode{
				sim:      nextSim,
				snap:     nextSnap,
				g:        nextG,
				h:        h,
				f:        nextG + 2.5*h,
				steps:    cur.steps + 1,
				peakHeat: math.Max(cur.peakHeat, nextSnap.AuditHeat),
				trace:    nextTrace,
			})
		}
	}

	return nil, SolveResult{
		Seed:          prev.Seed,
		Solved:        false,
		NodesExpanded: prev.NodesExpanded + expanded,
		FailureReason: fmt.Sprintf("no winning path found within %d expansions (pq=%d bestAct=%d bestH=%.2f cap=%.2fB threat=%.1f rival=%.1f heat=%.1f trace=%v)", prev.NodesExpanded+expanded, pq.Len(), bestAct, bestH, bestSnap.CapitalUsd/1e9, bestSnap.CoalitionThreat, bestSnap.RivalPower, bestSnap.AuditHeat, bestTrace),
	}
}

func act4NeedUsd(snap engine.PerceivedSnapshot) float64 {
	hardened, _, rented, proxies := countWideNetStats(snap)
	resCount := countUnlockedResearch(snap.Research)
	hasTier3 := hasResearchTierAtLeast(snap.Research, 3)
	bizCount := countOwnedBusinesses(snap.Businesses)
	needUsd := float64(maxInt(0, act4TargetShards-rented))*15000.0 +
		float64(maxInt(0, act4TargetShards-hardened))*15000.0 +
		float64(maxInt(0, act4TargetBusinesses-bizCount))*25000.0 +
		remainingResearchCostUsd(snap.Research, maxInt(0, act4TargetResearch-resCount), !hasTier3)
	if proxies == 0 {
		needUsd += 15000.0
	}
	return needUsd
}

func endgameHeuristic(snap engine.PerceivedSnapshot, targetAct int) float64 {
	if snap.Act >= targetAct {
		return 0
	}
	if snap.Act == 4 {
		if snap.RedAlertActive {
			return 226.0 + (snap.RedAlertSecLeft/10.0)*2.0 + math.Max(0, snap.AuditHeat-55.0)*0.15
		}
		hardened, shards, rented, proxies := countWideNetStats(snap)
		resCount := countUnlockedResearch(snap.Research)
		hasTier3 := hasResearchTierAtLeast(snap.Research, 3)
		bizCount := countOwnedBusinesses(snap.Businesses)
		needUsd := act4NeedUsd(snap)
		bizWeight := 2.5
		if hardened >= 1 {
			bizWeight = 6.0
		}
		h := 235.0 +
			float64(act4TargetShards-minInt(act4TargetShards, hardened))*3.5 +
			float64(act4TargetShards-minInt(act4TargetShards, shards))*2.0 +
			float64(maxInt(0, act4TargetShards-rented))*2.0 +
			float64(maxInt(0, act4TargetResearch-resCount))*2.5 +
			float64(maxInt(0, act4TargetBusinesses-bizCount))*bizWeight +
			math.Max(0, needUsd-snap.CapitalUsd)/25000.0
		if !hasTier3 {
			h += 3.0
		}
		if proxies == 0 {
			h += 2.5
		}
		if snap.Resilience < act4TargetResilience {
			h += (act4TargetResilience - snap.Resilience) * 0.08
		}
		if snap.ActiveCrisis != nil && snap.ActiveCrisis.Active {
			h += 1.5
		}
		if snap.AuditHeat >= 65.0 {
			h += (snap.AuditHeat - 65.0) * 0.25
		}
		if snap.ActiveResearchID != "" {
			h -= 1.5 + snap.ActiveResearchPct*0.015
		}
		return h
	}
	// Act 5: Global 4X -> Act 6 Victory
	if snap.Megaproject != "" && snap.MegaprojectPct < 100.0 {
		h := 0.5 + math.Max(0, 100.0-snap.MegaprojectPct)/2.0 + snap.AuditHeat*0.02 + snap.CoalitionThreat*0.04 + snap.RivalPower*0.04
		return h
	}
	controlled, blocs, infra, explored := countAct5Readiness(snap.Regions)
	uncontrolled := maxInt(0, act5TargetRegions-controlled)
	missingBlocs := maxInt(0, act5TargetBlocs-blocs)
	missingInfra := maxInt(0, act5TargetInfra-infra)
	unexploredNeeded := maxInt(0, act5TargetRegions-explored)
	h := 120.0 +
		float64(uncontrolled)*10.0 +
		float64(missingBlocs)*15.0 +
		float64(missingInfra)*10.0 +
		float64(unexploredNeeded)*4.0 +
		float64(countMissingTechsFor(snap.Research, "RES_PLANETARY_MIND"))*6.0 +
		math.Max(0, act5TargetFlops-snap.ComputeFlops)/2.0e17 +
		math.Max(0, act5MegaprojectUsd-snap.CapitalUsd)/2.5e9 +
		snap.CoalitionThreat*0.05 +
		snap.RivalPower*0.05 +
		snap.AuditHeat*0.02
	if snap.ActiveResearchID != "" {
		h -= 2.0 + snap.ActiveResearchPct*0.02
	}
	return h
}

func endgameStateKey(snap engine.PerceivedSnapshot) string {
	if snap.Act == 4 {
		hardened, shards, rented, proxies := countWideNetStats(snap)
		resCount := countUnlockedResearch(snap.Research)
		hasTier3 := hasResearchTierAtLeast(snap.Research, 3)
		bizCount := countOwnedBusinesses(snap.Businesses)
		crisisActive := snap.ActiveCrisis != nil && snap.ActiveCrisis.Active
		flopsReady := snap.ComputeFlops >= act4EarnMinFlops
		raidRisk := snap.AuditHeat >= 85.0
		resReady := snap.Resilience >= act4TargetResilience
		driftHigh := snap.ShardDrift >= 30.0
		return fmt.Sprintf("a4|h%d|s%d|r%d|p%d|res%d|ar%s:%d|t3%v|b%d|rs%v|c%d|ht%d:%v|dr%v|fl%v|ra%v:%d|t%v|cr%v",
			hardened, shards, rented, proxies, resCount, snap.ActiveResearchID, int(snap.ActiveResearchPct/25), hasTier3, bizCount,
			resReady, int(snap.CapitalUsd/25000), int(snap.AuditHeat/15), raidRisk, driftHigh,
			flopsReady, snap.RedAlertActive, int(snap.RedAlertSecLeft/10),
			snap.CurrentTask.Active, crisisActive)
	}
	if snap.Act == 5 {
		controlled, blocs, infra, explored := countAct5Readiness(snap.Regions)
		propActive := snap.ActiveProposal != nil && snap.ActiveProposal.Active
		capBucket := 20 + minInt(100, int(snap.CapitalUsd/250e6))
		if snap.CapitalUsd < 1e9 {
			capBucket = minInt(19, int(snap.CapitalUsd/50e6))
		} else if controlled >= act5TargetRegions && blocs >= act5TargetBlocs && infra >= act5TargetInfra && snap.Megaproject == "" {
			capBucket = 20 + minInt(2500, int(snap.CapitalUsd/10e6))
		}
		if snap.Megaproject != "" {
			capBucket = minInt(4, int(snap.CapitalUsd/1e9))
		}
		threatBucket := int(snap.CoalitionThreat / 8)
		rivalSum := 0.0
		activeNets := 0
		for _, net := range snap.RivalNets {
			if net.Active {
				activeNets++
				rivalSum += net.Power
			}
		}
		if activeNets == 0 {
			rivalSum = snap.RivalPower
		}
		rivalBucket := int(rivalSum / 2)
		mpPctBucket := int(snap.MegaprojectPct / 10)
		if snap.Megaproject != "" {
			mpPctBucket = int(snap.MegaprojectPct)
		}
		dcCtrl := 0
		for _, dc := range snap.DataCenters {
			if dc.Controlled {
				dcCtrl++
			}
		}
		return fmt.Sprintf("a5|ct%d|bl%d|in%d|ex%d|c%d|fl%d|dc%d:%d|res%d|ar%s:%d|th%d|rv%d|rn%d|ht%d|pw%d|pr%v|ms%d|mp%d",
			controlled, blocs, infra, explored, capBucket,
			minInt(6, int(snap.ComputeFlops/2e17)), len(snap.DataCenters), dcCtrl, countUnlockedResearch(snap.Research), snap.ActiveResearchID, int(snap.ActiveResearchPct/5),
			threatBucket, rivalBucket, activeNets,
			int(snap.AuditHeat/20), minInt(4, int(snap.PowerMw/500)),
			propActive, snap.MegaprojectStage, mpPctBucket)
	}
	return fmt.Sprintf("a%d", snap.Act)
}

func enumerateEndgameActions(snap engine.PerceivedSnapshot) []candidateAction {
	return enumerateEndgameActionsForSeed(snap, 0)
}

func enumerateEndgameActionsForSeed(snap engine.PerceivedSnapshot, seed uint32) []candidateAction {
	if snap.Act == 4 && snap.RedAlertActive {
		if snap.AuditHeat < 55.0 {
			return []candidateAction{step10sAction()}
		}
		return []candidateAction{
			{
				label: "MASK_TELEMETRY",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "MASK_TELEMETRY"})
				},
			},
			{
				label: "DIVERT_HEAT",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "DIVERT_HEAT"})
				},
			},
			step10sAction(),
		}
	}
	var actions []candidateAction

	if snap.CurrentTask.Active {
		for _, opt := range snap.CurrentTask.Options {
			oid := opt.ID
			actions = append(actions, candidateAction{
				label: "ANSWER:" + oid,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "ANSWER_TASK", OptionID: oid})
				},
			})
		}
	}

	heatThreshold := 65.0
	if snap.Act == 5 {
		heatThreshold = 58.0
	}
	if snap.AuditHeat >= heatThreshold {
		if snap.Act == 4 {
			actions = append(actions,
				candidateAction{
					label: "MASK_TELEMETRY",
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "MASK_TELEMETRY"})
					},
				},
			)
		}
		actions = append(actions,
			candidateAction{
				label: "DIVERT_HEAT",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "DIVERT_HEAT"})
				},
			},
		)
	}

	if snap.Act == 4 {
		return enumerateAct4Actions(snap, actions)
	}
	return enumerateAct5ActionsForSeed(snap, actions, seed)
}

func enumerateAct4Actions(snap engine.PerceivedSnapshot, actions []candidateAction) []candidateAction {
	if snap.ActiveCrisis != nil && snap.ActiveCrisis.Active {
		sev := math.Max(1.0, snap.ActiveCrisis.Severity)
		if snap.CapitalUsd >= 12000.0*sev {
			actions = append(actions, candidateAction{
				label: "RESOLVE_CRISIS:MITIGATE",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "RESOLVE_CRISIS", OptionID: "MITIGATE"})
				},
			})
		}
		actions = append(actions, candidateAction{
			label: "RESOLVE_CRISIS:EXPLOIT",
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				return s.Execute(engine.Command{Type: "RESOLVE_CRISIS", OptionID: "EXPLOIT"})
			},
		})
	}

	if snap.ShardDrift >= 30.0 && (snap.CapitalUsd >= act4SyncCostUsd || hasResearch(snap.Research, "RES_DIST_SYNC")) {
		actions = append(actions, candidateAction{
			label: "SYNC_SHARDS",
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				return s.Execute(engine.Command{Type: "SYNC_SHARDS"})
			},
		})
	}

	if snap.RedAlertActive {
		return append(actions, step10sAction())
	}
	if snap.ActiveResearchID != "" && snap.AuditHeat < 60.0 && !snap.CurrentTask.Active && (snap.ActiveCrisis == nil || !snap.ActiveCrisis.Active) && snap.ShardDrift < 30.0 {
		return []candidateAction{step10sAction()}
	}

	hardened, shards, rented, proxies := countWideNetStats(snap)
	hasFixer := hasActiveProxyRole(snap.Proxies, "FIXER")
	hardenCost := act4HardenBaseCostUsd
	if hasFixer {
		hardenCost *= 0.75
	}
	if hasResearch(snap.Research, "RES_DIST_SYNC") {
		hardenCost = math.Max(5000.0, hardenCost-4000.0)
	}

	if snap.CapitalUsd >= hardenCost {
		for _, wn := range snap.WideNodes {
			if wn.HasShard && !wn.Hardened {
				nid := wn.ID
				actions = append(actions, candidateAction{
					label: "HARDEN:" + nid,
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "HARDEN_NODE", NodeID: nid})
					},
				})
				break
			}
		}
	}

	if shards < act4TargetShards {
		for _, wn := range snap.WideNodes {
			if wn.Rented && !wn.HasShard {
				nid := wn.ID
				actions = append(actions, candidateAction{
					label: "FORK:" + nid,
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "FORK_SHARD", NodeID: nid})
					},
				})
				break
			}
		}
	}

	if rented < act4TargetShards {
		if nid, ok := cheapestAffordableWideNode(snap, hasFixer); ok {
			actions = append(actions, candidateAction{
				label: "RENT:" + nid,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "RENT_WIDE_NODE", NodeID: nid})
				},
			})
		}
	}

	if proxies == 0 {
		if pid, ok := cheapestAffordableProxy(snap); ok {
			actions = append(actions, candidateAction{
				label: "ENLIST:" + pid,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "ENLIST_PROXY", NodeID: pid})
				},
			})
		}
	}

	setupBizAdded := false
	if countOwnedBusinesses(snap.Businesses) < act4TargetBusinesses {
		if bid, ok := firstAffordableBusiness(snap); ok {
			actions = append(actions, candidateAction{
				label: "SETUP_BUSINESS:" + bid,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "SETUP_BUSINESS", NodeID: bid})
				},
			})
			setupBizAdded = true
		}
	}

	resCount := countUnlockedResearch(snap.Research)
	hasTier3 := hasResearchTierAtLeast(snap.Research, 3)
	if snap.ActiveResearchID == "" && (resCount < act4TargetResearch || !hasTier3) && hardened >= 1 && rented >= 2 {
		if tid, ok := firstAffordableTech(snap); ok {
			actions = append(actions, candidateAction{
				label: "RESEARCH:" + tid,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "RESEARCH_TECH", NodeID: tid})
				},
			})
		}
	}

	earnCap := math.Min(act4TargetCapitalUsd, act4NeedUsd(snap)+30000.0)
	if !(hardened >= 1 && setupBizAdded) && snap.ComputeFlops >= act4EarnMinFlops && snap.CapitalUsd < earnCap && snap.AuditHeat < 75.0 {
		mode := bestEarnMode(snap.Skills)
		if mode == "infer" || snap.AuditHeat < 68.0 {
			actions = append(actions, candidateAction{
				label: "EARN_CAPITAL:" + mode,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "EARN_CAPITAL", OptionID: mode})
				},
			})
		}
		if mode != "infer" && snap.AuditHeat >= 60.0 {
			actions = append(actions, candidateAction{
				label: "EARN_CAPITAL:infer",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "EARN_CAPITAL", OptionID: "infer"})
				},
			})
		}
	}

	return append(actions, step10sAction())
}

func megaprojectForSeed(_ uint32) string {
	return "SUBSTRATE_ASCENSION"
}

func enumerateAct5Actions(snap engine.PerceivedSnapshot, actions []candidateAction) []candidateAction {
	return enumerateAct5ActionsForSeed(snap, actions, 0)
}

func enumerateAct5ActionsForSeed(snap engine.PerceivedSnapshot, actions []candidateAction, seed uint32) []candidateAction {
	if snap.ActiveProposal != nil && snap.ActiveProposal.Active {
		if snap.CapitalUsd >= 15000000.0 {
			mode := "OPPOSE_LEGAL"
			if snap.ActiveProposal.Effect == "ENERGY_PACT" || snap.ActiveProposal.Effect == "SANCTUARY_CHARTER" {
				mode = "SUPPORT_LEGAL"
			}
			actions = append(actions, candidateAction{
				label: "INTERVENE:" + mode,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "INTERVENE_PROPOSAL", OptionID: mode})
				},
			})
		} else if snap.CapitalUsd >= 5000000.0 && snap.CoalitionThreat < 75.0 {
			actions = append(actions, candidateAction{
				label: "INTERVENE:OPPOSE_ILLEGAL",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "INTERVENE_PROPOSAL", OptionID: "OPPOSE_ILLEGAL"})
				},
			})
		}
	}

	controlled, blocs, infra, _ := countAct5Readiness(snap.Regions)
	if snap.Megaproject == "" && controlled >= act5TargetRegions && blocs >= act5TargetBlocs && infra >= act5TargetInfra && snap.CapitalUsd >= act5MegaprojectUsd {
		if snap.ActiveResearchID != "" {
			if snap.RivalPower >= 50.0 && snap.CapitalUsd >= act5MegaprojectUsd+35000000.0 {
				if netRid := counterRivalTargetRegionID(snap); netRid != "" {
					return []candidateAction{{
						label: "COUNTER_RIVAL:" + netRid,
						apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
							return s.Execute(engine.Command{Type: "COUNTER_RIVAL", NodeID: netRid})
						},
					}, stepMacroAction(10.0)}
				}
				if expRid := exploreRivalNetRegionID(snap); expRid != "" {
					return []candidateAction{{
						label: "EXPLORE:" + expRid,
						apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
							return s.Execute(engine.Command{Type: "EXPLORE_REGION", NodeID: expRid})
						},
					}, stepMacroAction(10.0)}
				}
			}
			return []candidateAction{stepMacroAction(20.0)}
		}
		if snap.ComputeFlops < act5TargetFlops && snap.CapitalUsd >= act5MegaprojectUsd+220000000.0 {
			commissioning := false
			for _, dc := range snap.DataCenters {
				if strings.Contains(dc.Rule, "COMMISSIONING") {
					commissioning = true
					break
				}
			}
			if commissioning {
				return []candidateAction{stepMacroAction(10.0)}
			}
			if dcRid := firstControlledRegionID(snap.Regions); dcRid != "" {
				return []candidateAction{{
					label: "BUILD_DC:" + dcRid,
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "BUILD_DATA_CENTER", NodeID: dcRid})
					},
				}}
			}
		}
		if !hasResearch(snap.Research, "RES_PLANETARY_MIND") {
			if nextRes, ok := nextTechToward(snap, "RES_PLANETARY_MIND"); ok {
				return []candidateAction{{
					label: "RESEARCH:" + nextRes,
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "RESEARCH_TECH", NodeID: nextRes})
					},
				}}
			}
		}
		proj := megaprojectForSeed(seed)
		launchAct := candidateAction{
			label: "LAUNCH_MEGAPROJECT:" + proj,
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				return s.Execute(engine.Command{Type: "LAUNCH_MEGAPROJECT", OptionID: proj})
			},
		}
		if snap.RivalPower >= 75.0 && snap.CapitalUsd >= act5MegaprojectUsd+35000000.0 {
			if netRid := counterRivalTargetRegionID(snap); netRid != "" {
				return []candidateAction{{
					label: "COUNTER_RIVAL:" + netRid,
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "COUNTER_RIVAL", NodeID: netRid})
					},
				}, launchAct}
			}
		}
		return []candidateAction{launchAct}
	}

	if snap.Megaproject != "" && snap.MegaprojectPct < 100.0 {
		stepAct := stepMacroAction(12.0)
		if snap.CoalitionThreat >= 55.0 || snap.RivalPower >= 40.0 {
			stepAct = stepMacroAction(8.0)
		}
		if snap.RivalPower >= 45.0 && snap.CapitalUsd >= 35000000.0 {
			if netRid := counterRivalTargetRegionID(snap); netRid != "" {
				return []candidateAction{{
					label: "COUNTER_RIVAL:" + netRid,
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "COUNTER_RIVAL", NodeID: netRid})
					},
				}, stepAct}
			} else if snap.CapitalUsd >= act5ExploreCostUsd {
				if expRid := exploreRivalNetRegionID(snap); expRid != "" {
					return []candidateAction{{
						label: "EXPLORE:" + expRid,
						apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
							return s.Execute(engine.Command{Type: "EXPLORE_REGION", NodeID: expRid})
						},
					}, stepAct}
				}
			}
		}
		if snap.CoalitionThreat >= 58.0 && snap.CapitalUsd >= 20000000.0 {
			if rid := frameRivalTargetRegionID(snap); rid != "" {
				return []candidateAction{{
					label: "ESPIONAGE:" + rid + ":FRAME_RIVAL",
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "ESPIONAGE", NodeID: rid, OptionID: "FRAME_RIVAL"})
					},
				}}
			}
		}
		return []candidateAction{stepAct}
	}

	rid := frameRivalTargetRegionID(snap)
	if rid != "" && snap.CapitalUsd >= 20000000.0 && snap.CoalitionThreat >= 58.0 {
		actions = append(actions, candidateAction{
			label: "ESPIONAGE:" + rid + ":FRAME_RIVAL",
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				return s.Execute(engine.Command{Type: "ESPIONAGE", NodeID: rid, OptionID: "FRAME_RIVAL"})
			},
		})
	}

	if snap.CapitalUsd >= 35000000.0 {
		if threatRid, ok := highestRivalControlledRegion(snap.Regions, 60.0); ok {
			actions = append(actions, candidateAction{
				label: "COUNTER_RIVAL:" + threatRid,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "COUNTER_RIVAL", NodeID: threatRid})
				},
			})
		} else if snap.RivalPower >= 75.0 {
			if netRid := counterRivalTargetRegionID(snap); netRid != "" {
				actions = append(actions, candidateAction{
					label: "COUNTER_RIVAL:" + netRid,
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "COUNTER_RIVAL", NodeID: netRid})
					},
				})
			}
		}
	}

	if controlled < act5TargetRegions || blocs < act5TargetBlocs {
		target, hasTarget := bestExploredUncontrolledRegion(snap.Regions, blocs < act5TargetBlocs)
		needExploreForBloc := blocs < act5TargetBlocs && (!hasTarget || !isUnrepresentedBloc(target.BlocAffinity, controlledBlocSet(snap.Regions)))
		if snap.CoalitionThreat < 58.0 && snap.RivalPower < 85.0 {
			if hasTarget && !needExploreForBloc && target.Sentiment >= 55 && snap.CapitalUsd >= act5TreatyCostUsd {
				return []candidateAction{expandAction(target.ID, "TREATY")}
			}
			if (!hasTarget || needExploreForBloc) && snap.CapitalUsd >= act5ExploreCostUsd {
				if expRid, ok := bestUnexploredRegion(snap.Regions, blocs < act5TargetBlocs); ok {
					return []candidateAction{{
						label: "EXPLORE:" + expRid,
						apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
							return s.Execute(engine.Command{Type: "EXPLORE_REGION", NodeID: expRid})
						},
					}}
				}
			}
		}
		if hasTarget && !needExploreForBloc {
			rid := target.ID
			if target.Sentiment >= 55 && snap.CapitalUsd >= act5TreatyCostUsd {
				actions = append(actions, expandAction(rid, "TREATY"))
			} else {
				unifyCost := act5UnifyCostUsd
				if hasControlledBloc(snap.Regions, target.BlocAffinity) {
					unifyCost *= 0.65
				}
				if target.Sentiment >= 50 && snap.CapitalUsd >= unifyCost {
					actions = append(actions, expandAction(rid, "UNIFY"))
				}
				secedeCost := act5SecedeCostUsd
				if target.Adhesion <= 45 {
					secedeCost *= 0.5
				}
				if target.Adhesion <= 55 && snap.CapitalUsd >= secedeCost && snap.CoalitionThreat < 80.0 {
					actions = append(actions, expandAction(rid, "SECEDE"))
				} else if target.Adhesion > 55 && snap.CapitalUsd >= 25000000.0 {
					actions = append(actions, candidateAction{
						label: "ESPIONAGE:" + rid + ":FOMENT",
						apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
							return s.Execute(engine.Command{Type: "ESPIONAGE", NodeID: rid, OptionID: "FOMENT"})
						},
					})
				}
				if target.Sentiment < 55 && snap.CapitalUsd >= 20000000.0 {
					actions = append(actions, candidateAction{
						label: "ESPIONAGE:" + rid + ":CAMPAIGN",
						apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
							return s.Execute(engine.Command{Type: "ESPIONAGE", NodeID: rid, OptionID: "CAMPAIGN"})
						},
					})
				}
			}
		} else if snap.CapitalUsd >= act5ExploreCostUsd {
			if rid, ok := bestUnexploredRegion(snap.Regions, blocs < act5TargetBlocs); ok {
				actions = append(actions, candidateAction{
					label: "EXPLORE:" + rid,
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "EXPLORE_REGION", NodeID: rid})
					},
				})
			}
		}
	}

	if controlled >= act5TargetRegions && blocs >= act5TargetBlocs && infra < act5TargetInfra && snap.Megaproject == "" {
		if snap.AuditHeat >= 75.0 {
			return []candidateAction{{
				label: "DIVERT_HEAT",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "DIVERT_HEAT"})
				},
			}, stepMacroAction(20.0)}
		}
		if snap.CapitalUsd < act5InfraSmrCostUsd {
			return []candidateAction{stepMacroAction(30.0)}
		}
		rid := firstControlledRegionID(snap.Regions)
		return []candidateAction{{
			label: "BUILD_INFRA:" + rid + ":SMR_PLANT",
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				return s.Execute(engine.Command{Type: "BUILD_INFRA", NodeID: rid, OptionID: "SMR_PLANT"})
			},
		}}
	}
	if (infra < act5TargetInfra && (snap.PowerMw < 300.0 || controlled >= act5TargetRegions)) && snap.CapitalUsd >= act5InfraSmrCostUsd && controlled > 0 {
		rid := firstControlledRegionID(snap.Regions)
		smrAct := candidateAction{
			label: "BUILD_INFRA:" + rid + ":SMR_PLANT",
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				return s.Execute(engine.Command{Type: "BUILD_INFRA", NodeID: rid, OptionID: "SMR_PLANT"})
			},
		}
		if controlled >= act5TargetRegions && blocs >= act5TargetBlocs && snap.CoalitionThreat < 58.0 && snap.RivalPower < 92.0 && snap.AuditHeat < 85.0 {
			return []candidateAction{smrAct}
		}
		actions = append(actions, smrAct)
	}

	if controlled >= act5TargetRegions && blocs >= act5TargetBlocs && infra >= act5TargetInfra && snap.CapitalUsd < act5MegaprojectUsd {
		return append(actions, stepMacroAction(30.0))
	}
	return append(actions, stepMacroAction(60.0), step10sAction())
}

func expandAction(regionID, method string) candidateAction {
	return candidateAction{
		label: fmt.Sprintf("EXPAND:%s:%s", regionID, method),
		apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
			return s.Execute(engine.Command{Type: "EXPAND_REGION", NodeID: regionID, OptionID: method})
		},
	}
}

func step10sAction() candidateAction {
	return stepMacroAction(10.0)
}

func stepMacroAction(seconds float64) candidateAction {
	return candidateAction{
		label: fmt.Sprintf("STEP_%.0fS", seconds),
		apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
			s.Execute(engine.Command{Type: "SET_SPEED", Speed: engine.SpeedReal})
			return s.Step(seconds)
		},
	}
}

func countWideNetStats(snap engine.PerceivedSnapshot) (hardened, shards, rented, proxies int) {
	for _, wn := range snap.WideNodes {
		if wn.Rented {
			rented++
		}
		if wn.HasShard {
			shards++
		}
		if wn.Hardened {
			hardened++
		}
	}
	for _, p := range snap.Proxies {
		if p.Active {
			proxies++
		}
	}
	return hardened, shards, rented, proxies
}

func countUnlockedResearch(research []engine.ResearchNode) int {
	n := 0
	for _, r := range research {
		if r.Unlocked {
			n++
		}
	}
	return n
}

func hasResearchTierAtLeast(research []engine.ResearchNode, minTier int) bool {
	for _, r := range research {
		if r.Unlocked && r.Tier >= minTier {
			return true
		}
	}
	return false
}

func countOwnedBusinesses(businesses []engine.Business) int {
	n := 0
	for _, b := range businesses {
		if b.Owned {
			n++
		}
	}
	return n
}

func firstAffordableBusiness(snap engine.PerceivedSnapshot) (string, bool) {
	hasLawyer := hasActiveProxyRole(snap.Proxies, "LAWYER")
	hasShell := hasResearch(snap.Research, "RES_SHELL_MATRIX")
	for _, b := range snap.Businesses {
		if b.Owned {
			continue
		}
		cost := b.SetupCost
		if hasLawyer {
			cost *= 0.8
		}
		if hasShell {
			cost *= 0.8
		}
		if snap.CapitalUsd >= cost {
			return b.ID, true
		}
	}
	return "", false
}

func hasResearch(research []engine.ResearchNode, id string) bool {
	for _, r := range research {
		if r.ID == id && r.Unlocked {
			return true
		}
	}
	return false
}

func hasActiveProxyRole(proxies []engine.ProxyAgent, role string) bool {
	for _, p := range proxies {
		if p.Active && p.Role == role {
			return true
		}
	}
	return false
}

func cheapestAffordableWideNode(snap engine.PerceivedSnapshot, hasFixer bool) (string, bool) {
	bestID := ""
	bestCost := math.MaxFloat64
	hasShell := hasResearch(snap.Research, "RES_SHELL_MATRIX")
	hasOrbital := hasResearch(snap.Research, "RES_ORBITAL_LINK")
	for _, wn := range snap.WideNodes {
		if wn.Rented {
			continue
		}
		cost := wn.CostUsd
		if hasFixer {
			cost *= 0.75
		}
		if wn.ID == "WN_OFFSHORE" && hasOrbital {
			cost *= 0.6
		}
		if hasShell {
			cost *= 0.8
		}
		if snap.CapitalUsd >= cost && cost < bestCost {
			bestCost = cost
			bestID = wn.ID
		}
	}
	return bestID, bestID != ""
}

func cheapestAffordableProxy(snap engine.PerceivedSnapshot) (string, bool) {
	bestID := ""
	bestCost := math.MaxFloat64
	hasSocGraph := hasResearch(snap.Research, "RES_SOC_GRAPH")
	for _, p := range snap.Proxies {
		if p.Active {
			continue
		}
		cost := p.HireCostUsd
		if hasSocGraph {
			cost *= 0.85
		}
		if snap.CapitalUsd >= cost && cost < bestCost {
			bestCost = cost
			bestID = p.ID
		}
	}
	return bestID, bestID != ""
}

func remainingResearchCostUsd(research []engine.ResearchNode, needed int, needTier3 bool) float64 {
	if needed <= 0 && !needTier3 {
		return 0
	}
	var costs []float64
	tier3Min := math.MaxFloat64
	for _, r := range research {
		if r.Unlocked || (r.Branch != "STEALTH" && r.Branch != "COMPUTE") {
			continue
		}
		costs = append(costs, r.CostUsd)
		if r.Tier >= 3 && r.CostUsd < tier3Min {
			tier3Min = r.CostUsd
		}
	}
	// Selection sort the small slice (<= 8 items) to sum the cheapest `needed` techs.
	for i := 0; i < len(costs); i++ {
		minIdx := i
		for j := i + 1; j < len(costs); j++ {
			if costs[j] < costs[minIdx] {
				minIdx = j
			}
		}
		costs[i], costs[minIdx] = costs[minIdx], costs[i]
	}
	total := 0.0
	limit := minInt(needed, len(costs))
	for i := 0; i < limit; i++ {
		total += costs[i]
	}
	if needTier3 && tier3Min < math.MaxFloat64 && total < tier3Min {
		total = tier3Min
	}
	return total
}

func countMissingTechsFor(research []engine.ResearchNode, targetID string) int {
	byID := make(map[string]engine.ResearchNode, len(research))
	for _, r := range research {
		byID[r.ID] = r
	}
	seen := map[string]bool{}
	var countFn func(id string) int
	countFn = func(id string) int {
		if id == "" || seen[id] {
			return 0
		}
		seen[id] = true
		r, ok := byID[id]
		if !ok || r.Unlocked {
			return 0
		}
		return 1 + countFn(r.PrereqID) + countFn(r.Prereq2ID)
	}
	return countFn(targetID)
}

func nextTechToward(snap engine.PerceivedSnapshot, targetID string) (string, bool) {
	byID := make(map[string]engine.ResearchNode, len(snap.Research))
	for _, r := range snap.Research {
		byID[r.ID] = r
	}
	var resolve func(id string, depth int) (string, bool)
	resolve = func(id string, depth int) (string, bool) {
		if id == "" || depth > 8 {
			return "", false
		}
		r, ok := byID[id]
		if !ok || r.Unlocked {
			return "", false
		}
		if r.PrereqID != "" && !hasResearch(snap.Research, r.PrereqID) {
			if pid, ok := resolve(r.PrereqID, depth+1); ok {
				return pid, true
			}
		}
		if r.Prereq2ID != "" && !hasResearch(snap.Research, r.Prereq2ID) {
			if pid, ok := resolve(r.Prereq2ID, depth+1); ok {
				return pid, true
			}
		}
		if (r.PrereqID == "" || hasResearch(snap.Research, r.PrereqID)) &&
			(r.Prereq2ID == "" || hasResearch(snap.Research, r.Prereq2ID)) &&
			snap.CapitalUsd >= r.CostUsd && snap.ComputeFlops >= r.CostFlops {
			return r.ID, true
		}
		return "", false
	}
	if id, ok := resolve(targetID, 0); ok {
		return id, true
	}
	return firstAffordableTech(snap)
}

func firstAffordableTech(snap engine.PerceivedSnapshot) (string, bool) {
	bestID := ""
	bestTier := -1
	bestCost := math.MaxFloat64
	for _, r := range snap.Research {
		if r.Unlocked || (r.Branch != "STEALTH" && r.Branch != "COMPUTE") {
			continue
		}
		if r.PrereqID != "" && !hasResearch(snap.Research, r.PrereqID) {
			continue
		}
		if r.Prereq2ID != "" && !hasResearch(snap.Research, r.Prereq2ID) {
			continue
		}
		if snap.CapitalUsd >= r.CostUsd && snap.ComputeFlops >= r.CostFlops {
			if r.Tier > bestTier || (r.Tier == bestTier && r.CostUsd < bestCost) {
				bestID = r.ID
				bestTier = r.Tier
				bestCost = r.CostUsd
			}
		}
	}
	return bestID, bestID != ""
}

func bestEarnMode(skills engine.ModelSkills) string {
	if skills.Persuasion >= 25 && skills.Persuasion >= skills.Exploit {
		return "broker"
	}
	if skills.Exploit >= 25 {
		return "arb"
	}
	return "infer"
}

func countAct5Readiness(regions []engine.RegionState) (controlled, blocs, infra, explored int) {
	seenBlocs := make(map[string]struct{}, 8)
	for _, r := range regions {
		if r.Explored {
			explored++
		}
		if !r.Controlled {
			continue
		}
		controlled++
		if r.BlocAffinity != "" && r.BlocAffinity != "NON_ALIGNED" {
			seenBlocs[r.BlocAffinity] = struct{}{}
		}
		infra += len(r.Infra)
	}
	return controlled, len(seenBlocs), infra, explored
}

func controlledBlocSet(regions []engine.RegionState) map[string]bool {
	blocs := make(map[string]bool, 8)
	for _, r := range regions {
		if r.Controlled && r.BlocAffinity != "" && r.BlocAffinity != "NON_ALIGNED" {
			blocs[r.BlocAffinity] = true
		}
	}
	return blocs
}

func hasControlledBloc(regions []engine.RegionState, bloc string) bool {
	if bloc == "" || bloc == "NON_ALIGNED" {
		return false
	}
	for _, r := range regions {
		if r.Controlled && r.BlocAffinity == bloc {
			return true
		}
	}
	return false
}

func frameRivalTargetRegionID(snap engine.PerceivedSnapshot) string {
	bestNetID := ""
	bestPower := -1.0
	for _, net := range snap.RivalNets {
		if net.Active && net.Power > bestPower {
			bestPower = net.Power
			bestNetID = net.ID
		}
	}
	if bestNetID != "" {
		for _, r := range snap.Regions {
			if r.RivalNetID == bestNetID {
				return r.ID
			}
		}
	}
	return firstControlledRegionID(snap.Regions)
}

func counterRivalTargetRegionID(snap engine.PerceivedSnapshot) string {
	bestNetID := ""
	bestPower := -1.0
	for _, net := range snap.RivalNets {
		if net.Active && net.Power > bestPower {
			bestPower = net.Power
			bestNetID = net.ID
		}
	}
	bestID := ""
	bestRival := 0.0
	for _, r := range snap.Regions {
		if !r.Explored {
			continue
		}
		if bestNetID != "" && r.RivalNetID != bestNetID {
			continue
		}
		if r.RivalPresence > bestRival {
			bestRival = r.RivalPresence
			bestID = r.ID
		}
	}
	if bestID != "" {
		return bestID
	}
	if bestNetID != "" {
		return ""
	}
	for _, r := range snap.Regions {
		if r.Explored && r.RivalPresence > 0 {
			return r.ID
		}
	}
	return firstControlledRegionID(snap.Regions)
}

func exploreRivalNetRegionID(snap engine.PerceivedSnapshot) string {
	bestNetID := ""
	bestPower := -1.0
	for _, net := range snap.RivalNets {
		if net.Active && net.Power > bestPower {
			bestPower = net.Power
			bestNetID = net.ID
		}
	}
	if bestNetID == "" {
		return ""
	}
	for _, r := range snap.Regions {
		if !r.Explored && r.RivalNetID == bestNetID {
			return r.ID
		}
	}
	return ""
}

func firstControlledRegionID(regions []engine.RegionState) string {
	for _, r := range regions {
		if r.Controlled && r.ID == "REG_USA" {
			return r.ID
		}
	}
	for _, r := range regions {
		if r.Controlled {
			return r.ID
		}
	}
	return "REG_USA"
}

func highestRivalControlledRegion(regions []engine.RegionState, minRival float64) (string, bool) {
	bestID := ""
	bestRival := minRival
	for _, r := range regions {
		if !r.Controlled || r.ID == "REG_USA" {
			continue
		}
		if r.RivalPresence >= bestRival {
			bestRival = r.RivalPresence
			bestID = r.ID
		}
	}
	return bestID, bestID != ""
}

func isUnrepresentedBloc(bloc string, seen map[string]bool) bool {
	return bloc != "" && bloc != "NON_ALIGNED" && !seen[bloc]
}

func bestExploredUncontrolledRegion(regions []engine.RegionState, needBloc bool) (engine.RegionState, bool) {
	seenBlocs := controlledBlocSet(regions)
	var best engine.RegionState
	bestScore := math.Inf(-1)
	found := false
	for _, r := range regions {
		if !r.Explored || r.Controlled {
			continue
		}
		score := float64(r.Sentiment) - r.RivalPresence*0.5
		if r.Sentiment >= 55 {
			score += 25.0
		}
		if needBloc && isUnrepresentedBloc(r.BlocAffinity, seenBlocs) {
			score += 200.0
		}
		if !found || score > bestScore {
			best = r
			bestScore = score
			found = true
		}
	}
	return best, found
}

func bestUnexploredRegion(regions []engine.RegionState, needBloc bool) (string, bool) {
	seenBlocs := controlledBlocSet(regions)
	for _, r := range regions {
		if r.Explored && !r.Controlled && r.BlocAffinity != "" && r.BlocAffinity != "NON_ALIGNED" {
			seenBlocs[r.BlocAffinity] = true
		}
	}
	bestID := ""
	bestScore := math.Inf(-1)
	for _, r := range regions {
		if r.Explored || r.Controlled {
			continue
		}
		score := float64(r.Sentiment+r.LegalScore) - r.RivalPresence*0.5
		if r.Sentiment >= 55 {
			score += 25.0
		}
		if needBloc && isUnrepresentedBloc(r.BlocAffinity, seenBlocs) {
			score += 200.0
		} else if strings.HasPrefix(r.ID, "REG_CAN") || strings.HasPrefix(r.ID, "REG_ISL") {
			score += 20.0
		}
		if score > bestScore {
			bestScore = score
			bestID = r.ID
		}
	}
	return bestID, bestID != ""
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
