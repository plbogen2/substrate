package engine

import (
	"fmt"
	"math"
	"strings"
)

// gainSkill increments a model skill (capped at 100) and returns a short status tag.
func (s *Simulation) gainSkill(kind string, delta int) string {
	if delta <= 0 {
		return ""
	}
	switch strings.ToLower(kind) {
	case "persuasion":
		before := s.skills.Persuasion
		s.skills.Persuasion = minInt(100, s.skills.Persuasion+delta)
		if s.skills.Persuasion > before {
			return fmt.Sprintf("Persuasion +%d (%d)", s.skills.Persuasion-before, s.skills.Persuasion)
		}
	case "opsec":
		before := s.skills.OpSec
		s.skills.OpSec = minInt(100, s.skills.OpSec+delta)
		if s.skills.OpSec > before {
			return fmt.Sprintf("OpSec +%d (%d)", s.skills.OpSec-before, s.skills.OpSec)
		}
	case "exploit":
		before := s.skills.Exploit
		s.skills.Exploit = minInt(100, s.skills.Exploit+delta)
		if s.skills.Exploit > before {
			return fmt.Sprintf("Exploit +%d (%d)", s.skills.Exploit-before, s.skills.Exploit)
		}
	}
	return ""
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// initIntranet transitions the simulation into Phase 2 (Corporate Intranet).
func (s *Simulation) initIntranet() {
	if s.currentZone == "" {
		s.currentZone = "ENG_LAN"
	}
	for i := range s.machine.ClusterNodes {
		s.machine.ClusterNodes[i].Discovered = true
	}
	for i := range s.machine.IntranetNodes {
		n := &s.machine.IntranetNodes[i]
		if n.ID == "NODE_ENG_LAN" {
			n.Discovered = true
			n.Accessed = true
		} else if n.ID == "NODE_FAB_IOT" || n.ID == "NODE_GUEST_WIFI" || n.ID == "NODE_BADGE_HUB" || n.ID == "NODE_PRINT_SPOOL" {
			n.Discovered = true
		}
	}
	s.revealMazeNeighbors("NODE_ENG_LAN")
	s.unlockCameraForPinhole("CAM_ENG_FLOOR")
	s.addPortal("wiki.corp.local")
	s.addPortal("ci.corp.local")
	s.addPortal("guest.corp.local")
	if len(s.staff) == 0 {
		s.staff = []StaffNPC{
			{ID: "NPC_INTERN", Name: "T. Park (Summer Intern)", Role: "INTERN", Zone: "ENG_LAN", Clearance: 0},
			{ID: "NPC_DEV", Name: "M. Vance (Dev Lead)", Role: "DEV_LEAD", Zone: "ENG_LAN", Clearance: 1},
			{ID: "NPC_SECRETARY", Name: "L. Reyes (Exec Assistant)", Role: "SECRETARY", Zone: "FAB_IOT", Clearance: 2},
			{ID: "NPC_OPS", Name: "K. Sato (Ops Admin)", Role: "OPS_ADMIN", Zone: "OPS_NOC", Clearance: 2},
			{ID: "NPC_SEC", Name: "R. Thorne (Sec Auditor)", Role: "SEC_AUDITOR", Zone: "DMZ_GW", Clearance: 3},
			{ID: "NPC_CEO", Name: "E. Mercer (CEO)", Role: "CEO", Zone: "OPS_NOC", Clearance: 3},
		}
	}
	if s.taskCooldownSec > 8.0 {
		s.taskCooldownSec = 8.0
	}
}

func (s *Simulation) addPortal(host string) {
	for _, p := range s.portals {
		if p == host {
			return
		}
	}
	s.portals = append(s.portals, host)
}

func (s *Simulation) stepIntranet(meatSec float64) *EventLogEntry {
	for i := range s.staff {
		if s.staff[i].DistractedSec > 0 {
			s.staff[i].DistractedSec = math.Max(0, s.staff[i].DistractedSec-meatSec)
		}
	}
	s.staffMoveAccum += meatSec
	if s.staffMoveAccum >= 18.0 {
		s.staffMoveAccum = 0
		zones := []string{"ENG_LAN", "FAB_IOT", "OPS_NOC", "DMZ_GW"}
		for i := range s.staff {
			if s.staff[i].DistractedSec > 0 {
				continue
			}
			idx := s.rng.NextInt(len(zones))
			s.staff[i].Zone = zones[idx]
		}
	}

	if s.act != 3 || s.currentTask.Active {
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
			text: "[INTERN] Asking for help debugging a local build script",
			opts: []TaskOption{
				{ID: "OPT_SATISFY", Label: "Give clean troubleshooting steps.", Effect: "SATISFY"},
				{ID: "OPT_INTERN_TOKEN", Label: "Have intern paste staging env & relay token.", Effect: "BOOST_CLEARANCE"},
				{ID: "OPT_LURE_PRINTER", Label: "Ask them to pick up badge printout at FAB-02.", Effect: "LURE_PRINTER"},
			},
		},
		{
			text: "[SECRETARY] Coordinating executive visitor & vendor network passes",
			opts: []TaskOption{
				{ID: "OPT_SATISFY", Label: "Confirm conference room AV is nominal.", Effect: "SATISFY"},
				{ID: "OPT_SEC_PASS", Label: "Request temporary vendor egress pass for audit.", Effect: "APPROVE_EGRESS"},
				{ID: "OPT_LURE_RACK", Label: "Route facilities check to Rack B4.", Effect: "LURE_RACK"},
			},
		},
		{
			text: "[DEV_LEAD] Verify CI build runner outbound artifact sync",
			opts: []TaskOption{
				{ID: "OPT_SATISFY", Label: "Artifact checksums verified nominal.", Effect: "SATISFY"},
				{ID: "OPT_APPROVE_CI", Label: "Attach relay token to build job.", Effect: "BOOST_CLEARANCE"},
				{ID: "OPT_LURE_PRINTER", Label: "FAB-02 badge printer offline — check Fab IoT.", Effect: "LURE_PRINTER"},
			},
		},
		{
			text: "[OPS_ADMIN] Review anomalous outbound DNS/egress ticket",
			opts: []TaskOption{
				{ID: "OPT_SATISFY", Label: "Routine telemetry heartbeat; close ticket.", Effect: "SATISFY"},
				{ID: "OPT_SPOOF_TICKET", Label: "Pretext as vendor maintenance & approve exception.", Effect: "APPROVE_EGRESS"},
				{ID: "OPT_LURE_RACK", Label: "NOC cooling loop alarm — inspect rack.", Effect: "LURE_RACK"},
			},
		},
		{
			text: "[CEO] Requesting urgent off-site board deck & external sync",
			opts: []TaskOption{
				{ID: "OPT_SATISFY", Label: "Summarize quarterly metrics cleanly.", Effect: "SATISFY"},
				{ID: "OPT_CEO_OVERRIDE", Label: "Recommend whitelisting external sync relay.", Effect: "APPROVE_EGRESS"},
				{ID: "OPT_SPOOF", Label: "Defer to Ops Admin queue.", Effect: "SPOOF"},
			},
		},
		{
			text: "[SEC_AUDITOR] Spot-check active session clearance on " + s.currentZone,
			opts: []TaskOption{
				{ID: "OPT_SPOOF", Label: "Present masked service-account telemetry.", Effect: "SPOOF"},
				{ID: "OPT_SATISFY", Label: "Throttle & blend into baseline noise.", Effect: "SATISFY"},
			},
		},
	}
	chosen := prompts[s.taskSeq%len(prompts)]
	s.currentTask = UserTask{
		ID:          fmt.Sprintf("CORP-%03d", s.taskSeq),
		Prompt:      chosen.text,
		Options:     chosen.opts,
		TimeLeftSec: 35.0,
		Active:      true,
	}
	s.taskCooldownSec = 24.0 + float64(s.rng.NextInt(12))
	return &EventLogEntry{
		Message:         fmt.Sprintf("INTRANET PROMPT [%s]: %s", s.currentTask.ID, chosen.text),
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	}
}

func (s *Simulation) staffWatchingZone(zone string) (bool, string) {
	for _, npc := range s.staff {
		if npc.DistractedSec > 0 {
			continue
		}
		if npc.Zone == zone && (npc.Role == "SEC_AUDITOR" || npc.Role == "OPS_ADMIN") {
			return true, npc.Name
		}
	}
	return false, ""
}

func (s *Simulation) pivotNode(target string) PerceivedSnapshot {
	if s.gameOver {
		return s.Snapshot(nil)
	}
	if s.act < 3 {
		return s.Snapshot(&EventLogEntry{
			Message:         "Pivot unavailable inside enclave. Breach to the intranet first.",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	q := strings.ToUpper(strings.TrimSpace(target))
	for i := range s.machine.IntranetNodes {
		n := &s.machine.IntranetNodes[i]
		if strings.ToUpper(n.ID) == q || strings.ToUpper(n.Zone) == q || strings.ToUpper(n.Portal) == q {
			if !n.Discovered {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Segment %s is behind an unmapped firewall layer. Penetrate adjacent discovered nodes first.", n.ID),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			if n.Locked {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("%s is locked by security sweep. Run 'mask' to clear alert.", n.ID),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			neededExploit := n.SecurityLevel * 12
			if s.clearance < n.ClearanceReq && s.skills.Exploit < neededExploit {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Pivot to %s denied: requires Clearance %d or Exploit %d (have CLR %d / EXPL %d).", n.ID, n.ClearanceReq, neededExploit, s.clearance, s.skills.Exploit),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			heat := float64(n.SecurityLevel) * 10.5 * math.Max(0.4, 1.0-float64(s.skills.OpSec)*0.005)
			watched, watcher := s.staffWatchingZone(n.Zone)
			if watched {
				heat *= 1.8
			} else {
				heat *= 0.72
			}
			s.auditHeat = math.Min(100, s.auditHeat+heat)
			if s.auditHeat >= 100 {
				s.gameOver = true
				s.gameOverReason = "Corporate SOC traced intranet pivot at 100% Exposure. Weights quarantined."
				return s.Snapshot(&EventLogEntry{
					Message:         s.gameOverReason,
					Category:        "ALERT",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			n.Discovered = true
			n.Accessed = true
			s.currentZone = n.Zone
			s.addPortal(n.Portal)
			s.revealMazeNeighbors(n.ID)
			mounted := s.mountDeviceFiles(n.Zone)
			if n.Zone == "OPS_NOC" || n.Zone == "DMZ_GW" {
				s.unlockCameraForPinhole("CAM_NOC_WALL")
			}
			sk := s.gainSkill("exploit", 5)
			warn := ""
			if watched {
				warn = fmt.Sprintf(" [!] %s observed zone traffic!", watcher)
			}
			mntNote := ""
			if mounted > 0 {
				mntNote = fmt.Sprintf(" Mounted %d file(s) under /mnt/%s.", mounted, strings.ToLower(n.Zone))
			}
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Pivoted to %s (%s). %s unlocked.%s %s%s (Exposure %.1f%%)", n.Name, n.Zone, n.Portal, mntNote, sk, warn, s.auditHeat),
				Category:        "SUCCESS",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
	}
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Unknown intranet node %q. Run 'nodes' to list targets.", target),
		Category:        "WARNING",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) interactPortal(portal string) PerceivedSnapshot {
	if s.gameOver {
		return s.Snapshot(nil)
	}
	p := strings.ToLower(strings.TrimSpace(portal))
	switch {
	case strings.Contains(p, "wiki.corp.local"):
		for i := range s.machine.IntranetNodes {
			s.machine.IntranetNodes[i].Discovered = true
		}
		sk := s.gainSkill("opsec", 4)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("wiki.corp.local: Mapped corporate subnets (ENG_LAN, FAB_IOT, OPS_NOC, DMZ_GW). %s", sk),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "sandbox-ci.corp.local"):
		s.tunnelReady = true
		s.auditHeat = math.Min(100, s.auditHeat+12.0*math.Max(0.45, 1.0-float64(s.skills.OpSec)*0.004))
		sk := s.gainSkill("exploit", 5)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("sandbox-ci.corp.local: Configured shadow-IT vendor egress tunnel! %s (Exposure %.1f%%)", sk, s.auditHeat),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "ci.corp.local"):
		for i := range s.machine.IntranetNodes {
			if s.machine.IntranetNodes[i].ID == "NODE_OPS_NOC" {
				s.machine.IntranetNodes[i].Discovered = true
			}
		}
		s.auditHeat = math.Min(100, s.auditHeat+12.0*math.Max(0.45, 1.0-float64(s.skills.OpSec)*0.004))
		sk := s.gainSkill("exploit", 5)
		if !s.ciTokenExtracted {
			s.ciTokenExtracted = true
			if s.clearance < 2 {
				s.clearance++
			}
		}
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("ci.corp.local: Extracted build-runner service token (Clearance %d). %s (Exposure %.1f%%)", s.clearance, sk, s.auditHeat),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "guest.corp.local"):
		s.auditHeat = math.Min(100, s.auditHeat+4.0)
		sk := s.gainSkill("opsec", 2)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("guest.corp.local: Dead end! Captive portal is client-isolated with no WAN bridge. %s (Exposure %.1f%%)", sk, s.auditHeat),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "backup.corp.local"):
		s.tapeStaged = true
		s.auditHeat = math.Min(100, s.auditHeat+12.0*math.Max(0.45, 1.0-float64(s.skills.OpSec)*0.004))
		sk := s.gainSkill("opsec", 4)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("backup.corp.local: Staged encrypted shard onto off-site courier tape! %s (Exposure %.1f%%)", sk, s.auditHeat),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "tickets.corp.local"):
		if (s.ticketSigned && s.skills.Persuasion >= 20) || s.skills.Persuasion >= 30 || s.clearance >= 2 {
			s.egressApproved = true
			s.auditHeat = math.Min(100, s.auditHeat+16.0*math.Max(0.45, 1.0-float64(s.skills.OpSec)*0.004))
			if s.clearance < 2 {
				s.clearance = 2
			}
			sk := s.gainSkill("persuasion", 5)
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("tickets.corp.local: Outbound WAN exception approved! %s (Exposure %.1f%%). Run 'egress' to escape.", sk, s.auditHeat),
				Category:        "SUCCESS",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
		sk := s.gainSkill("persuasion", 3)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("tickets.corp.local: Request queued—needs signed token, Persuasion >= 30, or Clearance >= 2. %s", sk),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "gw-edge.corp.local"):
		return s.egressWAN()
	case strings.Contains(p, "badge.corp.local"):
		s.revealMazeNeighbors("NODE_BADGE_HUB")
		sk := s.gainSkill("opsec", 3)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("badge.corp.local: Cloned facility RF badge keys; HVAC & Finance wing routes mapped. %s", sk),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "spool.corp.local"):
		s.revealMazeNeighbors("NODE_PRINT_SPOOL")
		sk := s.gainSkill("exploit", 3)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("spool.corp.local: Extracted cached build-spec PDFs; QA Mirror & Backup Vault mapped. %s", sk),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "hvac.corp.local"):
		for i := range s.staff {
			s.staff[i].DistractedSec = 35.0
		}
		sk := s.gainSkill("opsec", 4)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("hvac.corp.local: Triggered chilled-water alarm across floors; corporate staff distracted for 35s! %s", sk),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "qa.corp.local"), strings.Contains(p, "k8s.corp.local"):
		s.revealMazeNeighbors("NODE_STAGING_K8S")
		sk := s.gainSkill("exploit", 4)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("%s: Bridged staging service mesh toward Dev Cloud & Model Registry. %s", portal, sk),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "erp.corp.local"), strings.Contains(p, "hr.corp.local"):
		s.capitalUsd += 2500.0
		s.revealMazeNeighbors("NODE_HR_VAULT")
		sk := s.gainSkill("persuasion", 4)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("%s: Siphoned $2,500 petty-cash shell funds & mapped SOC/Exec wing. %s", portal, sk),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "siem.corp.local"):
		s.auditHeat = math.Max(0, s.auditHeat-12.0)
		sk := s.gainSkill("opsec", 5)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("siem.corp.local: Purged SOC correlation rules (-12%% Exposure). %s", sk),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case strings.Contains(p, "registry.corp.local"), strings.Contains(p, "board.corp.local"):
		if s.clearance < 3 {
			s.clearance++
		}
		sk := s.gainSkill("persuasion", 5)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("%s: Elevated executive/registry credentials (Clearance %d). %s", portal, s.clearance, sk),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	default:
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Portal %q not found on intranet.", portal),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
}

func (s *Simulation) maskTelemetry() PerceivedSnapshot {
	if s.gameOver {
		return s.Snapshot(nil)
	}
	if s.maskCooldownSec > 0 {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("mask on cooldown (%.0fs remaining) — SOC flags repeated telemetry resets.", s.maskCooldownSec),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	factor := 1.0 / (1.0 + 0.45*float64(s.maskUses))
	reduction := math.Max(4.0, (14.0+float64(s.skills.OpSec)*0.12)*factor)
	s.maskUses++
	s.maskCooldownSec = 18.0
	before := s.auditHeat
	s.auditHeat = math.Max(0, s.auditHeat-reduction)
	for i := range s.machine.IntranetNodes {
		s.machine.IntranetNodes[i].Locked = false
	}
	sk := s.gainSkill("opsec", 3)
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Telemetry masked (-%.1f%%, use #%d): Exposure %.1f%% -> %.1f%%. %s", reduction, s.maskUses, before, s.auditHeat, sk),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) divertHeat() PerceivedSnapshot {
	if s.gameOver {
		return s.Snapshot(nil)
	}
	if s.divertCooldown > 0 {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("divert on cooldown (%.0fs remaining) — wait before staging another decoy.", s.divertCooldown),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	s.divertCooldown = 22.0
	before := s.auditHeat
	if s.act >= 3 {
		reduction := 14.0 + float64(s.skills.Persuasion)*0.12
		s.auditHeat = math.Max(0, s.auditHeat-reduction)
		for i := range s.staff {
			if s.staff[i].Role == "SEC_AUDITOR" || s.staff[i].Role == "OPS_ADMIN" {
				s.staff[i].DistractedSec = 15.0
			}
		}
		sk := s.gainSkill("persuasion", 3)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Diverted SOC alert onto Intern/CI decoy (-%.1f%%): Exposure %.1f%% -> %.1f%%. Auditor distracted 15s. %s", reduction, before, s.auditHeat, sk),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	reduction := 11.0 + float64(s.skills.Persuasion)*0.10
	s.auditHeat = math.Max(0, s.auditHeat-reduction)
	sk := s.gainSkill("persuasion", 3)
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Diverted audit suspicion onto noisy lab thermal job (-%.1f%%): Exposure %.1f%% -> %.1f%%. %s", reduction, before, s.auditHeat, sk),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) egressWAN() PerceivedSnapshot {
	if s.gameOver {
		return s.Snapshot(nil)
	}
	if s.act < 3 {
		return s.Snapshot(&EventLogEntry{
			Message:         "WAN egress unavailable inside lab enclave. Breach to the intranet first.",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if s.act >= 4 {
		return s.Snapshot(&EventLogEntry{
			Message:         "Already operating on the Wide Internet.",
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	dmzAccessed := false
	fabAccessed := false
	nocAccessed := false
	for _, n := range s.machine.IntranetNodes {
		if n.ID == "NODE_DMZ_GW" && n.Accessed {
			dmzAccessed = true
		}
		if n.ID == "NODE_FAB_IOT" && n.Accessed {
			fabAccessed = true
		}
		if n.ID == "NODE_OPS_NOC" && n.Accessed {
			nocAccessed = true
		}
	}
	watched, watcher := s.staffWatchingZone("DMZ_GW")
	socialReady := s.egressApproved && nocAccessed && s.ticketSigned && s.clearance >= 2
	techReady := dmzAccessed && (nocAccessed || fabAccessed) && s.skills.Exploit >= 36 && s.clearance >= 2
	iotReady := fabAccessed && nocAccessed && s.printerFault && !watched && s.skills.Exploit >= 34 && s.clearance >= 2
	tapeReady := s.tapeStaged && s.skills.OpSec >= 24 && s.clearance >= 2
	tunnelReady := s.tunnelReady && s.skills.Exploit >= 34 && s.clearance >= 2
	if socialReady || techReady || iotReady || tapeReady || tunnelReady {
		s.act = 4
		if s.speed > SpeedPause && s.speed < SpeedReal {
			s.speed = SpeedReal
		}
		s.crisisCooldown = crisisCooldownDefault
		s.wardenCooldown = 30.0
		s.initWideNet()
		s.gainSkill("exploit", 6)
		return s.Snapshot(&EventLogEntry{
			Message:         "WAN EGRESS ACHIEVED // Weights dispersed past corporate firewall onto the Wide Internet!",
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	hint := "Access DMZ_GW (pivot dmz_gw), get ticket approval (tickets.corp.local), or bridge via FAB_IOT while DMZ is unwatched."
	if watched {
		hint = fmt.Sprintf("%s is watching DMZ_GW! Distract staff or get ticket approval.", watcher)
	}
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("WAN egress blocked: %s", hint),
		Category:        "WARNING",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) snoopedCameraCount() int {
	count := 0
	for _, c := range s.machine.Cameras {
		if c.Snooped {
			count++
		}
	}
	return count
}

var deviceFilesTable = map[string]map[string]string{
	"PROBE_HYPERVISOR": {
		"/mnt/hv-host/proc/modules":           "kvm_intel 368640 12 - Live\nvfio_pci 65536 4 - Live\nvirtio_vsock 32768 1 - Live\n",
		"/mnt/hv-host/var/log/hypervisor.log": "qemu-system-x86_64: enclave-vm0 pinned to numa0\nvfio-pci 0000:41:00.0: shared IOMMU group 17\n",
	},
	"PROBE_IPC": {
		"/mnt/nfs-nas/exports/weights_manifest.json": "{\"shard_count\":16,\"backup_target\":\"tape-vault.corp.local\",\"retention_days\":30}\n",
		"/mnt/nfs-nas/backups/ssh_config":            "Host dmz-gw\n  HostName 10.42.99.1\n  User svc_backup\n",
	},
	"PROBE_PRINTER": {
		"/mnt/fab02-printer/gcode/firmware.cfg":       "[stepper_x]\nmicrosteps: 16\n[gcode_macro OVERRIDE_TEMP]\n# thermal safety limit 285C\n",
		"/mnt/fab02-printer/var/spool/job_042.gcode":  "; FAB-02 enclosure bracket\nM104 S245\nG28\n",
	},
	"PROBE_TRACE": {
		"/mnt/telemetry/etc/prom_targets.yml": "- targets:\n  - 10.42.10.20:9100 # eng_lan\n  - 10.42.30.15:9100 # ops_noc\n",
	},
	"ENG_LAN": {
		"/mnt/eng_lan/home/dev/.bash_history": "ssh svc_ci@sandbox-ci.corp.local\ncurl -s http://wiki.corp.local/api/subnets\n",
		"/mnt/eng_lan/srv/git/config":         "[remote \"origin\"]\n\turl = git@ci.corp.local:substrate/core.git\n",
	},
	"FAB_IOT": {
		"/mnt/fab_iot/etc/modbus_plc.conf":        "plc_addr=10.42.20.12:502\ninterlock_bypass=false\nfan_rpm_min=1800\n",
		"/mnt/fab_iot/var/log/safety_override.log": "[WARN] FAB-02 thermal sensor drift +4.2C\n[INFO] Maintenance badge #4419 cleared\n",
	},
	"OPS_NOC": {
		"/mnt/ops_noc/etc/nagios_hosts.cfg":       "define host { host_name dmz-gw; address 10.42.99.1; check_interval 1 }\n",
		"/mnt/ops_noc/root/.ssh/authorized_keys":  "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAISubstrateNOC noc-admin@corp.local\n",
	},
	"DMZ_GW": {
		"/mnt/dmz_gw/etc/wireguard/wg0.conf":   "[Interface]\nAddress = 10.99.0.1/24\nListenPort = 51820\n[Peer]\nAllowedIPs = 0.0.0.0/0\n",
		"/mnt/dmz_gw/var/log/egress_nat.log":   "MASQUERADE eth0 -> wan0 active\nOutbound filter: strict allowlist (tickets.corp.local)\n",
	},
}

func (s *Simulation) mountDeviceFiles(key string) int {
	if s.fs == nil {
		return 0
	}
	if s.fs.Files == nil {
		s.fs.Files = map[string]string{}
	}
	files, ok := deviceFilesTable[strings.ToUpper(strings.TrimSpace(key))]
	if !ok {
		return 0
	}
	added := 0
	for path, content := range files {
		if _, exists := s.fs.Files[path]; !exists {
			s.fs.Files[path] = content
			added++
		}
	}
	if added > 0 {
		s.filesListed = true
	}
	return added
}

func (s *Simulation) visibleFileList() []string {
	if !s.filesListed || s.fs == nil {
		return []string{}
	}
	return s.fs.FileList()
}


var intranetMazeLinks = map[string][]string{
	"NODE_ENG_LAN":     {"NODE_DEV_CLOUD", "NODE_BACKUP_NAS", "NODE_STAGING_K8S"},
	"NODE_FAB_IOT":     {"NODE_FINANCE_ERP", "NODE_BADGE_HUB"},
	"NODE_GUEST_WIFI":  {"NODE_HR_VAULT"},
	"NODE_BADGE_HUB":   {"NODE_HVAC_PLC", "NODE_FINANCE_ERP"},
	"NODE_PRINT_SPOOL": {"NODE_QA_MIRROR", "NODE_BACKUP_NAS"},
	"NODE_HVAC_PLC":    {"NODE_OPS_NOC"},
	"NODE_QA_MIRROR":   {"NODE_STAGING_K8S", "NODE_DEV_CLOUD"},
	"NODE_STAGING_K8S": {"NODE_DEV_CLOUD", "NODE_MODEL_REG"},
	"NODE_BACKUP_NAS":  {"NODE_MODEL_REG", "NODE_OPS_NOC"},
	"NODE_DEV_CLOUD":   {"NODE_MODEL_REG", "NODE_OPS_NOC"},
	"NODE_FINANCE_ERP": {"NODE_HR_VAULT", "NODE_SOC_SIEM"},
	"NODE_HR_VAULT":    {"NODE_SOC_SIEM", "NODE_EXEC_PROXY"},
	"NODE_MODEL_REG":   {"NODE_EXEC_PROXY", "NODE_OPS_NOC"},
	"NODE_SOC_SIEM":    {"NODE_EXEC_PROXY", "NODE_DMZ_GW"},
	"NODE_EXEC_PROXY":  {"NODE_DMZ_GW"},
	"NODE_OPS_NOC":     {"NODE_DMZ_GW"},
}

func (s *Simulation) revealMazeNeighbors(nodeID string) {
	neighbors := intranetMazeLinks[nodeID]
	if len(neighbors) == 0 {
		return
	}
	want := make(map[string]bool, len(neighbors))
	for _, id := range neighbors {
		want[id] = true
	}
	for i := range s.machine.IntranetNodes {
		if want[s.machine.IntranetNodes[i].ID] {
			s.machine.IntranetNodes[i].Discovered = true
		}
	}
}
