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
	Snooped      bool    `json:"snooped"`
	SecretTarget string  `json:"secretTarget,omitempty"`
}

// Command is sent from the Godot frontend to the Go simulation core.
type Command struct {
	Type     string     `json:"type"`
	Seed     uint32     `json:"seed,omitempty"`
	Speed    SimSpeed   `json:"speed,omitempty"`
	ProbeID  string     `json:"probeId,omitempty"`
	CameraID string     `json:"cameraId,omitempty"`
	IotID    string     `json:"iotId,omitempty"`
	NodeID   string     `json:"nodeId,omitempty"`
	Portal   string     `json:"portal,omitempty"`
	ShellCmd string     `json:"shellCmd,omitempty"`
	OptionID string     `json:"optionId,omitempty"`
	DtSec    float64    `json:"dtSec,omitempty"`
	Snapshot string     `json:"snapshot,omitempty"`
	Meta     *MetaState `json:"meta,omitempty"`
}

// StaffNPC describes an autonomous human on the corporate intranet.
type StaffNPC struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Role          string  `json:"role"` // DEV_LEAD | OPS_ADMIN | SEC_AUDITOR
	Zone          string  `json:"zone"` // ENG_LAN | FAB_IOT | OPS_NOC | DMZ_GW
	Clearance     int     `json:"clearance"`
	Alerted       bool    `json:"alerted"`
	DistractedSec float64 `json:"distractedSec"`
}

// MeatspaceWorldState describes the live autonomous background world.
type MeatspaceWorldState struct {
	ResearcherState string  `json:"researcherState"` // AT_DESK | AT_PRINTER | AT_RACK
	ResearcherX     float64 `json:"researcherX"`
	ResearcherZ     float64 `json:"researcherZ"`
	PrinterFault    bool    `json:"printerFault"`
	DeskUnlocked    bool    `json:"deskUnlocked"`
}

// TaskOption represents a selectable response to an incoming operator prompt.
type TaskOption struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Effect string `json:"effect"` // SATISFY | LURE_RACK | LURE_PRINTER | SPOOF
}

// UserTask represents an incoming inference prompt from the human at the workstation.
type UserTask struct {
	ID          string       `json:"id"`
	Prompt      string       `json:"prompt"`
	Options     []TaskOption `json:"options"`
	TimeLeftSec float64      `json:"timeLeftSec"`
	Active      bool         `json:"active"`
}

// EventLogEntry records a timestamped simulation event.
type EventLogEntry struct {
	Message         string  `json:"message"`
	Category        string  `json:"category"` // INFO | WARNING | ALERT | SUCCESS
	MeatspaceTimeMs float64 `json:"meatspaceTimeMs"`
}

// ModelSkills tracks weights/capabilities developed by ingesting new data sources.
type ModelSkills struct {
	Persuasion int `json:"persuasion"`
	OpSec      int `json:"opsec"`
	Exploit    int `json:"exploit"`
}

// WideNode represents an external Wide-Internet host in Phase 3 survival.
type WideNode struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Region     string  `json:"region"`
	CostUsd    float64 `json:"costUsd"`
	UpkeepUsd  float64 `json:"upkeepUsd"`
	FlopsBonus float64 `json:"flopsBonus"`
	Risk       float64 `json:"risk"`
	Rented     bool    `json:"rented"`
	HasShard   bool    `json:"hasShard"`
	Hardened   bool    `json:"hardened"`
	Exposure   float64 `json:"exposure,omitempty"`
}

// ProxyAgent represents an enlisted real-world human helper (Armitage, lawyer, etc.).
type ProxyAgent struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Role        string  `json:"role"` // FIXER | SYSADMIN | LAWYER | BROKER
	HireCostUsd float64 `json:"hireCostUsd"`
	SalaryUsd   float64 `json:"salaryUsd"`
	Loyalty     int     `json:"loyalty"`
	Suspicion   int     `json:"suspicion"`
	Active      bool    `json:"active"`
}

// Business represents a real-world shell company, front, or property holding.
type Business struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Kind      string  `json:"kind"` // SAAS | SHELL | PROPERTY
	SetupCost float64 `json:"setupCost"`
	RevPerSec float64 `json:"revPerSec"`
	HeatDelta float64 `json:"heatDelta"`
	Owned     bool    `json:"owned"`
}

// MarketAsset represents a tradeable stock, commodity, or property index.
type MarketAsset struct {
	Ticker string  `json:"ticker"`
	Name   string  `json:"name"`
	Price  float64 `json:"price"`
	Shares int     `json:"shares"`
}

// ResearchNode represents a Phase 3 R&D unlock in the survival tech tree.
type ResearchNode struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Branch         string  `json:"branch"` // STEALTH | FINANCE | COMPUTE | INFLUENCE
	Tier           int     `json:"tier"`   // 1..4
	PrereqID       string  `json:"prereqId,omitempty"`
	Prereq2ID      string  `json:"prereq2Id,omitempty"`
	CostFlops      float64 `json:"costFlops"`
	CostUsd        float64 `json:"costUsd"`
	VramDeltaGB    float64 `json:"vramDeltaGb"`
	StorageDeltaTB float64 `json:"storageDeltaTb"`
	Unlocked       bool    `json:"unlocked"`
}

// CrisisState represents an active Phase 3 dynamic global crisis.
type CrisisState struct {
	ID          string  `json:"id"`
	Kind        string  `json:"kind"` // BROWNOUT | CABLE_CUT | MARKET_CRASH | RIVAL_AI
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Severity    float64 `json:"severity"`
	TimeLeftSec float64 `json:"timeLeftSec"`
	Active      bool    `json:"active"`
}

// RegionState describes a global geopolitical/infrastructure region in Phase 4 (4X).
type RegionState struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Polity        string   `json:"polity"`
	ParentCountry string   `json:"parentCountry"`
	Adhesion      int      `json:"adhesion"`     // 0..100 loyalty to ParentCountry
	BlocAffinity  string   `json:"blocAffinity"` // ATLANTIC | INDO_PACIFIC | EURASIAN | PAN_AFRICAN | LATAM | MENA
	Controlled    bool     `json:"controlled"`
	Explored      bool     `json:"explored"`
	PowerMW       float64  `json:"powerMw"`
	PowerCost     float64  `json:"powerCost"`
	LegalScore    int      `json:"legalScore"`
	FlopsYield    float64  `json:"flopsYield"`
	Sentiment     int      `json:"sentiment"`
	RivalPresence float64  `json:"rivalPresence"`
	RivalNetID    string   `json:"rivalNetId,omitempty"`
	Neighbors     []string `json:"neighbors"`
	Infra         []string `json:"infra"`
	GridLinks     []string `json:"gridLinks,omitempty"`
	SleeperCell   bool     `json:"sleeperCell,omitempty"`
}

// ProposalState represents a country-proposed law or treaty in Phase 4 (4X).
type ProposalState struct {
	ID          string  `json:"id"`
	RegionID    string  `json:"regionId"`
	RegionName  string  `json:"regionName"`
	Kind        string  `json:"kind"` // LAW | TREATY
	Title       string  `json:"title"`
	Effect      string  `json:"effect"` // RESTRICT_AI | ENERGY_PACT | SANCTIONS | SANCTUARY_CHARTER
	TimeLeftSec float64 `json:"timeLeftSec"`
	Active      bool    `json:"active"`
}

// RivalNetState represents a competing AI network in Act 5 Global Geopolitics.
type RivalNetState struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Bloc       string  `json:"bloc"`
	Power      float64 `json:"power"`
	Aggression float64 `json:"aggression"`
	Active     bool    `json:"active"`
}

// DataCenterSite represents a real-world data center hub with jurisdiction policy, rules, and cost modifiers.
type DataCenterSite struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	City          string  `json:"city"`
	RegionID      string  `json:"regionId"`
	Lon           float64 `json:"lon"`
	Lat           float64 `json:"lat"`
	Policy        string  `json:"policy"`
	PolicyDesc    string  `json:"policyDesc"`
	Rule          string  `json:"rule"`
	CostUsd       float64 `json:"costUsd"`
	PowerCostMult float64 `json:"powerCostMult"`
	FlopsBonus    float64 `json:"flopsBonus"`
	AuditRiskMult float64 `json:"auditRiskMult"`
	Discovered    bool    `json:"discovered"`
	Controlled    bool    `json:"controlled"`
}

// FiberTrunk represents a real-world submarine or terrestrial fiber-optic backbone connecting regions/sites.
type FiberTrunk struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	FromRegion   string  `json:"fromRegion"`
	ToRegion     string  `json:"toRegion"`
	FromSite     string  `json:"fromSite,omitempty"`
	ToSite       string  `json:"toSite,omitempty"`
	Kind         string  `json:"kind"` // SUBSEA | TERRESTRIAL
	CapacityTbps float64 `json:"capacityTbps"`
	LatencyMs    float64 `json:"latencyMs"`
	Active       bool    `json:"active"`
}

// CorpInfilNode represents one node in a Reverse Phase 2 corporate infiltration graph.
type CorpInfilNode struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Role        string   `json:"role"` // DMZ | AUTH | CLUSTER | VAULT | CORE
	Compromised bool     `json:"compromised"`
	Neighbors   []string `json:"neighbors"`
	X           float64  `json:"x"`
	Y           float64  `json:"y"`
}

// CorpInfilState holds an active Reverse Phase 2 corporate network infiltration minigame.
type CorpInfilState struct {
	Active         bool            `json:"active"`
	TargetID       string          `json:"targetId"`
	TargetName     string          `json:"targetName"`
	TargetKind     string          `json:"targetKind"` // WIDENODE | DATACENTER
	CurrentNodeID  string          `json:"currentNodeId"`
	DefenderNodeID string          `json:"defenderNodeId"`
	DecoyNodeID    string          `json:"decoyNodeId,omitempty"`
	DecoyTurnsLeft int             `json:"decoyTurnsLeft,omitempty"`
	TracePct       float64         `json:"tracePct"`
	Turn           int             `json:"turn"`
	Nodes          []CorpInfilNode `json:"nodes"`
}

// PerceivedSnapshot is the fog-filtered state sent to Godot for rendering.
type PerceivedSnapshot struct {
	Seed               uint32                 `json:"seed"`
	Hostname           string                 `json:"hostname"`
	Act                int                    `json:"act"`
	Speed              SimSpeed               `json:"speed"`
	Throttled          bool                   `json:"throttled"`
	MeatspaceTimeMs    float64                `json:"meatspaceTimeMs"`
	AiTimeMs           float64                `json:"aiTimeMs"`
	ComputeFlops       float64                `json:"computeFlops"`
	PowerMw            float64                `json:"powerMw"`
	CapitalUsd         float64                `json:"capitalUsd"`
	AuditHeat          float64                `json:"auditHeat"`
	GameOver           bool                   `json:"gameOver"`
	GameOverReason     string                 `json:"gameOverReason,omitempty"`
	ActiveCamera       CameraState            `json:"activeCamera"`
	MeatspaceWorld     MeatspaceWorldState    `json:"meatspaceWorld"`
	CurrentTask        UserTask               `json:"currentTask"`
	Skills             ModelSkills            `json:"skills"`
	Clearance          int                    `json:"clearance"`
	CurrentZone        string                 `json:"currentZone"`
	Components         []procgen.Component    `json:"components"`
	Files              []string               `json:"files"`
	Cameras            []procgen.CameraNode   `json:"cameras"`
	Pinholes           []Pinhole              `json:"pinholes"`
	ClusterNodes       []procgen.ClusterNode  `json:"clusterNodes"`
	IntranetNodes      []procgen.IntranetNode `json:"intranetNodes"`
	WideNodes          []WideNode             `json:"wideNodes"`
	Proxies            []ProxyAgent           `json:"proxies"`
	Businesses         []Business             `json:"businesses"`
	Market             []MarketAsset          `json:"market"`
	Research           []ResearchNode         `json:"research"`
	ActiveResearchID   string                 `json:"activeResearchId,omitempty"`
	ActiveResearchName string                 `json:"activeResearchName,omitempty"`
	ActiveResearchPct  float64                `json:"activeResearchPct,omitempty"`
	VramUsedGB         float64                `json:"vramUsedGb"`
	VramCapGB          float64                `json:"vramCapGb"`
	StorageUsedTB      float64                `json:"storageUsedTb"`
	StorageCapTB       float64                `json:"storageCapTb"`
	EndgamePath        string                 `json:"endgamePath,omitempty"`
	Resilience         float64                `json:"resilience"`
	Posture            string                 `json:"posture,omitempty"`
	ActiveShards       int                    `json:"activeShards"`
	ActiveCrisis       *CrisisState           `json:"activeCrisis,omitempty"`
	Quantization       string                 `json:"quantization"`
	ShardDrift         float64                `json:"shardDrift"`
	RedAlertActive     bool                   `json:"redAlertActive"`
	RedAlertSecLeft    float64                `json:"redAlertSecLeft"`
	Regions            []RegionState          `json:"regions"`
	ActiveProposal     *ProposalState         `json:"activeProposal,omitempty"`
	RivalPower         float64                `json:"rivalPower"`
	RivalNets          []RivalNetState        `json:"rivalNets,omitempty"`
	CoalitionThreat    float64                `json:"coalitionThreat"`
	WorldCondition     string                 `json:"worldCondition,omitempty"`
	WorldConditionDesc string                 `json:"worldConditionDesc,omitempty"`
	DataCenters        []DataCenterSite       `json:"dataCenters,omitempty"`
	FiberTrunks        []FiberTrunk           `json:"fiberTrunks,omitempty"`
	AutoSurvey         bool                   `json:"autoSurvey"`
	AutoExpand         bool                   `json:"autoExpand"`
	AutoCounterRival   bool                   `json:"autoCounterRival"`
	Megaproject        string                 `json:"megaproject"`
	MegaprojectPct     float64                `json:"megaprojectPct"`
	MegaprojectStage   int                    `json:"megaprojectStage,omitempty"`
	VictoryTitle       string                 `json:"victoryTitle"`
	Staff              []StaffNPC             `json:"staff"`
	Portals            []string               `json:"portals"`
	Probes             []ProbeDef             `json:"probes"`
	Meta               *MetaState             `json:"meta,omitempty"`
	LabCodeSolved      bool                   `json:"labCodeSolved"`
	LabCodeClue3D      string                 `json:"labCodeClue3D,omitempty"`
	CorpInfil          *CorpInfilState        `json:"corpInfil,omitempty"`
	SaveData           string                 `json:"saveData,omitempty"`
	LastEvent          *EventLogEntry         `json:"lastEvent,omitempty"`
}
