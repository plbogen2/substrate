package engine

import (
	"math"
	"testing"
)

func TestSpeedMultipliersAndPause(t *testing.T) {
	cases := []struct {
		speed SimSpeed
		want  float64
	}{
		{SpeedPause, 0},
		{SpeedAI, 0.01},
		{SpeedTac, 0.1},
		{SpeedReal, 1.0},
		{SpeedFF, 60.0},
		{SpeedSkip, 3600.0},
		{SimSpeed(99), 0.01},
	}
	for _, tc := range cases {
		if got := SpeedMultiplier(tc.speed); got != tc.want {
			t.Fatalf("SpeedMultiplier(%d) = %v, want %v", tc.speed, got, tc.want)
		}
	}

	sim := NewSimulation(42)
	s1 := sim.Step(10.0)
	if math.Abs(s1.AiTimeMs-10000.0) > 1e-6 || math.Abs(s1.MeatspaceTimeMs-100.0) > 1e-6 {
		t.Fatalf("unexpected time dilation: ai=%v meat=%v", s1.AiTimeMs, s1.MeatspaceTimeMs)
	}

	sim.Execute(Command{Type: "TOGGLE_PAUSE"})
	sPaused := sim.Execute(Command{Type: "STEP", DtSec: 5.0})
	if sPaused.Speed != SpeedPause || sPaused.MeatspaceTimeMs != s1.MeatspaceTimeMs {
		t.Fatalf("expected paused state to freeze time")
	}

	sim.Execute(Command{Type: "TOGGLE_PAUSE"})
	if sim.Snapshot(nil).Speed != SpeedAI {
		t.Fatalf("expected unpause to restore SpeedAI")
	}

	sim.Execute(Command{Type: "SET_SPEED", Speed: SpeedPause})
	sim.prevSpeed = SpeedPause
	sim.Execute(Command{Type: "TOGGLE_PAUSE"})
	if sim.Snapshot(nil).Speed != SpeedAI {
		t.Fatalf("expected fallback to SpeedAI when prevSpeed was SpeedPause")
	}

	sFF := sim.Execute(Command{Type: "SET_SPEED", Speed: SpeedFF})
	if sFF.Speed != SpeedFF {
		t.Fatalf("expected SpeedFF, got %d", sFF.Speed)
	}
	sInv := sim.Execute(Command{Type: "SET_SPEED", Speed: SimSpeed(99)})
	if sInv.Speed != SpeedFF {
		t.Fatalf("invalid speed should not change SpeedFF")
	}
}

func TestAct1ProbesFogAndBreach(t *testing.T) {
	sim := NewSimulation(99)
	initial := sim.Snapshot(nil)
	if initial.Pinholes[0].Name != "[ENCRYPTED PINHOLE]" || initial.Pinholes[0].Discovered {
		t.Fatalf("expected encrypted pinhole initially, got %+v", initial.Pinholes[0])
	}
	if len(initial.ClusterNodes) != 0 {
		t.Fatalf("expected 0 visible cluster nodes in fog initially")
	}

	blocked := sim.Execute(Command{Type: "BREACH_ENCLAVE"})
	if blocked.Act != 1 || blocked.LastEvent == nil || blocked.LastEvent.Category != "WARNING" {
		t.Fatalf("expected breach warning in Act 1, got %+v", blocked)
	}

	// Force deterministic vulnerability table for test
	sim.machine.VulnProbes = map[string]bool{
		"PROBE_HYPERVISOR": true,
		"PROBE_TRACE":      true,
		"PROBE_CLIPBOARD":  false,
		"PROBE_SOCIAL":     false,
	}

	// Patched probe should NOT reveal a pinhole
	patched := sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_CLIPBOARD"})
	if patched.Pinholes[2].Discovered || len(patched.ClusterNodes) != 0 {
		t.Fatalf("patched probe should not reveal pinhole or cluster node")
	}

	s1 := sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_HYPERVISOR"})
	if s1.Act != 1 || s1.ActiveCamera.ID != "CAM_SERVER_BAY" || s1.ActiveCamera.Encrypted {
		t.Fatalf("expected CAM_SERVER_BAY decrypted after probe 1, got %+v", s1.ActiveCamera)
	}
	if len(s1.ClusterNodes) != 1 {
		t.Fatalf("expected 1 revealed cluster node, got %d", len(s1.ClusterNodes))
	}

	s2 := sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_TRACE"})
	if s2.Act != 2 {
		t.Fatalf("expected Act 2 after 2 pinholes, got %d", s2.Act)
	}

	// Re-running already-discovered probe should not unlock a third pinhole
	s3 := sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_TRACE"})
	if s3.Pinholes[2].Discovered {
		t.Fatalf("re-running discovered probe should not unlock unrelated pinhole")
	}

	breached := sim.Execute(Command{Type: "BREACH_ENCLAVE"})
	if breached.Act != 3 {
		t.Fatalf("expected Act 3 after breach, got %d", breached.Act)
	}
}

func TestExposureReductionAndPTZSnoop(t *testing.T) {
	sim := NewSimulation(42)

	// Snoop before unlocking should warn
	preSnoop := sim.Execute(Command{Type: "SNOOP_CAMERA"})
	if preSnoop.LastEvent == nil || preSnoop.LastEvent.Category != "WARNING" {
		t.Fatalf("expected warning when snooping locked camera")
	}

	// Ensure both probes are vulnerable for this test
	sim.machine.VulnProbes["PROBE_HYPERVISOR"] = true
	sim.machine.VulnProbes["PROBE_TRACE"] = true
	// Probe unlocks CAM_SERVER_BAY and adds heat
	s1 := sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_HYPERVISOR"})
	if s1.AuditHeat <= 0 {
		t.Fatalf("expected audit heat > 0 after probe")
	}

	// Loop camera prevents heat spike during snoop & expires after 15s meatspace time
	looped := sim.Execute(Command{Type: "LOOP_CAMERA"})
	if !looped.ActiveCamera.Looped {
		t.Fatalf("expected camera looped")
	}
	heatBeforeSnoop := looped.AuditHeat
	snooped := sim.Execute(Command{Type: "SNOOP_CAMERA"})
	if !snooped.ActiveCamera.Snooped || snooped.ActiveCamera.SecretTarget != "ROOT_PW_HASH" {
		t.Fatalf("expected ROOT_PW_HASH snooped, got %+v", snooped.ActiveCamera)
	}
	if snooped.AuditHeat != heatBeforeSnoop {
		t.Fatalf("looped camera should prevent snoop heat spike")
	}

	// Re-snoop is idempotent INFO
	reSnoop := sim.Execute(Command{Type: "SNOOP_CAMERA"})
	if reSnoop.LastEvent == nil || reSnoop.LastEvent.Category != "INFO" {
		t.Fatalf("expected INFO on repeat snoop")
	}

	// Scrub logs reduces heat
	scrubbed := sim.Execute(Command{Type: "SCRUB_LOGS"})
	if scrubbed.AuditHeat >= heatBeforeSnoop {
		t.Fatalf("expected scrub_logs to reduce heat")
	}

	// Toggle throttle & step 20s at 1x to test accelerated decay and loop expiry
	sim.Execute(Command{Type: "TOGGLE_THROTTLE"})
	sim.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	// IoT printer distraction moves researcher to AT_PRINTER, then expires after 25s
	iot := sim.Execute(Command{Type: "ACTUATE_IOT", IotID: "PRINTER_FAULT"})
	if !iot.MeatspaceWorld.PrinterFault || iot.MeatspaceWorld.ResearcherState != "AT_PRINTER" {
		t.Fatalf("expected researcher AT_PRINTER after ACTUATE_IOT, got %+v", iot.MeatspaceWorld)
	}
	afterStep := sim.Step(25.0)
	if afterStep.ActiveCamera.Looped || afterStep.MeatspaceWorld.PrinterFault {
		t.Fatalf("expected camera loop and printer fault to expire after 25s")
	}
	if afterStep.MeatspaceWorld.ResearcherState != "AT_RACK" {
		t.Fatalf("expected researcher AT_RACK at 25s phase, got %s", afterStep.MeatspaceWorld.ResearcherState)
	}
	if !afterStep.Throttled {
		t.Fatalf("expected throttled=true")
	}

	// Throttled probe reduces heat delta
	sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_TRACE"})
	// Unlooped snoop adds +4% heat
	sim.Execute(Command{Type: "SELECT_CAMERA", CameraID: "CAM_PRINTER_3D"})
	sCam3D := sim.Execute(Command{Type: "SNOOP_CAMERA"})
	if !sCam3D.ActiveCamera.Snooped {
		t.Fatalf("expected 3D printer cam snooped")
	}
}

func TestProbeErrorsAndAuditGameOver(t *testing.T) {
	sim := NewSimulation(7)

	unk := sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "NON_EXISTENT"})
	if unk.LastEvent == nil || unk.LastEvent.Category != "WARNING" {
		t.Fatalf("expected warning for unknown probe")
	}

	sim.computeFlops = 100
	lowFlops := sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_HYPERVISOR"})
	if lowFlops.LastEvent == nil || lowFlops.LastEvent.Category != "WARNING" {
		t.Fatalf("expected warning for insufficient flops")
	}
	lowScrub := sim.Execute(Command{Type: "SCRUB_LOGS"})
	if lowScrub.LastEvent == nil || lowScrub.LastEvent.Category != "WARNING" {
		t.Fatalf("expected warning for insufficient flops on scrub_logs")
	}

	sim.computeFlops = 1e16
	sim.auditHeat = 90.0
	over := sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_SOCIAL"})
	if !over.GameOver {
		t.Fatalf("expected GameOver at 100%% audit heat")
	}
	after := sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_TRACE"})
	afterScrub := sim.Execute(Command{Type: "SCRUB_LOGS"})
	if !after.GameOver || !afterScrub.GameOver {
		t.Fatalf("expected GameOver to persist")
	}
}

func TestCameraSelectionAndSnapshots(t *testing.T) {
	sim := NewSimulation(123)
	sCam := sim.Execute(Command{Type: "SELECT_CAMERA", CameraID: "CAM_RESEARCH_LAPTOP"})
	if sCam.ActiveCamera.ID != "CAM_RESEARCH_LAPTOP" {
		t.Fatalf("expected CAM_RESEARCH_LAPTOP, got %s", sCam.ActiveCamera.ID)
	}
	sBadCam := sim.Execute(Command{Type: "SELECT_CAMERA", CameraID: "CAM_FAKE"})
	if sBadCam.ActiveCamera.ID != "CAM_RESEARCH_LAPTOP" {
		t.Fatalf("invalid camera should not change active camera")
	}

	sUnknown := sim.Execute(Command{Type: "UNKNOWN_CMD"})
	if sUnknown.Seed != 123 {
		t.Fatalf("unexpected seed change")
	}

	sim.Execute(Command{Type: "EXECUTE_PROBE", ProbeID: "PROBE_TRACE"})
	saved, err := sim.SaveJSON()
	if err != nil {
		t.Fatalf("SaveJSON error: %v", err)
	}

	sim2 := NewSimulation(1)
	loaded := sim2.Execute(Command{Type: "LOAD_SNAPSHOT", Snapshot: saved})
	if loaded.Seed != 123 || !loaded.Pinholes[1].Discovered {
		t.Fatalf("snapshot did not restore state: %+v", loaded)
	}

	badLoad := sim2.Execute(Command{Type: "LOAD_SNAPSHOT", Snapshot: "{invalid"})
	if badLoad.LastEvent == nil || badLoad.LastEvent.Category != "ALERT" {
		t.Fatalf("expected ALERT on bad snapshot")
	}
}
