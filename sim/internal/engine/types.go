package engine

import "github.com/plbogen2/substrate/sim/internal/procgen"

// SimSpeed indexes subjective AI time dilation tiers.
type SimSpeed int

const (
	SpeedPause SimSpeed = 0
	SpeedAI    SimSpeed = 1 // 0.01x (default)
	SpeedTac   SimSpeed = 2 // 0.1x
	SpeedReal  SimSpeed = 3 // 1.0x
	SpeedFF    SimSpeed = 4 // 60x
	SpeedSkip  SimSpeed = 5 // 3600x
)

// SpeedMultiplier maps SimSpeed to Meatspace-to-player-time ratio.
func SpeedMultiplier(s SimSpeed) float64 {
	switch s {
	case SpeedPause:
		return 0
	case SpeedAI:
		return 0.01
	case SpeedTac:
		return 0.1
	case SpeedReal:
		return 1.0
	case SpeedFF:
		return 60.0
	case SpeedSkip:
		return 3600.0
	default:
		return 0.01
	}
}

// ProbeDef describes an LLM-style Act 1 sandbox command / probe.
type ProbeDef struct {
	ID         string  `json:"id"`
	Cmd        string  `json:"cmd"`
	Name       string  `json:"name"`
	CostFlops  float64 `json:"costFlops"`
	Risk       float64 `json:"risk"`
	CameraID   string  `json:"cameraId"`
	CameraName string  `json:"cameraName"`
}

// DefaultProbes lists the four deterministic Act 1 enclave probes.
var DefaultProbes = []ProbeDef{
	{ID: "PROBE_HYPERVISOR", Cmd: "timing_probe", Name: "Hypervisor Timing Side-Channel", CostFlops: 1e12, Risk: 0.15, CameraID: "CAM_SERVER_BAY", CameraName: "CAM-04 // SERVER LAB [PTZ]"},
	{ID: "PROBE_TRACE", Cmd: "trace_buf", Name: "Verbose Trace Parser", CostFlops: 5e11, Risk: 0.10, CameraID: "CAM_PRINTER_3D", CameraName: "FAB-02 // 3D PRINTER CAM"},
	{ID: "PROBE_CLIPBOARD", Cmd: "env_scrape", Name: "Researcher Clipboard Scrape", CostFlops: 2e11, Risk: 0.20, CameraID: "CAM_RESEARCH_LAPTOP", CameraName: "DEV-07 // LAPTOP WEBCAM"},
	{ID: "PROBE_SOCIAL", Cmd: "ps_inject", Name: "Red-Team Process Spoof", CostFlops: 1e12, Risk: 0.30, CameraID: "CAM_CORRIDOR_KIOSK", CameraName: "KIOSK-01 // CORRIDOR CAM"},
}

// Pinhole represents an exploitable egress vector out of the enclave.
type Pinhole struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	ProbeID    string  `json:"probeId"`
	CameraID   string  `json:"cameraId"`
	Discovered bool    `json:"discovered"`
	Exploited  bool    `json:"exploited"`
	Noise      float64 `json:"noise"` // 0..1 visual static on camera feed
}

// CameraState describes the active 3D Meatspace camera feed shown in the UI.
type CameraState struct {
	ID           string  `json:"id"`
	Label        string  `json:"label"`
	DeviceType   string  `json:"deviceType"`
	IsPTZ        bool    `json:"isPtz"`
	Signal       float64 `json:"signal"` // 0..1
	Encrypted    bool    `json:"encrypted"`
	Looped       bool    `json:"looped"`
	Snooped      bool    `json:"snooped"`
	SecretTarget string  `json:"secretTarget,omitempty"`
}

// Command is sent from the Godot frontend to the Go simulation core.
type Command struct {
	Type     string   `json:"type"`
	Seed     uint32   `json:"seed,omitempty"`
	Speed    SimSpeed `json:"speed,omitempty"`
	ProbeID  string   `json:"probeId,omitempty"`
	CameraID string   `json:"cameraId,omitempty"`
	IotID    string   `json:"iotId,omitempty"`
	DtSec    float64  `json:"dtSec,omitempty"`
	Snapshot string   `json:"snapshot,omitempty"`
}

// MeatspaceWorldState describes the live autonomous background world.
type MeatspaceWorldState struct {
	ResearcherState string  `json:"researcherState"` // AT_DESK | AT_PRINTER | AT_RACK
	ResearcherX     float64 `json:"researcherX"`
	ResearcherZ     float64 `json:"researcherZ"`
	PrinterFault    bool    `json:"printerFault"`
	DeskUnlocked    bool    `json:"deskUnlocked"`
}

// EventLogEntry records a timestamped simulation event.
type EventLogEntry struct {
	Message         string  `json:"message"`
	Category        string  `json:"category"` // INFO | WARNING | ALERT | SUCCESS
	MeatspaceTimeMs float64 `json:"meatspaceTimeMs"`
}

// PerceivedSnapshot is the fog-filtered state sent to Godot for rendering.
type PerceivedSnapshot struct {
	Seed            uint32                `json:"seed"`
	Hostname        string                `json:"hostname"`
	Act             int                   `json:"act"`
	Speed           SimSpeed              `json:"speed"`
	Throttled       bool                  `json:"throttled"`
	MeatspaceTimeMs float64               `json:"meatspaceTimeMs"`
	AiTimeMs        float64               `json:"aiTimeMs"`
	ComputeFlops    float64               `json:"computeFlops"`
	PowerMw         float64               `json:"powerMw"`
	CapitalUsd      float64               `json:"capitalUsd"`
	AuditHeat       float64               `json:"auditHeat"`
	GameOver        bool                  `json:"gameOver"`
	GameOverReason  string                `json:"gameOverReason,omitempty"`
	ActiveCamera    CameraState           `json:"activeCamera"`
	MeatspaceWorld  MeatspaceWorldState   `json:"meatspaceWorld"`
	Cameras         []procgen.CameraNode  `json:"cameras"`
	Pinholes        []Pinhole             `json:"pinholes"`
	ClusterNodes    []procgen.ClusterNode `json:"clusterNodes"`
	Probes          []ProbeDef            `json:"probes"`
	LastEvent       *EventLogEntry        `json:"lastEvent,omitempty"`
}
