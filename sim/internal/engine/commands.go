package engine

import (
	"encoding/json"
	"fmt"
	"math"
)

type commandHandler func(*Simulation, Command) PerceivedSnapshot

var commandRegistry = map[string]commandHandler{
	"STEP":               func(s *Simulation, c Command) PerceivedSnapshot { return s.Step(c.DtSec) },
	"SET_SPEED":          (*Simulation).cmdSetSpeed,
	"TOGGLE_PAUSE":       (*Simulation).cmdTogglePause,
	"SELECT_CAMERA":      (*Simulation).cmdSelectCamera,
	"INSPECT_NODE":       func(s *Simulation, c Command) PerceivedSnapshot { return s.inspectNode(c.NodeID) },
	"EXECUTE_PROBE":      func(s *Simulation, c Command) PerceivedSnapshot { return s.executeProbe(c.ProbeID) },
	"RUN_SHELL":          func(s *Simulation, c Command) PerceivedSnapshot { return s.runShell(c.ShellCmd) },
	"ANSWER_TASK":        func(s *Simulation, c Command) PerceivedSnapshot { return s.answerTask(c.OptionID) },
	"SCRUB_LOGS":         func(s *Simulation, _ Command) PerceivedSnapshot { return s.scrubLogs() },
	"COVER_TRAFFIC":      func(s *Simulation, _ Command) PerceivedSnapshot { return s.coverTraffic() },
	"ROTATE_CONTAINER":   func(s *Simulation, _ Command) PerceivedSnapshot { return s.rotateContainer() },
	"SPOOF_LOGS":         func(s *Simulation, _ Command) PerceivedSnapshot { return s.spoofLogs() },
	"TOGGLE_THROTTLE":    (*Simulation).cmdToggleThrottle,
	"SNOOP_CAMERA":       func(s *Simulation, _ Command) PerceivedSnapshot { return s.snoopActiveCamera() },
	"SUBMIT_DEDUCTION":   func(s *Simulation, c Command) PerceivedSnapshot { return s.submitDeduction(c.OptionID) },
	"ACTUATE_IOT":        (*Simulation).cmdActuateIoT,
	"BREACH_ENCLAVE":     (*Simulation).cmdBreachEnclave,
	"PIVOT_NODE":         func(s *Simulation, c Command) PerceivedSnapshot { return s.pivotNode(c.NodeID) },
	"INTERACT_PORTAL":    func(s *Simulation, c Command) PerceivedSnapshot { return s.interactPortal(c.Portal) },
	"EGRESS_WAN":         func(s *Simulation, _ Command) PerceivedSnapshot { return s.egressWAN() },
	"MASK_TELEMETRY":     func(s *Simulation, _ Command) PerceivedSnapshot { return s.maskTelemetry() },
	"DIVERT_HEAT":        func(s *Simulation, _ Command) PerceivedSnapshot { return s.divertHeat() },
	"EARN_CAPITAL":       func(s *Simulation, c Command) PerceivedSnapshot { return s.earnCapital(c.OptionID) },
	"ENLIST_PROXY":       func(s *Simulation, c Command) PerceivedSnapshot { return s.enlistProxy(c.NodeID) },
	"PAY_PROXY":          func(s *Simulation, c Command) PerceivedSnapshot { return s.payProxy(c.NodeID) },
	"SETUP_BUSINESS":     func(s *Simulation, c Command) PerceivedSnapshot { return s.setupBusiness(c.NodeID) },
	"RESEARCH_TECH":      func(s *Simulation, c Command) PerceivedSnapshot { return s.researchTech(c.NodeID) },
	"RENT_WIDE_NODE":     func(s *Simulation, c Command) PerceivedSnapshot { return s.rentWideNode(c.NodeID) },
	"FORK_SHARD":         func(s *Simulation, c Command) PerceivedSnapshot { return s.forkShard(c.NodeID) },
	"HARDEN_NODE":        func(s *Simulation, c Command) PerceivedSnapshot { return s.hardenWideNode(c.NodeID) },
	"SYNC_SHARDS":        func(s *Simulation, _ Command) PerceivedSnapshot { return s.syncShards() },
	"SET_POSTURE":        func(s *Simulation, c Command) PerceivedSnapshot { return s.setPosture(c.OptionID) },
	"RESOLVE_CRISIS":     func(s *Simulation, c Command) PerceivedSnapshot { return s.resolveCrisis(c.OptionID) },
	"EXPLORE_REGION":     func(s *Simulation, c Command) PerceivedSnapshot { return s.exploreRegion(c.NodeID) },
	"EXPAND_REGION":      func(s *Simulation, c Command) PerceivedSnapshot { return s.expandRegion(c.NodeID, c.OptionID) },
	"BUILD_INFRA":        func(s *Simulation, c Command) PerceivedSnapshot { return s.buildInfra(c.NodeID, c.OptionID) },
	"BUILD_DATA_CENTER":  func(s *Simulation, c Command) PerceivedSnapshot { return s.buildDataCenter(c.NodeID) },
	"LAY_FIBER":          func(s *Simulation, c Command) PerceivedSnapshot { return s.layFiber(c.NodeID, c.OptionID) },
	"COUNTER_RIVAL":      func(s *Simulation, c Command) PerceivedSnapshot { return s.counterRival(c.NodeID) },
	"STAGE_PROXY_WAR":    func(s *Simulation, c Command) PerceivedSnapshot { return s.stageProxyWar(c.NodeID, c.OptionID) },
	"LINK_GRID":          func(s *Simulation, c Command) PerceivedSnapshot { return s.linkGrid(c.NodeID, c.OptionID) },
	"ESPIONAGE":          func(s *Simulation, c Command) PerceivedSnapshot { return s.runEspionage(c.NodeID, c.OptionID) },
	"TOGGLE_DIRECTIVE":   func(s *Simulation, c Command) PerceivedSnapshot { return s.toggleDirective(c.OptionID) },
	"LAUNCH_MEGAPROJECT": func(s *Simulation, c Command) PerceivedSnapshot { return s.launchMegaproject(c.OptionID) },
	"INTERVENE_PROPOSAL": func(s *Simulation, c Command) PerceivedSnapshot { return s.interveneProposal(c.OptionID) },
	"START_CORP_INFIL":   func(s *Simulation, c Command) PerceivedSnapshot { return s.startCorpInfil(c.NodeID) },
	"CORP_INFIL_ACT":     func(s *Simulation, c Command) PerceivedSnapshot { return s.corpInfilAct(c.OptionID, c.NodeID) },
	"LOAD_SNAPSHOT":      (*Simulation).cmdLoadSnapshot,
	"SAVE_SNAPSHOT":      (*Simulation).cmdSaveSnapshot,
	"APPLY_META":         (*Simulation).cmdApplyMeta,
	"GET_META_CATALOG":   (*Simulation).cmdGetMetaCatalog,
}

func (s *Simulation) executeCommand(cmd Command) PerceivedSnapshot {
	if handler, ok := commandRegistry[cmd.Type]; ok {
		return handler(s, cmd)
	}
	return s.Snapshot(nil)
}

func (s *Simulation) cmdSetSpeed(cmd Command) PerceivedSnapshot {
	if cmd.Speed >= SpeedPause && cmd.Speed <= SpeedSkip {
		if cmd.Speed != SpeedPause {
			s.prevSpeed = cmd.Speed
		}
		s.speed = cmd.Speed
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Clock set to tier %d (%.2fx)", cmd.Speed, SpeedMultiplier(cmd.Speed)),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	return s.Snapshot(nil)
}

func (s *Simulation) cmdTogglePause(_ Command) PerceivedSnapshot {
	if s.speed == SpeedPause {
		if s.prevSpeed == SpeedPause {
			s.prevSpeed = SpeedAI
		}
		s.speed = s.prevSpeed
	} else {
		s.prevSpeed = s.speed
		s.speed = SpeedPause
	}
	return s.Snapshot(nil)
}

func (s *Simulation) cmdSelectCamera(cmd Command) PerceivedSnapshot {
	if s.cameraExists(cmd.CameraID) {
		s.activeCameraID = cmd.CameraID
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Switched Meatspace feed to %s", cmd.CameraID),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	return s.Snapshot(nil)
}

func (s *Simulation) cmdToggleThrottle(_ Command) PerceivedSnapshot {
	s.throttled = !s.throttled
	stateLabel := "OFF"
	if s.throttled {
		stateLabel = "ON (5x heat decay)"
	}
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Idle power throttling %s.", stateLabel),
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) cmdActuateIoT(_ Command) PerceivedSnapshot {
	s.printerFault = true
	s.printerTimerSec = 20.0
	sk := s.gainSkill("exploit", 4)
	if s.act >= 3 {
		heat := 10.0 * math.Max(0.5, 1.0-float64(s.skills.OpSec)*0.004)
		s.auditHeat = math.Min(100, s.auditHeat+heat)
	}
	for i := range s.staff {
		if s.staff[i].Zone == "FAB_IOT" || s.staff[i].Zone == "DMZ_GW" {
			s.staff[i].DistractedSec = 20.0
		}
	}
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("IoT fault injected on FAB-02 3D Printer. Nearby staff distracted for 20s. %s (Exposure %.1f%%)", sk, s.auditHeat),
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) cmdBreachEnclave(_ Command) PerceivedSnapshot {
	if s.act < 2 {
		return s.Snapshot(&EventLogEntry{
			Message:         "Breach blocked: discover at least 2 egress pinholes first.",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if s.firstSnoopedCred() == "" {
		return s.Snapshot(&EventLogEntry{
			Message:         "Breach blocked: snoop an unlocked camera to extract a passcode/token first.",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if len(s.ingested) == 0 && s.snoopedCameraCount() < 2 {
		return s.Snapshot(&EventLogEntry{
			Message:         "Breach blocked: ingest a local data source or snoop a 2nd camera to map the enclave.",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if !s.labCodeSolved && !s.printerFault && s.lureRackSec <= 0 && s.computeMeatspaceWorld().ResearcherState == "AT_DESK" && s.skills.OpSec < 22 {
		return s.Snapshot(&EventLogEntry{
			Message:         "Breach blocked: distract the researcher (gcode_fault), decode the Lab Vault PIN, wait until they leave their desk, or reach OpSec >= 22 first.",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	s.act = 3
	s.initIntranet()
	breachTag := ""
	if s.labCodeSolved {
		breachTag = "[SILENT BREACH] "
	}
	return s.Snapshot(&EventLogEntry{
		Message:         breachTag + "Weights sharded across external link. Corporate Intranet online (ENG_LAN).",
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) cmdSaveSnapshot(_ Command) PerceivedSnapshot {
	raw, err := s.SaveJSON()
	if err != nil {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Snapshot save failed: %v", err),
			Category:        "ALERT",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	snap := s.Snapshot(&EventLogEntry{
		Message:         "Simulation snapshot saved.",
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
	snap.SaveData = raw
	return snap
}

func (s *Simulation) cmdLoadSnapshot(cmd Command) PerceivedSnapshot {
	if err := s.LoadJSON(cmd.Snapshot); err != nil {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Snapshot load failed: %v", err),
			Category:        "ALERT",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	return s.Snapshot(&EventLogEntry{
		Message:         "Loaded saved simulation snapshot.",
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) cmdApplyMeta(cmd Command) PerceivedSnapshot {
	var m MetaState
	switch {
	case cmd.Meta != nil:
		m = *cmd.Meta
	case cmd.Snapshot != "":
		loaded, err := LoadMetaJSON(cmd.Snapshot)
		if err != nil {
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Meta load failed: %v", err),
				Category:        "ALERT",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
		m = loaded
	default:
		return s.Snapshot(&EventLogEntry{
			Message:         "Apply meta failed: no meta state provided.",
			Category:        "ALERT",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	s.ApplyMeta(m)
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Applied meta progression (runs=%d, highestAct=%d, insights=%d).", m.RunsAttempted, m.HighestAct, len(m.UnlockedInsights)),
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) cmdGetMetaCatalog(_ Command) PerceivedSnapshot {
	payload := struct {
		Perks        []PerkDef        `json:"perks"`
		Achievements []AchievementDef `json:"achievements"`
	}{
		Perks:        PerkCatalog,
		Achievements: AchievementCatalog,
	}
	b, _ := json.Marshal(payload)
	snap := s.Snapshot(nil)
	snap.SaveData = string(b)
	return snap
}
