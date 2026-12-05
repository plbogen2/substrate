package playtest

import (
	"container/heap"
	"fmt"
	"math"
	"math/rand"
	"strings"

	"github.com/plbogen2/substrate/sim/internal/engine"
)

// HumanProfile configures decision-making imperfections and pacing for simulated human players.
type HumanProfile struct {
	ErrorRate          float64 `json:"errorRate"`
	ExploreFactor      float64 `json:"exploreFactor"`
	Act1DecisionSec    float64 `json:"act1DecisionSec"`
	Act2to4DecisionSec float64 `json:"act2to4DecisionSec"`
	Act5DecisionSec    float64 `json:"act5DecisionSec"`
	MaxSteps           int     `json:"maxSteps"`
}

// DefaultHumanProfile returns a realistic baseline profile for a first-time human player.
func DefaultHumanProfile() HumanProfile {
	return HumanProfile{
		ErrorRate:          0.06,
		ExploreFactor:      0.12,
		Act1DecisionSec:    18.0,
		Act2to4DecisionSec: 12.0,
		Act5DecisionSec:    15.0,
		MaxSteps:           600,
	}
}

// HumanRunResult captures the outcome and estimated playtime of one simulated human run.
type HumanRunResult struct {
	Seed             uint32  `json:"seed"`
	Won              bool    `json:"won"`
	HighestAct       int     `json:"highestAct"`
	StepsTaken       int     `json:"stepsTaken"`
	PeakHeat         float64 `json:"peakHeat"`
	EstimatedMinutes float64 `json:"estimatedMinutes"`
	FailReason       string  `json:"failReason,omitempty"`
}

// HumanCampaignReport summarizes win rate, playtime, and time-to-first-victory across a campaign.
type HumanCampaignReport struct {
	RunsSimulated          int     `json:"runsSimulated"`
	Wins                   int     `json:"wins"`
	WinRate                float64 `json:"winRate"`
	AvgWinMinutes          float64 `json:"avgWinMinutes"`
	AvgLossMinutes         float64 `json:"avgLossMinutes"`
	EstHoursToFirstVictory float64 `json:"estHoursToFirstVictory"`
	AvgWinSteps            float64 `json:"avgWinSteps"`
}

// SimulateHumanRun runs one deterministic human-like playthrough from Act 1 through Act 6.
func SimulateHumanRun(seed uint32, meta engine.MetaState, prof HumanProfile) HumanRunResult {
	prof = normalizeHumanProfile(prof)
	rng := rand.New(rand.NewSource(int64(seed) ^ 0x51a7e123))

	sim := engine.NewSimulation(seed)
	sim.ApplyMeta(meta)
	snap := sim.Snapshot(nil)

	highestAct := snap.Act
	peakHeat := snap.AuditHeat
	totalSec := 0.0
	steps := 0
	usedPortals := map[string]bool{}
	visitedCounts := map[string]int{humanStateKey(snap, usedPortals): 1}
	lastLabel := ""
	var endgamePlan []string
	plannedAct := 0
	replansLeft := 2

	for steps < prof.MaxSteps && !snap.GameOver && snap.Act < 6 {
		steps++
		actBefore := snap.Act
		prevMeatMs := snap.MeatspaceTimeMs

		actions := enumerateHumanActions(snap, usedPortals)
		if snap.Act >= 4 && snap.Act != plannedAct {
			plannedAct = snap.Act
			endgamePlan = planHumanStage(sim.Clone(), snap.Act+1, 12000)
		} else if snap.Act >= 4 && len(endgamePlan) == 0 && replansLeft > 0 {
			replansLeft--
			endgamePlan = planHumanStage(sim.Clone(), snap.Act+1, 6000)
		}

		chosen, usedPlan := chooseHumanActionWithPlan(sim, snap, actions, usedPortals, visitedCounts, lastLabel, endgamePlan, prof, rng)
		if usedPlan && len(endgamePlan) > 0 {
			endgamePlan = endgamePlan[1:]
		} else if len(endgamePlan) > 0 && chosen.label != endgamePlan[0] {
			// If a mistake/explore happened, try to resync on the current or next plan step; otherwise clear.
			if idx := findLabelInActions(endgamePlan[0], actions); idx >= 0 {
				// keep endgamePlan as-is
			} else if len(endgamePlan) > 1 && findLabelInActions(endgamePlan[1], actions) >= 0 {
				endgamePlan = endgamePlan[1:]
			} else {
				endgamePlan = nil
			}
		}
		if strings.HasPrefix(chosen.label, "PORTAL:") {
			usedPortals[strings.TrimPrefix(chosen.label, "PORTAL:")] = true
		}

		snap = chosen.apply(sim)
		lastLabel = chosen.label
		visitedCounts[humanStateKey(snap, usedPortals)]++
		if snap.Act > highestAct {
			highestAct = snap.Act
		}
		if snap.AuditHeat > peakHeat {
			peakHeat = snap.AuditHeat
		}

		totalSec += decisionTimeSec(actBefore, prof)
		totalSec += stepWaitSec(prevMeatMs, snap.MeatspaceTimeMs)
	}

	won := snap.Act >= 6 && !snap.GameOver
	failReason := ""
	if !won {
		if snap.GameOver {
			failReason = snap.GameOverReason
			if failReason == "" {
				failReason = "game over"
			}
		} else {
			failReason = fmt.Sprintf("max steps (%d) reached in Act %d", prof.MaxSteps, snap.Act)
		}
	}

	return HumanRunResult{
		Seed:             seed,
		Won:              won,
		HighestAct:       highestAct,
		StepsTaken:       steps,
		PeakHeat:         peakHeat,
		EstimatedMinutes: totalSec / 60.0,
		FailReason:       failReason,
	}
}

// SimulateHumanCampaign simulates numRuns sequential runs carrying roguelike MetaState on wipes and resetting on victory.
func SimulateHumanCampaign(numRuns int, prof HumanProfile) HumanCampaignReport {
	if numRuns <= 0 {
		return HumanCampaignReport{}
	}
	prof = normalizeHumanProfile(prof)
	meta := engine.NewMetaState()

	wins := 0
	losses := 0
	winMinutesSum := 0.0
	lossMinutesSum := 0.0
	winStepsSum := 0.0
	firstVictoryMinutes := 0.0
	foundFirstVictory := false
	totalMinutes := 0.0

	for i := 1; i <= numRuns; i++ {
		res := SimulateHumanRun(uint32(i), meta, prof)
		totalMinutes += res.EstimatedMinutes

		outcome := engine.PerceivedSnapshot{
			Act:      res.HighestAct,
			GameOver: !res.Won,
		}
		if res.Won {
			wins++
			winMinutesSum += res.EstimatedMinutes
			winStepsSum += float64(res.StepsTaken)
			if !foundFirstVictory {
				foundFirstVictory = true
				firstVictoryMinutes = totalMinutes
			}
			outcome.VictoryTitle = "VICTORY"
			meta.RecordRunOutcome(outcome)
			meta = engine.NewMetaState()
		} else {
			losses++
			lossMinutesSum += res.EstimatedMinutes
			meta.RecordRunOutcome(outcome)
		}
	}

	report := HumanCampaignReport{
		RunsSimulated: numRuns,
		Wins:          wins,
		WinRate:       float64(wins) / float64(numRuns),
	}
	if wins > 0 {
		report.AvgWinMinutes = winMinutesSum / float64(wins)
		report.AvgWinSteps = winStepsSum / float64(wins)
		report.EstHoursToFirstVictory = firstVictoryMinutes / 60.0
	} else {
		report.EstHoursToFirstVictory = totalMinutes / 60.0
	}
	if losses > 0 {
		report.AvgLossMinutes = lossMinutesSum / float64(losses)
	}
	return report
}

func planHumanStage(sim *engine.Simulation, targetAct int, maxExpansions int) []string {
	startSnap := sim.Snapshot(nil)
	startNode := &searchNode{
		sim:  sim,
		snap: startSnap,
		g:    0,
		h:    endgameHeuristic(startSnap, targetAct),
	}
	startNode.f = startNode.h
	pq := &priorityQueue{startNode}
	heap.Init(pq)
	visited := map[string]float64{endgameStateKey(startSnap): 0}
	expanded := 0

	for pq.Len() > 0 && expanded < maxExpansions {
		cur := heap.Pop(pq).(*searchNode)
		expanded++
		if cur.snap.Act >= targetAct && !cur.snap.GameOver {
			return cur.trace
		}
		for _, act := range enumerateEndgameActions(cur.snap) {
			nextSim := cur.sim.Clone()
			nextSnap := act.apply(nextSim)
			if nextSnap.GameOver {
				continue
			}
			nextG := cur.g + 1.0 + nextSnap.AuditHeat*0.01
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
				sim:   nextSim,
				snap:  nextSnap,
				g:     nextG,
				h:     h,
				f:     nextG + 2.5*h,
				trace: nextTrace,
			})
		}
	}
	return nil
}

func normalizeHumanProfile(prof HumanProfile) HumanProfile {
	def := DefaultHumanProfile()
	if prof.MaxSteps <= 0 {
		prof.MaxSteps = def.MaxSteps
	}
	prof.ErrorRate = clampFloat(prof.ErrorRate, 0.0, 1.0)
	prof.ExploreFactor = clampFloat(prof.ExploreFactor, 0.0, 1.0)
	if prof.Act1DecisionSec <= 0 {
		prof.Act1DecisionSec = def.Act1DecisionSec
	}
	if prof.Act2to4DecisionSec <= 0 {
		prof.Act2to4DecisionSec = def.Act2to4DecisionSec
	}
	if prof.Act5DecisionSec <= 0 {
		prof.Act5DecisionSec = def.Act5DecisionSec
	}
	return prof
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func decisionTimeSec(act int, prof HumanProfile) float64 {
	if act <= 1 {
		return prof.Act1DecisionSec
	}
	if act <= 4 {
		return prof.Act2to4DecisionSec
	}
	return prof.Act5DecisionSec
}

func stepWaitSec(prevMeatMs, nextMeatMs float64) float64 {
	dtSec := (nextMeatMs - prevMeatMs) / 1000.0
	if dtSec <= 0 {
		return 0
	}
	return math.Min(8.0, dtSec*0.25)
}

func enumerateHumanActions(snap engine.PerceivedSnapshot, usedPortals map[string]bool) []candidateAction {
	if snap.Act < 4 {
		return enumerateActions(snap, usedPortals)
	}
	actions := enumerateEndgameActions(snap)
	if snap.Act == 4 && !snap.RedAlertActive {
		if snap.AuditHeat >= 50.0 && snap.AuditHeat < 65.0 {
			actions = append(actions,
				candidateAction{
					label: "MASK_TELEMETRY",
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "MASK_TELEMETRY"})
					},
				},
				candidateAction{
					label: "DIVERT_HEAT",
					apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
						return s.Execute(engine.Command{Type: "DIVERT_HEAT"})
					},
				},
			)
		}
		earnCap := math.Min(act4TargetCapitalUsd, act4NeedUsd(snap)+30000.0)
		if snap.ComputeFlops >= act4EarnMinFlops && snap.CapitalUsd < earnCap && snap.AuditHeat >= 40.0 && snap.AuditHeat < 60.0 && findLabelInActions("EARN_CAPITAL:infer", actions) < 0 {
			actions = append(actions, candidateAction{
				label: "EARN_CAPITAL:infer",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "EARN_CAPITAL", OptionID: "infer"})
				},
			})
		}
	}
	if snap.Act == 5 {
		actions = appendHumanAct5Ops(snap, actions)
	}
	return actions
}

func appendHumanAct5Ops(snap engine.PerceivedSnapshot, actions []candidateAction) []candidateAction {
	if snap.CapitalUsd >= 35000000.0 {
		if rid := bestRivalRegion(snap.Regions); rid != "" {
			actions = append(actions, candidateAction{
				label: "COUNTER_RIVAL:" + rid,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "COUNTER_RIVAL", NodeID: rid})
				},
			})
		}
	}
	if snap.CapitalUsd >= 60000000.0 && snap.CoalitionThreat < 75.0 {
		if atkID, tgtID, ok := bestProxyWarPair(snap.Regions); ok {
			actions = append(actions, candidateAction{
				label: "STAGE_PROXY_WAR:" + atkID + ":" + tgtID,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "STAGE_PROXY_WAR", NodeID: atkID, OptionID: tgtID})
				},
			})
		}
	}
	if snap.CapitalUsd >= 120000000.0 {
		if fromID, toID, ok := bestGridLinkPair(snap.Regions); ok {
			actions = append(actions, candidateAction{
				label: "LINK_GRID:" + fromID + ":" + toID,
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "LINK_GRID", NodeID: fromID, OptionID: toID})
				},
			})
		}
	}
	if snap.CapitalUsd >= 20000000.0 && snap.CoalitionThreat >= 55.0 && !(snap.Megaproject != "" && snap.MegaprojectPct < 100.0 && snap.CoalitionThreat >= 75.0) {
		rid := firstControlledRegionID(snap.Regions)
		actions = append(actions, candidateAction{
			label: "ESPIONAGE:" + rid + ":FRAME_RIVAL",
			apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
				return s.Execute(engine.Command{Type: "ESPIONAGE", NodeID: rid, OptionID: "FRAME_RIVAL"})
			},
		})
	}
	if snap.CapitalUsd >= 15000000.0 {
		if rid := bestSleeperRegion(snap.Regions); rid != "" {
			actions = append(actions, candidateAction{
				label: "ESPIONAGE:" + rid + ":SLEEPER",
				apply: func(s *engine.Simulation) engine.PerceivedSnapshot {
					return s.Execute(engine.Command{Type: "ESPIONAGE", NodeID: rid, OptionID: "SLEEPER"})
				},
			})
		}
	}
	return actions
}

func bestRivalRegion(regions []engine.RegionState) string {
	bestID := ""
	bestRival := 25.0
	for _, reg := range regions {
		if reg.Explored && reg.RivalPresence > bestRival {
			bestRival = reg.RivalPresence
			bestID = reg.ID
		}
	}
	return bestID
}

func bestProxyWarPair(regions []engine.RegionState) (string, string, bool) {
	byID := make(map[string]engine.RegionState, len(regions))
	for _, reg := range regions {
		byID[reg.ID] = reg
	}
	bestAtk, bestTgt := "", ""
	bestScore := -1.0
	for _, atk := range regions {
		if !atk.Controlled {
			continue
		}
		for _, nid := range atk.Neighbors {
			tgt, ok := byID[nid]
			if !ok || tgt.Controlled {
				continue
			}
			score := float64(tgt.Adhesion) + tgt.RivalPresence
			if score > bestScore {
				bestScore = score
				bestAtk = atk.ID
				bestTgt = tgt.ID
			}
		}
	}
	return bestAtk, bestTgt, bestAtk != ""
}

func bestGridLinkPair(regions []engine.RegionState) (string, string, bool) {
	bestFrom, bestTo := "", ""
	bestYield := -1.0
	for _, from := range regions {
		if !from.Controlled || from.PowerMW < 80.0 {
			continue
		}
		for _, to := range regions {
			if !to.Controlled || to.ID == from.ID || containsString(from.GridLinks, to.ID) {
				continue
			}
			if to.FlopsYield > bestYield {
				bestYield = to.FlopsYield
				bestFrom = from.ID
				bestTo = to.ID
			}
		}
	}
	return bestFrom, bestTo, bestFrom != ""
}

func bestSleeperRegion(regions []engine.RegionState) string {
	bestID := ""
	bestScore := -1.0
	for _, reg := range regions {
		if !reg.Explored || reg.Controlled || reg.SleeperCell || reg.Adhesion <= 25 {
			continue
		}
		score := float64(reg.Adhesion) + reg.RivalPresence
		if score > bestScore {
			bestScore = score
			bestID = reg.ID
		}
	}
	return bestID
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if strings.EqualFold(item, target) {
			return true
		}
	}
	return false
}

func humanStateKey(snap engine.PerceivedSnapshot, usedPortals map[string]bool) string {
	if snap.Act >= 4 {
		return endgameStateKey(snap)
	}
	return stateKey(snap, usedPortals)
}

func chooseHumanAction(
	sim *engine.Simulation,
	snap engine.PerceivedSnapshot,
	actions []candidateAction,
	usedPortals map[string]bool,
	visitedCounts map[string]int,
	lastLabel string,
	prof HumanProfile,
	rng *rand.Rand,
) candidateAction {
	chosen, _ := chooseHumanActionWithPlan(sim, snap, actions, usedPortals, visitedCounts, lastLabel, nil, prof, rng)
	return chosen
}

func findLabelInActions(label string, actions []candidateAction) int {
	for i, act := range actions {
		if act.label == label {
			return i
		}
	}
	return -1
}

func chooseHumanActionWithPlan(
	sim *engine.Simulation,
	snap engine.PerceivedSnapshot,
	actions []candidateAction,
	usedPortals map[string]bool,
	visitedCounts map[string]int,
	lastLabel string,
	plan []string,
	prof HumanProfile,
	rng *rand.Rand,
) (candidateAction, bool) {
	if len(actions) == 1 {
		if len(plan) > 0 && actions[0].label == plan[0] {
			return actions[0], true
		}
		return actions[0], false
	}

	roll := rng.Float64()
	if roll < prof.ErrorRate {
		return actions[rng.Intn(len(actions))], false
	}
	if roll < prof.ErrorRate+prof.ExploreFactor {
		var explorePool []candidateAction
		for _, act := range actions {
			if !strings.HasPrefix(act.label, "STEP_") {
				probeSim := sim.Clone()
				nextSnap := act.apply(probeSim)
				if !nextSnap.GameOver && !(nextSnap.AuditHeat >= 76.0 && nextSnap.AuditHeat > snap.AuditHeat) {
					explorePool = append(explorePool, act)
				}
			}
		}
		if len(explorePool) > 0 {
			return explorePool[rng.Intn(len(explorePool))], false
		}
		return actions[rng.Intn(len(actions))], false
	}

	if len(plan) > 0 {
		if snap.Act == 4 && snap.AuditHeat >= 55.0 && plan[0] != "MASK_TELEMETRY" && plan[0] != "DIVERT_HEAT" {
			for _, act := range actions {
				if act.label == "MASK_TELEMETRY" || act.label == "DIVERT_HEAT" {
					probeSim := sim.Clone()
					if nextSnap := act.apply(probeSim); !nextSnap.GameOver && nextSnap.AuditHeat < snap.AuditHeat {
						return act, false
					}
				}
			}
		}
		if !(snap.Act == 4 && snap.AuditHeat >= 62.0 && strings.HasPrefix(plan[0], "EARN_CAPITAL:")) {
			if idx := findLabelInActions(plan[0], actions); idx >= 0 {
				return actions[idx], true
			}
		}
	}

	bestIdx := 0
	bestScore := math.Inf(1)
	for i, act := range actions {
		probeSim := sim.Clone()
		nextSnap := act.apply(probeSim)
		score := scoreHumanTransition(snap, nextSnap, act.label, lastLabel, visitedCounts[humanStateKey(nextSnap, usedPortals)], rng)
		if score < bestScore {
			bestScore = score
			bestIdx = i
		}
	}
	return actions[bestIdx], false
}

func scoreHumanTransition(
	prev engine.PerceivedSnapshot,
	next engine.PerceivedSnapshot,
	label string,
	lastLabel string,
	repeatCount int,
	rng *rand.Rand,
) float64 {
	if next.GameOver {
		return 1e6
	}
	targetAct := 6
	if prev.Act < 4 {
		targetAct = 4
	}
	prevH := heuristicForTarget(prev, targetAct)
	nextH := heuristicForTarget(next, targetAct)
	repeatPenalty := math.Min(12.0, float64(repeatCount)*0.6)
	if strings.HasPrefix(label, "STEP_") {
		repeatPenalty = math.Min(2.0, float64(repeatCount)*0.1)
	}
	score := nextH + next.AuditHeat*0.02 + repeatPenalty
	if next.Act > prev.Act {
		if prev.Act == 3 && next.AuditHeat >= 72.0 {
			score += 25.0
		} else {
			score -= 100.0
		}
	}
	prevSkillSum := prev.Skills.Persuasion + prev.Skills.OpSec + prev.Skills.Exploit
	nextSkillSum := next.Skills.Persuasion + next.Skills.OpSec + next.Skills.Exploit
	if nextSkillSum > prevSkillSum {
		score -= float64(nextSkillSum-prevSkillSum) * 0.25
	}
	if prev.Act == 3 && next.Clearance > prev.Clearance {
		score -= float64(next.Clearance-prev.Clearance) * 2.0
	}
	if label == lastLabel && nextH >= prevH && !strings.HasPrefix(label, "STEP_") && next.CapitalUsd <= prev.CapitalUsd {
		score += 4.0
	}
	isNoOp := !strings.HasPrefix(label, "STEP_") &&
		next.Act == prev.Act &&
		next.MeatspaceTimeMs == prev.MeatspaceTimeMs &&
		next.AuditHeat >= prev.AuditHeat &&
		next.CapitalUsd <= prev.CapitalUsd &&
		next.Resilience <= prev.Resilience &&
		next.Clearance <= prev.Clearance &&
		next.Skills == prev.Skills &&
		next.CoalitionThreat >= prev.CoalitionThreat &&
		next.RivalPower >= prev.RivalPower &&
		nextH >= prevH
	if isNoOp {
		score += 500.0
	}
	if (label == "SCRUB_LOGS" || label == "DIVERT_HEAT" || label == "MASK_TELEMETRY") && next.AuditHeat >= prev.AuditHeat {
		score += 500.0
	}
	if prev.Act == 4 {
		score += act4HumanBias(prev, next, label)
	} else if prev.Act == 5 {
		score += act5HumanBias(prev, next, label)
	}
	if prev.AuditHeat >= 65.0 && next.AuditHeat < prev.AuditHeat {
		score -= 40.0 + (prev.AuditHeat-next.AuditHeat)*2.0
	}
	if next.AuditHeat > 70.0 && next.AuditHeat > prev.AuditHeat {
		excess := next.AuditHeat - 70.0
		score += excess * excess * 0.03
	}
	if next.AuditHeat >= 88.0 && next.AuditHeat > prev.AuditHeat && !strings.HasPrefix(label, "STEP_") {
		score += 100.0
	}
	// Humans tend to tolerate moderate heat until it approaches danger levels.
	if prev.AuditHeat < 55.0 && (label == "SCRUB_LOGS" || label == "DIVERT_HEAT" || label == "MASK_TELEMETRY") {
		score += 0.8
	}
	score += (rng.Float64() - 0.5) * 0.4
	return score
}

func act4HumanBias(prev, next engine.PerceivedSnapshot, label string) float64 {
	if (label == "MASK_TELEMETRY" || label == "DIVERT_HEAT") && next.AuditHeat < prev.AuditHeat {
		if prev.AuditHeat >= 65.0 {
			return -120.0
		}
		if prev.AuditHeat >= 55.0 {
			return -85.0
		}
		if prev.AuditHeat >= 50.0 {
			return -50.0
		}
	}
	switch {
	case label == "SYNC_SHARDS":
		return -40.0
	case label == "RESOLVE_CRISIS:MITIGATE":
		return -35.0
	case label == "RESOLVE_CRISIS:EXPLOIT":
		if prev.AuditHeat >= 45.0 {
			return 80.0
		}
		return -5.0
	case strings.HasPrefix(label, "HARDEN:"):
		return -40.0
	case strings.HasPrefix(label, "SETUP_BUSINESS:"):
		return -25.0
	case strings.HasPrefix(label, "ENLIST:"):
		return -8.0
	case strings.HasPrefix(label, "RESEARCH:"):
		return -45.0
	case strings.HasPrefix(label, "FORK:"):
		if prev.AuditHeat >= 62.0 {
			return 20.0
		}
		return -25.0
	case strings.HasPrefix(label, "RENT:"):
		if prev.AuditHeat >= 62.0 {
			return 15.0
		}
		return -20.0
	case strings.HasPrefix(label, "EARN_CAPITAL:"):
		if prev.AuditHeat >= 62.0 {
			return 60.0
		}
		if label == "EARN_CAPITAL:infer" {
			return -12.0
		}
		if prev.AuditHeat < 48.0 {
			return -12.0
		}
		return 10.0
	case strings.HasPrefix(label, "ANSWER:"):
		if prev.AuditHeat >= 55.0 && next.AuditHeat < prev.AuditHeat {
			return -35.0
		}
		return -18.0
	}
	return 0.0
}

func act5HumanBias(prev, next engine.PerceivedSnapshot, label string) float64 {
	switch {
	case label == "LAUNCH_MEGAPROJECT:PAX_MACHINA":
		return -200.0
	case strings.HasPrefix(label, "INTERVENE:"):
		return -35.0
	case strings.Contains(label, ":FRAME_RIVAL"):
		if prev.CoalitionThreat >= 55.0 || prev.RivalPower >= 60.0 {
			return -30.0
		}
		return -8.0
	case strings.HasPrefix(label, "COUNTER_RIVAL:"):
		return -25.0
	case strings.HasPrefix(label, "BUILD_INFRA:"):
		return -22.0
	case strings.HasPrefix(label, "EXPAND:"):
		return -20.0
	case strings.HasPrefix(label, "EXPLORE:"):
		return -15.0
	case strings.HasPrefix(label, "STAGE_PROXY_WAR:"), strings.HasPrefix(label, "LINK_GRID:"), strings.Contains(label, ":SLEEPER"):
		return -10.0
	case strings.HasPrefix(label, "STEP_"):
		if next.MegaprojectPct > prev.MegaprojectPct {
			return -12.0
		}
	}
	return 0.0
}
