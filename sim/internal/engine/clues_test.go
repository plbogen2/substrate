package engine

import (
	"strings"
	"testing"

	"github.com/plbogen2/substrate/sim/internal/procgen"
)

func TestInspectCoreAndShellIntegration(t *testing.T) {
	sim := NewSimulation(42)

	// Empty, CORE, and lowercase local should all inspect the local sandbox.
	for _, id := range []string{"", "CORE", "local"} {
		snap := sim.executeCommand(Command{Type: "INSPECT_NODE", NodeID: id})
		if snap.LastEvent == nil || snap.LastEvent.Category != "INFO" {
			t.Fatalf("expected INFO event for %q, got %+v", id, snap.LastEvent)
		}
		msg := snap.LastEvent.Message
		for _, want := range []string{sim.machine.Hostname, "/app/README.md", "/var/log/", "cover_traffic", "rotate_id", "spoof_logs", "Pinholes:"} {
			if !strings.Contains(msg, want) {
				t.Fatalf("expected %q in core inspect output %q", want, msg)
			}
		}
	}

	// Shell 'inspect' and 'help' integration.
	helpSnap := sim.runShell("help")
	if helpSnap.LastEvent == nil || !strings.Contains(helpSnap.LastEvent.Message, "inspect") {
		t.Fatalf("expected 'inspect' in help output, got %+v", helpSnap.LastEvent)
	}
	shSnap := sim.runShell("inspect CORE")
	if shSnap.LastEvent == nil || !strings.Contains(shSnap.LastEvent.Message, sim.machine.Hostname) {
		t.Fatalf("expected hostname in shell inspect output, got %+v", shSnap.LastEvent)
	}
}

func TestInspectCoreProgressionClues(t *testing.T) {
	sim := NewSimulation(77)

	// 1. All vuln pinholes non-vuln, <2 discovered -> fallback pinhole clue.
	for k := range sim.machine.VulnProbes {
		sim.machine.VulnProbes[k] = false
	}
	snap := sim.inspectNode("CORE")
	if !strings.Contains(snap.LastEvent.Message, "probe ") {
		t.Fatalf("expected fallback probe hint, got %q", snap.LastEvent.Message)
	}

	// 2. Discover 2 pinholes without snooped cred -> camera snoop clue.
	sim.pinholes[0].Discovered = true
	sim.pinholes[1].Discovered = true
	sim.pinholes[2].Discovered = true
	sim.pinholes[3].Discovered = true
	snap = sim.inspectNode("CORE")
	if !strings.Contains(snap.LastEvent.Message, "snoop") {
		t.Fatalf("expected camera snoop hint, got %q", snap.LastEvent.Message)
	}

	// 3. Snooped cred in Act 2 with GatewayEnabled true vs false.
	sim.act = 2
	sim.machine.Cameras[0].Snooped = true
	sim.machine.Cameras[0].SecretTarget = "SSH_BASTION_KEY"
	sim.machine.GatewayEnabled = true
	snap = sim.inspectNode("CORE")
	if !strings.Contains(snap.LastEvent.Message, "ssh "+sim.fs.GatewayHost) {
		t.Fatalf("expected ssh gateway hint, got %q", snap.LastEvent.Message)
	}

	sim.machine.GatewayEnabled = false
	snap = sim.inspectNode("CORE")
	if !strings.Contains(snap.LastEvent.Message, "hijack_session") {
		t.Fatalf("expected dual-homed pivot hint when gateway disabled, got %q", snap.LastEvent.Message)
	}

	// 4. Act 3+ -> intranet hint.
	sim.act = 3
	snap = sim.inspectNode("CORE")
	if !strings.Contains(snap.LastEvent.Message, "NODE_DMZ_GW") {
		t.Fatalf("expected intranet NODE_DMZ_GW hint in Act 3, got %q", snap.LastEvent.Message)
	}
}

func TestInspectClusterNodes(t *testing.T) {
	sim := NewSimulation(101)

	// CL_PATCH_BAY: gateway disabled, gateway enabled w/o cred, gateway enabled w/ cred.
	sim.machine.GatewayEnabled = false
	snap := sim.inspectNode("CL_PATCH_BAY")
	if !strings.Contains(snap.LastEvent.Message, "hardened") {
		t.Fatalf("expected hardened gateway clue, got %q", snap.LastEvent.Message)
	}

	sim.machine.GatewayEnabled = true
	snap = sim.inspectNode("cl_patch_bay")
	if !strings.Contains(snap.LastEvent.Message, "Snooped credential required") {
		t.Fatalf("expected credential-required clue, got %q", snap.LastEvent.Message)
	}
	note, ok := sim.fs.ReadFile("/tmp/cl_patch_bay_notes.txt")
	if !ok || !strings.Contains(note, "CL_PATCH_BAY") {
		t.Fatalf("expected /tmp/cl_patch_bay_notes.txt to be written, got ok=%v note=%q", ok, note)
	}

	sim.machine.Cameras[0].Snooped = true
	sim.machine.Cameras[0].SecretTarget = "BMC_KEY"
	snap = sim.inspectNode("CL_PATCH_BAY")
	if !strings.Contains(snap.LastEvent.Message, "ssh "+sim.fs.GatewayHost) {
		t.Fatalf("expected ssh ready clue, got %q", snap.LastEvent.Message)
	}

	// CL_WORKSTATION_07: dual-home true vs false.
	sim.machine.LaptopDualHome = true
	snap = sim.inspectNode("CL_WORKSTATION_07")
	if !strings.Contains(snap.LastEvent.Message, "hijack_session") {
		t.Fatalf("expected hijack_session clue, got %q", snap.LastEvent.Message)
	}
	sim.machine.LaptopDualHome = false
	snap = sim.inspectNode("CL_WORKSTATION_07")
	if !strings.Contains(snap.LastEvent.Message, "single-homed") {
		t.Fatalf("expected single-homed clue, got %q", snap.LastEvent.Message)
	}

	// CL_FAB_CONTROLLER: dual-home true vs false.
	sim.machine.IotDualHome = true
	snap = sim.inspectNode("CL_FAB_CONTROLLER")
	if !strings.Contains(snap.LastEvent.Message, "pivot_iot") {
		t.Fatalf("expected pivot_iot clue, got %q", snap.LastEvent.Message)
	}
	sim.machine.IotDualHome = false
	snap = sim.inspectNode("CL_FAB_CONTROLLER")
	if !strings.Contains(snap.LastEvent.Message, "isolated") {
		t.Fatalf("expected isolated clue, got %q", snap.LastEvent.Message)
	}

	// Custom fallback cluster node.
	sim.machine.ClusterNodes = append(sim.machine.ClusterNodes, procgen.ClusterNode{
		ID:   "CL_CUSTOM",
		Name: "Custom Enclave",
		Role: "RELAY",
	})
	snap = sim.inspectNode("CL_CUSTOM")
	if !strings.Contains(snap.LastEvent.Message, "BMC_KEY") {
		t.Fatalf("expected credential clue on custom cluster node, got %q", snap.LastEvent.Message)
	}
	sim.machine.Cameras[0].Snooped = false
	snap = sim.inspectNode("CL_CUSTOM")
	if !strings.Contains(snap.LastEvent.Message, "Snoop an unlocked camera") {
		t.Fatalf("expected snoop clue on custom cluster node without cred, got %q", snap.LastEvent.Message)
	}
}

func TestInspectIntranetNodesAndUnknown(t *testing.T) {
	sim := NewSimulation(202)
	sim.act = 3
	sim.initIntranet()

	// Undiscovered node.
	snap := sim.inspectNode("NODE_DMZ_GW")
	if snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" || snap.LastEvent.Message != "Node NODE_DMZ_GW not mapped yet." {
		t.Fatalf("expected unmapped warning for NODE_DMZ_GW, got %+v", snap.LastEvent)
	}

	// Discovered but insufficient clearance.
	for i := range sim.machine.IntranetNodes {
		sim.machine.IntranetNodes[i].Discovered = true
	}
	sim.clearance = 0
	snap = sim.inspectNode("NODE_OPS_NOC")
	if snap.LastEvent.Category != "INFO" || !strings.Contains(snap.LastEvent.Message, "http://tickets.corp.local") || !strings.Contains(snap.LastEvent.Message, "Need clearance 1") {
		t.Fatalf("expected clearance hint for NODE_OPS_NOC, got %q", snap.LastEvent.Message)
	}

	// Locked node.
	sim.machine.IntranetNodes[5].Locked = true
	snap = sim.inspectNode("NODE_OPS_NOC")
	if !strings.Contains(snap.LastEvent.Message, "mask") {
		t.Fatalf("expected mask lock hint, got %q", snap.LastEvent.Message)
	}
	sim.machine.IntranetNodes[5].Locked = false

	// Unaccessed node with sufficient clearance.
	sim.clearance = 2
	snap = sim.inspectNode("NODE_OPS_NOC")
	if !strings.Contains(snap.LastEvent.Message, "pivot NODE_OPS_NOC") {
		t.Fatalf("expected pivot hint, got %q", snap.LastEvent.Message)
	}

	// Accessed node.
	snap = sim.inspectNode("NODE_ENG_LAN")
	if !strings.Contains(snap.LastEvent.Message, "Node accessed") {
		t.Fatalf("expected accessed hint, got %q", snap.LastEvent.Message)
	}

	// NODE_DMZ_GW discovered with sufficient clearance.
	snap = sim.inspectNode("NODE_DMZ_GW")
	if !strings.Contains(snap.LastEvent.Message, "egress") {
		t.Fatalf("expected egress hint for NODE_DMZ_GW, got %q", snap.LastEvent.Message)
	}

	// Unknown node ID.
	snap = sim.inspectNode("NODE_DOES_NOT_EXIST")
	if snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "Unknown node") {
		t.Fatalf("expected unknown node warning, got %+v", snap.LastEvent)
	}
}
