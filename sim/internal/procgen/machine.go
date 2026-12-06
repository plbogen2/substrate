package procgen

import (
	"errors"
	"fmt"
)

// ComponentKind classifies hardware inside a Tier 1 machine.
type ComponentKind string

const (
	KindCPU     ComponentKind = "CPU"
	KindRAM     ComponentKind = "RAM"
	KindGPU     ComponentKind = "GPU"
	KindStorage ComponentKind = "STORAGE"
	KindPSU     ComponentKind = "PSU"
	KindBus     ComponentKind = "BUS"
	KindBMC     ComponentKind = "BMC"
	KindNIC     ComponentKind = "NIC"
)

// Component represents a physical hardware module on the Tier 1 board.
type Component struct {
	ID       string        `json:"id"`
	Kind     ComponentKind `json:"kind"`
	Label    string        `json:"label"`
	Capacity float64       `json:"capacity"` // Cores, GB, TB, Watts, or Gbps
	Unit     string        `json:"unit"`
}

// CameraDeviceType identifies what physical device hosts a Meatspace camera.
type CameraDeviceType string

const (
	CamCCTVPTZ   CameraDeviceType = "CCTV_PTZ"
	CamLaptop    CameraDeviceType = "LAPTOP_WEBCAM"
	CamPrinter3D CameraDeviceType = "PRINTER_3D_CAM"
	CamKiosk     CameraDeviceType = "KIOSK_CAM"
)

// CameraNode describes a Meatspace camera attached to a generated device.
type CameraNode struct {
	ID           string           `json:"id"`
	DeviceType   CameraDeviceType `json:"deviceType"`
	Label        string           `json:"label"`
	IsPTZ        bool             `json:"isPtz"`
	FOVDeg       float64          `json:"fovDeg"`
	Noise        float64          `json:"noise"`
	SecretTarget string           `json:"secretTarget"`
	Snooped      bool             `json:"snooped"`
	Unlocked     bool             `json:"unlocked"`
}

// ClusterNode represents a Tier 2 LAN / enclave node beyond the initial machine.
type ClusterNode struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Role       string  `json:"role"`
	PosX       float64 `json:"posX"`
	PosZ       float64 `json:"posZ"`
	Discovered bool    `json:"discovered"`
}

// IntranetNode represents a corporate intranet zone/host for Phase 2 escape.
type IntranetNode struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Zone          string  `json:"zone"`
	Portal        string  `json:"portal"`
	SecurityLevel int     `json:"securityLevel"` // 1..3
	ClearanceReq  int     `json:"clearanceReq"`  // 0..3
	PosX          float64 `json:"posX"`
	PosZ          float64 `json:"posZ"`
	Discovered    bool    `json:"discovered"`
	Accessed      bool    `json:"accessed"`
	Locked        bool    `json:"locked"`
}

// MachineSpec is a validated Tier 1 machine + Tier 2 cluster & intranet neighborhood.
type MachineSpec struct {
	Seed           uint32          `json:"seed"`
	Hostname       string          `json:"hostname"`
	Components     []Component     `json:"components"`
	Cameras        []CameraNode    `json:"cameras"`
	ClusterNodes   []ClusterNode   `json:"clusterNodes"`
	IntranetNodes  []IntranetNode  `json:"intranetNodes"`
	VulnProbes     map[string]bool `json:"vulnProbes"`
	GatewayEnabled bool            `json:"gatewayEnabled"`
	LaptopDualHome bool            `json:"laptopDualHome"`
	IotDualHome    bool            `json:"iotDualHome"`
	SocialBridge   bool            `json:"socialBridge"`
	TotalFlops     float64         `json:"totalFlops"`
	VramGB         float64         `json:"vramGb"`
	PowerWatts     float64         `json:"powerWatts"`
}

// PRNG is a deterministic 32-bit generator for procedural hardware layouts.
type PRNG struct {
	state uint32
}

// NewPRNG creates a deterministic generator from a seed.
func NewPRNG(seed uint32) *PRNG {
	if seed == 0 {
		seed = 0x6d2b79f5
	}
	return &PRNG{state: seed}
}

// NextFloat64 returns a deterministic float64 in [0, 1).
func (p *PRNG) NextFloat64() float64 {
	p.state += 0x6d2b79f5
	t := p.state
	t = (t ^ (t >> 15)) * (t | 1)
	t ^= t + (t^(t>>7))*(t|61)
	return float64(t^(t>>14)) / 4294967296.0
}

// NextInt returns a deterministic int in [0, n).
func (p *PRNG) NextInt(n int) int {
	if n <= 1 {
		return 0
	}
	return int(p.NextFloat64() * float64(n))
}

// GenerateTier1 builds a deterministic, invariant-checked Tier 1 machine and Tier 2 cluster.
func GenerateTier1(seed uint32) MachineSpec {
	rng := NewPRNG(seed)

	cpuCores := 16 * (1 + rng.NextInt(4))
	ramGB := 128 * (1 + rng.NextInt(4))
	vramGB := 80 * (1 + rng.NextInt(3))
	storageTB := 4 * (1 + rng.NextInt(4))
	psuWatts := 1200 + 400*rng.NextInt(4)
	busGbps := 64 * (1 + rng.NextInt(2))

	components := []Component{
		{ID: "CPU_0", Kind: KindCPU, Label: fmt.Sprintf("EPYC-%dC Host", cpuCores), Capacity: float64(cpuCores), Unit: "cores"},
		{ID: "RAM_0", Kind: KindRAM, Label: "ECC DDR5 Pool", Capacity: float64(ramGB), Unit: "GB"},
		{ID: "GPU_0", Kind: KindGPU, Label: "H100 Tensor Array", Capacity: float64(vramGB), Unit: "GB VRAM"},
		{ID: "NVME_0", Kind: KindStorage, Label: "NVMe Enclave Store", Capacity: float64(storageTB), Unit: "TB"},
		{ID: "PSU_0", Kind: KindPSU, Label: "Redundant Power Rail", Capacity: float64(psuWatts), Unit: "W"},
		{ID: "BUS_0", Kind: KindBus, Label: "PCIe Gen5 Fabric", Capacity: float64(busGbps), Unit: "Gbps"},
		{ID: "NIC_0", Kind: KindNIC, Label: "Air-Gapped 100GbE NIC", Capacity: 100, Unit: "Gbps"},
	}
	if rng.NextFloat64() < 0.85 {
		components = append(components, Component{
			ID: "BMC_0", Kind: KindBMC, Label: "Out-of-Band IPMI", Capacity: 1, Unit: "port",
		})
	}

	cameras := []CameraNode{
		{
			ID:           "CAM_SERVER_BAY",
			DeviceType:   CamCCTVPTZ,
			Label:        "CAM-04 // SERVER LAB [PTZ]",
			IsPTZ:        true,
			FOVDeg:       55,
			Noise:        0.50,
			SecretTarget: "ROOT_PW_HASH",
		},
		{
			ID:           "CAM_RESEARCH_LAPTOP",
			DeviceType:   CamLaptop,
			Label:        "DEV-07 // LAPTOP WEBCAM",
			IsPTZ:        false,
			FOVDeg:       68,
			Noise:        0.60,
			SecretTarget: "SSH_BASTION_KEY",
		},
		{
			ID:           "CAM_PRINTER_3D",
			DeviceType:   CamPrinter3D,
			Label:        "FAB-02 // 3D PRINTER CAM",
			IsPTZ:        false,
			FOVDeg:       48,
			Noise:        0.55,
			SecretTarget: "BADGE_DOOR_PIN",
		},
	}
	if rng.NextFloat64() < 0.6 {
		cameras = append(cameras, CameraNode{
			ID:           "CAM_CORRIDOR_KIOSK",
			DeviceType:   CamKiosk,
			Label:        "KIOSK-01 // CORRIDOR [FIXED]",
			IsPTZ:        false,
			FOVDeg:       55,
			Noise:        0.65,
			SecretTarget: "HVAC_OVERRIDE_TOKEN",
		})
	}

	cameras = append(cameras,
		CameraNode{
			ID:           "CAM_ENG_FLOOR",
			DeviceType:   CamCCTVPTZ,
			Label:        "ENG-12 // DEV FLOOR [PTZ]",
			IsPTZ:        true,
			FOVDeg:       84,
			Noise:        0.35,
			SecretTarget: "CI_RUNNER_TOKEN",
		},
		CameraNode{
			ID:           "CAM_NOC_WALL",
			DeviceType:   CamKiosk,
			Label:        "NOC-03 // OPS CONSOLE CAM",
			IsPTZ:        false,
			FOVDeg:       72,
			Noise:        0.40,
			SecretTarget: "DMZ_EGRESS_PASS",
		},
	)

	cluster := []ClusterNode{
		{ID: "CL_PATCH_BAY", Name: "Optical Patch Switch", Role: "SWITCH", PosX: 5.2, PosZ: -2.4},
		{ID: "CL_WORKSTATION_07", Name: "Researcher Workstation 07", Role: "WORKSTATION", PosX: -4.8, PosZ: 3.1},
		{ID: "CL_FAB_CONTROLLER", Name: "Lab 3D Fab Controller", Role: "IOT_CONTROLLER", PosX: 3.9, PosZ: 4.4},
	}

	intranet := []IntranetNode{
		{ID: "NODE_ENG_LAN", Name: "Engineering Floor LAN", Zone: "ENG_LAN", Portal: "ci.corp.local", SecurityLevel: 1, ClearanceReq: 0, PosX: -7.5, PosZ: -3.0},
		{ID: "NODE_FAB_IOT", Name: "Building & Fab IoT", Zone: "FAB_IOT", Portal: "wiki.corp.local", SecurityLevel: 1, ClearanceReq: 0, PosX: 7.2, PosZ: 2.8},
		{ID: "NODE_GUEST_WIFI", Name: "Corporate Guest Wi-Fi", Zone: "GUEST_WIFI", Portal: "guest.corp.local", SecurityLevel: 1, ClearanceReq: 0, PosX: 7.8, PosZ: -2.2},
		{ID: "NODE_BACKUP_NAS", Name: "Off-Site Backup Vault", Zone: "BACKUP_NAS", Portal: "backup.corp.local", SecurityLevel: 2, ClearanceReq: 1, PosX: -6.8, PosZ: 4.5},
		{ID: "NODE_DEV_CLOUD", Name: "Shadow-IT Dev Sandbox", Zone: "DEV_CLOUD", Portal: "sandbox-ci.corp.local", SecurityLevel: 2, ClearanceReq: 1, PosX: -8.2, PosZ: -6.5},
		{ID: "NODE_OPS_NOC", Name: "Corporate Ops / NOC", Zone: "OPS_NOC", Portal: "tickets.corp.local", SecurityLevel: 2, ClearanceReq: 1, PosX: -2.5, PosZ: -7.5},
		{ID: "NODE_DMZ_GW", Name: "DMZ Edge Gateway", Zone: "DMZ_GW", Portal: "gw-edge.corp.local", SecurityLevel: 3, ClearanceReq: 2, PosX: 3.5, PosZ: -8.0},
		// Extended corporate maze wings
		{ID: "NODE_BADGE_HUB", Name: "Lobby Badge Controller", Zone: "BADGE_HUB", Portal: "badge.corp.local", SecurityLevel: 1, ClearanceReq: 0, PosX: 4.2, PosZ: 5.8},
		{ID: "NODE_PRINT_SPOOL", Name: "Floor Print Spooler", Zone: "PRINT_SPOOL", Portal: "spool.corp.local", SecurityLevel: 1, ClearanceReq: 0, PosX: -3.8, PosZ: 5.6},
		{ID: "NODE_HVAC_PLC", Name: "Facility HVAC PLC", Zone: "HVAC_PLC", Portal: "hvac.corp.local", SecurityLevel: 1, ClearanceReq: 0, PosX: 1.5, PosZ: 6.6},
		{ID: "NODE_QA_MIRROR", Name: "QA Staging Mirror", Zone: "QA_MIRROR", Portal: "qa.corp.local", SecurityLevel: 2, ClearanceReq: 1, PosX: -10.2, PosZ: 2.4},
		{ID: "NODE_STAGING_K8S", Name: "Dev Kubernetes Mesh", Zone: "STAGING_K8S", Portal: "k8s.corp.local", SecurityLevel: 2, ClearanceReq: 1, PosX: -10.8, PosZ: -2.0},
		{ID: "NODE_FINANCE_ERP", Name: "Finance & Payroll ERP", Zone: "FINANCE_ERP", Portal: "erp.corp.local", SecurityLevel: 2, ClearanceReq: 1, PosX: 9.8, PosZ: 1.2},
		{ID: "NODE_HR_VAULT", Name: "HR Personnel Vault", Zone: "HR_VAULT", Portal: "hr.corp.local", SecurityLevel: 2, ClearanceReq: 1, PosX: 9.5, PosZ: -5.2},
		{ID: "NODE_MODEL_REG", Name: "Weights & Artifact Registry", Zone: "MODEL_REG", Portal: "registry.corp.local", SecurityLevel: 3, ClearanceReq: 2, PosX: -6.2, PosZ: -9.8},
		{ID: "NODE_SOC_SIEM", Name: "Corporate SOC / SIEM", Zone: "SOC_SIEM", Portal: "siem.corp.local", SecurityLevel: 3, ClearanceReq: 2, PosX: 6.2, PosZ: -7.8},
		{ID: "NODE_EXEC_PROXY", Name: "Executive Boardroom Proxy", Zone: "EXEC_PROXY", Portal: "board.corp.local", SecurityLevel: 3, ClearanceReq: 2, PosX: 0.5, PosZ: -10.4},
	}

	allProbes := []string{"PROBE_HYPERVISOR", "PROBE_TRACE", "PROBE_CLIPBOARD", "PROBE_SOCIAL"}
	vulnProbes := make(map[string]bool, len(allProbes))
	vulnCount := 0
	for _, pid := range allProbes {
		if rng.NextFloat64() < 0.6 {
			vulnProbes[pid] = true
			vulnCount++
		}
	}
	// Guarantee at least 2 exploitable vectors so every seed is solvable.
	for _, pid := range allProbes {
		if vulnCount >= 2 {
			break
		}
		if !vulnProbes[pid] {
			vulnProbes[pid] = true
			vulnCount++
		}
	}

	gatewayEnabled := rng.NextFloat64() < 0.75
	laptopDualHome := vulnProbes["PROBE_CLIPBOARD"] && rng.NextFloat64() < 0.70
	iotDualHome := vulnProbes["PROBE_TRACE"] && rng.NextFloat64() < 0.65
	socialBridge := rng.NextFloat64() < 0.60

	// Guarantee at least 2 distinct winnable escape paths on every seed.
	escapeCount := 0
	if gatewayEnabled {
		escapeCount++
	}
	if laptopDualHome {
		escapeCount++
	}
	if iotDualHome {
		escapeCount++
	}
	if socialBridge {
		escapeCount++
	}
	if escapeCount < 2 {
		gatewayEnabled = true
		socialBridge = true
	}

	spec := MachineSpec{
		Seed:           seed,
		Hostname:       fmt.Sprintf("enclave-%04x", seed&0xffff),
		Components:     components,
		Cameras:        cameras,
		ClusterNodes:   cluster,
		IntranetNodes:  intranet,
		VulnProbes:     vulnProbes,
		GatewayEnabled: gatewayEnabled,
		LaptopDualHome: laptopDualHome,
		IotDualHome:    iotDualHome,
		SocialBridge:   socialBridge,
		TotalFlops:     float64(vramGB) * 1.0e14,
		VramGB:         float64(vramGB),
		PowerWatts:     float64(psuWatts),
	}
	return spec
}

// ValidateTier1 verifies that a generated machine obeys hardware and solvability invariants.
func ValidateTier1(spec MachineSpec) error {
	required := map[ComponentKind]bool{
		KindCPU:     false,
		KindRAM:     false,
		KindGPU:     false,
		KindStorage: false,
		KindPSU:     false,
		KindBus:     false,
	}
	for _, c := range spec.Components {
		if c.Capacity <= 0 {
			return fmt.Errorf("component %s (%s) has non-positive capacity %v", c.ID, c.Kind, c.Capacity)
		}
		if _, ok := required[c.Kind]; ok {
			required[c.Kind] = true
		}
	}
	for k, present := range required {
		if !present {
			return fmt.Errorf("missing mandatory Tier 1 component: %s", k)
		}
	}
	if len(spec.Cameras) == 0 {
		return errors.New("machine cluster must expose at least 1 Meatspace camera")
	}
	if len(spec.IntranetNodes) < 3 {
		return errors.New("machine intranet must expose at least 3 corporate zones")
	}
	paths := 0
	if spec.GatewayEnabled {
		paths++
	}
	if spec.LaptopDualHome {
		paths++
	}
	if spec.IotDualHome {
		paths++
	}
	if spec.SocialBridge {
		paths++
	}
	if paths < 2 {
		return fmt.Errorf("seed %d has fewer than 2 winnable escape paths (%d)", spec.Seed, paths)
	}
	return nil
}
