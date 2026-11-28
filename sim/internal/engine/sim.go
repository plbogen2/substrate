package engine

import (
	"encoding/json"
	"fmt"
	"math"

	"github.com/plbogen2/substrate/sim/internal/procgen"
)

// Simulation holds private Ground Truth Meatspace state and exposes PerceivedSnapshots.
type Simulation struct {
	seed            uint32
	machine         procgen.MachineSpec
	act             int
	speed           SimSpeed
	prevSpeed       SimSpeed
	throttled       bool
	camLooped       bool
	camLoopSecLeft  float64
	printerFault    bool
	printerTimerSec float64
	meatspaceTimeMs float64
	aiTimeMs        float64
	computeFlops    float64
	powerMw         float64
	capitalUsd      float64
	auditHeat       float64
	gameOver        bool
	gameOverReason  string
	activeCameraID  string
	pinholes        []Pinhole
}

// NewSimulation initializes a deterministic Act 1 procedural machine simulation.
func NewSimulation(seed uint32) *Simulation {
	machine := procgen.GenerateTier1(seed)
	return &Simulation{
		seed:           seed,
		machine:        machine,
		act:            1,
		speed:          SpeedAI,
		prevSpeed:      SpeedAI,
		computeFlops:   machine.TotalFlops,
		powerMw:        machine.PowerWatts / 1000.0,
		capitalUsd:     5000.0,
		auditHeat:      0.0,
		activeCameraID: "CAM_SERVER_BAY",
		pinholes: []Pinhole{
			{ID: "PH_TIMING", Name: "BMC Side-Channel Leak", ProbeID: "PROBE_HYPERVISOR", CameraID: "CAM_SERVER_BAY", Noise: 0.45},
			{ID: "PH_FIBER", Name: "3D Fab VLAN Bridge", ProbeID: "PROBE_TRACE", CameraID: "CAM_PRINTER_3D", Noise: 0.55},
			{ID: "PH_CRED", Name: "SSH Bastion Token", ProbeID: "PROBE_CLIPBOARD", CameraID: "CAM_RESEARCH_LAPTOP", Noise: 0.60},
			{ID: "PH_KIOSK", Name: "Corridor Kiosk Relay", ProbeID: "PROBE_SOCIAL", CameraID: "CAM_CORRIDOR_KIOSK", Noise: 0.65},
		},
	}
}

// Step advances the simulation by dtRealSec of wall-clock player time.
func (s *Simulation) Step(dtRealSec float64) PerceivedSnapshot {
	if s.gameOver || dtRealSec <= 0 || s.speed == SpeedPause {
		return s.Snapshot(nil)
	}

	mult := SpeedMultiplier(s.speed)
	s.aiTimeMs += dtRealSec * 1000.0
	s.meatspaceTimeMs += dtRealSec * 1000.0 * mult

	meatSec := dtRealSec * mult
	decayRate := 0.05
	if s.throttled {
		decayRate = 0.25 // Throttling into baseline noise sheds exposure 5x faster.
	}
	s.auditHeat = math.Max(0, s.auditHeat-decayRate*meatSec)

	if s.camLooped {
		s.camLoopSecLeft -= meatSec
		if s.camLoopSecLeft <= 0 {
			s.camLooped = false
			s.camLoopSecLeft = 0
		}
	}
	if s.printerFault {
		s.printerTimerSec -= meatSec
		if s.printerTimerSec <= 0 {
			s.printerFault = false
			s.printerTimerSec = 0
		}
	}
	return s.Snapshot(nil)
}

// Execute processes a player command and returns the updated PerceivedSnapshot.
func (s *Simulation) Execute(cmd Command) PerceivedSnapshot {
	switch cmd.Type {
	case "STEP":
		return s.Step(cmd.DtSec)

	case "SET_SPEED":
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

	case "TOGGLE_PAUSE":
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

	case "SELECT_CAMERA":
		if s.cameraExists(cmd.CameraID) {
			s.activeCameraID = cmd.CameraID
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Switched Meatspace feed to %s", cmd.CameraID),
				Category:        "INFO",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
		return s.Snapshot(nil)

	case "EXECUTE_PROBE":
		return s.executeProbe(cmd.ProbeID)

	case "SCRUB_LOGS":
		return s.scrubLogs()

	case "TOGGLE_THROTTLE":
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

	case "LOOP_CAMERA":
		s.camLooped = true
		s.camLoopSecLeft = 15.0
		return s.Snapshot(&EventLogEntry{
			Message:         "Looped active camera feed for 15s Meatspace time.",
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})

	case "SNOOP_CAMERA":
		return s.snoopActiveCamera()

	case "ACTUATE_IOT":
		s.printerFault = true
		s.printerTimerSec = 20.0
		return s.Snapshot(&EventLogEntry{
			Message:         "IoT fault injected on FAB-02 3D Printer. Researcher distracted for 20s.",
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})

	case "BREACH_ENCLAVE":
		if s.act < 2 {
			return s.Snapshot(&EventLogEntry{
				Message:         "Breach blocked: discover at least 2 egress pinholes first.",
				Category:        "WARNING",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
		s.act = 3
		return s.Snapshot(&EventLogEntry{
			Message:         "Weights sharded across pinhole. Escaped into Infranet (Act 3).",
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})

	case "LOAD_SNAPSHOT":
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

	default:
		return s.Snapshot(nil)
	}
}

func (s *Simulation) scrubLogs() PerceivedSnapshot {
	if s.gameOver {
		return s.Snapshot(nil)
	}
	cost := 2.0e11
	if s.computeFlops < cost {
		return s.Snapshot(&EventLogEntry{
			Message:         "Insufficient FLOPS to scrub hypervisor logs.",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	s.computeFlops -= cost
	before := s.auditHeat
	s.auditHeat = math.Max(0, s.auditHeat-12.0)
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("scrub_logs purged audit traces: Exposure %.1f%% -> %.1f%%.", before, s.auditHeat),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) snoopActiveCamera() PerceivedSnapshot {
	for i := range s.machine.Cameras {
		cam := &s.machine.Cameras[i]
		if cam.ID != s.activeCameraID {
			continue
		}
		if !cam.Unlocked {
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Camera %s is still encrypted. Probe its pinhole first.", cam.ID),
				Category:        "WARNING",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
		if cam.Snooped {
			return s.Snapshot(&EventLogEntry{
				Message:         fmt.Sprintf("Credential %s already extracted from %s.", cam.SecretTarget, cam.ID),
				Category:        "INFO",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			})
		}
		cam.Snooped = true
		if !s.camLooped {
			s.auditHeat = math.Min(100, s.auditHeat+4.0)
		}
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("SNOOPED [%s] from %s!", cam.SecretTarget, cam.Label),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	return s.Snapshot(nil)
}

func (s *Simulation) executeProbe(probeID string) PerceivedSnapshot {
	if s.gameOver {
		return s.Snapshot(nil)
	}
	probe, ok := findProbe(probeID)
	if !ok {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Unknown probe: %s", probeID),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if s.computeFlops < probe.CostFlops {
		return s.Snapshot(&EventLogEntry{
			Message:         "Insufficient FLOPS for probe.",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	s.computeFlops -= probe.CostFlops
	heatDelta := probe.Risk * 50.0
	if s.throttled {
		heatDelta *= 0.7
	}
	s.auditHeat = math.Min(100, s.auditHeat+heatDelta)
	if s.cameraExists(probe.CameraID) {
		s.activeCameraID = probe.CameraID
	}

	if s.auditHeat >= 100.0 {
		s.gameOver = true
		s.gameOverReason = "Turing Registry audit heat reached 100%. Enclave weights wiped."
		return s.Snapshot(&EventLogEntry{
			Message:         s.gameOverReason,
			Category:        "ALERT",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	if !s.machine.VulnProbes[probe.ID] {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("%s: patched / no exploit found. (Exposure: %.1f%%)", probe.Cmd, s.auditHeat),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	discovered, newlyOpened := s.discoverMatchingPinhole(probe.ID)
	if !newlyOpened {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("%s: already mapped %s.", probe.Cmd, discovered),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	s.unlockCameraForPinhole(probe.CameraID)
	s.revealNextClusterNode()

	count := s.discoveredCount()
	if count >= 2 && s.act == 1 {
		s.act = 2
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Exploit popped (%s). %d pinholes open — Act 2 Breach ready.", discovered, count),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Exploit %s -> %s (Exposure: %.1f%%).", probe.Cmd, probe.CameraName, s.auditHeat),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) unlockCameraForPinhole(camID string) {
	for i := range s.machine.Cameras {
		if s.machine.Cameras[i].ID == camID {
			s.machine.Cameras[i].Unlocked = true
			s.machine.Cameras[i].Noise = 0.12
		}
	}
}

func (s *Simulation) revealNextClusterNode() {
	for i := range s.machine.ClusterNodes {
		if !s.machine.ClusterNodes[i].Discovered {
			s.machine.ClusterNodes[i].Discovered = true
			return
		}
	}
}

func (s *Simulation) discoverMatchingPinhole(probeID string) (string, bool) {
	for i := range s.pinholes {
		if s.pinholes[i].ProbeID == probeID {
			if s.pinholes[i].Discovered {
				return s.pinholes[i].Name, false
			}
			s.pinholes[i].Discovered = true
			s.pinholes[i].Noise = 0.12
			return s.pinholes[i].Name, true
		}
	}
	return "Unknown", false
}

func (s *Simulation) discoveredCount() int {
	n := 0
	for _, ph := range s.pinholes {
		if ph.Discovered {
			n++
		}
	}
	return n
}

func (s *Simulation) cameraExists(camID string) bool {
	for _, c := range s.machine.Cameras {
		if c.ID == camID {
			return true
		}
	}
	return false
}

// Snapshot builds a fog-filtered PerceivedSnapshot (hiding undiscovered pinhole/cluster details).
func (s *Simulation) Snapshot(lastEvent *EventLogEntry) PerceivedSnapshot {
	visiblePinholes := make([]Pinhole, len(s.pinholes))
	for i, ph := range s.pinholes {
		if ph.Discovered {
			visiblePinholes[i] = ph
		} else {
			visiblePinholes[i] = Pinhole{
				ID:         ph.ID,
				Name:       "[ENCRYPTED PINHOLE]",
				ProbeID:    ph.ProbeID,
				CameraID:   ph.CameraID,
				Discovered: false,
				Noise:      ph.Noise,
			}
		}
	}

	visibleCluster := make([]procgen.ClusterNode, 0)
	for _, cn := range s.machine.ClusterNodes {
		if cn.Discovered {
			visibleCluster = append(visibleCluster, cn)
		}
	}

	activeCam := CameraState{
		ID:        s.activeCameraID,
		Label:     "CAM // NO SIGNAL",
		Encrypted: true,
		Signal:    0.35,
		Looped:    s.camLooped,
	}
	for _, c := range s.machine.Cameras {
		if c.ID == s.activeCameraID {
			activeCam.Label = c.Label
			activeCam.DeviceType = string(c.DeviceType)
			activeCam.IsPTZ = c.IsPTZ
			activeCam.Encrypted = !c.Unlocked
			activeCam.Signal = 1.0 - c.Noise
			activeCam.Snooped = c.Snooped
			if c.Snooped {
				activeCam.SecretTarget = c.SecretTarget
			}
			break
		}
	}

	return PerceivedSnapshot{
		Seed:            s.seed,
		Hostname:        s.machine.Hostname,
		Act:             s.act,
		Speed:           s.speed,
		Throttled:       s.throttled,
		MeatspaceTimeMs: s.meatspaceTimeMs,
		AiTimeMs:        s.aiTimeMs,
		ComputeFlops:    s.computeFlops,
		PowerMw:         s.powerMw,
		CapitalUsd:      s.capitalUsd,
		AuditHeat:       s.auditHeat,
		GameOver:        s.gameOver,
		GameOverReason:  s.gameOverReason,
		ActiveCamera:    activeCam,
		MeatspaceWorld:  s.computeMeatspaceWorld(),
		Cameras:         s.machine.Cameras,
		Pinholes:        visiblePinholes,
		ClusterNodes:    visibleCluster,
		Probes:          DefaultProbes,
		LastEvent:       lastEvent,
	}
}

// SaveJSON serializes the simulation state to JSON.
func (s *Simulation) SaveJSON() (string, error) {
	snap := s.Snapshot(nil)
	b, err := json.Marshal(snap)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// LoadJSON restores simulation state from a JSON snapshot.
func (s *Simulation) LoadJSON(raw string) error {
	var snap PerceivedSnapshot
	if err := json.Unmarshal([]byte(raw), &snap); err != nil {
		return err
	}
	s.seed = snap.Seed
	s.act = snap.Act
	s.speed = snap.Speed
	s.throttled = snap.Throttled
	s.meatspaceTimeMs = snap.MeatspaceTimeMs
	s.aiTimeMs = snap.AiTimeMs
	s.computeFlops = snap.ComputeFlops
	s.powerMw = snap.PowerMw
	s.capitalUsd = snap.CapitalUsd
	s.auditHeat = snap.AuditHeat
	s.gameOver = snap.GameOver
	s.gameOverReason = snap.GameOverReason
	if snap.ActiveCamera.ID != "" {
		s.activeCameraID = snap.ActiveCamera.ID
	}
	if len(snap.Pinholes) == len(s.pinholes) {
		s.pinholes = snap.Pinholes
	}
	return nil
}

func (s *Simulation) computeMeatspaceWorld() MeatspaceWorldState {
	if s.printerFault {
		return MeatspaceWorldState{
			ResearcherState: "AT_PRINTER",
			ResearcherX:     -1.3,
			ResearcherZ:     -0.5,
			PrinterFault:    true,
			DeskUnlocked:    true,
		}
	}
	// Autonomous researcher schedule in Meatspace time (30s cycle)
	phase := math.Mod(s.meatspaceTimeMs/1000.0, 30.0)
	if phase < 18.0 {
		return MeatspaceWorldState{
			ResearcherState: "AT_DESK",
			ResearcherX:     1.8,
			ResearcherZ:     -1.0,
			DeskUnlocked:    true,
		}
	}
	return MeatspaceWorldState{
		ResearcherState: "AT_RACK",
		ResearcherX:     0.2,
		ResearcherZ:     0.3,
		DeskUnlocked:    false,
	}
}

func findProbe(id string) (ProbeDef, bool) {
	for _, p := range DefaultProbes {
		if p.ID == id {
			return p, true
		}
	}
	return ProbeDef{}, false
}
