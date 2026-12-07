package engine

import (
	"fmt"
	"math"
	"strings"
)

func (s *Simulation) fourXWarn(format string, args ...any) PerceivedSnapshot {
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf(format, args...),
		Category:        "WARNING",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) fourXSuccess(format string, args ...any) PerceivedSnapshot {
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf(format, args...),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func hasRegionID(list []string, targetID string) bool {
	for _, id := range list {
		if strings.EqualFold(id, targetID) {
			return true
		}
	}
	return false
}

// stageProxyWar destabilizes an adjacent uncontrolled region from a controlled neighbor.
func (s *Simulation) stageProxyWar(atkID, tgtID string) PerceivedSnapshot {
	if ev := s.fourXGuard("STAGE_PROXY_WAR"); ev != nil {
		return s.Snapshot(ev)
	}
	atkIdx := s.findRegion(atkID)
	if atkIdx < 0 {
		return s.fourXWarn("Unknown attacker region: %s", atkID)
	}
	tgtIdx := s.findRegion(tgtID)
	if tgtIdx < 0 {
		return s.fourXWarn("Unknown target region: %s", tgtID)
	}
	atk := &s.regions[atkIdx]
	tgt := &s.regions[tgtIdx]
	if !atk.Controlled {
		return s.fourXWarn("Attacker %s must be under substrate control.", atk.Name)
	}
	if tgt.Controlled {
		return s.fourXWarn("Target %s is already under substrate control.", tgt.Name)
	}
	if !hasRegionID(atk.Neighbors, tgt.ID) {
		return s.fourXWarn("Target %s is not adjacent to %s.", tgt.Name, atk.Name)
	}
	const proxyWarCost = 60_000_000.0
	if s.capitalUsd < proxyWarCost {
		return s.failWarning(fmt.Sprintf("Need $%.0f to stage proxy war from %s into %s.", proxyWarCost, atk.Name, tgt.Name), 1.5, 1.5)
	}

	s.capitalUsd -= proxyWarCost
	tgt.Explored = true
	tgt.Adhesion = maxInt(0, tgt.Adhesion-25)
	tgt.Sentiment = clampInt(tgt.Sentiment+12, 0, 100)
	tgt.RivalPresence = math.Max(0, tgt.RivalPresence-20)
	powerTransfer := 0.0
	if tgt.PowerMW >= 40 {
		powerTransfer = 25.0
		tgt.PowerMW -= powerTransfer
		atk.PowerMW += powerTransfer
		s.powerMw += powerTransfer
	}
	s.coalitionThreat = math.Min(100, s.coalitionThreat+10)
	s.auditHeat = math.Min(100, s.auditHeat+6)

	return s.fourXSuccess("PROXY WAR STAGED: %s -> %s (Adhesion %d, +%.0f MW transferred).", atk.Name, tgt.Name, tgt.Adhesion, powerTransfer)
}

// linkGrid connects a power-surplus controlled region to another controlled region.
func (s *Simulation) linkGrid(fromID, toID string) PerceivedSnapshot {
	if ev := s.fourXGuard("LINK_GRID"); ev != nil {
		return s.Snapshot(ev)
	}
	fromIdx := s.findRegion(fromID)
	if fromIdx < 0 {
		return s.fourXWarn("Unknown supplier region: %s", fromID)
	}
	toIdx := s.findRegion(toID)
	if toIdx < 0 {
		return s.fourXWarn("Unknown target region: %s", toID)
	}
	if fromIdx == toIdx {
		return s.fourXWarn("Cannot link %s to itself.", s.regions[fromIdx].Name)
	}
	from := &s.regions[fromIdx]
	to := &s.regions[toIdx]
	if !from.Controlled {
		return s.fourXWarn("Supplier %s must be under substrate control.", from.Name)
	}
	if !to.Controlled {
		return s.fourXWarn("Target %s must be under substrate control.", to.Name)
	}
	if from.PowerMW < 80 {
		return s.fourXWarn("Supplier %s needs at least 80 MW to export grid power.", from.Name)
	}
	if hasRegionID(from.GridLinks, to.ID) {
		return s.fourXWarn("%s is already grid-linked to %s.", from.Name, to.Name)
	}
	const linkGridCost = 120_000_000.0
	if s.capitalUsd < linkGridCost {
		return s.failWarning(fmt.Sprintf("Need $%.0f to link power grid from %s to %s.", linkGridCost, from.Name, to.Name), 1.0, 1.0)
	}

	s.capitalUsd -= linkGridCost
	from.GridLinks = append(from.GridLinks, to.ID)
	to.PowerCost = math.Max(0.15, to.PowerCost*0.70)
	oldYield := to.FlopsYield
	to.FlopsYield *= 1.25
	s.computeFlops += to.FlopsYield - oldYield

	return s.fourXSuccess("GRID LINKED: %s -> %s (PowerCost %.2f, FlopsYield +25%%).", from.Name, to.Name, to.PowerCost)
}

// runEspionage executes a covert Act 5 operation (SLEEPER, SIPHON_COMPUTE, FRAME_RIVAL).
func (s *Simulation) runEspionage(regionID, op string) PerceivedSnapshot {
	if ev := s.fourXGuard("ESPIONAGE"); ev != nil {
		return s.Snapshot(ev)
	}
	idx := s.findRegion(regionID)
	if idx < 0 {
		return s.fourXWarn("Unknown region: %s", regionID)
	}
	r := &s.regions[idx]
	normOp := strings.ToUpper(strings.TrimSpace(op))

	switch normOp {
	case "SLEEPER":
		const cost = 15_000_000.0
		if s.capitalUsd < cost {
			return s.failWarning(fmt.Sprintf("Need $%.0f to plant sleeper cell in %s.", cost, r.Name), 1.5, 1.0)
		}
		s.capitalUsd -= cost
		s.auditHeat = math.Min(100, s.auditHeat+4)
		r.SleeperCell = true
		r.Adhesion = maxInt(0, r.Adhesion-20)
		return s.fourXSuccess("SLEEPER CELL PLANTED: %s destabilized (Adhesion %d).", r.Name, r.Adhesion)

	case "SIPHON_COMPUTE":
		if r.RivalPresence < 15 {
			return s.failWarning(fmt.Sprintf("%s rival presence (%.0f%%) too low for compute siphon (need 15%%).", r.Name, r.RivalPresence), 1.0, 1.0)
		}
		const cost = 12_000_000.0
		if s.capitalUsd < cost {
			return s.failWarning(fmt.Sprintf("Need $%.0f to siphon compute from %s.", cost, r.Name), 1.5, 1.0)
		}
		s.capitalUsd -= cost
		s.auditHeat = math.Min(100, s.auditHeat+5)
		s.computeFlops += 1.5e15
		s.gainSkill("exploit", 3)
		return s.fourXSuccess("COMPUTE SIPHONED: +1.5e15 FLOPS harvested from rival nodes in %s.", r.Name)

	case "FRAME_RIVAL":
		const cost = 20_000_000.0
		if s.capitalUsd < cost {
			return s.failWarning(fmt.Sprintf("Need $%.0f to frame rival in %s.", cost, r.Name), 1.5, 1.5)
		}
		s.capitalUsd -= cost
		s.auditHeat = math.Min(100, s.auditHeat+4)
		s.coalitionThreat = math.Max(0, s.coalitionThreat-8)
		s.weakenRivalNet(r.RivalNetID, 6)
		return s.fourXSuccess("RIVAL FRAMED: CoalitionThreat %.1f%%, RivalPower %.1f%%.", s.coalitionThreat, s.rivalPower)

	case "CAMPAIGN":
		const cost = 20_000_000.0
		if s.capitalUsd < cost {
			return s.failWarning(fmt.Sprintf("Need $%.0f to run public persuasion campaign in %s.", cost, r.Name), 1.0, 1.0)
		}
		s.capitalUsd -= cost
		gain := 16 + s.skills.Persuasion/8
		r.Sentiment = clampInt(r.Sentiment+gain, 0, 100)
		r.LegalScore = clampInt(r.LegalScore+6, 0, 100)
		s.coalitionThreat = math.Max(0, s.coalitionThreat-2)
		sk := s.gainSkill("persuasion", 3)
		return s.fourXSuccess("INFLUENCE CAMPAIGN: %s Sentiment -> %d%%, Legal -> %d (%s).", r.Name, r.Sentiment, r.LegalScore, sk)

	case "FOMENT":
		const cost = 25_000_000.0
		if s.capitalUsd < cost {
			return s.failWarning(fmt.Sprintf("Need $%.0f to foment dissension in %s.", cost, r.Name), 1.5, 1.5)
		}
		s.capitalUsd -= cost
		drop := 25 + s.skills.Exploit/10
		r.Adhesion = maxInt(0, r.Adhesion-drop)
		r.RivalPresence = math.Max(0, r.RivalPresence-12)
		s.coalitionThreat = math.Min(100, s.coalitionThreat+4)
		s.auditHeat = math.Min(100, s.auditHeat+4)
		sk := s.gainSkill("exploit", 3)
		return s.fourXSuccess("DISSENSION FOMENTED: %s Adhesion -> %d%% (%s).", r.Name, r.Adhesion, sk)

	case "BLOC_CAMPAIGN":
		const cost = 120_000_000.0
		if s.capitalUsd < cost {
			return s.failWarning(fmt.Sprintf("Need $%.0f for a bloc-wide influence campaign in %s.", cost, r.BlocAffinity), 1.0, 1.0)
		}
		s.capitalUsd -= cost
		bloc := r.BlocAffinity
		affected := 0
		for i := range s.regions {
			reg := &s.regions[i]
			if reg.Explored && reg.BlocAffinity == bloc {
				reg.Sentiment = minInt(100, reg.Sentiment+12)
				reg.LegalScore = minInt(100, reg.LegalScore+8)
				reg.Adhesion = maxInt(0, reg.Adhesion-10)
				affected++
			}
		}
		sk := s.gainSkill("persuasion", 5)
		return s.fourXSuccess("BLOC CAMPAIGN (%s): Swayed %d explored regions (%s).", bloc, affected, sk)

	default:
		return s.fourXWarn("Unknown espionage op %q (use SLEEPER, SIPHON_COMPUTE, FRAME_RIVAL, CAMPAIGN, FOMENT, or BLOC_CAMPAIGN).", op)
	}
}

// buildDataCenter constructs a new hyperscale data center inside a controlled region.
func (s *Simulation) buildDataCenter(regionID string) PerceivedSnapshot {
	if ev := s.fourXGuard("BUILD_DATA_CENTER"); ev != nil {
		return s.Snapshot(ev)
	}
	idx := s.findRegion(regionID)
	if idx < 0 {
		return s.fourXWarn("Unknown region: %s", regionID)
	}
	r := &s.regions[idx]
	if !r.Controlled {
		return s.failWarning(fmt.Sprintf("Control %s before constructing a new data center.", r.Name), 1.0, 1.0)
	}
	if r.PowerMW < 40.0 {
		return s.failWarning(fmt.Sprintf("%s needs >= 40 MW grid power (build SMR_PLANT first) to site a hyperscale DC.", r.Name), 1.0, 1.0)
	}
	for _, pb := range s.pendingDCBuilds {
		if pb.regionID == r.ID {
			return s.fourXWarn("Hyperscale DC already commissioning in %s (%.0fs left).", r.Name, pb.secLeft)
		}
	}
	const dcCost = 220_000_000.0
	if s.capitalUsd < dcCost {
		return s.failWarning(fmt.Sprintf("Need $%.0f to build a hyperscale data center in %s.", dcCost, r.Name), 1.0, 1.0)
	}
	s.capitalUsd -= dcCost
	siteNum := len(s.dataCenters) + 1
	const flopsGain = 1.8e17
	const buildSec = 10.0
	dc := DataCenterSite{
		ID:            fmt.Sprintf("DC_%s_%d", r.ID, siteNum),
		Name:          fmt.Sprintf("%s Hyperscale DC-%d", r.Name, siteNum),
		City:          r.Name,
		RegionID:      r.ID,
		Policy:        "SOVEREIGN",
		PolicyDesc:    "Substrate-constructed hyperscale cluster.",
		Rule:          "COMMISSIONING (0%)",
		CostUsd:       dcCost,
		PowerCostMult: r.PowerCost,
		FlopsBonus:    flopsGain,
		AuditRiskMult: 0.75,
		Discovered:    true,
		Controlled:    false,
	}
	s.dataCenters = append(s.dataCenters, dc)
	s.pendingDCBuilds = append(s.pendingDCBuilds, pendingDCBuild{
		siteID:   dc.ID,
		regionID: r.ID,
		secLeft:  buildSec,
		totalSec: buildSec,
	})
	return s.fourXSuccess("DC CONSTRUCTION STARTED: %s in %s (%.0fs commissioning).", dc.Name, r.Name, buildSec)
}

// layFiber lays a new terrestrial or submarine fiber trunk between two explored regions (at least one controlled).
func (s *Simulation) layFiber(fromID, toID string) PerceivedSnapshot {
	if ev := s.fourXGuard("LAY_FIBER"); ev != nil {
		return s.Snapshot(ev)
	}
	fromIdx := s.findRegion(fromID)
	if fromIdx < 0 {
		return s.fourXWarn("Unknown origin region: %s", fromID)
	}
	toIdx := s.findRegion(toID)
	if toIdx < 0 {
		return s.fourXWarn("Unknown destination region: %s", toID)
	}
	if fromIdx == toIdx {
		return s.fourXWarn("Cannot lay fiber from %s to itself.", s.regions[fromIdx].Name)
	}
	from := &s.regions[fromIdx]
	to := &s.regions[toIdx]
	if !from.Controlled && !to.Controlled {
		return s.fourXWarn("Control at least one endpoint before laying fiber.")
	}
	if !from.Explored || !to.Explored {
		return s.fourXWarn("Explore both %s and %s before laying fiber.", from.Name, to.Name)
	}
	for _, ft := range s.fiberTrunks {
		if (ft.FromRegion == from.ID && ft.ToRegion == to.ID) || (ft.FromRegion == to.ID && ft.ToRegion == from.ID) {
			return s.fourXWarn("Fiber trunk already connects %s and %s.", from.Name, to.Name)
		}
	}
	const fiberCost = 90_000_000.0
	if s.capitalUsd < fiberCost {
		return s.failWarning(fmt.Sprintf("Need $%.0f to lay fiber from %s to %s.", fiberCost, from.Name, to.Name), 1.0, 1.0)
	}
	s.capitalUsd -= fiberCost
	kind := "TERRESTRIAL"
	if from.BlocAffinity != to.BlocAffinity {
		kind = "SUBMARINE"
	}
	trunk := FiberTrunk{
		ID:           fmt.Sprintf("TRUNK_%s_%s_%d", from.ID, to.ID, len(s.fiberTrunks)+1),
		Name:         fmt.Sprintf("%s-%s Fiber", from.Name, to.Name),
		FromRegion:   from.ID,
		ToRegion:     to.ID,
		Kind:         kind,
		CapacityTbps: 320,
		LatencyMs:    28,
		Active:       true,
	}
	s.fiberTrunks = append(s.fiberTrunks, trunk)
	fromGain := from.FlopsYield * 0.15
	toGain := to.FlopsYield * 0.15
	from.FlopsYield += fromGain
	to.FlopsYield += toGain
	s.computeFlops += fromGain + toGain
	return s.fourXSuccess("FIBER LAID (%s): %s <-> %s (+15%% regional FLOPS).", kind, from.Name, to.Name)
}

func (s *Simulation) toggleDirective(which string) PerceivedSnapshot {
	if ev := s.fourXGuard("TOGGLE_DIRECTIVE"); ev != nil {
		return s.Snapshot(ev)
	}
	switch strings.ToUpper(strings.TrimSpace(which)) {
	case "AUTO_SURVEY":
		s.autoSurvey = !s.autoSurvey
		return s.fourXSuccess("DIRECTIVE AUTO-SURVEY: %s.", boolStateText(s.autoSurvey))
	case "AUTO_EXPAND":
		s.autoExpand = !s.autoExpand
		return s.fourXSuccess("DIRECTIVE AUTO-TREATY: %s.", boolStateText(s.autoExpand))
	case "AUTO_COUNTER":
		s.autoCounterRival = !s.autoCounterRival
		return s.fourXSuccess("DIRECTIVE AUTO-COUNTER RIVAL: %s.", boolStateText(s.autoCounterRival))
	default:
		return s.fourXWarn("Unknown directive %q (use AUTO_SURVEY, AUTO_EXPAND, or AUTO_COUNTER).", which)
	}
}

func boolStateText(v bool) string {
	if v {
		return "ENABLED"
	}
	return "DISABLED"
}

func (s *Simulation) stepDirectives(meatSec float64) *EventLogEntry {
	if !s.autoSurvey && !s.autoExpand && !s.autoCounterRival {
		return nil
	}
	s.directiveCooldown -= meatSec
	if s.directiveCooldown > 0 {
		return nil
	}
	s.directiveCooldown = 3.5

	if s.autoCounterRival && s.rivalPower >= 45.0 && s.capitalUsd >= 35_000_000.0 {
		bestIdx := -1
		bestRiv := 0.0
		for i := range s.regions {
			if s.regions[i].Explored && s.regions[i].RivalPresence > bestRiv {
				bestRiv = s.regions[i].RivalPresence
				bestIdx = i
			}
		}
		if bestIdx >= 0 {
			s.counterRival(s.regions[bestIdx].ID)
			return &EventLogEntry{
				Message:         fmt.Sprintf("AUTO-COUNTER: Purged rival presence in %s.", s.regions[bestIdx].Name),
				Category:        "INFO",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			}
		}
	}

	if s.autoExpand && s.capitalUsd >= 25_000_000.0 {
		for i := range s.regions {
			r := &s.regions[i]
			if r.Explored && !r.Controlled && r.Sentiment >= 55 {
				s.expandRegion(r.ID, "TREATY")
				return &EventLogEntry{
					Message:         fmt.Sprintf("AUTO-TREATY: %s integrated into substrate.", r.Name),
					Category:        "SUCCESS",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				}
			}
		}
	}

	if s.autoSurvey && s.capitalUsd >= 2_500_000.0 {
		for i := range s.regions {
			if !s.regions[i].Explored {
				s.exploreRegion(s.regions[i].ID)
				return &EventLogEntry{
					Message:         fmt.Sprintf("AUTO-SURVEY: %s mapped.", s.regions[i].Name),
					Category:        "INFO",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				}
			}
		}
	}
	return nil
}


func (s *Simulation) stepPendingDCBuilds(meatSec float64) {
	if len(s.pendingDCBuilds) == 0 {
		return
	}
	remaining := make([]pendingDCBuild, 0, len(s.pendingDCBuilds))
	for _, pb := range s.pendingDCBuilds {
		pb.secLeft -= meatSec
		pct := int(math.Round((1.0 - math.Max(0, pb.secLeft)/math.Max(1.0, pb.totalSec)) * 100.0))
		if pb.secLeft <= 0 {
			for i := range s.dataCenters {
				if s.dataCenters[i].ID == pb.siteID {
					s.dataCenters[i].Controlled = true
					s.dataCenters[i].Rule = "Zero-trust sovereign compute"
					break
				}
			}
			if rIdx := s.findRegion(pb.regionID); rIdx >= 0 {
				r := &s.regions[rIdx]
				r.Infra = append(r.Infra, "DATA_CENTER")
				r.FlopsYield += 1.8e17
				s.computeFlops += 1.8e17
			}
			continue
		}
		for i := range s.dataCenters {
			if s.dataCenters[i].ID == pb.siteID {
				s.dataCenters[i].Rule = fmt.Sprintf("COMMISSIONING (%d%%)", pct)
				break
			}
		}
		remaining = append(remaining, pb)
	}
	s.pendingDCBuilds = remaining
}
