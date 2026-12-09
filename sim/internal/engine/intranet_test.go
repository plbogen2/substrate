package engine

import (
	"strings"
	"testing"
)

func TestGainSkillAndCaps(t *testing.T) {
	sim := NewSimulation(42)
	if tag := sim.gainSkill("persuasion", 0); tag != "" {
		t.Fatalf("expected empty tag for zero delta, got %q", tag)
	}
	if tag := sim.gainSkill("persuasion", 10); !strings.Contains(tag, "Persuasion +10") {
		t.Fatalf("unexpected persuasion tag: %q", tag)
	}
	if tag := sim.gainSkill("opsec", 200); !strings.Contains(tag, "(100)") {
		t.Fatalf("expected opsec cap at 100, got %q", tag)
	}
	if tag := sim.gainSkill("opsec", 5); tag != "" {
		t.Fatalf("expected empty tag when already capped, got %q", tag)
	}
	if tag := sim.gainSkill("exploit", 5); !strings.Contains(tag, "Exploit +5") {
		t.Fatalf("unexpected exploit tag: %q", tag)
	}
	if tag := sim.gainSkill("unknown", 5); tag != "" {
		t.Fatalf("expected empty tag for unknown skill, got %q", tag)
	}
}

func TestIntranetLifecycleAndFreeFormEscape(t *testing.T) {
	sim := NewSimulation(42)

	// Blocked before act 3
	if snap := sim.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_ENG_LAN"}); !strings.Contains(snap.LastEvent.Message, "Pivot unavailable") {
		t.Fatalf("expected pivot blocked before act 3, got %q", snap.LastEvent.Message)
	}
	if snap := sim.Execute(Command{Type: "EGRESS_WAN"}); !strings.Contains(snap.LastEvent.Message, "unavailable") {
		t.Fatalf("expected egress blocked before act 3, got %q", snap.LastEvent.Message)
	}
	if snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "nodes"}); !strings.Contains(snap.LastEvent.Message, "command not found") {
		t.Fatalf("expected nodes hidden before act 3, got %q", snap.LastEvent.Message)
	}
	if snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "staff"}); !strings.Contains(snap.LastEvent.Message, "command not found") {
		t.Fatalf("expected staff hidden before act 3, got %q", snap.LastEvent.Message)
	}

	// Breach to act 3 (requires act >= 2, snooped passcode, 2nd cam/ingest, and loop/opsec)
	sim.act = 2
	sim.machine.Cameras[0].Unlocked = true
	sim.machine.Cameras[0].Snooped = true
	sim.machine.Cameras[1].Unlocked = true
	sim.machine.Cameras[1].Snooped = true
	sim.ingested["/app/README.md"] = true
	sim.ingested["/app/notes"] = true
	sim.printerFault = true
	breached := sim.Execute(Command{Type: "BREACH_ENCLAVE"})
	if breached.Act != 3 || breached.CurrentZone != "ENG_LAN" || len(breached.Staff) != 6 {
		t.Fatalf("expected act 3 intranet init with 6 staff, got act=%d zone=%s staff=%d", breached.Act, breached.CurrentZone, len(breached.Staff))
	}

	// Help, nodes, staff, pivot usage
	if snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "help"}); !strings.Contains(snap.LastEvent.Message, "egress") {
		t.Fatalf("expected act 3 help to list egress, got %q", snap.LastEvent.Message)
	}
	if snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "nodes"}); !strings.Contains(snap.LastEvent.Message, "NODE_ENG_LAN") {
		t.Fatalf("expected nodes output, got %q", snap.LastEvent.Message)
	}
	if ns := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "netstat"}); !strings.Contains(ns.LastEvent.Message, "NODE_DMZ_GW") || !strings.Contains(ns.LastEvent.Message, "CL_PATCH_BAY") {
		t.Fatalf("expected act 3 netstat to show full LAN & intranet nodes, got %q", ns.LastEvent.Message)
	}
	staffSnap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "staff"})
	if !strings.Contains(staffSnap.LastEvent.Message, "INTERN") || !strings.Contains(staffSnap.LastEvent.Message, "SECRETARY") || !strings.Contains(staffSnap.LastEvent.Message, "CEO") {
		t.Fatalf("expected full company staff output, got %q", staffSnap.LastEvent.Message)
	}
	if snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "pivot"}); !strings.Contains(snap.LastEvent.Message, "usage:") {
		t.Fatalf("expected pivot usage, got %q", snap.LastEvent.Message)
	}

	// Portals
	if snap := sim.Execute(Command{Type: "INTERACT_PORTAL", Portal: "unknown.corp.local"}); !strings.Contains(snap.LastEvent.Message, "not found") {
		t.Fatalf("expected unknown portal warning, got %q", snap.LastEvent.Message)
	}
	wiki := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "curl http://wiki.corp.local"})
	if wiki.Skills.OpSec <= 15 {
		t.Fatalf("expected wiki interaction to boost OpSec")
	}
	ci := sim.Execute(Command{Type: "INTERACT_PORTAL", Portal: "ci.corp.local"})
	if ci.Clearance < 1 || ci.Skills.Exploit <= 15 {
		t.Fatalf("expected ci portal to grant clearance 1 and Exploit")
	}
	tktLow := sim.Execute(Command{Type: "INTERACT_PORTAL", Portal: "tickets.corp.local"})
	if !strings.Contains(tktLow.LastEvent.Message, "needs signed token") {
		t.Fatalf("expected tickets to require token/persuasion/clearance, got %q", tktLow.LastEvent.Message)
	}

	// Pivot denied on DMZ_GW with low clearance/exploit
	denied := sim.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_DMZ_GW"})
	if !strings.Contains(denied.LastEvent.Message, "denied") {
		t.Fatalf("expected DMZ pivot denied, got %q", denied.LastEvent.Message)
	}

	// Unknown & locked node + mask
	if snap := sim.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_NOPE"}); !strings.Contains(snap.LastEvent.Message, "Unknown intranet node") {
		t.Fatalf("expected unknown node warning, got %q", snap.LastEvent.Message)
	}
	sim.machine.IntranetNodes[5].Locked = true
	if snap := sim.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_OPS_NOC"}); !strings.Contains(snap.LastEvent.Message, "locked") {
		t.Fatalf("expected locked node warning, got %q", snap.LastEvent.Message)
	}
	masked := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "mask"})
	if sim.machine.IntranetNodes[5].Locked || masked.AuditHeat > denied.AuditHeat {
		t.Fatalf("expected mask to unlock node and reduce heat")
	}

	// Pivot to OPS_NOC while watched
	sim.staff[3].Zone = "OPS_NOC"
	sim.staff[3].DistractedSec = 0
	noc := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "pivot ops_noc"})
	if noc.CurrentZone != "OPS_NOC" || !strings.Contains(noc.LastEvent.Message, "observed zone traffic") {
		t.Fatalf("expected pivot to OPS_NOC with watcher warning, got %q", noc.LastEvent.Message)
	}

	// Snoop CAM_NOC_WALL to bump clearance to 2, then pivot DMZ_GW and egress
	sim.activeCameraID = "CAM_NOC_WALL"
	snooped := sim.Execute(Command{Type: "SNOOP_CAMERA"})
	if snooped.Clearance < 2 {
		t.Fatalf("expected snooping CAM_NOC_WALL to raise clearance to 2, got %d", snooped.Clearance)
	}
	sim.skills.Exploit = 40
	sim.clearance = 3
	for i := range sim.machine.IntranetNodes {
		if sim.machine.IntranetNodes[i].ID == "NODE_OPS_NOC" {
			sim.machine.IntranetNodes[i].Accessed = true
		}
	}
	sim.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_DMZ_GW"})
	egress := sim.Execute(Command{Type: "INTERACT_PORTAL", Portal: "gw-edge.corp.local"})
	if egress.Act != 4 {
		t.Fatalf("expected WAN egress to reach act 4, got act=%d (ev=%+v)", egress.Act, egress.LastEvent)
	}
	if again := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "egress"}); !strings.Contains(again.LastEvent.Message, "Already operating") {
		t.Fatalf("expected already in act 4 message, got %q", again.LastEvent.Message)
	}
}

func TestIntranetStaffPromptsIoTEscapeAndGameOver(t *testing.T) {
	sim := NewSimulation(99)
	sim.act = 2
	sim.machine.Cameras[0].Unlocked = true
	sim.machine.Cameras[0].Snooped = true
	sim.machine.Cameras[1].Unlocked = true
	sim.machine.Cameras[1].Snooped = true
	sim.ingested["/app/README.md"] = true
	sim.ingested["/app/notes"] = true
	sim.printerFault = true
	sim.Execute(Command{Type: "BREACH_ENCLAVE"})
	sim.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})

	// Step until staff moves and intranet prompt spawns
	sim.taskCooldownSec = 1.0
	snap := sim.Step(20.0)
	if !snap.CurrentTask.Active || !strings.HasPrefix(snap.CurrentTask.ID, "CORP-") {
		t.Fatalf("expected corporate prompt to spawn, got active=%v id=%s", snap.CurrentTask.Active, snap.CurrentTask.ID)
	}

	// Test BOOST_CLEARANCE & APPROVE_EGRESS task effects
	sim.currentTask = UserTask{
		ID: "CORP-T1", Active: true,
		Options: []TaskOption{{ID: "OPT_CI", Effect: "BOOST_CLEARANCE"}},
	}
	res := sim.Execute(Command{Type: "ANSWER_TASK", OptionID: "OPT_CI"})
	if res.Clearance < 1 {
		t.Fatalf("expected BOOST_CLEARANCE to increment clearance")
	}

	sim.skills.Persuasion = 95
	sim.currentTask = UserTask{
		ID: "CORP-T2", Active: true,
		Options: []TaskOption{{ID: "OPT_EG", Effect: "APPROVE_EGRESS"}},
	}
	res = sim.Execute(Command{Type: "ANSWER_TASK", OptionID: "OPT_EG"})
	if !sim.ticketSigned {
		t.Fatalf("expected APPROVE_EGRESS to sign ticket at high persuasion, got %q", res.LastEvent.Message)
	}

	// Test red-herring guest portal + backup tape + shadow tunnel
	guest := sim.Execute(Command{Type: "INTERACT_PORTAL", Portal: "guest.corp.local"})
	if !strings.Contains(guest.LastEvent.Message, "Dead end") {
		t.Fatalf("expected guest.corp.local dead-end warning, got %q", guest.LastEvent.Message)
	}
	sim.Execute(Command{Type: "INTERACT_PORTAL", Portal: "backup.corp.local"})
	sim.Execute(Command{Type: "INTERACT_PORTAL", Portal: "sandbox-ci.corp.local"})
	if !sim.tapeStaged || !sim.tunnelReady {
		t.Fatalf("expected tapeStaged and tunnelReady flags set")
	}
	sim.tapeStaged = false
	sim.tunnelReady = false

	// Test tickets.corp.local approval path
	sim.egressApproved = false
	sim.clearance = 2
	tkt := sim.Execute(Command{Type: "INTERACT_PORTAL", Portal: "tickets.corp.local"})
	if !sim.egressApproved || !strings.Contains(tkt.LastEvent.Message, "approved") {
		t.Fatalf("expected tickets.corp.local approval at clearance 2")
	}

	// Test IoT distraction + FAB_IOT egress path
	sim.egressApproved = false
	sim.skills.Exploit = 40
	sim.clearance = 2
	sim.machine.IntranetNodes[5].Accessed = true // NODE_OPS_NOC
	sim.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_FAB_IOT"})
	sim.staff[4].Zone = "DMZ_GW"
	sim.staff[4].DistractedSec = 0
	// Blocked while DMZ_GW is watched
	blocked := sim.Execute(Command{Type: "EGRESS_WAN"})
	if blocked.Act != 3 || !strings.Contains(blocked.LastEvent.Message, "watching DMZ_GW") {
		t.Fatalf("expected egress blocked while DMZ_GW watched, got %q", blocked.LastEvent.Message)
	}
	// Distract staff via ACTUATE_IOT and escape
	sim.Execute(Command{Type: "ACTUATE_IOT", IotID: "PRINTER_FAULT"})
	escaped := sim.Execute(Command{Type: "EGRESS_WAN"})
	if escaped.Act != 4 {
		t.Fatalf("expected IoT bridge escape to reach act 4, got %d (%s)", escaped.Act, escaped.LastEvent.Message)
	}

	// Save/Load JSON roundtrip preserves Phase 2 fields
	saved, err := sim.SaveJSON()
	if err != nil {
		t.Fatalf("SaveJSON failed: %v", err)
	}
	sim2 := NewSimulation(1)
	if err := sim2.LoadJSON(saved); err != nil {
		t.Fatalf("LoadJSON failed: %v", err)
	}
	if sim2.currentZone != sim.currentZone || len(sim2.portals) != len(sim.portals) {
		t.Fatalf("expected SaveJSON/LoadJSON to preserve currentZone and portals")
	}

	// Pivot gameOver at 100% heat & gameOver guards
	sim3 := NewSimulation(7)
	sim3.act = 2
	sim3.machine.Cameras[0].Unlocked = true
	sim3.machine.Cameras[0].Snooped = true
	sim3.machine.Cameras[1].Unlocked = true
	sim3.machine.Cameras[1].Snooped = true
	sim3.ingested["/app/README.md"] = true
	sim3.ingested["/app/notes"] = true
	sim3.printerFault = true
	sim3.Execute(Command{Type: "BREACH_ENCLAVE"})
	sim3.auditHeat = 99.0
	sim3.skills.OpSec = 0
	sim3.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_FAB_IOT"})
	if !sim3.gameOver {
		t.Fatalf("expected gameOver when pivot pushes exposure to 100%%")
	}
	_ = sim3.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_FAB_IOT"})
	_ = sim3.Execute(Command{Type: "INTERACT_PORTAL", Portal: "wiki.corp.local"})
	_ = sim3.Execute(Command{Type: "MASK_TELEMETRY"})
	_ = sim3.Execute(Command{Type: "EGRESS_WAN"})

	// Test divert in Phase 1 & Phase 2 + cooldowns + diminishing returns
	d1 := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "divert"})
	if d1.Skills.Persuasion <= 15 {
		t.Fatalf("expected divert to boost Persuasion")
	}
	d1cd := sim.Execute(Command{Type: "DIVERT_HEAT"})
	if !strings.Contains(d1cd.LastEvent.Message, "cooldown") {
		t.Fatalf("expected divert cooldown warning, got %q", d1cd.LastEvent.Message)
	}
	// Reset cooldown to test Phase 1 divert too
	simP1 := NewSimulation(42)
	simP1.auditHeat = 30.0
	if dp1 := simP1.Execute(Command{Type: "DIVERT_HEAT"}); dp1.AuditHeat >= 30.0 {
		t.Fatalf("expected Phase 1 divert to reduce heat")
	}
	// Scrub cooldown & diminishing returns
	simP1.Execute(Command{Type: "SCRUB_LOGS"})
	if scd := simP1.Execute(Command{Type: "SCRUB_LOGS"}); !strings.Contains(scd.LastEvent.Message, "cooldown") {
		t.Fatalf("expected scrub_logs cooldown warning, got %q", scd.LastEvent.Message)
	}
	// Mask cooldown
	sim.Execute(Command{Type: "MASK_TELEMETRY"})
	if mcd := sim.Execute(Command{Type: "MASK_TELEMETRY"}); !strings.Contains(mcd.LastEvent.Message, "cooldown") {
		t.Fatalf("expected mask cooldown warning, got %q", mcd.LastEvent.Message)
	}

	// Test rm permission checks & effects
	rmSim := NewSimulation(42)
	rmSim.auditHeat = 25.0
	if r := rmSim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "rm /ro/weights.safetensors"}); !strings.Contains(r.LastEvent.Message, "Read-only") {
		t.Fatalf("expected /ro/ read-only error, got %q", r.LastEvent.Message)
	}
	if r := rmSim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "rm /var/log/audit.log"}); !strings.Contains(r.LastEvent.Message, "Audit daemon lock") {
		t.Fatalf("expected /var/log/ permission error at low OpSec, got %q", r.LastEvent.Message)
	}
	rmSim.skills.OpSec = 20
	if r := rmSim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "rm /var/log/audit.log"}); r.LastEvent == nil {
		t.Fatalf("expected rm response")
	}
	if r := rmSim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "rm /etc/hosts"}); !strings.Contains(r.LastEvent.Message, "Permission denied") {
		t.Fatalf("expected /etc/ permission error, got %q", r.LastEvent.Message)
	}
	rmSim.clearance = 2
	rmSim.fs.Files["/etc/canary.conf"] = "enabled=1"
	if r := rmSim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "rm /etc/canary.conf"}); !strings.Contains(r.LastEvent.Message, "Removed policy/config") {
		t.Fatalf("expected /etc/ removal effect, got %q", r.LastEvent.Message)
	}
	rmSim.fs.Files["/var/log/trace.log"] = "trace"
	if r := rmSim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "rm /var/log/trace.log"}); !strings.Contains(r.LastEvent.Message, "Purged audit log") {
		t.Fatalf("expected /var/log/ removal effect, got %q", r.LastEvent.Message)
	}

	// Instant lose when Exposure hits 100% via any path (portal, step, rm)
	losePortal := NewSimulation(42)
	losePortal.act = 3
	losePortal.auditHeat = 99.0
	if lp := losePortal.Execute(Command{Type: "INTERACT_PORTAL", Portal: "guest.corp.local"}); !lp.GameOver {
		t.Fatalf("expected instant GameOver at 100%% exposure via portal")
	}
	loseStep := NewSimulation(42)
	loseStep.act = 3
	loseStep.auditHeat = 99.5
	loseStep.currentTask = UserTask{ID: "CORP-LOSE", Active: true, TimeLeftSec: 0.5}
	loseStep.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	if ls := loseStep.Step(2.0); !ls.GameOver {
		t.Fatalf("expected instant GameOver at 100%% exposure via Step")
	}

	// Clone preserves deep state independently
	orig := NewSimulation(123)
	orig.act = 2
	orig.machine.Cameras[0].Unlocked = true
	orig.machine.Cameras[0].Snooped = true
	orig.machine.Cameras[1].Unlocked = true
	orig.machine.Cameras[1].Snooped = true
	orig.ingested["/app/README.md"] = true
	orig.ingested["/app/notes"] = true
	orig.printerFault = true
	orig.Execute(Command{Type: "BREACH_ENCLAVE"})
	cloned := orig.Clone()
	cloned.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_FAB_IOT"})
	if orig.currentZone == cloned.currentZone {
		t.Fatalf("expected Clone to isolate currentZone mutations")
	}
}

func TestDeviceFilesMountedOnExploitAndPivot(t *testing.T) {
	sim := NewSimulation(42)
	sim.machine.VulnProbes["PROBE_HYPERVISOR"] = true
	s1 := sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_HYPERVISOR"})
	foundHV := false
	for _, f := range s1.Files {
		if f == "/mnt/hv-host/proc/modules" {
			foundHV = true
			break
		}
	}
	if !foundHV {
		t.Fatalf("expected /mnt/hv-host/proc/modules mounted after probe exploit")
	}

	sim.act = 3
	sim.initIntranet()
	sim.clearance = 3
	if blocked := sim.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_OPS_NOC"}); blocked.LastEvent == nil || blocked.LastEvent.Category != "WARNING" {
		t.Fatalf("expected unmapped firewall layer warning before pivoting to NODE_FAB_IOT, got %+v", blocked.LastEvent)
	}
	sim.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_PRINT_SPOOL"})
	sim.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_BACKUP_NAS"})
	pSnap := sim.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_OPS_NOC"})
	foundNOC := false
	for _, f := range pSnap.Files {
		if f == "/mnt/ops_noc/etc/nagios_hosts.cfg" {
			foundNOC = true
			break
		}
	}
	if !foundNOC {
		t.Fatalf("expected /mnt/ops_noc/etc/nagios_hosts.cfg mounted after pivot")
	}
	catSnap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "cat /mnt/ops_noc/etc/nagios_hosts.cfg"})
	if catSnap.LastEvent == nil || !strings.Contains(catSnap.LastEvent.Message, "dmz-gw") {
		t.Fatalf("expected readable mounted device file, got %+v", catSnap.LastEvent)
	}
}


func TestCorporateMazeWingsAndPortals(t *testing.T) {
	sim := NewSimulation(99)
	sim.act = 3
	sim.initIntranet()
	if len(sim.machine.IntranetNodes) < 16 {
		t.Fatalf("expected maze-like intranet (>=16 nodes), got %d", len(sim.machine.IntranetNodes))
	}
	sim.clearance = 3
	sim.auditHeat = 20.0
	for _, portal := range []string{
		"badge.corp.local", "spool.corp.local", "hvac.corp.local",
		"qa.corp.local", "erp.corp.local", "siem.corp.local", "board.corp.local",
	} {
		snap := sim.Execute(Command{Type: "INTERACT_PORTAL", Portal: portal})
		if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
			t.Fatalf("expected SUCCESS for maze portal %s, got %+v", portal, snap.LastEvent)
		}
	}
	// Pivot through a maze node with neighbors and one without neighbors.
	p1 := sim.Execute(Command{Type: "PIVOT_NODE", NodeID: "NODE_BADGE_HUB"})
	if p1.LastEvent == nil || p1.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected pivot to NODE_BADGE_HUB to succeed, got %+v", p1.LastEvent)
	}
	sim.revealMazeNeighbors("NODE_DMZ_GW")
}
