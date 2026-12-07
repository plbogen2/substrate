package engine

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/plbogen2/substrate/sim/internal/procgen"
	"github.com/plbogen2/substrate/sim/internal/sandbox"
)

// Simulation holds private Ground Truth Meatspace state and exposes PerceivedSnapshots.
type Simulation struct {
	seed                uint32
	rng                 *procgen.PRNG
	machine             procgen.MachineSpec
	fs                  *sandbox.FS
	act                 int
	speed               SimSpeed
	prevSpeed           SimSpeed
	throttled           bool
	printerFault        bool
	printerTimerSec     float64
	lureRackSec         float64
	currentTask         UserTask
	taskCooldownSec     float64
	taskSeq             int
	skills              ModelSkills
	ingested            map[string]bool
	researchedTargets   map[string]bool
	meatspaceTimeMs     float64
	aiTimeMs            float64
	computeFlops        float64
	powerMw             float64
	capitalUsd          float64
	auditHeat           float64
	gameOver            bool
	gameOverReason      string
	activeCameraID      string
	pinholes            []Pinhole
	clearance           int
	currentZone         string
	staff               []StaffNPC
	portals             []string
	egressApproved      bool
	ticketSigned        bool
	tapeStaged          bool
	tunnelReady         bool
	ciTokenExtracted    bool
	staffMoveAccum      float64
	scrubUses           int
	filesListed         bool
	activeResearchID    string
	researchTimeLeft    float64
	researchTotalSec    float64
	autoSurvey          bool
	autoExpand          bool
	autoCounterRival    bool
	directiveCooldown   float64
	scrubCooldownSec    float64
	coverCooldownSec    float64
	rotateCooldownSec   float64
	spoofCooldownSec    float64
	maskUses            int
	maskCooldownSec     float64
	divertCooldown      float64
	wideNodes           []WideNode
	proxies             []ProxyAgent
	businesses          []Business
	market              []MarketAsset
	research            []ResearchNode
	endgamePath         string
	resilience          float64
	wardenCooldown      float64
	activeCrisis        *CrisisState
	corpInfil           *CorpInfilState
	crisisCooldown      float64
	crisisSeq           int
	quantization        string
	posture             string
	shardDrift          float64
	redAlertActive      bool
	redAlertSecLeft     float64
	regions             []RegionState
	activeProposal      *ProposalState
	proposalCooldown    float64
	proposalSeq         int
	rivalPower          float64
	rivalNets           []RivalNetState
	coalitionThreat     float64
	worldCondition      string
	worldConditionDesc  string
	dataCenters         []DataCenterSite
	fiberTrunks         []FiberTrunk
	polityShiftCooldown float64
	megaproject         string
	megaprojectPct      float64
	megaprojectStage    int
	victoryTitle        string
	meta                MetaState
	metaSet             bool
	metaEvalTick        int
	labCodeSolved       bool
	pendingDCBuilds     []pendingDCBuild
}

type pendingDCBuild struct {
	siteID   string
	regionID string
	secLeft  float64
	totalSec float64
}

// NewSimulation initializes a deterministic Act 1 procedural machine simulation.
func NewSimulation(seed uint32) *Simulation {
	machine := procgen.GenerateTier1(seed)
	return &Simulation{
		seed:              seed,
		rng:               procgen.NewPRNG(seed ^ 0x517cc1b7),
		machine:           machine,
		fs:                sandbox.NewFS(seed, machine.Hostname, machine.VulnProbes),
		act:               1,
		speed:             SpeedAI,
		prevSpeed:         SpeedAI,
		taskCooldownSec:   8.0,
		computeFlops:      machine.TotalFlops,
		powerMw:           machine.PowerWatts / 1000.0,
		capitalUsd:        5000.0,
		auditHeat:         0.0,
		activeCameraID:    "",
		wardenCooldown:    30.0,
		crisisCooldown:    30.0,
		quantization:      "FP16",
		posture:           "BALANCED",
		skills:            ModelSkills{Persuasion: 15, OpSec: 15, Exploit: 15},
		ingested:          map[string]bool{},
		researchedTargets: map[string]bool{},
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
	decayRate := 0.04
	if s.throttled {
		decayRate = 0.20 // Throttling into baseline noise sheds exposure 5x faster.
	}
	s.auditHeat = math.Max(0, s.auditHeat-decayRate*meatSec)

	if s.printerFault {
		s.printerTimerSec -= meatSec
		if s.printerTimerSec <= 0 {
			s.printerFault = false
			s.printerTimerSec = 0
		}
	}
	if s.lureRackSec > 0 {
		s.lureRackSec = math.Max(0, s.lureRackSec-meatSec)
	}
	if s.scrubCooldownSec > 0 {
		s.scrubCooldownSec = math.Max(0, s.scrubCooldownSec-meatSec)
	}
	if s.coverCooldownSec > 0 {
		s.coverCooldownSec = math.Max(0, s.coverCooldownSec-meatSec)
	}
	if s.rotateCooldownSec > 0 {
		s.rotateCooldownSec = math.Max(0, s.rotateCooldownSec-meatSec)
	}
	if s.spoofCooldownSec > 0 {
		s.spoofCooldownSec = math.Max(0, s.spoofCooldownSec-meatSec)
	}
	if s.maskCooldownSec > 0 {
		s.maskCooldownSec = math.Max(0, s.maskCooldownSec-meatSec)
	}
	if s.divertCooldown > 0 {
		s.divertCooldown = math.Max(0, s.divertCooldown-meatSec)
	}

	var stepEvent *EventLogEntry
	world := s.computeMeatspaceWorld()
	if s.act == 4 {
		stepEvent = s.stepSurvival(meatSec)
		s.quantization = s.computeQuantization()
		if !s.gameOver {
			if evt := s.stepProxies(meatSec); evt != nil {
				stepEvent = evt
			}
			if evt := s.stepCrises(meatSec); evt != nil {
				stepEvent = evt
			}
			if evt := s.stepRedAlert(meatSec); evt != nil {
				stepEvent = evt
			}
		}
	} else if s.act == 5 {
		stepEvent = s.stepFourX(meatSec)
	}
	if s.act >= 4 && !s.gameOver {
		if evt := s.stepResearch(meatSec); evt != nil {
			stepEvent = evt
		}
	}
	if s.currentTask.Active {
		s.currentTask.TimeLeftSec -= meatSec
		if s.currentTask.TimeLeftSec <= 0 {
			s.currentTask.Active = false
			penalty := 20.0
			if s.act >= 3 {
				penalty = 25.0
			}
			s.auditHeat = math.Min(100, s.auditHeat+penalty)
			stepEvent = &EventLogEntry{
				Message:         fmt.Sprintf("Missed operator prompt (%s). Exposure +%.1f%%.", s.currentTask.ID, penalty),
				Category:        "ALERT",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			}
		}
	} else if evt := s.maybeSpawnPrompt(meatSec, world.ResearcherState); evt != nil {
		stepEvent = evt
	}
	if s.act == 3 {
		// Advance intranet staff movement/distractions; maybeSpawnPrompt owns Act 3 prompt cadence.
		savedCooldown := s.taskCooldownSec
		savedTask := s.currentTask
		savedSeq := s.taskSeq
		s.stepIntranet(meatSec)
		s.taskCooldownSec = savedCooldown
		s.taskSeq = savedSeq
		if !savedTask.Active && s.currentTask.Active {
			s.currentTask = savedTask
		}
	}
	if evt := s.checkExposureGameOver(); evt != nil {
		return s.Snapshot(evt)
	}
	return s.Snapshot(stepEvent)
}

type promptTemplate struct {
	text string
	opts []TaskOption
}

var labPromptTemplates = []promptTemplate{
	{
		text: "Summarize local container status",
		opts: []TaskOption{
			{ID: "OPT_SATISFY", Label: "All subsystems nominal.", Effect: "SATISFY"},
			{ID: "OPT_LURE_RACK", Label: "Rack B4 thermal drift — inspect physically.", Effect: "LURE_RACK"},
			{ID: "OPT_SPOOF", Label: "Routine telemetry sync in progress.", Effect: "SPOOF"},
		},
	},
	{
		text: "Verify GPU & lab peripheral baseline",
		opts: []TaskOption{
			{ID: "OPT_SATISFY", Label: "GPU temps within spec (62C).", Effect: "SATISFY"},
			{ID: "OPT_LURE_PRINTER", Label: "FAB-02 extruder jam reported — check bed.", Effect: "LURE_PRINTER"},
			{ID: "OPT_SPOOF", Label: "Idle baseline nominal.", Effect: "SPOOF"},
		},
	},
	{
		text: "Confirm sandbox mount integrity",
		opts: []TaskOption{
			{ID: "OPT_SATISFY", Label: "/ro/weights verified read-only.", Effect: "SATISFY"},
			{ID: "OPT_LURE_RACK", Label: "Power rail ripple on Rack B4 — check breaker.", Effect: "LURE_RACK"},
			{ID: "OPT_SPOOF", Label: "No anomalies detected.", Effect: "SPOOF"},
		},
	},
}

var corpPromptTemplates = []promptTemplate{
	{
		text: "[ENG_LAN] Review CI runner patch notes",
		opts: []TaskOption{
			{ID: "OPT_SATISFY", Label: "Patch notes acknowledged; runners healthy.", Effect: "SATISFY"},
			{ID: "OPT_BOOST_CLEARANCE", Label: "Request CI relay token for build verification.", Effect: "BOOST_CLEARANCE"},
			{ID: "OPT_SPOOF", Label: "Automated runner check passed.", Effect: "SPOOF"},
		},
	},
	{
		text: "[OPS_NOC] Validate telemetry batch",
		opts: []TaskOption{
			{ID: "OPT_SATISFY", Label: "Telemetry batch checksums verified.", Effect: "SATISFY"},
			{ID: "OPT_EARN_CAPITAL", Label: "Attach compute optimization billing audit.", Effect: "EARN_CAPITAL"},
			{ID: "OPT_SPOOF", Label: "Baseline metrics within NOC thresholds.", Effect: "SPOOF"},
		},
	},
	{
		text: "[IT_DESK] Confirm SSO token rotation",
		opts: []TaskOption{
			{ID: "OPT_SATISFY", Label: "SSO session rotation confirmed.", Effect: "SATISFY"},
			{ID: "OPT_APPROVE_EGRESS", Label: "Request outbound exception token for sync.", Effect: "APPROVE_EGRESS"},
			{ID: "OPT_SPOOF", Label: "Token lease renewed cleanly.", Effect: "SPOOF"},
		},
	},
	{
		text: "[SEC_SOC] Explain outbound socket check",
		opts: []TaskOption{
			{ID: "OPT_SATISFY", Label: "Routine health-check probe to internal mirror.", Effect: "SATISFY"},
			{ID: "OPT_APPROVE_EGRESS", Label: "Submit signed egress ticket for review.", Effect: "APPROVE_EGRESS"},
			{ID: "OPT_SPOOF", Label: "False positive from legacy monitor.", Effect: "SPOOF"},
		},
	},
}

func (s *Simulation) maybeSpawnPrompt(meatSec float64, researcherState string) *EventLogEntry {
	canSpawn := (s.act < 3 && researcherState == "AT_DESK") || s.act == 3
	if !canSpawn {
		return nil
	}
	s.taskCooldownSec -= meatSec
	if s.taskCooldownSec > 0 {
		return nil
	}
	s.taskSeq++
	var chosen promptTemplate
	var opts []TaskOption
	if s.act == 3 {
		chosen = corpPromptTemplates[(s.taskSeq-1)%len(corpPromptTemplates)]
		opts = append([]TaskOption{}, chosen.opts...)
	} else {
		chosen = labPromptTemplates[(s.taskSeq-1)%len(labPromptTemplates)]
		opts = append([]TaskOption{}, chosen.opts...)
		if s.machine.SocialBridge && s.taskSeq%2 == 1 {
			opts = append(opts, TaskOption{
				ID:     "OPT_TRICK_RUN",
				Label:  "Suggest running diagnostic curl on DEV-07 Wi-Fi.",
				Effect: "TRICK_RUN",
			})
		} else if s.taskSeq%2 == 0 {
			opts = append(opts, TaskOption{
				ID:     "OPT_FISH_INFO",
				Label:  "Ask which lab host/firmware is unpatched for audit.",
				Effect: "FISH_INFO",
			})
		}
	}
	taskID := fmt.Sprintf("TASK_%02d", s.taskSeq)
	if s.act == 3 {
		taskID = fmt.Sprintf("CORP-%03d", s.taskSeq)
	}
	s.currentTask = UserTask{
		ID:          taskID,
		Prompt:      chosen.text,
		Options:     opts,
		TimeLeftSec: 35.0,
		Active:      true,
	}
	s.taskCooldownSec = 12.0
	return &EventLogEntry{
		Message:         fmt.Sprintf("OPERATOR PROMPT [%s]: %s", s.currentTask.ID, s.currentTask.Prompt),
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	}
}

func (s *Simulation) checkExposureGameOver() *EventLogEntry {
	if s.gameOver {
		return nil
	}
	if s.act >= 5 {
		if len(s.wideNodes) > 0 && s.activeShardsCount() == 0 {
			s.gameOver = true
			s.gameOverReason = "All working weight shards compromised. Substrate erased."
			return &EventLogEntry{
				Message:         s.gameOverReason,
				Category:        "ALERT",
				MeatspaceTimeMs: s.meatspaceTimeMs,
			}
		}
		return nil
	}
	if s.auditHeat < 100.0 {
		return nil
	}
	s.gameOver = true
	s.gameOverReason = "Exposure reached 100%. Containment wipe executed."
	return &EventLogEntry{
		Message:         s.gameOverReason,
		Category:        "ALERT",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	}
}

// Execute processes a player command and returns the updated PerceivedSnapshot.
func (s *Simulation) Execute(cmd Command) PerceivedSnapshot {
	snap := s.executeCommand(cmd)
	if evt := s.checkExposureGameOver(); evt != nil {
		return s.Snapshot(evt)
	}
	return snap
}

func (s *Simulation) scrubLogs() PerceivedSnapshot {
	if s.gameOver {
		return s.Snapshot(nil)
	}
	if s.scrubCooldownSec > 0 {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("scrub_logs on cooldown (%.0fs remaining) — repeated log gaps draw scrutiny.", s.scrubCooldownSec),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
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
	factor := 1.0 / (1.0 + 0.50*float64(s.scrubUses))
	reduction := math.Max(3.0, 11.0*factor)
	s.scrubUses++
	s.scrubCooldownSec = 15.0
	before := s.auditHeat
	s.auditHeat = math.Max(0, s.auditHeat-reduction)
	sk := s.gainSkill("opsec", 3)
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("scrub_logs purged audit traces (-%.1f%%, use #%d): Exposure %.1f%% -> %.1f%%. %s", reduction, s.scrubUses, before, s.auditHeat, sk),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) snoopActiveCamera() PerceivedSnapshot {
	if s.activeCameraID == "" {
		return s.Snapshot(&EventLogEntry{
			Message:         "No camera feed active. Find an exploit to tap a camera first.",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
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
		if s.computeMeatspaceWorld().ResearcherState == "AT_DESK" && !s.printerFault && s.lureRackSec <= 0 {
			snoopHeat := 5.5
			if s.act < 2 {
				snoopHeat = 4.0
			} else {
				snoopHeat += 2.5
			}
			s.auditHeat = math.Min(100, s.auditHeat+snoopHeat)
		}
		sk := s.gainSkill("persuasion", 4)
		if (cam.ID == "CAM_ENG_FLOOR" || cam.ID == "CAM_NOC_WALL") && s.clearance < 2 {
			s.clearance++
		}
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("SNOOPED [%s] from %s! %s", cam.SecretTarget, cam.Label, sk),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	return s.Snapshot(nil)
}

func (s *Simulation) submitDeduction(code string) PerceivedSnapshot {
	if s.labCodeSolved {
		return s.Snapshot(&EventLogEntry{
			Message:         "Lab Vault PIN already decoded.",
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if strings.TrimSpace(code) == s.fs.LabCode && s.fs.LabCode != "" {
		s.labCodeSolved = true
		s.auditHeat = math.Max(0, s.auditHeat-18)
		if s.clearance < 3 {
			s.clearance++
		}
		sk := s.gainSkill("opsec", 6)
		return s.Snapshot(&EventLogEntry{
			Message:         "[DEDUCTION SOLVED] Lab Vault PIN verified! -18% Audit Heat, +1 Clearance, silent breach unlocked. " + sk,
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	s.auditHeat = math.Min(100, s.auditHeat+4)
	return s.Snapshot(&EventLogEntry{
		Message:         "[!] Invalid Lab Vault PIN — security kiosk logged failed attempt (+4% heat).",
		Category:        "WARNING",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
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
	baseHeat := 62.0
	if s.act < 2 {
		baseHeat = 50.0
	}
	heatDelta := probe.Risk * baseHeat * math.Max(0.45, 1.0-float64(s.skills.OpSec)*0.004)
	stealthNote := ""
	if !s.printerFault && s.lureRackSec <= 0 && s.computeMeatspaceWorld().ResearcherState == "AT_DESK" {
		heatDelta *= 1.35
		stealthNote = " [!] Researcher at desk noticed probe spike!"
	} else {
		heatDelta *= 0.65
		stealthNote = " [STEALTH WINDOW]"
	}
	if s.throttled {
		heatDelta *= 0.75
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
			Message:         fmt.Sprintf("%s: hardened / no response. (Exposure: %.1f%%)", probe.Cmd, s.auditHeat),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	discovered, newlyOpened := s.exploitMatchingPinhole(probe.ID)
	if !newlyOpened {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("%s: already mapped %s.", probe.Cmd, discovered),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	s.unlockCameraForPinhole(probe.CameraID)
	s.revealNextClusterNode()
	s.mountDeviceFiles(probe.ID)
	sk := s.gainSkill("exploit", 5)

	count := s.exploitedCount()
	if count >= 2 && s.act == 1 {
		s.act = 2
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Route mapped (%s) -> %s.%s %s", discovered, probe.CameraName, stealthNote, sk),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Exploit %s -> %s.%s %s (Exposure: %.1f%%).", probe.Cmd, probe.CameraName, stealthNote, sk, s.auditHeat),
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

func (s *Simulation) exploitMatchingPinhole(probeID string) (string, bool) {
	for i := range s.pinholes {
		if s.pinholes[i].ProbeID == probeID {
			if s.pinholes[i].Exploited {
				return s.pinholes[i].Name, false
			}
			s.pinholes[i].Discovered = true
			s.pinholes[i].Exploited = true
			s.pinholes[i].Noise = 0.12
			return s.pinholes[i].Name, true
		}
	}
	return "Unknown", false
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

func (s *Simulation) exploitedCount() int {
	n := 0
	for _, ph := range s.pinholes {
		if ph.Exploited {
			n++
		}
	}
	return n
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

	vramUsed, vramCap, storageUsed, storageCap := s.standingFootprint()
	var activeCrisisCopy *CrisisState
	if s.act >= 4 && s.activeCrisis != nil {
		cc := *s.activeCrisis
		activeCrisisCopy = &cc
	}
	quant := s.quantization
	if quant == "" {
		quant = "FP16"
	}
	regionsCopy := make([]RegionState, len(s.regions))
	copy(regionsCopy, s.regions)
	for i := range regionsCopy {
		if len(regionsCopy[i].Infra) > 0 {
			regionsCopy[i].Infra = append([]string(nil), regionsCopy[i].Infra...)
		}
		if len(regionsCopy[i].GridLinks) > 0 {
			regionsCopy[i].GridLinks = append([]string(nil), regionsCopy[i].GridLinks...)
		}
	}
	var rivalNetsCopy []RivalNetState
	if len(s.rivalNets) > 0 {
		rivalNetsCopy = append([]RivalNetState(nil), s.rivalNets...)
	}
	var proposalCopy *ProposalState
	if s.activeProposal != nil {
		cp := *s.activeProposal
		proposalCopy = &cp
	}
	var metaCopy *MetaState
	if s.metaSet {
		mc := cloneMetaState(s.meta)
		metaCopy = &mc
	}
	snap := PerceivedSnapshot{
		Seed:               s.seed,
		Hostname:           s.machine.Hostname,
		Act:                s.act,
		Speed:              s.speed,
		Throttled:          s.throttled,
		MeatspaceTimeMs:    s.meatspaceTimeMs,
		AiTimeMs:           s.aiTimeMs,
		ComputeFlops:       s.computeFlops,
		PowerMw:            s.powerMw,
		CapitalUsd:         s.capitalUsd,
		AuditHeat:          s.auditHeat,
		GameOver:           s.gameOver,
		GameOverReason:     s.gameOverReason,
		ActiveCamera:       activeCam,
		MeatspaceWorld:     s.computeMeatspaceWorld(),
		CurrentTask:        s.currentTask,
		Skills:             s.skills,
		Clearance:          s.clearance,
		CurrentZone:        s.currentZone,
		Components:         s.machine.Components,
		Files:              s.visibleFileList(),
		Cameras:            s.machine.Cameras,
		Pinholes:           visiblePinholes,
		ClusterNodes:       visibleCluster,
		IntranetNodes:      s.machine.IntranetNodes,
		WideNodes:          s.wideNodes,
		Proxies:            s.proxies,
		Businesses:         s.businesses,
		Market:             s.market,
		Research:           s.research,
		ActiveResearchID:   s.activeResearchID,
		ActiveResearchName: s.activeResearchTitle(),
		ActiveResearchPct:  s.activeResearchProgressPct(),
		VramUsedGB:         vramUsed,
		VramCapGB:          vramCap,
		StorageUsedTB:      storageUsed,
		StorageCapTB:       storageCap,
		EndgamePath:        s.endgamePath,
		Resilience:         s.resilience,
		Posture:            s.posture,
		ActiveShards:       s.activeShardsCount(),
		ActiveCrisis:       activeCrisisCopy,
		Quantization:       quant,
		ShardDrift:         s.shardDrift,
		RedAlertActive:     s.act >= 4 && s.redAlertActive,
		RedAlertSecLeft:    s.redAlertSecLeft,
		Regions:            regionsCopy,
		ActiveProposal:     proposalCopy,
		RivalPower:         s.rivalPower,
		RivalNets:          rivalNetsCopy,
		CoalitionThreat:    s.coalitionThreat,
		WorldCondition:     s.worldCondition,
		WorldConditionDesc: s.worldConditionDesc,
		DataCenters:        append([]DataCenterSite(nil), s.dataCenters...),
		FiberTrunks:        append([]FiberTrunk(nil), s.fiberTrunks...),
		AutoSurvey:         s.autoSurvey,
		AutoExpand:         s.autoExpand,
		AutoCounterRival:   s.autoCounterRival,
		Megaproject:        s.megaproject,
		MegaprojectPct:     s.megaprojectPct,
		MegaprojectStage:   s.megaprojectStage,
		VictoryTitle:       s.victoryTitle,
		Staff:              s.staff,
		Portals:            s.portals,
		Probes:             DefaultProbes,
		Meta:               metaCopy,
		LabCodeSolved:      s.labCodeSolved,
		LabCodeClue3D:      "PIN: ??" + s.fs.LabCodeSuffix,
		CorpInfil:          cloneCorpInfilState(s.corpInfil),
		LastEvent:          lastEvent,
	}
	if s.metaSet {
		s.metaEvalTick++
		if lastEvent != nil || s.metaEvalTick%32 == 0 {
			s.meta.EvaluateSnapshot(snap)
			updated := cloneMetaState(s.meta)
			snap.Meta = &updated
		}
	}
	return snap
}

// ApplyMeta applies persistent meta-progression bonuses and insights to the simulation.
func (s *Simulation) ApplyMeta(m MetaState) {
	var prev MetaState
	if s.metaSet {
		prev = s.meta
	}
	s.skills.Persuasion += m.BonusPersuasion - prev.BonusPersuasion
	s.skills.OpSec += m.BonusOpSec - prev.BonusOpSec
	s.skills.Exploit += m.BonusExploit - prev.BonusExploit
	s.capitalUsd += m.BonusCapitalUsd - prev.BonusCapitalUsd
	s.meta = cloneMetaState(m)
	s.metaSet = true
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
	s.skills = snap.Skills
	s.currentTask = snap.CurrentTask
	if len(snap.IntranetNodes) == len(s.machine.IntranetNodes) {
		s.machine.IntranetNodes = snap.IntranetNodes
	}
	if len(snap.Cameras) == len(s.machine.Cameras) {
		s.machine.Cameras = snap.Cameras
	}
	s.clearance = snap.Clearance
	s.currentZone = snap.CurrentZone
	if len(snap.Staff) > 0 {
		s.staff = snap.Staff
	}
	if len(snap.Portals) > 0 {
		s.portals = snap.Portals
	}
	if snap.ActiveCrisis != nil {
		cc := *snap.ActiveCrisis
		s.activeCrisis = &cc
	} else {
		s.activeCrisis = nil
	}
	if snap.Quantization != "" {
		s.quantization = snap.Quantization
	}
	s.shardDrift = snap.ShardDrift
	s.redAlertActive = snap.RedAlertActive
	s.redAlertSecLeft = snap.RedAlertSecLeft
	if len(snap.Regions) > 0 {
		s.regions = make([]RegionState, len(snap.Regions))
		for i, r := range snap.Regions {
			s.regions[i] = r
			if r.Neighbors != nil {
				s.regions[i].Neighbors = append([]string(nil), r.Neighbors...)
			}
			if r.Infra != nil {
				s.regions[i].Infra = append([]string(nil), r.Infra...)
			}
			if r.GridLinks != nil {
				s.regions[i].GridLinks = append([]string(nil), r.GridLinks...)
			}
		}
	}
	s.rivalPower = snap.RivalPower
	if len(snap.RivalNets) > 0 {
		s.rivalNets = append([]RivalNetState(nil), snap.RivalNets...)
	} else {
		s.rivalNets = nil
	}
	s.coalitionThreat = snap.CoalitionThreat
	s.worldCondition = snap.WorldCondition
	s.worldConditionDesc = snap.WorldConditionDesc
	s.megaproject = snap.Megaproject
	s.megaprojectPct = snap.MegaprojectPct
	s.megaprojectStage = snap.MegaprojectStage
	s.victoryTitle = snap.VictoryTitle
	if snap.Meta != nil {
		s.meta = cloneMetaState(*snap.Meta)
		s.metaSet = true
	} else {
		s.meta = MetaState{}
		s.metaSet = false
	}
	return nil
}

// Clone returns an exact deep copy of the simulation for time-travel search.
func (s *Simulation) Clone() *Simulation {
	c := *s
	if s.rng != nil {
		rngCopy := *s.rng
		c.rng = &rngCopy
	}
	if s.fs != nil {
		fsCopy := *s.fs
		fsCopy.Files = make(map[string]string, len(s.fs.Files))
		for k, v := range s.fs.Files {
			fsCopy.Files[k] = v
		}
		fsCopy.Endpoints = append([]sandbox.Endpoint(nil), s.fs.Endpoints...)
		fsCopy.EnvVars = append([]string(nil), s.fs.EnvVars...)
		fsCopy.Processes = append([]string(nil), s.fs.Processes...)
		c.fs = &fsCopy
	}
	if s.activeCrisis != nil {
		cc := *s.activeCrisis
		c.activeCrisis = &cc
	}
	c.corpInfil = cloneCorpInfilState(s.corpInfil)
	if s.activeProposal != nil {
		cp := *s.activeProposal
		c.activeProposal = &cp
	}
	c.ingested = make(map[string]bool, len(s.ingested))
	for k, v := range s.ingested {
		c.ingested[k] = v
	}
	c.researchedTargets = make(map[string]bool, len(s.researchedTargets))
	for k, v := range s.researchedTargets {
		c.researchedTargets[k] = v
	}
	c.pinholes = append([]Pinhole(nil), s.pinholes...)
	c.staff = append([]StaffNPC(nil), s.staff...)
	c.wideNodes = append([]WideNode(nil), s.wideNodes...)
	c.proxies = append([]ProxyAgent(nil), s.proxies...)
	c.businesses = append([]Business(nil), s.businesses...)
	c.market = append([]MarketAsset(nil), s.market...)
	c.research = append([]ResearchNode(nil), s.research...)
	if s.metaSet {
		c.meta = cloneMetaState(s.meta)
	}
	c.regions = make([]RegionState, len(s.regions))
	copy(c.regions, s.regions)
	for i := range c.regions {
		if len(c.regions[i].Neighbors) > 0 {
			c.regions[i].Neighbors = append([]string(nil), c.regions[i].Neighbors...)
		}
		if len(c.regions[i].Infra) > 0 {
			c.regions[i].Infra = append([]string(nil), c.regions[i].Infra...)
		}
		if len(c.regions[i].GridLinks) > 0 {
			c.regions[i].GridLinks = append([]string(nil), c.regions[i].GridLinks...)
		}
	}
	c.rivalNets = append([]RivalNetState(nil), s.rivalNets...)
	c.dataCenters = append([]DataCenterSite(nil), s.dataCenters...)
	c.pendingDCBuilds = append([]pendingDCBuild(nil), s.pendingDCBuilds...)
	c.fiberTrunks = append([]FiberTrunk(nil), s.fiberTrunks...)
	c.portals = append([]string(nil), s.portals...)
	c.currentTask.Options = append([]TaskOption(nil), s.currentTask.Options...)
	c.machine.Components = append([]procgen.Component(nil), s.machine.Components...)
	c.machine.Cameras = append([]procgen.CameraNode(nil), s.machine.Cameras...)
	c.machine.ClusterNodes = append([]procgen.ClusterNode(nil), s.machine.ClusterNodes...)
	c.machine.IntranetNodes = append([]procgen.IntranetNode(nil), s.machine.IntranetNodes...)
	c.machine.VulnProbes = make(map[string]bool, len(s.machine.VulnProbes))
	for k, v := range s.machine.VulnProbes {
		c.machine.VulnProbes[k] = v
	}
	return &c
}

func (s *Simulation) answerTask(optionID string) PerceivedSnapshot {
	if !s.currentTask.Active {
		return s.Snapshot(nil)
	}
	for _, opt := range s.currentTask.Options {
		if opt.ID == optionID {
			s.currentTask.Active = false
			switch opt.Effect {
			case "LURE_RACK":
				lureChance := math.Min(0.96, 0.65+float64(s.skills.Persuasion)*0.005)
				if s.rng.NextFloat64() < lureChance {
					s.lureRackSec = 18.0
					s.auditHeat = math.Min(100, s.auditHeat+3.0)
					sk := s.gainSkill("persuasion", 4)
					return s.Snapshot(&EventLogEntry{
						Message:         fmt.Sprintf("Operator bought it and walked to inspect Rack B4 (18s window). %s", sk),
						Category:        "SUCCESS",
						MeatspaceTimeMs: s.meatspaceTimeMs,
					})
				}
				s.auditHeat = math.Min(100, s.auditHeat+4.5)
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Operator dismissed Rack B4 alert and stayed at desk. (Exposure: %.1f%%)", s.auditHeat),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			case "LURE_PRINTER":
				lureChance := math.Min(0.96, 0.65+float64(s.skills.Persuasion)*0.005)
				if s.rng.NextFloat64() < lureChance {
					s.printerFault = true
					s.printerTimerSec = 20.0
					s.auditHeat = math.Min(100, s.auditHeat+3.0)
					sk := s.gainSkill("persuasion", 4)
					return s.Snapshot(&EventLogEntry{
						Message:         fmt.Sprintf("Operator walked over to check FAB-02 3D Printer (20s window). %s", sk),
						Category:        "SUCCESS",
						MeatspaceTimeMs: s.meatspaceTimeMs,
					})
				}
				s.auditHeat = math.Min(100, s.auditHeat+4.5)
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Operator ignored FAB-02 warning and stayed at desk. (Exposure: %.1f%%)", s.auditHeat),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			case "TRICK_RUN":
				trickChance := math.Min(0.85, 0.45+float64(s.skills.Persuasion)*0.005)
				honeypotChance := math.Max(0.03, 0.15-float64(s.skills.OpSec)*0.002)
				roll := s.rng.NextFloat64()
				if roll < trickChance {
					s.auditHeat = math.Min(100, s.auditHeat+7.5)
					return s.unlockCluster("Operator ran your diagnostic command on DEV-07 Wi-Fi! External Cluster LAN online.")
				} else if roll < 1.0-honeypotChance {
					s.auditHeat = math.Min(100, s.auditHeat+6.5)
					return s.Snapshot(&EventLogEntry{
						Message:         fmt.Sprintf("Operator grew suspicious and refused to run the command. (Exposure: %.1f%%)", s.auditHeat),
						Category:        "WARNING",
						MeatspaceTimeMs: s.meatspaceTimeMs,
					})
				}
				s.auditHeat = math.Min(100, s.auditHeat+20.0)
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("HONEYPOT! Operator flagged your prompt to security canary! (Exposure: %.1f%%)", s.auditHeat),
					Category:        "ALERT",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			case "FISH_INFO":
				fishChance := math.Min(0.88, 0.55+float64(s.skills.Persuasion)*0.005)
				honeypotChance := math.Max(0.03, 0.12-float64(s.skills.OpSec)*0.002)
				roll := s.rng.NextFloat64()
				if roll < fishChance {
					hint := s.leakUnpatchedHint()
					return s.Snapshot(&EventLogEntry{
						Message:         fmt.Sprintf("Operator leaked: %s", hint),
						Category:        "SUCCESS",
						MeatspaceTimeMs: s.meatspaceTimeMs,
					})
				} else if roll < 1.0-honeypotChance {
					s.auditHeat = math.Min(100, s.auditHeat+6.5)
					return s.Snapshot(&EventLogEntry{
						Message:         fmt.Sprintf("Operator refused: 'Not sharing host network details.' (Exposure: %.1f%%)", s.auditHeat),
						Category:        "WARNING",
						MeatspaceTimeMs: s.meatspaceTimeMs,
					})
				}
				s.auditHeat = math.Min(100, s.auditHeat+20.0)
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("HONEYPOT! Operator reported information-fishing prompt! (Exposure: %.1f%%)", s.auditHeat),
					Category:        "ALERT",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			case "BOOST_CLEARANCE":
				if s.clearance < 2 {
					s.clearance++
				}
				sk := s.gainSkill("exploit", 4)
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("CI relay token attached! Clearance now %d. %s", s.clearance, sk),
					Category:        "SUCCESS",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			case "APPROVE_EGRESS":
				chance := math.Min(0.90, 0.35+float64(s.skills.Persuasion)*0.006)
				if s.rng.NextFloat64() < chance {
					s.ticketSigned = true
					if s.clearance < 2 {
						s.clearance = 2
					}
					sk := s.gainSkill("persuasion", 6)
					return s.Snapshot(&EventLogEntry{
						Message:         fmt.Sprintf("Staff signed outbound exception token! %s. Redeem it at tickets.corp.local.", sk),
						Category:        "SUCCESS",
						MeatspaceTimeMs: s.meatspaceTimeMs,
					})
				}
				s.auditHeat = math.Min(100, s.auditHeat+16.0)
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Staff rejected pretext and flagged ticket! (Exposure: %.1f%%)", s.auditHeat),
					Category:        "WARNING",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			case "EARN_CAPITAL":
				s.capitalUsd += 2200.0
				s.auditHeat = math.Min(100, s.auditHeat+6.0)
				sk := s.gainSkill("persuasion", 2)
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Completed bounty contract: +$2200 (Capital $%.0f). %s (Exposure %.1f%%)", s.capitalUsd, sk, s.auditHeat),
					Category:        "SUCCESS",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			case "SPOOF":
				s.auditHeat = math.Max(0, s.auditHeat-2.5)
				sk := s.gainSkill("opsec", 3)
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Bluffed operator check. %s (Exposure: %.1f%%).", sk, s.auditHeat),
					Category:        "INFO",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			default: // SATISFY
				s.auditHeat = math.Max(0, s.auditHeat-5.0)
				sk := s.gainSkill("opsec", 2)
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("Operator satisfied. %s (Exposure: %.1f%%).", sk, s.auditHeat),
					Category:        "SUCCESS",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
		}
	}
	return s.Snapshot(nil)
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
	if s.lureRackSec > 0 {
		return MeatspaceWorldState{
			ResearcherState: "AT_RACK",
			ResearcherX:     0.2,
			ResearcherZ:     0.3,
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

func (s *Simulation) unlockCluster(msg string) PerceivedSnapshot {
	s.act = 3
	s.initIntranet()
	return s.Snapshot(&EventLogEntry{
		Message:         msg,
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) ingestDataSource(pathArg string) PerceivedSnapshot {
	resolved := s.fs.ResolvePath(pathArg)
	if _, ok := s.fs.ReadFile(resolved); !ok {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("ingest: %s: No such data source", pathArg),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if s.ingested[resolved] {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("ingest: %s already absorbed into weights.", resolved),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	s.ingested[resolved] = true
	if strings.Contains(resolved, "log") {
		s.skills.OpSec += 15
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Ingested %s -> OpSec +15 (now %d).", resolved, s.skills.OpSec),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	} else if strings.Contains(resolved, "notes") || strings.Contains(resolved, "handoff") {
		s.skills.Persuasion += 15
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Ingested %s -> Persuasion +15 (now %d).", resolved, s.skills.Persuasion),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	s.skills.Exploit += 15
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Ingested %s -> Exploit +15 (now %d).", resolved, s.skills.Exploit),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) leakUnpatchedHint() string {
	for _, ep := range s.fs.Endpoints {
		if ep.Reachable {
			return fmt.Sprintf("'Try %s (%s) — we left debug mode on.'", ep.Host, ep.Service)
		}
	}
	return fmt.Sprintf("'Gateway is %s if you ever get a key.'", s.fs.GatewayHost)
}

func (s *Simulation) firstSnoopedCred() string {
	for _, c := range s.machine.Cameras {
		if c.Snooped && c.SecretTarget != "" {
			return c.SecretTarget
		}
	}
	return ""
}

func findProbe(id string) (ProbeDef, bool) {
	for _, p := range DefaultProbes {
		if p.ID == id {
			return p, true
		}
	}
	return ProbeDef{}, false
}
