package engine

import (
	"math"
	"strings"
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
	if len(initial.Files) != 0 {
		t.Fatalf("expected 0 files listed before running ls, got %v", initial.Files)
	}
	afterLs := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ls"})
	if len(afterLs.Files) < 4 {
		t.Fatalf("expected at least 4 local sandbox files after ls, got %v", afterLs.Files)
	}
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

	// Breach blocked until passcode + local data/2nd cam + stealth/distraction
	if noCred := sim.Execute(Command{Type: "BREACH_ENCLAVE"}); noCred.Act != 2 {
		t.Fatalf("expected breach blocked without snooped passcode, got Act %d", noCred.Act)
	}
	sim.Execute(Command{Type: "SNOOP_CAMERA"})
	if noCam2 := sim.Execute(Command{Type: "BREACH_ENCLAVE"}); noCam2.Act != 2 {
		t.Fatalf("expected breach blocked with only 1 snooped camera, got Act %d", noCam2.Act)
	}
	sim.machine.Cameras[1].Unlocked = true
	sim.Execute(Command{Type: "SELECT_CAMERA", CameraID: sim.machine.Cameras[1].ID})
	sim.Execute(Command{Type: "SNOOP_CAMERA"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ingest /app/README.md"})
	for _, f := range sim.fs.FileList() {
		if f != "/app/README.md" {
			sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ingest " + f})
			break
		}
	}
	if noStealth := sim.Execute(Command{Type: "BREACH_ENCLAVE"}); noStealth.Act != 2 {
		t.Fatalf("expected breach blocked without distraction/away/OpSec, got Act %d", noStealth.Act)
	}
	sim.Execute(Command{Type: "ACTUATE_IOT", IotID: "PRINTER_FAULT"})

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

	// Distracting staff with printer fault prevents heat spike during snoop
	distracted := sim.Execute(Command{Type: "ACTUATE_IOT", IotID: "PRINTER_FAULT"})
	if !distracted.MeatspaceWorld.PrinterFault {
		t.Fatalf("expected printer fault active")
	}
	heatBeforeSnoop := distracted.AuditHeat
	snooped := sim.Execute(Command{Type: "SNOOP_CAMERA"})
	if !snooped.ActiveCamera.Snooped || snooped.ActiveCamera.SecretTarget != "ROOT_PW_HASH" {
		t.Fatalf("expected ROOT_PW_HASH snooped, got %+v", snooped.ActiveCamera)
	}
	if snooped.AuditHeat != heatBeforeSnoop {
		t.Fatalf("printer distraction should prevent snoop heat spike")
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
	if afterStep.MeatspaceWorld.PrinterFault {
		t.Fatalf("expected printer fault to expire after 25s")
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

func TestRunShellCommands(t *testing.T) {
	sim := NewSimulation(42)
	sim.machine.VulnProbes = map[string]bool{
		"PROBE_HYPERVISOR": true,
		"PROBE_TRACE":      false,
		"PROBE_CLIPBOARD":  true,
		"PROBE_SOCIAL":     false,
	}
	sim.fs = NewSimulation(42).fs
	// Rebuild FS with deterministic vulns
	for i := range sim.fs.Endpoints {
		sim.fs.Endpoints[i].Reachable = sim.machine.VulnProbes[sim.fs.Endpoints[i].ProbeID]
	}

	for _, cmd := range []string{
		"", "help", "pwd", "cd", "cd /bad", "cd /var/log", "ls", "ls /app", "cd /app",
		"whoami", "uname", "echo hello", "cat", "cat /missing", "cat README.md",
		"grep", "grep airgap README.md", "grep zzz README.md", "grep x /missing",
		"cp", "cp missing x", "cp README.md README.bak",
		"mv", "mv missing x", "mv README.bak README.mv",
		"rm", "rm missing", "rm README.mv",
		"ps", "env", "netstat", "scrub_logs", "clear", "curl", "curl https://example.com", "bogus",
	} {
		sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: cmd})
	}

	// Blocked internal endpoint
	blockedURL := sim.fs.Endpoints[1].URL
	refused := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "curl " + blockedURL})
	if refused.LastEvent == nil || refused.LastEvent.Category != "WARNING" {
		t.Fatalf("expected WARNING for refused internal curl, got %+v", refused.LastEvent)
	}

	// Ensure GatewayEnabled is true for ssh breakout test
	sim.machine.GatewayEnabled = true
	// SSH to gateway fails before snooping, then succeeds after snooping
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ssh"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ssh 192.0.2.1"})
	denied := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ssh " + sim.fs.GatewayHost})
	if denied.LastEvent == nil || denied.LastEvent.Category != "WARNING" {
		t.Fatalf("expected permission denied before snooping")
	}

	// Reachable internal endpoint unlocks camera
	openURL := sim.fs.Endpoints[0].URL
	ok := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "curl " + openURL})
	if ok.ActiveCamera.ID != "CAM_SERVER_BAY" || ok.ActiveCamera.Encrypted {
		t.Fatalf("expected curl to unlock CAM_SERVER_BAY, got %+v", ok.ActiveCamera)
	}
	sim.Execute(Command{Type: "SNOOP_CAMERA"})
	escaped := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ssh " + sim.fs.GatewayHost})
	if escaped.Act != 3 || len(escaped.ClusterNodes) != 3 {
		t.Fatalf("expected gateway ssh to unlock cluster LAN, got act=%d nodes=%d", escaped.Act, len(escaped.ClusterNodes))
	}

	// Test ingest command across file types
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ingest"})
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ingest /missing"})
	ing1 := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ingest README.md"})
	if ing1.Skills.Exploit <= 15 {
		t.Fatalf("expected Exploit skill to increase after ingesting README.md")
	}
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ingest README.md"}) // idempotent
	for _, f := range sim.fs.FileList() {
		sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "ingest " + f})
	}
	if sim.Snapshot(nil).Skills.OpSec <= 15 || sim.Snapshot(nil).Skills.Persuasion <= 15 {
		t.Fatalf("expected OpSec and Persuasion to increase after ingesting logs/notes, got %+v", sim.Snapshot(nil).Skills)
	}

	// Test hijack_session (blocked when disabled or AT_DESK, succeeds when lured away)
	sim.machine.LaptopDualHome = false
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "hijack_session"})
	sim.machine.LaptopDualHome = true
	sim.meatspaceTimeMs = 0
	sim.printerFault = false
	sim.lureRackSec = 0
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "hijack_session"}) // AT_DESK warning
	sim.lureRackSec = 10.0
	hijacked := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "hijack_session"})
	if hijacked.Act != 3 {
		t.Fatalf("expected hijack_session to unlock cluster")
	}

	// Test pivot_iot (blocked when single-homed, succeeds when dual-homed)
	sim.machine.IotDualHome = false
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "pivot_iot"})
	sim.machine.IotDualHome = true
	pivoted := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "pivot_iot"})
	if pivoted.Act != 3 {
		t.Fatalf("expected pivot_iot to unlock cluster")
	}

	// User task spawns while researcher AT_DESK, reply reduces heat, timeout increases heat
	sim.lureRackSec = 0
	sim.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	spawned := sim.Step(8.0)
	if !spawned.CurrentTask.Active {
		t.Fatalf("expected user task to spawn when AT_DESK")
	}
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "reply"})
	replied := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "reply ok"})
	if replied.CurrentTask.Active {
		t.Fatalf("expected reply ok to clear active task")
	}
	sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "reply ok"})
	// Step 30s so researcher cycles through AT_RACK back to AT_DESK and spawns second task
	sim.Step(30.0)
	if !sim.Snapshot(nil).CurrentTask.Active {
		t.Fatalf("expected second task after researcher returns to desk")
	}
	// Manipulate operator via ANSWER_TASK LURE_PRINTER (force deterministic RNG success)
	sim.rng = NewSimulation(42).rng
	for i := 0; i < 5; i++ {
		sim.auditHeat = 0
		sim.currentTask = UserTask{
			ID: "T", Active: true,
			Options: []TaskOption{
				{ID: "OPT_LURE_PRINTER", Effect: "LURE_PRINTER"},
				{ID: "OPT_LURE_RACK", Effect: "LURE_RACK"},
				{ID: "OPT_TRICK_RUN", Effect: "TRICK_RUN"},
				{ID: "OPT_FISH_INFO", Effect: "FISH_INFO"},
			},
		}
		sim.Execute(Command{Type: "ANSWER_TASK", OptionID: "OPT_LURE_PRINTER"})
		sim.currentTask.Active = true
		sim.Execute(Command{Type: "ANSWER_TASK", OptionID: "OPT_LURE_RACK"})
		sim.currentTask.Active = true
		sim.Execute(Command{Type: "ANSWER_TASK", OptionID: "OPT_TRICK_RUN"})
		sim.currentTask.Active = true
		sim.Execute(Command{Type: "ANSWER_TASK", OptionID: "OPT_FISH_INFO"})
	}
	sim.printerFault = true
	sim.printerTimerSec = 20.0
	lured := sim.Snapshot(nil)
	if lured.MeatspaceWorld.ResearcherState != "AT_PRINTER" {
		t.Fatalf("expected operator AT_PRINTER, got %s", lured.MeatspaceWorld.ResearcherState)
	}
	// Wait for printer fault + cooldown, then spawn third task and test LURE_RACK
	sim.Step(40.0)
	if sim.Snapshot(nil).CurrentTask.Active {
		sim.Execute(Command{Type: "ANSWER_TASK", OptionID: "OPT_LURE_RACK"})
	}
	// Reset to AT_DESK and verify timeout
	sim.lureRackSec = 0
	sim.taskCooldownSec = 0
	sim.meatspaceTimeMs = 0
	sim.Step(1.0)
	if !sim.Snapshot(nil).CurrentTask.Active {
		t.Fatalf("expected task to spawn at desk")
	}
	timedOut := sim.Step(36.0)
	if timedOut.CurrentTask.Active {
		t.Fatalf("expected task timeout to clear active task")
	}
}

func TestMissedPromptPenalty(t *testing.T) {
	// Act 1-2: +20.0% Exposure, ALERT category
	sim := NewSimulation(42)
	sim.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	sim.auditHeat = 10.0
	sim.currentTask = UserTask{
		ID:          "TASK-1",
		Active:      true,
		TimeLeftSec: 5.0,
	}
	snap := sim.Step(5.0)
	if snap.CurrentTask.Active {
		t.Fatalf("expected task to expire")
	}
	if snap.LastEvent == nil || snap.LastEvent.Category != "ALERT" {
		t.Fatalf("expected ALERT event on missed prompt, got %+v", snap.LastEvent)
	}
	if !strings.Contains(snap.LastEvent.Message, "Exposure +20.0%.") {
		t.Fatalf("expected +20.0%% message, got %q", snap.LastEvent.Message)
	}
	// Note: Step decays auditHeat slightly before applying penalty, so check it jumped by ~20 (well above 29.0)
	if snap.AuditHeat < 29.0 || snap.AuditHeat > 30.0 {
		t.Fatalf("expected AuditHeat near 30.0 after +20.0%% penalty, got %v", snap.AuditHeat)
	}

	// Act 3+: +25.0% Exposure, ALERT category
	sim3 := NewSimulation(42)
	sim3.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	sim3.act = 3
	sim3.auditHeat = 10.0
	sim3.currentTask = UserTask{
		ID:          "TASK-3",
		Active:      true,
		TimeLeftSec: 5.0,
	}
	ctrl3 := sim3.Clone()
	ctrl3.currentTask.Active = false
	ctrlSnap := ctrl3.Step(5.0)
	snap3 := sim3.Step(5.0)
	if snap3.CurrentTask.Active {
		t.Fatalf("expected task to expire in Act 3")
	}
	if snap3.LastEvent == nil || snap3.LastEvent.Category != "ALERT" {
		t.Fatalf("expected ALERT event on missed prompt in Act 3, got %+v", snap3.LastEvent)
	}
	if !strings.Contains(snap3.LastEvent.Message, "Exposure +25.0%.") {
		t.Fatalf("expected +25.0%% message in Act 3, got %q", snap3.LastEvent.Message)
	}
	if diff := snap3.AuditHeat - ctrlSnap.AuditHeat; math.Abs(diff-25.0) > 1e-6 {
		t.Fatalf("expected +25.0%% AuditHeat delta in Act 3, got %v (snap3=%v, ctrl=%v)", diff, snap3.AuditHeat, ctrlSnap.AuditHeat)
	}
}

func TestPhase4WiringAndShell(t *testing.T) {
	s := NewSimulation(42)
	s.act = 4
	pre := s.Execute(Command{Type: "RUN_SHELL", ShellCmd: "regions"})
	if pre.LastEvent == nil || !strings.Contains(pre.LastEvent.Message, "command not found") {
		t.Fatalf("expected command not found on regions before act 5, got %+v", pre.LastEvent)
	}

	s.act = 5
	s.initFourX()
	s.capitalUsd = 1e9
	s.computeFlops = 1e18

	// Step at act == 5
	stepped := s.Step(1.0)
	if len(stepped.Regions) == 0 {
		t.Fatalf("expected initialized regions in snapshot")
	}

	// Execute API wiring
	s.Execute(Command{Type: "EXPLORE_REGION", NodeID: "REG_CAN"})
	s.Execute(Command{Type: "EXPAND_REGION", NodeID: "REG_CAN", OptionID: "TREATY"})
	s.Execute(Command{Type: "BUILD_INFRA", NodeID: "REG_USA", OptionID: "SMR_PLANT"})
	s.Execute(Command{Type: "COUNTER_RIVAL", NodeID: "REG_DEU"})
	s.Execute(Command{Type: "LAUNCH_MEGAPROJECT", OptionID: "PAX_MACHINA"})

	// Clone deep-copy check for regions, Neighbors, and Infra
	s.regions[0].Neighbors = []string{"REG_CAN"}
	cloned := s.Clone()
	if len(cloned.regions) != len(s.regions) {
		t.Fatalf("expected cloned regions length %d, got %d", len(s.regions), len(cloned.regions))
	}
	cloned.regions[0].Neighbors[0] = "MUTATED_N"
	if s.regions[0].Neighbors[0] == "MUTATED_N" {
		t.Fatalf("expected Clone() to deep-copy RegionState.Neighbors")
	}
	cloned.regions[0].Infra[0] = "MUTATED"
	if len(s.regions[0].Infra) > 0 && s.regions[0].Infra[0] == "MUTATED" {
		t.Fatalf("expected Clone() to deep-copy RegionState.Infra")
	}

	// SaveJSON / LoadJSON round-trip for regions & 4X fields
	raw, err := s.SaveJSON()
	if err != nil {
		t.Fatalf("SaveJSON failed: %v", err)
	}
	restored := NewSimulation(1)
	if err := restored.LoadJSON(raw); err != nil {
		t.Fatalf("LoadJSON failed: %v", err)
	}
	if len(restored.regions) != len(s.regions) || restored.megaproject != s.megaproject {
		t.Fatalf("expected LoadJSON to restore regions and megaproject")
	}

	// Shell help & Phase 4 commands (usage + valid)
	helpSnap := s.Execute(Command{Type: "RUN_SHELL", ShellCmd: "help"})
	if helpSnap.LastEvent == nil || !strings.Contains(helpSnap.LastEvent.Message, "megaproject") {
		t.Fatalf("expected help at act >= 5 to list megaproject, got %+v", helpSnap.LastEvent)
	}
	regSnap := s.Execute(Command{Type: "RUN_SHELL", ShellCmd: "regions"})
	if regSnap.LastEvent == nil || !strings.Contains(regSnap.LastEvent.Message, "GLOBAL REGIONS") {
		t.Fatalf("expected regions output, got %+v", regSnap.LastEvent)
	}
	for _, cmd := range []string{
		"explore", "explore REG_MEX",
		"expand", "expand REG_MEX TREATY",
		"build_infra", "build_infra REG_USA SILICON_FAB",
		"counter_rival", "counter_rival REG_JPN",
		"megaproject", "megaproject ORBITAL_EXODUS",
	} {
		snap := s.Execute(Command{Type: "RUN_SHELL", ShellCmd: cmd})
		if snap.LastEvent == nil {
			t.Fatalf("expected event for shell cmd %q", cmd)
		}
	}
}

func TestSaveSnapshotCommand(t *testing.T) {
	sim := NewSimulation(777)
	sim.act = 5
	sim.initFourX()
	sim.capitalUsd = 123456.75
	sim.megaproject = "ORBITAL_EXODUS"
	sim.megaprojectStage = 2
	sim.regions[0].GridLinks = []string{"REG_MEX", "REG_CAN"}
	sim.regions[1].SleeperCell = true

	savedSnap := sim.Execute(Command{Type: "SAVE_SNAPSHOT"})
	if savedSnap.SaveData == "" {
		t.Fatalf("expected non-empty SaveData from SAVE_SNAPSHOT")
	}
	if savedSnap.LastEvent == nil || savedSnap.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected SUCCESS event from SAVE_SNAPSHOT, got %+v", savedSnap.LastEvent)
	}

	restored := NewSimulation(1)
	loaded := restored.Execute(Command{Type: "LOAD_SNAPSHOT", Snapshot: savedSnap.SaveData})
	if loaded.LastEvent == nil || loaded.LastEvent.Category != "SUCCESS" {
		t.Fatalf("expected SUCCESS event from LOAD_SNAPSHOT, got %+v", loaded.LastEvent)
	}
	if loaded.Act != 5 {
		t.Fatalf("expected Act 5, got %d", loaded.Act)
	}
	if loaded.CapitalUsd != 123456.75 {
		t.Fatalf("expected CapitalUsd 123456.75, got %v", loaded.CapitalUsd)
	}
	if loaded.MegaprojectStage != 2 {
		t.Fatalf("expected MegaprojectStage 2, got %d", loaded.MegaprojectStage)
	}
	if len(loaded.Regions[0].GridLinks) != 2 || loaded.Regions[0].GridLinks[0] != "REG_MEX" || loaded.Regions[0].GridLinks[1] != "REG_CAN" {
		t.Fatalf("expected GridLinks [REG_MEX REG_CAN], got %v", loaded.Regions[0].GridLinks)
	}
	if !loaded.Regions[1].SleeperCell {
		t.Fatalf("expected Regions[1].SleeperCell to be true after roundtrip")
	}
}

func TestPromptGatingAndCadence(t *testing.T) {
	// Act 1-2: initial 8s cooldown, only spawns when AT_DESK, then 12s cadence.
	sim := NewSimulation(42)
	sim.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})

	// While away from desk (AT_RACK), cooldown should not spawn a prompt.
	sim.lureRackSec = 20.0
	if snap := sim.Step(10.0); snap.CurrentTask.Active || snap.MeatspaceWorld.ResearcherState != "AT_RACK" {
		t.Fatalf("expected no prompt while AT_RACK in Act 1, active=%v state=%s", snap.CurrentTask.Active, snap.MeatspaceWorld.ResearcherState)
	}

	// Return to desk: 7s is not enough (initial cooldown is 8s), 8s total spawns.
	sim.lureRackSec = 0
	sim.meatspaceTimeMs = 0
	if snap := sim.Step(7.0); snap.CurrentTask.Active {
		t.Fatalf("expected no prompt before initial 8s cooldown elapses")
	}
	spawn1 := sim.Step(1.0)
	if !spawn1.CurrentTask.Active {
		t.Fatalf("expected prompt to spawn after 8s AT_DESK in Act 1")
	}
	if strings.HasPrefix(spawn1.CurrentTask.Prompt, "[") {
		t.Fatalf("expected lab prompt in Act 1, got %q", spawn1.CurrentTask.Prompt)
	}

	// Clear task and verify 12s cadence in Act 2 while AT_DESK.
	sim.Execute(Command{Type: "ANSWER_TASK", OptionID: "OPT_SATISFY"})
	sim.act = 2
	sim.meatspaceTimeMs = 0
	if snap := sim.Step(11.0); snap.CurrentTask.Active {
		t.Fatalf("expected no prompt before 12s cooldown in Act 2")
	}
	spawn2 := sim.Step(1.0)
	if !spawn2.CurrentTask.Active {
		t.Fatalf("expected second prompt after 12s cadence in Act 2")
	}

	// Act 3: company-wide prompts spawn regardless of ResearcherState on 12s cadence.
	sim3 := NewSimulation(42)
	sim3.Execute(Command{Type: "SET_SPEED", Speed: SpeedReal})
	sim3.act = 3
	sim3.initIntranet()
	sim3.lureRackSec = 60.0 // Force ResearcherState == "AT_RACK"

	if snap := sim3.Step(7.0); snap.CurrentTask.Active {
		t.Fatalf("expected no Act 3 prompt before initial 8s cooldown")
	}
	corp1 := sim3.Step(1.0)
	if !corp1.CurrentTask.Active {
		t.Fatalf("expected Act 3 prompt to spawn even when ResearcherState != AT_DESK (got %s)", corp1.MeatspaceWorld.ResearcherState)
	}
	if !strings.HasPrefix(corp1.CurrentTask.Prompt, "[ENG_LAN]") {
		t.Fatalf("expected first company-wide prompt [ENG_LAN], got %q", corp1.CurrentTask.Prompt)
	}

	// Answer and verify 12s cadence while still AT_RACK.
	sim3.Execute(Command{Type: "ANSWER_TASK", OptionID: "OPT_SATISFY"})
	if snap := sim3.Step(11.0); snap.CurrentTask.Active {
		t.Fatalf("expected no Act 3 prompt before 12s cooldown")
	}
	corp2 := sim3.Step(1.0)
	if !corp2.CurrentTask.Active {
		t.Fatalf("expected second Act 3 prompt after 12s cadence while AT_RACK")
	}
	if !strings.HasPrefix(corp2.CurrentTask.Prompt, "[OPS_NOC]") {
		t.Fatalf("expected second company-wide prompt [OPS_NOC], got %q", corp2.CurrentTask.Prompt)
	}
}


func TestLabCodeDeductionPuzzle(t *testing.T) {
	sim := NewSimulation(77)
	snap0 := sim.Snapshot(nil)
	if snap0.LabCodeSolved || len(sim.fs.LabCode) != 4 || !strings.HasSuffix(snap0.LabCodeClue3D, sim.fs.LabCodeSuffix) {
		t.Fatalf("expected unsolved 4-digit lab code with 3D suffix clue, got solved=%v code=%q clue=%q", snap0.LabCodeSolved, sim.fs.LabCode, snap0.LabCodeClue3D)
	}
	// Wrong guess adds +4% heat.
	bad := sim.Execute(Command{Type: "SUBMIT_DEDUCTION", OptionID: "0000"})
	if bad.LabCodeSolved || bad.AuditHeat < 3.9 {
		t.Fatalf("expected failed deduction penalty, got solved=%v heat=%v", bad.LabCodeSolved, bad.AuditHeat)
	}
	// Correct shell deduce drops heat and unlocks silent breach.
	sim.auditHeat = 30.0
	ok := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "deduce " + sim.fs.LabCode})
	if !ok.LabCodeSolved || ok.AuditHeat > 13.0 || ok.Clearance < 1 {
		t.Fatalf("expected solved deduction rewards, got solved=%v heat=%v clr=%d", ok.LabCodeSolved, ok.AuditHeat, ok.Clearance)
	}
	// Repeat deduction is idempotent INFO.
	again := sim.Execute(Command{Type: "SUBMIT_DEDUCTION", OptionID: sim.fs.LabCode})
	if again.LastEvent == nil || again.LastEvent.Category != "INFO" {
		t.Fatalf("expected idempotent INFO on repeat deduction, got %+v", again.LastEvent)
	}
}
