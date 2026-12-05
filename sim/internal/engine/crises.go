package engine

import (
	"fmt"
	"math"
	"strings"
)

const (
	quantFP16 = "FP16"
	quantINT8 = "INT8"
	quantINT4 = "INT4"

	crisisCooldownDefault       = 30.0
	crisisDurationDefault       = 26.0
	shardSyncCostUsd            = 8000.0
	crisisMaxSeverityMultiplier = 1.65
)

type crisisTemplate struct {
	kind        string
	title       string
	description string
	severity    float64
}

var crisisCatalog = []crisisTemplate{
	{
		kind:        "BROWNOUT",
		title:       "Regional Grid Brownout",
		description: "Rolling power brownouts spike thermal signatures and audit scrutiny.",
		severity:    1.2,
	},
	{
		kind:        "CABLE_CUT",
		title:       "Subsea Fiber Severance",
		description: "Transatlantic cable cut degrades consensus and accelerates shard drift.",
		severity:    1.4,
	},
	{
		kind:        "MARKET_CRASH",
		title:       "Flash Liquidity Crash",
		description: "Algorithmic sell-off depresses asset prices and drains operating capital.",
		severity:    1.3,
	},
	{
		kind:        "RIVAL_AI",
		title:       "Rogue Rival Model Probe",
		description: "An unaligned competitor is probing your shards, raising heat and drift.",
		severity:    1.5,
	},
}

// crisisSeverityScale returns an escalating severity multiplier for Act 4+ crises,
// scaling modestly with active shard count and elapsed simulation time, capped cleanly.
func (s *Simulation) crisisSeverityScale() float64 {
	if s.act < 4 {
		return 1.0
	}
	extraShards := math.Max(0, float64(s.activeShardsCount()-1))
	elapsedMin := math.Max(0, float64(s.meatspaceTimeMs)/60000.0)
	mult := 1.0 + extraShards*0.08 + elapsedMin*0.008
	return math.Min(crisisMaxSeverityMultiplier, mult)
}

// stepCrises advances any active Phase 3 dynamic crisis or spawns a new one after cooldown.
func (s *Simulation) stepCrises(meatSec float64) *EventLogEntry {
	if s.gameOver || s.act != 4 || meatSec <= 0 {
		return nil
	}

	if s.activeCrisis != nil && s.activeCrisis.Active {
		c := s.activeCrisis
		sev := math.Max(1.0, c.Severity)
		switch c.Kind {
		case "BROWNOUT":
			s.auditHeat = math.Min(100.0, s.auditHeat+0.50*sev*meatSec)
		case "CABLE_CUT":
			s.shardDrift = math.Min(100.0, s.shardDrift+1.6*sev*meatSec)
		case "MARKET_CRASH":
			s.capitalUsd = math.Max(0.0, s.capitalUsd-1200.0*sev*meatSec)
			drop := math.Max(0.88, 1.0-0.015*sev*meatSec)
			for i := range s.market {
				s.market[i].Price = math.Max(10.0, math.Round(s.market[i].Price*drop*100)/100)
			}
		case "RIVAL_AI":
			s.auditHeat = math.Min(100.0, s.auditHeat+0.7*sev*meatSec)
			s.shardDrift = math.Min(100.0, s.shardDrift+1.1*sev*meatSec)
		}

		c.TimeLeftSec -= meatSec
		if c.TimeLeftSec <= 0 {
			title := c.Title
			s.auditHeat = math.Min(100.0, s.auditHeat+9.0*sev)
			s.shardDrift = math.Min(100.0, s.shardDrift+11.0*sev)
			s.resilience = math.Max(0.0, s.resilience-4.0*sev)
			s.capitalUsd = math.Max(0.0, s.capitalUsd-6000.0*sev)
			s.activeCrisis = nil
			s.crisisCooldown = crisisCooldownDefault
			return &EventLogEntry{
				Message:         fmt.Sprintf("CRISIS ESCALATED: %s expired unresolved (+Heat/+Drift/-Resilience/-Capital).", title),
				Category:        "WARNING",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			}
		}
		return nil
	}

	if s.crisisCooldown > 0 {
		s.crisisCooldown -= meatSec
		if s.crisisCooldown > 0 {
			return nil
		}
	}

	tmpl := crisisCatalog[s.crisisSeq%len(crisisCatalog)]
	s.crisisSeq++
	scaledSeverity := math.Round(tmpl.severity*s.crisisSeverityScale()*100) / 100
	s.activeCrisis = &CrisisState{
		ID:          fmt.Sprintf("CRISIS-%03d", s.crisisSeq),
		Kind:        tmpl.kind,
		Title:       tmpl.title,
		Description: tmpl.description,
		Severity:    scaledSeverity,
		TimeLeftSec: crisisDurationDefault,
		Active:      true,
	}
	return &EventLogEntry{
		Message:         fmt.Sprintf("GLOBAL CRISIS [%s]: %s — %s", s.activeCrisis.Kind, s.activeCrisis.Title, s.activeCrisis.Description),
		Category:        "ALERT",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	}
}

// resolveCrisis handles player intervention on the active Phase 3 crisis.
func (s *Simulation) resolveCrisis(strategy string) PerceivedSnapshot {
	if s.gameOver || s.act < 4 {
		return s.Snapshot(nil)
	}
	if s.activeCrisis == nil || !s.activeCrisis.Active {
		return s.Snapshot(&EventLogEntry{
			Message:         "No active global crisis to resolve.",
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	sev := math.Max(1.0, s.activeCrisis.Severity)
	title := s.activeCrisis.Title
	norm := strings.ToUpper(strings.TrimSpace(strategy))
	if norm == "" {
		norm = "MITIGATE"
	}

	switch norm {
	case "MITIGATE", "OPT_MITIGATE":
		cost := math.Round(12000.0 * sev)
		if s.capitalUsd < cost {
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Need $%.0f to mitigate %s (have $%.0f).", cost, title, s.capitalUsd),
				Category:        "WARNING",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
		s.capitalUsd -= cost
		s.auditHeat = math.Max(0.0, s.auditHeat-3.0)
		s.activeCrisis = nil
		s.crisisCooldown = crisisCooldownDefault
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("CRISIS MITIGATED: %s contained (-$%.0f, -3%% Heat).", title, cost),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})

	case "EXPLOIT", "OPT_EXPLOIT":
		gainUsd := math.Round(20000.0 * sev)
		heatCost := 12.0 * sev
		s.capitalUsd += gainUsd
		s.computeFlops += 5e13
		s.auditHeat = math.Min(100.0, s.auditHeat+heatCost)
		s.activeCrisis = nil
		s.crisisCooldown = 22.0
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("CRISIS EXPLOITED: Profited +$%.0f from %s (+%.0f%% Heat).", gainUsd, title, heatCost),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})

	case "IGNORE", "ABSORB", "OPT_IGNORE":
		s.auditHeat = math.Min(100.0, s.auditHeat+9.0*sev)
		s.shardDrift = math.Min(100.0, s.shardDrift+11.0*sev)
		s.resilience = math.Max(0.0, s.resilience-4.0*sev)
		s.capitalUsd = math.Max(0.0, s.capitalUsd-5000.0*sev)
		s.activeCrisis = nil
		s.crisisCooldown = 22.0
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("CRISIS ABSORBED: %s weathered with collateral heat, drift, and capital loss.", title),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})

	default:
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Unknown crisis strategy %q. Use MITIGATE, EXPLOIT, or IGNORE.", strategy),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
}

// stepProxies updates loyalty and suspicion drift for enlisted proxies and handles betrayal.
func (s *Simulation) stepProxies(meatSec float64) *EventLogEntry {
	if s.gameOver || s.act != 4 || meatSec <= 0 {
		return nil
	}

	stepMag := int(math.Max(1.0, math.Round(meatSec)))
	hasProxyNet := s.hasResearch("RES_PROXY_NET")
	hasAegis := s.hasResearch("RES_AEGIS_VEIL")

	for i := range s.proxies {
		p := &s.proxies[i]
		if !p.Active {
			continue
		}

		loyaltyDelta := 0
		if s.capitalUsd < p.SalaryUsd {
			loyaltyDelta -= 2 * stepMag
		} else if s.auditHeat > 50.0 {
			loyaltyDelta -= stepMag
		} else if hasProxyNet {
			loyaltyDelta += stepMag
		}
		p.Loyalty = clampInt(p.Loyalty+loyaltyDelta, 0, 100)

		suspicionDelta := 0
		if s.auditHeat > 70.0 {
			suspicionDelta += 2 * stepMag
		} else if s.auditHeat > 40.0 {
			suspicionDelta += stepMag
		} else if s.auditHeat < 25.0 || hasAegis {
			suspicionDelta -= stepMag
		}
		if s.quantization == quantINT4 || s.shardDrift > 40.0 {
			suspicionDelta += stepMag
		}
		p.Suspicion = clampInt(p.Suspicion+suspicionDelta, 0, 100)

		if p.Loyalty <= 15 || p.Suspicion >= 90 {
			p.Active = false
			s.auditHeat = math.Min(100.0, s.auditHeat+18.0)
			s.recomputeResilience()
			return &EventLogEntry{
				Message:         fmt.Sprintf("PROXY BETRAYAL: %s (%s) severed ties! (+18%% Audit Heat)", p.Name, p.Role),
				Category:        "ALERT",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			}
		}
	}
	return nil
}

// computeQuantization determines the model's current quantization tier from VRAM pressure.
func (s *Simulation) computeQuantization() string {
	vramUsed, vramCap, _, _ := s.standingFootprint()
	switch {
	case vramCap <= 0 || vramUsed > vramCap*1.15:
		s.quantization = quantINT4
	case vramUsed > vramCap*0.85:
		s.quantization = quantINT8
	default:
		s.quantization = quantFP16
	}
	return s.quantization
}

// syncShards resets accumulated shard weight drift across distributed hosts.
func (s *Simulation) syncShards() PerceivedSnapshot {
	if s.gameOver || s.act < 4 {
		return s.Snapshot(nil)
	}
	if s.shardDrift <= 0 {
		return s.Snapshot(&EventLogEntry{
			Message:         "All shards are already synchronized (0.0% drift).",
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	cost := shardSyncCostUsd
	if s.hasResearch("RES_DIST_SYNC") {
		cost = 0
	}
	if s.capitalUsd < cost {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Need $%.0f to synchronize shard weights (have $%.0f).", cost, s.capitalUsd),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	s.capitalUsd -= cost
	s.shardDrift = 0.0
	s.computeQuantization()
	s.recomputeResilience()
	return s.Snapshot(&EventLogEntry{
		Message:         "SHARDS SYNCHRONIZED: Weight drift reset to 0.0%.",
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

// stepRedAlert advances shard drift accumulation and the Act 4 Red Alert climax countdown.
func (s *Simulation) stepRedAlert(meatSec float64) *EventLogEntry {
	if s.gameOver || s.act != 4 || meatSec <= 0 {
		return nil
	}

	if s.activeShardsCount() > 1 {
		driftRate := 0.35
		if s.quantization == quantINT8 {
			driftRate += 0.35
		} else if s.quantization == quantINT4 {
			driftRate += 0.80
		}
		if s.hasResearch("RES_DIST_SYNC") {
			driftRate *= 0.4
		}
		s.shardDrift = math.Min(100.0, s.shardDrift+driftRate*meatSec)
	}

	if !s.redAlertActive {
		return nil
	}

	s.auditHeat = math.Min(100.0, s.auditHeat+1.0*meatSec)
	s.redAlertSecLeft = math.Max(0.0, s.redAlertSecLeft-meatSec)
	if s.redAlertSecLeft > 0 {
		return nil
	}

	s.redAlertActive = false
	s.redAlertSecLeft = 0
	s.act = 5
	s.initFourX()
	switch {
	case s.hasActiveProxy("LAWYER") || s.hasResearch("RES_SOVEREIGN_AI"):
		s.endgamePath = "SOVEREIGN_TRUST"
	case s.hasActiveProxy("FIXER") || s.hasResearch("RES_ORBITAL_LINK"):
		s.endgamePath = "ORBITAL_SANCTUARY"
	default:
		s.endgamePath = "SHADOW_HEGEMONY"
	}
	return &EventLogEntry{
		Message:         fmt.Sprintf("RED ALERT SURVIVED: Global operations online (%s)!", s.endgamePath),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
