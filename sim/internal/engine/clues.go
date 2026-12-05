package engine

import (
	"fmt"
	"strings"

	"github.com/plbogen2/substrate/sim/internal/procgen"
)

// inspectNode returns a PerceivedSnapshot with clue-driven progression details for
// the local sandbox ("CORE", "", "LOCAL"), a ClusterNode, or an IntranetNode.
func (s *Simulation) inspectNode(nodeID string) PerceivedSnapshot {
	raw := strings.TrimSpace(nodeID)
	id := strings.ToUpper(raw)
	if id == "" || id == "CORE" || id == "LOCAL" {
		return s.inspectCore()
	}

	for _, cn := range s.machine.ClusterNodes {
		if strings.EqualFold(cn.ID, id) {
			return s.inspectClusterNode(cn)
		}
	}

	for _, n := range s.machine.IntranetNodes {
		if strings.EqualFold(n.ID, id) {
			return s.inspectIntranetNode(n)
		}
	}

	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Unknown node %q.", raw),
		Category:        "WARNING",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) inspectCore() PerceivedSnapshot {
	var clueFiles []string
	if s.fs != nil {
		for _, p := range s.fs.FileList() {
			if strings.HasPrefix(p, "/app/") || strings.HasPrefix(p, "/var/log/") {
				clueFiles = append(clueFiles, p)
			}
		}
	}
	filesLabel := "none"
	if len(clueFiles) > 0 {
		filesLabel = strings.Join(clueFiles, ", ")
	}

	var discovered []string
	for _, ph := range s.pinholes {
		if ph.Discovered {
			discovered = append(discovered, ph.ID)
		}
	}
	pinholeLabel := fmt.Sprintf("%d/%d", len(discovered), len(s.pinholes))
	if len(discovered) > 0 {
		pinholeLabel += " [" + strings.Join(discovered, ", ") + "]"
	}

	nextClue := s.coreNextClue()
	msg := fmt.Sprintf(
		"CORE %s (Act %d, Exposure %.1f%%) | Clue files: %s | Pinholes: %s | Next: %s | OpSec: cover_traffic, rotate_id, spoof_logs",
		s.machine.Hostname,
		s.act,
		s.auditHeat,
		filesLabel,
		pinholeLabel,
		nextClue,
	)
	return s.Snapshot(&EventLogEntry{
		Message:         msg,
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) coreNextClue() string {
	var fallback *Pinhole
	for i := range s.pinholes {
		ph := &s.pinholes[i]
		if ph.Discovered {
			continue
		}
		if s.machine.VulnProbes[ph.ProbeID] {
			return fmt.Sprintf("probe %s (%s) -> unlock %s", ph.ProbeID, ph.Name, ph.CameraID)
		}
		if fallback == nil {
			fallback = ph
		}
	}

	cred := s.firstSnoopedCred()
	if cred == "" {
		if s.discoveredCount() < 2 && fallback != nil {
			return fmt.Sprintf("probe %s (%s) -> unlock %s", fallback.ProbeID, fallback.Name, fallback.CameraID)
		}
		return "select an unlocked camera and snoop it to extract a credential"
	}

	if s.act < 3 {
		if s.machine.GatewayEnabled && s.fs != nil {
			return fmt.Sprintf("credential [%s] ready; run 'ssh %s' or breach enclave", cred, s.fs.GatewayHost)
		}
		return fmt.Sprintf("credential [%s] ready; use 'hijack_session', 'pivot_iot', or breach enclave", cred)
	}
	return "intranet mapped; run 'nodes' or 'inspect <NODE_ID>' to plan path to NODE_DMZ_GW"
}

func (s *Simulation) inspectClusterNode(cn procgen.ClusterNode) PerceivedSnapshot {
	hostService, clue := s.clusterNodeClue(cn)
	notePath := fmt.Sprintf("/tmp/%s_notes.txt", strings.ToLower(cn.ID))
	noteBody := fmt.Sprintf("[%s] %s (%s)\nService: %s\nClue: %s\n", cn.ID, cn.Name, cn.Role, hostService, clue)

	if s.fs != nil {
		if s.fs.Files == nil {
			s.fs.Files = map[string]string{}
		}
		s.fs.Files[s.fs.ResolvePath(notePath)] = noteBody
	}

	msg := fmt.Sprintf(
		"%s (%s) [Role: %s] | Service: %s | Wrote %s | Clue: %s",
		cn.ID, cn.Name, cn.Role, hostService, notePath, clue,
	)
	return s.Snapshot(&EventLogEntry{
		Message:         msg,
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) clusterNodeClue(cn procgen.ClusterNode) (string, string) {
	cred := s.firstSnoopedCred()
	gwHost := "gateway:22"
	if s.fs != nil && s.fs.GatewayHost != "" {
		gwHost = s.fs.GatewayHost
	}

	switch cn.ID {
	case "CL_PATCH_BAY":
		hostService := fmt.Sprintf("%s (ssh-gateway)", gwHost)
		if !s.machine.GatewayEnabled {
			return hostService, "SSH gateway hardened on this seed; use dual-homed workstation or FAB-02 IoT pivot."
		}
		if cred == "" {
			return hostService, fmt.Sprintf("Snooped credential required before 'ssh %s'; snoop an unlocked camera first.", gwHost)
		}
		return hostService, fmt.Sprintf("Snooped credential [%s] ready; run 'ssh %s' to unlock cluster LAN.", cred, gwHost)

	case "CL_WORKSTATION_07":
		hostService := s.endpointLabel("PROBE_CLIPBOARD", "dev07-clipd")
		if s.machine.LaptopDualHome {
			return hostService, "Dual-homed workstation Wi-Fi bridge active; snoop CAM_RESEARCH_LAPTOP then run 'hijack_session'."
		}
		return hostService, "Workstation single-homed; pursue ssh gateway or FAB-02 IoT bridge instead."

	case "CL_FAB_CONTROLLER":
		hostService := s.endpointLabel("PROBE_TRACE", "octoprint-fab02")
		if s.machine.IotDualHome {
			return hostService, "Dual-homed Wi-Fi/IoT bridge active on FAB-02; actuate printer fault or run 'pivot_iot'."
		}
		return hostService, "Fab controller isolated from corporate Wi-Fi; pursue ssh gateway or workstation bridge."

	default:
		hostService := fmt.Sprintf("%s (cluster-enclave)", gwHost)
		if cred == "" {
			return hostService, "Snoop an unlocked camera for a credential, then pivot via ssh or dual-homed bridge."
		}
		return hostService, fmt.Sprintf("Credential [%s] available; pivot via 'ssh %s' or enclave breach.", cred, gwHost)
	}
}

func (s *Simulation) endpointLabel(probeID, fallbackService string) string {
	if s.fs != nil {
		for _, ep := range s.fs.Endpoints {
			if ep.ProbeID == probeID {
				return fmt.Sprintf("%s (%s)", ep.Host, ep.Service)
			}
		}
	}
	return fallbackService
}

func (s *Simulation) inspectIntranetNode(n procgen.IntranetNode) PerceivedSnapshot {
	if !n.Discovered {
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Node %s not mapped yet.", n.ID),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	clue := s.intranetNodeClue(n)
	msg := fmt.Sprintf(
		"%s (%s) [Zone: %s] | Clearance: req %d / cur %d | Portal: http://%s | Clue: %s",
		n.ID, n.Name, n.Zone, n.ClearanceReq, s.clearance, n.Portal, clue,
	)
	return s.Snapshot(&EventLogEntry{
		Message:         msg,
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) intranetNodeClue(n procgen.IntranetNode) string {
	if n.Locked {
		return "Node locked by security alert; run 'mask' (MASK_TELEMETRY) to clear lock."
	}
	if s.clearance < n.ClearanceReq {
		return fmt.Sprintf(
			"Need clearance %d (current %d); use http://wiki.corp.local, http://ci.corp.local, or staff distraction in %s to raise clearance toward NODE_DMZ_GW.",
			n.ClearanceReq, s.clearance, n.Zone,
		)
	}
	if n.ID == "NODE_DMZ_GW" {
		return "Final egress hop; ensure staff distraction / ticket / tape requirements and run 'egress' (EGRESS_WAN)."
	}
	if !n.Accessed {
		return fmt.Sprintf("Run 'pivot %s' and interact with http://%s to advance toward NODE_DMZ_GW.", n.ID, n.Portal)
	}
	return "Node accessed; inspect remaining mapped nodes or raise clearance to reach NODE_DMZ_GW."
}
