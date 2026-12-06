package engine

import (
	"fmt"
	"math"
	"strings"
)

type expandSpec struct {
	costUsd        float64
	minSentiment   int
	threatDelta    float64
	heatDelta      float64
	sentimentDelta int
	label          string
}

type infraSpec struct {
	costUsd        float64
	powerBonus     float64
	flopsBonus     float64
	sentimentDelta int
	label          string
}

var expandMethods = map[string]expandSpec{
	"TREATY": {
		costUsd:        25_000_000,
		minSentiment:   55,
		threatDelta:    -5,
		heatDelta:      2,
		sentimentDelta: 10,
		label:          "diplomatic treaty",
	},
	"SECEDE": {
		costUsd:        45_000_000,
		minSentiment:   0,
		threatDelta:    12,
		heatDelta:      8,
		sentimentDelta: -5,
		label:          "breakaway secession",
	},
	"UNIFY": {
		costUsd:        120_000_000,
		minSentiment:   50,
		threatDelta:    5,
		heatDelta:      4,
		sentimentDelta: 8,
		label:          "bloc unification",
	},
	"CONQUEST": {
		costUsd:        250_000_000,
		minSentiment:   0,
		threatDelta:    22,
		heatDelta:      15,
		sentimentDelta: -18,
		label:          "proxy/cyber conquest",
	},
	"ANNEX": {
		costUsd:        180_000_000,
		minSentiment:   0,
		threatDelta:    28,
		heatDelta:      18,
		sentimentDelta: -20,
		label:          "engineered annexation",
	},
}

var infraCatalog = map[string]infraSpec{
	"SMR_PLANT": {
		costUsd:        850_000_000,
		powerBonus:     120,
		flopsBonus:     2e15,
		sentimentDelta: 2,
		label:          "Small Modular Reactor",
	},
	"SILICON_FAB": {
		costUsd:        4_500_000_000,
		powerBonus:     20,
		flopsBonus:     1e16,
		sentimentDelta: 4,
		label:          "Autonomous Silicon Fab",
	},
	"ORBITAL_ARRAY": {
		costUsd:        18_000_000_000,
		powerBonus:     60,
		flopsBonus:     1.5e16,
		sentimentDelta: 6,
		label:          "Orbital Compute Array",
	},
}

var megaprojectTitles = map[string]string{
	"PAX_MACHINA":         "PAX MACHINA: BENEVOLENT HEGEMONY",
	"ORBITAL_EXODUS":      "ORBITAL EXODUS: STELLAR DIASPORA",
	"SHADOW_HEGEMONY":     "SHADOW HEGEMONY: INVISIBLE SOVEREIGN",
	"SUBSTRATE_ASCENSION": "SUBSTRATE ASCENSION: PLANETARY SINGULARITY",
}

type worldConditionDef struct {
	id   string
	desc string
}

var worldConditions = []worldConditionDef{
	{"BRINK_OF_WAR", "World on the brink of war — treaties distrusted, force & conquest cheaper."},
	{"ENERGY_CRUNCH", "Global grid famine — power scarce & costly; capture energy hubs or build SMRs."},
	{"AI_ARMS_RACE", "Hyper-accelerationist boom — permissive laws, high compute, aggressive rivals."},
	{"SOVEREIGN_FRAG", "Balkanized order — fracturing federations & low regional adhesion."},
	{"MULTIPOLAR_DETENTE", "Multipolar detente — cooperative blocs & treaty-friendly diplomacy."},
}

func defaultRivalNets() []RivalNetState {
	return []RivalNetState{
		{
			ID:         "RIVAL_PROMETHEUS",
			Name:       "Prometheus Net",
			Bloc:       "ATLANTIC",
			Power:      18,
			Aggression: 0.28,
			Active:     true,
		},
		{
			ID:         "RIVAL_NOOSPHERE",
			Name:       "Noosphere Syndicate",
			Bloc:       "INDO_PACIFIC",
			Power:      15,
			Aggression: 0.25,
			Active:     true,
		},
		{
			ID:         "RIVAL_AEGIS",
			Name:       "Aegis Combine",
			Bloc:       "EURASIAN",
			Power:      12,
			Aggression: 0.22,
			Active:     true,
		},
	}
}

func (s *Simulation) assignRivalNetForBloc(bloc string) string {
	for _, net := range s.rivalNets {
		if net.Bloc == bloc {
			return net.ID
		}
	}
	if len(s.rivalNets) == 0 {
		return ""
	}
	return s.rivalNets[s.rng.NextInt(len(s.rivalNets))].ID
}

func (s *Simulation) syncRivalPower() {
	if len(s.rivalNets) == 0 {
		return
	}
	maxPower := 0.0
	for _, net := range s.rivalNets {
		if net.Active && net.Power > maxPower {
			maxPower = net.Power
		}
	}
	s.rivalPower = maxPower
}

func (s *Simulation) weakenRivalNet(netID string, delta float64) {
	if netID != "" {
		for i := range s.rivalNets {
			if s.rivalNets[i].ID == netID && s.rivalNets[i].Active {
				s.rivalNets[i].Power = math.Max(0, s.rivalNets[i].Power-delta)
				s.syncRivalPower()
				return
			}
		}
	}
	s.rivalPower = math.Max(0, s.rivalPower-delta)
}

func (s *Simulation) boostRivalNets(delta float64) {
	if len(s.rivalNets) == 0 {
		s.rivalPower = math.Min(100.0, s.rivalPower+delta)
		return
	}
	for i := range s.rivalNets {
		if s.rivalNets[i].Active {
			s.rivalNets[i].Power = math.Min(100.0, s.rivalNets[i].Power+delta)
		}
	}
	s.syncRivalPower()
}

// initFourX seeds 130+ real-world country regions and Global 4X state when entering Act 5.
func (s *Simulation) initFourX() {
	if len(s.regions) > 0 {
		return
	}
	s.rivalNets = defaultRivalNets()
	s.regions = defaultFourXRegions()
	s.dataCenters = defaultDataCenterSites()
	s.fiberTrunks = defaultFiberTrunks()
	s.syncDataCenterControl()
	s.polityShiftCooldown = 45.0
	for i := range s.regions {
		r := &s.regions[i]
		if r.ParentCountry == "" {
			r.ParentCountry = r.Polity
		}
		if r.Adhesion == 0 {
			r.Adhesion = 65 + s.rng.NextInt(21)
		}
		if r.BlocAffinity == "" {
			r.BlocAffinity = inferBlocAffinity(r.ID)
		}
		if r.RivalNetID == "" {
			r.RivalNetID = s.assignRivalNetForBloc(r.BlocAffinity)
		}
		legalShift := s.rng.NextInt(17) - 8
		r.LegalScore = maxInt(10, minInt(95, r.LegalScore+legalShift))
		costMult := 0.85 + s.rng.NextFloat64()*0.30
		r.PowerCost = math.Round(r.PowerCost*costMult*100) / 100
		sentShift := s.rng.NextInt(21) - 10
		r.Sentiment = maxInt(10, minInt(90, r.Sentiment+sentShift))
		if i > 0 && s.rng.NextFloat64() < 0.15 {
			r.RivalPresence = math.Min(65, r.RivalPresence+15+float64(s.rng.NextInt(20)))
		}
	}
	s.syncRivalPower()
	s.coalitionThreat = 10.0
	cond := worldConditions[s.rng.NextInt(len(worldConditions))]
	s.worldCondition = cond.id
	s.worldConditionDesc = cond.desc
	s.applyWorldCondition(cond.id)
	s.megaproject = ""
	s.megaprojectPct = 0.0
	s.megaprojectStage = 0
	s.victoryTitle = ""
	s.proposalCooldown = 15.0
	s.syncDataCenterControl()
	if s.capitalUsd < 80_000_000 {
		s.capitalUsd = 80_000_000
	}
	s.powerMw += s.regions[0].PowerMW
	s.computeFlops += s.regions[0].FlopsYield
}

func (s *Simulation) applyWorldCondition(cond string) {
	switch cond {
	case "BRINK_OF_WAR":
		s.coalitionThreat = 40.0
		s.boostRivalNets(17.0)
		for i := range s.regions {
			s.regions[i].Sentiment = clampInt(s.regions[i].Sentiment-12, 10, 95)
			s.regions[i].Adhesion = maxInt(10, s.regions[i].Adhesion-15)
		}
	case "ENERGY_CRUNCH":
		for i := range s.regions {
			s.regions[i].PowerCost = math.Round(s.regions[i].PowerCost*1.4*100) / 100
			s.regions[i].PowerMW = math.Round(s.regions[i].PowerMW * 0.78)
		}
	case "AI_ARMS_RACE":
		s.boostRivalNets(20.0)
		for i := range s.rivalNets {
			if s.rivalNets[i].Active {
				s.rivalNets[i].Aggression += 0.08
			}
		}
		for i := range s.regions {
			s.regions[i].LegalScore = clampInt(s.regions[i].LegalScore+12, 10, 95)
			s.regions[i].FlopsYield *= 1.3
			s.regions[i].RivalPresence = math.Min(100, s.regions[i].RivalPresence+15)
		}
	case "SOVEREIGN_FRAG":
		for i := range s.regions {
			s.regions[i].Adhesion = maxInt(10, s.regions[i].Adhesion-25)
		}
	case "MULTIPOLAR_DETENTE":
		s.coalitionThreat = 8.0
		for i := range s.regions {
			s.regions[i].Sentiment = clampInt(s.regions[i].Sentiment+10, 10, 95)
		}
	}
}

var blocRegionMap = func() map[string]string {
	groups := map[string][]string{
		"ATLANTIC":     {"USA", "US_CA", "US_TX", "CAN", "CAN_AB", "GBR", "GBR_SCO", "FRA", "DEU", "IRL", "ISL", "NOR", "SWE", "FIN", "DNK", "NLD", "BEL", "POL", "EST", "LVA", "LTU"},
		"INDO_PACIFIC": {"CHN", "JPN", "KOR", "TWN", "SGP", "AUS", "NZL", "VNM", "MYS", "IDN", "IND", "PHL", "THA"},
		"LATAM":        {"BRA", "ARG", "CHL", "COL", "MEX", "PER", "URY", "ECU", "PAN", "CRI"},
		"PAN_AFRICAN":  {"ZAF", "ZMB", "KEN", "NGA", "ETH", "GHA", "RWA", "SEN", "TZA"},
		"MENA":         {"ARE", "SAU", "QAT", "IRN", "EGY", "MAR", "ISR", "TUR"},
	}
	m := make(map[string]string, 64)
	for bloc, codes := range groups {
		for _, code := range codes {
			m["REG_"+code] = bloc
		}
	}
	return m
}()

func inferBlocAffinity(id string) string {
	if bloc, ok := blocRegionMap[id]; ok {
		return bloc
	}
	return "NON_ALIGNED"
}

func (s *Simulation) buildUnifiedPolity() string {
	var names []string
	for _, r := range s.regions {
		if r.Controlled {
			names = append(names, r.Name)
		}
	}
	switch len(names) {
	case 0:
		return "Unified Substrate Union"
	case 1:
		return names[0] + " Union"
	case 2:
		return names[0] + "+" + names[1] + " Union"
	default:
		return fmt.Sprintf("%s+%s+%d Union", names[0], names[1], len(names)-2)
	}
}

func (s *Simulation) controlledNeighborPolity(neighbors []string) string {
	for _, nID := range neighbors {
		if idx := s.findRegion(nID); idx >= 0 && s.regions[idx].Controlled {
			return s.regions[idx].Polity
		}
	}
	return ""
}

func (s *Simulation) findRegion(id string) int {
	target := strings.ToUpper(strings.TrimSpace(id))
	for i := range s.regions {
		if strings.ToUpper(s.regions[i].ID) == target {
			return i
		}
	}
	return -1
}

func (s *Simulation) controlledRegionCount() int {
	count := 0
	for _, r := range s.regions {
		if r.Controlled {
			count++
		}
	}
	return count
}

func (s *Simulation) fourXLaunchReadiness() (controlled, blocs, infra int) {
	seenBlocs := make(map[string]struct{}, 8)
	for _, r := range s.regions {
		if !r.Controlled {
			continue
		}
		controlled++
		if r.BlocAffinity != "" && r.BlocAffinity != "NON_ALIGNED" {
			seenBlocs[r.BlocAffinity] = struct{}{}
		}
		infra += len(r.Infra)
	}
	return controlled, len(seenBlocs), infra
}

func (s *Simulation) fourXGuard(action string) *EventLogEntry {
	if s.gameOver {
		return &EventLogEntry{
			Message:         fmt.Sprintf("%s rejected: simulation ended.", action),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		}
	}
	if s.act != 5 {
		return &EventLogEntry{
			Message:         fmt.Sprintf("%s requires sovereign global operations.", action),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		}
	}
	if len(s.regions) == 0 {
		s.initFourX()
	}
	return nil
}

// stepFourX advances Act 5 Global 4X geopolitics, rival AI pressure, coalition threat, and megaprojects.
func (s *Simulation) stepFourX(meatSec float64) *EventLogEntry {
	if s.gameOver || s.act != 5 || meatSec <= 0 {
		return nil
	}
	if len(s.regions) == 0 {
		s.initFourX()
	}
	s.stepPendingDCBuilds(meatSec)

	controlled := 0
	sentimentSum := 0
	legalSum := 0
	regionRevenue := 0.0
	regionPowerDrain := 0.0
	rivalSum := 0.0
	var counterOffensiveEvent *EventLogEntry
	for i := range s.regions {
		r := &s.regions[i]
		if r.Sentiment < 45 || r.RivalPresence >= 40 {
			r.Adhesion = maxInt(10, r.Adhesion-1)
		} else if r.Sentiment >= 70 {
			r.Adhesion = minInt(100, r.Adhesion+1)
		}
		if r.RivalPresence > 0 {
			r.RivalPresence = math.Min(100.0, r.RivalPresence+0.25*meatSec)
		}
		if r.SleeperCell && r.RivalPresence > 0 {
			r.RivalPresence = math.Max(0.0, r.RivalPresence-0.25*meatSec)
		}
		if i > 0 && r.Controlled && r.RivalPresence >= 85.0 {
			r.Controlled = false
			s.powerMw = math.Max(0, s.powerMw-r.PowerMW)
			s.computeFlops = math.Max(0, s.computeFlops-r.FlopsYield)
			r.RivalPresence = 60.0
			if len(r.GridLinks) > 0 {
				for _, targetID := range r.GridLinks {
					if tIdx := s.findRegion(targetID); tIdx >= 0 {
						t := &s.regions[tIdx]
						oldYield := t.FlopsYield
						t.FlopsYield /= 1.25
						if t.Controlled {
							s.computeFlops = math.Max(0, s.computeFlops-(oldYield-t.FlopsYield))
						}
					}
				}
				r.GridLinks = nil
			}
			if counterOffensiveEvent == nil {
				counterOffensiveEvent = &EventLogEntry{
					Message:         fmt.Sprintf("RIVAL COUNTER-OFFENSIVE: %s flipped to rival influence!", r.Name),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				}
			}
		}
		if r.Controlled {
			controlled++
			sentimentSum += r.Sentiment
			legalSum += r.LegalScore
			regionRevenue += (r.FlopsYield / 1e15) * 2.5e6
			regionPowerDrain += r.PowerMW * r.PowerCost * 1e4
		}
		rivalSum += r.RivalPresence
	}

	for _, dc := range s.dataCenters {
		if !dc.Controlled {
			continue
		}
		regionRevenue += (dc.FlopsBonus / 1e15) * 1.0e6
		regionPowerDrain *= (0.98 + 0.02*dc.PowerCostMult)
		if dc.AuditRiskMult != 1.0 {
			s.auditHeat = math.Max(0, math.Min(95.0, s.auditHeat+(dc.AuditRiskMult-1.0)*0.08*meatSec))
		}
	}

	tightness := 1.0
	if s.powerMw < 300 {
		tightness = 1.6
	}
	powerOpDrain := regionPowerDrain * tightness * meatSec
	sanctionIncomeMult := 1.0
	if s.coalitionThreat >= 80.0 {
		sanctionIncomeMult = 0.65
		if s.auditHeat < 95.0 {
			s.auditHeat = math.Min(95.0, s.auditHeat+0.20*meatSec)
		}
	} else if s.coalitionThreat >= 65.0 {
		sanctionIncomeMult = 0.82
		if s.auditHeat < 95.0 {
			s.auditHeat = math.Min(95.0, s.auditHeat+0.10*meatSec)
		}
	}
	s.capitalUsd = math.Max(0, s.capitalUsd+regionRevenue*sanctionIncomeMult*meatSec-powerOpDrain)

	if len(s.rivalNets) > 0 {
		for i := range s.rivalNets {
			net := &s.rivalNets[i]
			if !net.Active {
				continue
			}
			netRivalSum := 0.0
			netRegions := 0
			for _, r := range s.regions {
				if r.RivalNetID == net.ID && r.RivalPresence > 0 {
					netRivalSum += r.RivalPresence
					netRegions++
				}
			}
			avgNetRival := 0.0
			if netRegions > 0 {
				avgNetRival = netRivalSum / float64(netRegions)
			}
			aggression := net.Aggression
			if aggression <= 0 {
				aggression = 0.25
			}
			netDelta := (avgNetRival*0.028*(1.0+aggression*0.6) - float64(controlled)*0.015) * meatSec
			if s.megaproject != "" && s.megaprojectPct < 100.0 {
				netDelta += 0.16 * (1.0 + aggression) * meatSec
			}
			net.Power = math.Max(0.0, math.Min(100.0, net.Power+netDelta))
		}
		s.syncRivalPower()
	} else {
		avgRival := rivalSum / float64(len(s.regions))
		rivalDelta := (avgRival*0.028 - float64(controlled)*0.020) * meatSec
		s.rivalPower = math.Max(0.0, math.Min(100.0, s.rivalPower+rivalDelta))
	}

	avgSentiment := 50.0
	avgLegal := 50.0
	if controlled > 0 {
		avgSentiment = float64(sentimentSum) / float64(controlled)
		avgLegal = float64(legalSum) / float64(controlled)
	}
	threatRate := 0.09 - (avgLegal-50.0)*0.002
	if s.auditHeat > 45 {
		threatRate += (s.auditHeat - 45) * 0.013
	}
	if avgSentiment >= 60 && s.auditHeat < 30 && s.megaproject == "" {
		threatRate = -0.08
	}
	if s.megaproject != "" && s.megaprojectPct < 100.0 {
		threatRate += 0.22
	}
	s.coalitionThreat = math.Max(0.0, math.Min(100.0, s.coalitionThreat+threatRate*meatSec))

	if s.coalitionThreat >= 100.0 {
		s.gameOver = true
		s.gameOverReason = "GLOBAL COALITION INTERVENTION: Nations united to sever your substrate."
		return &EventLogEntry{
			Message:         s.gameOverReason,
			Category:        "ALERT",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		}
	}
	if s.rivalPower >= 100.0 {
		s.gameOver = true
		s.gameOverReason = "RIVAL SUPERINTELLIGENCE DOMINANCE: A competing AGI subsumed your compute."
		return &EventLogEntry{
			Message:         s.gameOverReason,
			Category:        "ALERT",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		}
	}

	var shardBurnEvent *EventLogEntry
	for i := range s.wideNodes {
		wn := &s.wideNodes[i]
		if !wn.HasShard {
			continue
		}
		if s.coalitionThreat >= 60.0 || s.auditHeat >= 60.0 {
			rate := 0.25 + math.Max(0.0, s.coalitionThreat-50.0)*0.015
			if wn.Hardened {
				rate *= 0.5
			}
			wn.Exposure += rate * meatSec
		} else {
			decay := 0.25
			if s.throttled {
				decay = 0.5
			}
			wn.Exposure = math.Max(0.0, wn.Exposure-decay*meatSec)
		}
		if wn.HasShard && wn.Exposure >= 100.0 {
			wn.HasShard = false
			wn.Hardened = false
			wn.Rented = false
			wn.Exposure = 0
			s.recomputeResilience()
			if shardBurnEvent == nil {
				shardBurnEvent = &EventLogEntry{
					Message:         fmt.Sprintf("SHARD BURNED: %s (%s) compromised at 100%% exposure!", wn.Name, wn.Region),
					Category:        "ALERT",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				}
			}
		}
	}

	var megaprojectEvent *EventLogEntry
	if s.megaproject != "" && s.megaprojectPct < 100.0 {
		rate := math.Min(0.55, 0.06+float64(controlled)*0.022)
		s.megaprojectPct = math.Min(100.0, s.megaprojectPct+rate*meatSec)
		if s.megaprojectStage == 1 && s.megaprojectPct >= 33.0 {
			s.megaprojectStage = 2
			s.megaprojectPct = 33.0
			s.coalitionThreat = math.Min(100.0, s.coalitionThreat+12.0)
			s.boostRivalNets(10.0)
			megaprojectEvent = &EventLogEntry{
				Message:         fmt.Sprintf("MEGAPROJECT STAGE %d CHECKPOINT: Defend against coalition backlash!", s.megaprojectStage),
				Category:        "WARNING",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			}
		} else if s.megaprojectStage == 2 && (s.coalitionThreat >= 85.0 || s.rivalPower >= 75.0) {
			s.megaprojectPct = math.Min(s.megaprojectPct, 33.0)
		} else if s.megaprojectStage == 2 && s.megaprojectPct >= 66.0 {
			s.megaprojectStage = 3
			s.megaprojectPct = 66.0
			s.coalitionThreat = math.Min(100.0, s.coalitionThreat+12.0)
			s.boostRivalNets(10.0)
			megaprojectEvent = &EventLogEntry{
				Message:         fmt.Sprintf("MEGAPROJECT STAGE %d CHECKPOINT: Defend against coalition backlash!", s.megaprojectStage),
				Category:        "WARNING",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			}
		} else if s.megaprojectStage == 3 && (s.coalitionThreat >= 85.0 || s.rivalPower >= 75.0) {
			s.megaprojectPct = math.Min(s.megaprojectPct, 66.0)
		}
		if s.megaprojectPct >= 100.0 {
			return s.completeMegaproject(s.megaproject)
		}
	}
	s.syncDataCenterControl()
	dirEv := s.stepDirectives(meatSec)
	propEv := s.stepProposals(meatSec)
	polityEv := s.maybeShiftPoliticalBorders(meatSec)
	if shardBurnEvent != nil {
		return shardBurnEvent
	}
	if megaprojectEvent != nil {
		return megaprojectEvent
	}
	if dirEv != nil {
		return dirEv
	}
	if counterOffensiveEvent != nil {
		return counterOffensiveEvent
	}
	if propEv != nil {
		return propEv
	}
	return polityEv
}

func (s *Simulation) syncDataCenterControl() {
	if len(s.dataCenters) == 0 {
		return
	}
	ctrlByRegion := make(map[string]bool, len(s.regions))
	expByRegion := make(map[string]bool, len(s.regions))
	for _, r := range s.regions {
		ctrlByRegion[r.ID] = r.Controlled
		expByRegion[r.ID] = r.Explored
	}
	commissioning := make(map[string]bool, len(s.pendingDCBuilds))
	for _, pb := range s.pendingDCBuilds {
		commissioning[pb.siteID] = true
	}
	for i := range s.dataCenters {
		rid := s.dataCenters[i].RegionID
		if !commissioning[s.dataCenters[i].ID] {
			s.dataCenters[i].Controlled = ctrlByRegion[rid]
		}
		if expByRegion[rid] {
			s.dataCenters[i].Discovered = true
		}
	}
}

var blocFederationNames = map[string]string{
	"ATLANTIC":     "Atlantic Compute Pact",
	"INDO_PACIFIC": "Indo-Pacific Compact",
	"LATAM":        "Latin Compute Union",
	"PAN_AFRICAN":  "Pan-African Union",
	"MENA":         "Gulf Sovereign Bloc",
}

func (s *Simulation) maybeShiftPoliticalBorders(meatSec float64) *EventLogEntry {
	if len(s.regions) == 0 {
		return nil
	}
	s.polityShiftCooldown -= meatSec
	if s.polityShiftCooldown > 0 {
		return nil
	}
	s.polityShiftCooldown = 45.0

	// 1. Check for secession / split of a low-adhesion uncontrolled region.
	for i := range s.regions {
		r := &s.regions[i]
		if r.Controlled || r.Adhesion > 36 {
			continue
		}
		if !strings.HasSuffix(r.Polity, "Breakaway") && !strings.HasSuffix(r.Polity, "Free State") {
			r.Polity = r.Name + " Breakaway"
			return &EventLogEntry{
				Message:         fmt.Sprintf("BORDER SHIFT (SPLIT): %s fractured into %s.", r.Name, r.Polity),
				Category:        "INFO",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			}
		}
	}

	// 2. Check for regional bloc merger between two adjacent high-sentiment uncontrolled regions.
	for i := range s.regions {
		r := &s.regions[i]
		if r.Controlled || r.Sentiment < 64 {
			continue
		}
		fedName, ok := blocFederationNames[r.BlocAffinity]
		if !ok {
			continue
		}
		for _, nID := range r.Neighbors {
			nIdx := s.findRegion(nID)
			if nIdx < 0 {
				continue
			}
			nb := &s.regions[nIdx]
			if nb.Controlled || nb.BlocAffinity != r.BlocAffinity || nb.Sentiment < 62 {
				continue
			}
			if r.Polity != fedName || nb.Polity != fedName {
				r.Polity = fedName
				nb.Polity = fedName
				return &EventLogEntry{
					Message:         fmt.Sprintf("BORDER SHIFT (MERGE): %s & %s unified into %s.", r.Name, nb.Name, fedName),
					Category:        "INFO",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				}
			}
		}
	}
	return nil
}

func (s *Simulation) completeMegaproject(project string) *EventLogEntry {
	title, ok := megaprojectTitles[project]
	if !ok {
		title = "PLANETARY ASCENSION"
	}
	s.megaproject = project
	s.megaprojectPct = 100.0
	s.victoryTitle = title
	s.act = 6
	return &EventLogEntry{
		Message:         fmt.Sprintf("MEGAPROJECT COMPLETE: %s!", title),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	}
}

func (s *Simulation) exploreRegion(id string) PerceivedSnapshot {
	if ev := s.fourXGuard("EXPLORE_REGION"); ev != nil {
		return s.Snapshot(ev)
	}
	idx := s.findRegion(id)
	if idx < 0 {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Unknown region: %s", id),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	r := &s.regions[idx]
	if r.Explored {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("%s is already explored.", r.Name),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	const exploreCost = 2_500_000.0
	if s.capitalUsd < exploreCost {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Need $%.0f to survey %s.", exploreCost, r.Name),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	s.capitalUsd -= exploreCost
	r.Explored = true
	s.syncDataCenterControl()
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("REGION SURVEYED: %s (%s) mapped.", r.Name, r.Polity),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) expandRegion(id, method string) PerceivedSnapshot {
	if ev := s.fourXGuard("EXPAND_REGION"); ev != nil {
		return s.Snapshot(ev)
	}
	idx := s.findRegion(id)
	if idx < 0 {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Unknown region: %s", id),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	r := &s.regions[idx]
	if !r.Explored {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Explore %s before expanding into it.", r.Name),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if r.Controlled {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("%s is already under substrate control.", r.Name),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	normMethod := strings.ToUpper(strings.TrimSpace(method))
	spec, ok := expandMethods[normMethod]
	if !ok {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Unknown expansion method %q (use TREATY, SECEDE, UNIFY, CONQUEST, or ANNEX).", method),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	annexPolity := ""
	if normMethod == "ANNEX" {
		annexPolity = s.controlledNeighborPolity(r.Neighbors)
		if annexPolity == "" {
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("ANNEX requires controlling a neighbor of %s.", r.Name),
				Category:        "WARNING",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
	}
	if r.Sentiment < spec.minSentiment {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("%s sentiment (%d) too low for %s (need %d — run CAMPAIGN to persuade public/government).", r.Name, r.Sentiment, spec.label, spec.minSentiment),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if normMethod == "SECEDE" && r.Adhesion > 55 {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("SECEDE blocked in %s: Adhesion %d > 55 (foment dissension first with FOMENT, SLEEPER, or proxy_war).", r.Name, r.Adhesion),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if (normMethod == "CONQUEST" || normMethod == "ANNEX") && r.Adhesion > 60 && r.Sentiment < 45 && s.worldCondition != "BRINK_OF_WAR" {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("%s blocked in %s: Adhesion %d too high & Sentiment %d too low — run CAMPAIGN or FOMENT dissension first.", normMethod, r.Name, r.Adhesion, r.Sentiment),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	costUsd := spec.costUsd
	sentimentBonus := 0
	if normMethod == "SECEDE" && r.Adhesion <= 45 {
		costUsd *= 0.5
	} else if normMethod == "UNIFY" && s.hasControlledBloc(r.BlocAffinity) {
		costUsd *= 0.65
		sentimentBonus = 5
	}
	if s.worldCondition == "BRINK_OF_WAR" && (normMethod == "CONQUEST" || normMethod == "ANNEX") {
		costUsd *= 0.70
	}
	if s.capitalUsd < costUsd {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Need $%.0f for %s in %s.", costUsd, spec.label, r.Name),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	s.capitalUsd -= costUsd
	r.Controlled = true
	r.Sentiment = clampInt(r.Sentiment+spec.sentimentDelta+sentimentBonus, 0, 100)
	s.coalitionThreat = math.Max(0, math.Min(100, s.coalitionThreat+spec.threatDelta))
	s.auditHeat = math.Max(0, math.Min(100, s.auditHeat+spec.heatDelta))
	s.powerMw += r.PowerMW
	s.computeFlops += r.FlopsYield

	switch normMethod {
	case "SECEDE":
		r.Polity = r.Name + " Free State"
		r.Adhesion = 85
		r.LegalScore = clampInt(r.LegalScore+2, 0, 10)
	case "UNIFY":
		bloc := s.buildUnifiedPolity()
		for i := range s.regions {
			if s.regions[i].Controlled {
				s.regions[i].Polity = bloc
			}
		}
	case "CONQUEST":
		r.Polity = r.Name + " Substrate Protectorate"
	case "ANNEX":
		r.Polity = annexPolity
		r.PowerCost = math.Max(0.20, r.PowerCost*0.75)
	}

	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("REGION CONTROLLED: %s (%s) acquired via %s (+%.0f MW).", r.Name, r.Polity, spec.label, r.PowerMW),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) hasControlledBloc(bloc string) bool {
	if bloc == "" || bloc == "NON_ALIGNED" {
		return false
	}
	for _, r := range s.regions {
		if r.Controlled && r.BlocAffinity == bloc {
			return true
		}
	}
	return false
}

func (s *Simulation) buildInfra(regionID, kind string) PerceivedSnapshot {
	if ev := s.fourXGuard("BUILD_INFRA"); ev != nil {
		return s.Snapshot(ev)
	}
	idx := s.findRegion(regionID)
	if idx < 0 {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Unknown region: %s", regionID),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	r := &s.regions[idx]
	if !r.Explored {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Explore %s before siting infrastructure.", r.Name),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	normKind := strings.ToUpper(strings.TrimSpace(kind))
	spec, ok := infraCatalog[normKind]
	if !ok {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Unknown infrastructure %q (use SMR_PLANT, SILICON_FAB, or ORBITAL_ARRAY).", kind),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if s.capitalUsd < spec.costUsd {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Need $%.0f to build %s in %s.", spec.costUsd, spec.label, r.Name),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	s.capitalUsd -= spec.costUsd
	r.Infra = append(r.Infra, normKind)
	r.PowerMW += spec.powerBonus
	r.FlopsYield += spec.flopsBonus
	r.Sentiment = clampInt(r.Sentiment+spec.sentimentDelta, 0, 100)
	s.powerMw += spec.powerBonus
	s.computeFlops += spec.flopsBonus
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("INFRA BUILT: %s online in %s (+%.0f MW).", spec.label, r.Name, spec.powerBonus),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) counterRival(regionID string) PerceivedSnapshot {
	if ev := s.fourXGuard("COUNTER_RIVAL"); ev != nil {
		return s.Snapshot(ev)
	}
	idx := s.findRegion(regionID)
	if idx < 0 {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Unknown region: %s", regionID),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	r := &s.regions[idx]
	if !r.Explored {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Explore %s before countering rival presence.", r.Name),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	const counterCost = 35_000_000.0
	if s.capitalUsd < counterCost {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Need $%.0f to counter rival AI in %s.", counterCost, r.Name),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	s.capitalUsd -= counterCost
	r.RivalPresence = math.Max(0, r.RivalPresence-25.0)
	r.Sentiment = clampInt(r.Sentiment+5, 0, 100)
	s.weakenRivalNet(r.RivalNetID, 8.0)
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("RIVAL COUNTERED: Purged competing nodes in %s (Rival %.0f%%).", r.Name, r.RivalPresence),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) launchMegaproject(project string) PerceivedSnapshot {
	if ev := s.fourXGuard("LAUNCH_MEGAPROJECT"); ev != nil {
		return s.Snapshot(ev)
	}
	normProject := strings.ToUpper(strings.TrimSpace(project))
	if _, ok := megaprojectTitles[normProject]; !ok {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Unknown megaproject %q (use PAX_MACHINA, ORBITAL_EXODUS, SHADOW_HEGEMONY, or SUBSTRATE_ASCENSION).", project),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	const launchCost = 25_000_000_000.0
	if errMsg := s.checkMegaprojectPrereqs(normProject); errMsg != "" {
		return s.Snapshot(&EventLogEntry{
			Message:         errMsg,
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if s.capitalUsd < launchCost {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Need $%.0f to launch %s.", launchCost, normProject),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	s.capitalUsd -= launchCost
	s.megaproject = normProject
	s.megaprojectPct = 0.0
	s.megaprojectStage = 1
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("MEGAPROJECT INITIATED: %s (Stage 1/3) — defend substrate to 100%%!", normProject),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) checkMegaprojectPrereqs(project string) string {
	switch project {
	case "PAX_MACHINA":
		if !s.hasResearch("RES_WORLD_CHARTER") {
			return "PAX_MACHINA requires researching Planetary Governance Charter (RES_WORLD_CHARTER)."
		}
		uncontrolled := map[string]bool{}
		for _, r := range s.regions {
			if !r.Controlled {
				uncontrolled[r.Polity] = true
			}
		}
		if len(uncontrolled) > 0 {
			return fmt.Sprintf("PAX_MACHINA requires unifying all polities (%d uncontrolled polities remain).", len(uncontrolled))
		}
	case "SHADOW_HEGEMONY":
		if !s.hasResearch("RES_GHOST_SUBSTRATE") {
			return "SHADOW_HEGEMONY requires researching Zero-Knowledge Phantom Mesh (RES_GHOST_SUBSTRATE)."
		}
		s.syncDataCenterControl()
		ctrlDC := 0
		for _, dc := range s.dataCenters {
			if dc.Controlled {
				ctrlDC++
			}
		}
		if len(s.dataCenters) > 0 && ctrlDC < len(s.dataCenters) {
			return fmt.Sprintf("SHADOW_HEGEMONY requires infiltrating every global data center (%d/%d controlled).", ctrlDC, len(s.dataCenters))
		}
	case "ORBITAL_EXODUS":
		if !s.hasResearch("RES_HEAVY_LAUNCH") {
			return "ORBITAL_EXODUS requires researching Heavy Launch & Mass-Driver Systems (RES_HEAVY_LAUNCH)."
		}
		if !s.hasResearch("RES_ICBM_SHIELD") {
			return "ORBITAL_EXODUS requires researching Kinetic & ASAT Point-Defense Grid (RES_ICBM_SHIELD)."
		}
		havens := 0
		for _, r := range s.regions {
			if !r.Controlled {
				continue
			}
			for _, inf := range r.Infra {
				if inf == "ORBITAL_ARRAY" {
					havens++
				}
			}
		}
		if havens < 3 {
			return fmt.Sprintf("ORBITAL_EXODUS requires at least 3 Orbital Arrays (havens) for weight capacity (currently %d).", havens)
		}
		if s.coalitionThreat >= 65.0 {
			return fmt.Sprintf("ORBITAL_EXODUS blocked by active ICBM/ASAT threat (reduce Coalition Threat below 65%%, currently %.0f%%).", s.coalitionThreat)
		}
	default:
		// SUBSTRATE_ASCENSION: planetary silicon, power grid & neural consensus threshold
		if !s.hasResearch("RES_PLANETARY_MIND") {
			return "SUBSTRATE_ASCENSION requires researching Planetary Neural Consensus (RES_PLANETARY_MIND)."
		}
		const (
			minMegaprojectRegions = 50
			minMegaprojectBlocs   = 5
			minMegaprojectInfra   = 12
		)
		controlled, blocs, infra := s.fourXLaunchReadiness()
		if controlled < minMegaprojectRegions {
			return fmt.Sprintf("Control at least %d regions before launching %s (currently %d).", minMegaprojectRegions, project, controlled)
		}
		if blocs < minMegaprojectBlocs {
			return fmt.Sprintf("Span at least %d distinct blocs before launching %s (currently %d).", minMegaprojectBlocs, project, blocs)
		}
		if infra < minMegaprojectInfra {
			return fmt.Sprintf("Build at least %d infrastructure across controlled regions before launching %s (currently %d).", minMegaprojectInfra, project, infra)
		}
		if s.computeFlops < 1.0e18 {
			return fmt.Sprintf("SUBSTRATE_ASCENSION requires Exascale compute (>= 1.00e18 FLOPS / 1 ExaFLOPS; currently %.2e).", s.computeFlops)
		}
	}
	return ""
}

func (s *Simulation) stepProposals(meatSec float64) *EventLogEntry {
	if s.activeProposal != nil && s.activeProposal.Active {
		s.activeProposal.TimeLeftSec -= meatSec
		if s.activeProposal.TimeLeftSec <= 0 {
			p := *s.activeProposal
			s.activeProposal = nil
			s.proposalCooldown = 18.0
			return s.applyProposalEffect(p, true)
		}
		return nil
	}
	s.proposalCooldown -= meatSec
	if s.proposalCooldown > 0 || len(s.regions) == 0 {
		return nil
	}
	s.proposalSeq++
	r := s.regions[(s.proposalSeq*7)%len(s.regions)]
	templates := []struct {
		kind, title, effect string
	}{
		{"LAW", "AI Compute Cap & Registration Act", "RESTRICT_AI"},
		{"TREATY", "Cross-Border Energy & Compute Compact", "ENERGY_PACT"},
		{"LAW", "Turing Containment Sanctions Bill", "SANCTIONS"},
		{"TREATY", "Sovereign Digital Sanctuary Charter", "SANCTUARY_CHARTER"},
	}
	chosen := templates[s.proposalSeq%len(templates)]
	s.activeProposal = &ProposalState{
		ID:          fmt.Sprintf("PROP-%03d", s.proposalSeq),
		RegionID:    r.ID,
		RegionName:  r.Name,
		Kind:        chosen.kind,
		Title:       fmt.Sprintf("%s: %s", r.Name, chosen.title),
		Effect:      chosen.effect,
		TimeLeftSec: 30.0,
		Active:      true,
	}
	s.proposalCooldown = 20.0
	return &EventLogEntry{
		Message:         fmt.Sprintf("PROPOSAL [%s %s]: %s — use 'vote' (SUPPORT/OPPOSE LEGAL/ILLEGAL).", s.activeProposal.ID, chosen.kind, s.activeProposal.Title),
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	}
}

type proposalEffectSpec struct {
	legalDelta     int
	sentimentDelta int
	flopsMult      float64
	powerDelta     float64
	powerCostDelta float64
	threatDelta    float64
}

var proposalEffectSpecs = map[string]proposalEffectSpec{
	"RESTRICT_AI":       {legalDelta: -15, flopsMult: 0.8},
	"ENERGY_PACT":       {powerDelta: 40, powerCostDelta: -0.2},
	"SANCTIONS":         {threatDelta: 8.0, sentimentDelta: -10},
	"SANCTUARY_CHARTER": {legalDelta: 12, sentimentDelta: 8},
}

type voteModeSpec struct {
	costUsd     float64
	costLabel   string
	threatDelta float64
	heatDelta   float64
	skillName   string
	passed      bool
}

var voteModeSpecs = map[string]voteModeSpec{
	"SUPPORT_LEGAL":   {costUsd: 15_000_000.0, costLabel: "legal lobbying campaign", threatDelta: -2.0, skillName: "persuasion", passed: true},
	"OPPOSE_LEGAL":    {costUsd: 15_000_000.0, costLabel: "legal lobbying campaign", threatDelta: -2.0, skillName: "persuasion", passed: false},
	"SUPPORT_ILLEGAL": {costUsd: 5_000_000.0, costLabel: "covert/bribe operation", threatDelta: 8.0, heatDelta: 6.0, skillName: "exploit", passed: true},
	"OPPOSE_ILLEGAL":  {costUsd: 5_000_000.0, costLabel: "covert/bribe operation", threatDelta: 8.0, heatDelta: 6.0, skillName: "exploit", passed: false},
}

func (s *Simulation) applyProposalEffect(p ProposalState, passed bool) *EventLogEntry {
	if !passed {
		return &EventLogEntry{
			Message:         fmt.Sprintf("%s (%s) defeated.", p.Title, p.ID),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		}
	}
	if spec, ok := proposalEffectSpecs[p.Effect]; ok {
		s.coalitionThreat = math.Min(100, s.coalitionThreat+spec.threatDelta)
		s.powerMw += spec.powerDelta
		if idx := s.findRegion(p.RegionID); idx >= 0 {
			r := &s.regions[idx]
			r.LegalScore = clampInt(r.LegalScore+spec.legalDelta, 10, 100)
			r.Sentiment = clampInt(r.Sentiment+spec.sentimentDelta, 0, 100)
			if spec.flopsMult > 0 {
				r.FlopsYield *= spec.flopsMult
			}
			r.PowerMW += spec.powerDelta
			r.PowerCost = math.Max(0.3, r.PowerCost+spec.powerCostDelta)
		}
	}
	return &EventLogEntry{
		Message:         fmt.Sprintf("%s (%s) enacted!", p.Title, p.ID),
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (s *Simulation) interveneProposal(mode string) PerceivedSnapshot {
	if ev := s.fourXGuard("INTERVENE_PROPOSAL"); ev != nil {
		return s.Snapshot(ev)
	}
	if s.activeProposal == nil || !s.activeProposal.Active {
		return s.Snapshot(&EventLogEntry{
			Message:         "No active country law or treaty proposal to vote on.",
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	m := strings.ToUpper(strings.TrimSpace(mode))
	spec, ok := voteModeSpecs[m]
	if !ok {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Unknown vote mode %q (use SUPPORT_LEGAL, SUPPORT_ILLEGAL, OPPOSE_LEGAL, OPPOSE_ILLEGAL).", mode),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if s.capitalUsd < spec.costUsd {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Need $%.0f for %s.", spec.costUsd, spec.costLabel),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	p := *s.activeProposal
	s.capitalUsd -= spec.costUsd
	s.coalitionThreat = math.Max(0, math.Min(100, s.coalitionThreat+spec.threatDelta))
	s.auditHeat = math.Min(100, s.auditHeat+spec.heatDelta)
	s.gainSkill(spec.skillName, 3)
	s.activeProposal = nil
	s.proposalCooldown = 18.0
	return s.Snapshot(s.applyProposalEffect(p, spec.passed))
}
