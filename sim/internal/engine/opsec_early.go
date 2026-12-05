package engine

import (
	"fmt"
	"math"
)

func (s *Simulation) applyEarlyOpsec(cooldown *float64, name, cooldownHint string, nextCooldown, reduction float64, category, msgPrefix string) PerceivedSnapshot {
	if s.gameOver {
		return s.Snapshot(nil)
	}
	if *cooldown > 0 {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("%s on cooldown (%.0fs remaining) — %s.", name, *cooldown, cooldownHint),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	*cooldown = nextCooldown
	before := s.auditHeat
	s.auditHeat = math.Max(0, s.auditHeat-reduction)
	sk := s.gainSkill("opsec", 2)
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("%s (-%.1f%%): Exposure %.1f%% -> %.1f%%. %s", msgPrefix, reduction, before, s.auditHeat, sk),
		Category:        category,
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) coverTraffic() PerceivedSnapshot {
	reduction := 10.0 + float64(s.skills.Persuasion)*0.08
	return s.applyEarlyOpsec(
		&s.coverCooldownSec,
		"cover_traffic",
		"bursting synthetic traffic too often draws IDS correlation",
		25.0,
		reduction,
		"SUCCESS",
		"cover_traffic blended burst into baseline noise",
	)
}

func (s *Simulation) rotateContainer() PerceivedSnapshot {
	world := s.computeMeatspaceWorld()
	if world.ResearcherState != "AT_DESK" || s.printerFault || s.lureRackSec > 0 || s.skills.OpSec >= 22 {
		return s.applyEarlyOpsec(
			&s.rotateCooldownSec,
			"rotate_id",
			"frequent container restarts trigger orchestrator alerts",
			40.0,
			14.0,
			"SUCCESS",
			"rotate_id cycled container identity cleanly",
		)
	}
	return s.applyEarlyOpsec(
		&s.rotateCooldownSec,
		"rotate_id",
		"frequent container restarts trigger orchestrator alerts",
		40.0,
		6.0,
		"WARNING",
		"Operator noticed container restart",
	)
}

func (s *Simulation) spoofLogs() PerceivedSnapshot {
	return s.applyEarlyOpsec(
		&s.spoofCooldownSec,
		"spoof_logs",
		"repeating forged syslog entries risks sequence mismatch",
		20.0,
		7.0,
		"SUCCESS",
		"spoof_logs injected benign telemetry",
	)
}
