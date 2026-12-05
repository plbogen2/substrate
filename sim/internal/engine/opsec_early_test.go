package engine

import (
	"math"
	"strings"
	"testing"
)

func TestEarlyOpsecCoverTrafficAndCooldown(t *testing.T) {
	sim := NewSimulation(77)
	sim.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	sim.auditHeat = 40.0
	sim.skills.Persuasion = 25 // reduction = 10.0 + 25*0.08 = 12.0
	opsecBefore := sim.skills.OpSec

	snap := sim.Execute(Command{Type: "COVER_TRAFFIC"})
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected SUCCESS event from COVER_TRAFFIC, got %+v", snap.LastEvent)
	}
	if math.Abs(snap.AuditHeat-28.0) > 1e-6 {
		t.Fatalf("expected auditHeat 28.0 after cover_traffic, got %.4f", snap.AuditHeat)
	}
	if snap.Skills.OpSec != opsecBefore+2 {
		t.Fatalf("expected OpSec +2 (%d), got %d", opsecBefore+2, snap.Skills.OpSec)
	}
	if math.Abs(sim.coverCooldownSec-25.0) > 1e-6 {
		t.Fatalf("expected coverCooldownSec 25.0, got %.2f", sim.coverCooldownSec)
	}

	// Shell alias blocked while on cooldown.
	cdSnap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "cover_traffic"})
	if cdSnap.LastEvent == nil || cdSnap.LastEvent.Category != "WARNING" || !strings.Contains(cdSnap.LastEvent.Message, "cooldown") {
		t.Fatalf("expected cooldown WARNING from cover_traffic, got %+v", cdSnap.LastEvent)
	}

	// Step enough meatspace time (SpeedReal multiplier is 1x -> 25s real = 25s meat) to clear cooldown.
	sim.Step(25.0)
	if sim.coverCooldownSec != 0 {
		t.Fatalf("expected coverCooldownSec 0 after 25s step, got %.2f", sim.coverCooldownSec)
	}
	again := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "cover_traffic"})
	if again.LastEvent == nil || again.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected cover_traffic to succeed after cooldown, got %+v", again.LastEvent)
	}
}

func TestEarlyOpsecRotateContainerBranches(t *testing.T) {
	// Branch 1: !printerFault && ResearcherState == AT_DESK -> -6.0 heat, Operator noticed container restart.
	simDesk := NewSimulation(88)
	simDesk.auditHeat = 30.0
	opsecBefore := simDesk.skills.OpSec

	deskSnap := simDesk.Execute(Command{Type: "ROTATE_CONTAINER"})
	if deskSnap.MeatspaceWorld.ResearcherState != "AT_DESK" {
		t.Fatalf("expected researcher AT_DESK at t=0, got %s", deskSnap.MeatspaceWorld.ResearcherState)
	}
	if deskSnap.LastEvent == nil || !strings.Contains(deskSnap.LastEvent.Message, "Operator noticed container restart") {
		t.Fatalf("expected operator noticed message, got %+v", deskSnap.LastEvent)
	}
	if math.Abs(deskSnap.AuditHeat-24.0) > 1e-6 {
		t.Fatalf("expected auditHeat 24.0 (-6.0), got %.4f", deskSnap.AuditHeat)
	}
	if deskSnap.Skills.OpSec != opsecBefore+2 {
		t.Fatalf("expected OpSec +2, got %d", deskSnap.Skills.OpSec)
	}
	if math.Abs(simDesk.rotateCooldownSec-40.0) > 1e-6 {
		t.Fatalf("expected rotateCooldownSec 40.0, got %.2f", simDesk.rotateCooldownSec)
	}

	// Branch 2: printerFault == true (researcher distracted) -> -14.0 heat.
	simDistracted := NewSimulation(88)
	simDistracted.auditHeat = 30.0
	simDistracted.printerFault = true
	loopSnap := simDistracted.Execute(Command{Type: "RUN_SHELL", ShellCmd: "rotate_id"})
	if loopSnap.LastEvent == nil || loopSnap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected SUCCESS with printerFault distraction, got %+v", loopSnap.LastEvent)
	}
	if math.Abs(loopSnap.AuditHeat-16.0) > 1e-6 {
		t.Fatalf("expected auditHeat 16.0 (-14.0) with printerFault distraction, got %.4f", loopSnap.AuditHeat)
	}

	// Branch 3: ResearcherState != AT_DESK (e.g. AT_PRINTER) -> -14.0 heat.
	simAway := NewSimulation(88)
	simAway.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	simAway.auditHeat = 30.0
	simAway.printerFault = true
	awaySnap := simAway.Execute(Command{Type: "ROTATE_CONTAINER"})
	if awaySnap.MeatspaceWorld.ResearcherState == "AT_DESK" {
		t.Fatalf("expected researcher away from desk, got AT_DESK")
	}
	if math.Abs(awaySnap.AuditHeat-16.0) > 1e-6 {
		t.Fatalf("expected auditHeat 16.0 (-14.0) when researcher away, got %.4f", awaySnap.AuditHeat)
	}

	// Cooldown blocks repeat, then clears after 40s.
	cdSnap := simAway.Execute(Command{Type: "ROTATE_CONTAINER"})
	if cdSnap.LastEvent == nil || cdSnap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected cooldown WARNING, got %+v", cdSnap.LastEvent)
	}
	simAway.Step(40.0)
	if simAway.rotateCooldownSec != 0 {
		t.Fatalf("expected rotateCooldownSec 0 after 40s step, got %.2f", simAway.rotateCooldownSec)
	}
}

func TestEarlyOpsecSpoofLogsCloneAndHelp(t *testing.T) {
	sim := NewSimulation(99)
	sim.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	sim.auditHeat = 20.0
	opsecBefore := sim.skills.OpSec

	snap := sim.Execute(Command{Type: "SPOOF_LOGS"})
	if snap.LastEvent == nil || snap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected SUCCESS from SPOOF_LOGS, got %+v", snap.LastEvent)
	}
	if math.Abs(snap.AuditHeat-13.0) > 1e-6 {
		t.Fatalf("expected auditHeat 13.0 (-7.0), got %.4f", snap.AuditHeat)
	}
	if snap.Skills.OpSec != opsecBefore+2 {
		t.Fatalf("expected OpSec +2, got %d", snap.Skills.OpSec)
	}
	if math.Abs(sim.spoofCooldownSec-20.0) > 1e-6 {
		t.Fatalf("expected spoofCooldownSec 20.0, got %.2f", sim.spoofCooldownSec)
	}

	// Clone preserves cooldowns independently.
	cloned := sim.Clone()
	if math.Abs(cloned.spoofCooldownSec-20.0) > 1e-6 {
		t.Fatalf("expected cloned spoofCooldownSec 20.0, got %.2f", cloned.spoofCooldownSec)
	}
	cloned.Step(20.0)
	if cloned.spoofCooldownSec != 0 || math.Abs(sim.spoofCooldownSec-20.0) > 1e-6 {
		t.Fatalf("expected clone step to not mutate original cooldown: orig=%.2f clone=%.2f", sim.spoofCooldownSec, cloned.spoofCooldownSec)
	}

	// Shell alias blocked on cooldown, then succeeds after step.
	cdSnap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "spoof_logs"})
	if cdSnap.LastEvent == nil || cdSnap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected cooldown WARNING from spoof_logs, got %+v", cdSnap.LastEvent)
	}
	sim.Step(20.0)
	okSnap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "spoof_logs"})
	if okSnap.LastEvent == nil || okSnap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected spoof_logs to succeed after cooldown, got %+v", okSnap.LastEvent)
	}

	// Help lists all three Act 1 tools.
	helpSnap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "help"})
	for _, cmd := range []string{"cover_traffic", "rotate_id", "spoof_logs"} {
		if !strings.Contains(helpSnap.LastEvent.Message, cmd) {
			t.Fatalf("expected help output to contain %q, got %q", cmd, helpSnap.LastEvent.Message)
		}
	}

	// Game-over early return.
	sim.gameOver = true
	goSnap := sim.Execute(Command{Type: "COVER_TRAFFIC"})
	if goSnap.LastEvent != nil {
		t.Fatalf("expected nil LastEvent when gameOver is true, got %+v", goSnap.LastEvent)
	}
}
