package playtest

import (
	"reflect"
	"testing"

	"github.com/plbogen2/substrate/sim/internal/engine"
)

func TestReplaySeed1ReachesAct6(t *testing.T) {
	cmds, res := SolveFullCommands(1)
	if !res.Solved {
		t.Fatalf("SolveFullCommands(1) did not solve (steps=%d): %s", res.OptimalSteps, res.FailureReason)
	}
	if len(cmds) == 0 {
		t.Fatalf("SolveFullCommands(1) returned empty command list")
	}

	sim := engine.NewSimulation(1)
	var snap engine.PerceivedSnapshot
	for _, cmd := range cmds {
		snap = sim.Execute(cmd)
	}
	if snap.GameOver {
		t.Fatalf("replayed seed 1 ended in GameOver at act %d", snap.Act)
	}
	if snap.Act < 6 {
		t.Fatalf("replayed seed 1 reached act %d, want >= 6", snap.Act)
	}
}

func TestTraceToCommandsAllLabels(t *testing.T) {
	trace := []string{
		"ANSWER:OPT_1",
		"SCRUB_LOGS",
		"DIVERT_HEAT",
		"PROBE:P_CAM",
		"LOOP_CAMERA",
		"SNOOP_CAMERA",
		"BREACH_ENCLAVE",
		"INGEST:/app/notes.txt",
		"EGRESS_WAN",
		"PORTAL:backup.corp.local",
		"PIVOT:OPS_NOC",
		"SELECT_CAMERA:CAM_1",
		"SNOOP:CAM_2",
		"ACTUATE_IOT",
		"MASK_TELEMETRY",
		"STEP_10S",
		"STEP_120S",
		"RESOLVE_CRISIS:MITIGATE",
		"SYNC_SHARDS",
		"HARDEN:WN_1",
		"FORK:WN_2",
		"RENT:WN_3",
		"ENLIST:PROXY_1",
		"RESEARCH:RES_1",
		"SETUP_BUSINESS:BIZ_1",
		"BIZ:BIZ_2",
		"EARN_CAPITAL:infer",
		"EARN:arb",
		"INTERVENE:SUPPORT_LEGAL",
		"ESPIONAGE:REG_EU:FRAME_RIVAL",
		"COUNTER_RIVAL:REG_AS",
		"LAUNCH_MEGAPROJECT:PAX_MACHINA",
		"EXPLORE:REG_NA",
		"BUILD_INFRA:REG_NA:SMR_PLANT",
		"EXPAND:REG_NA:TREATY",
		"STEP_BADS",
		"EXPAND:NO_COLON",
		"UNKNOWN_LABEL",
	}

	want := []engine.Command{
		{Type: "ANSWER_TASK", OptionID: "OPT_1"},
		{Type: "SCRUB_LOGS"},
		{Type: "DIVERT_HEAT"},
		{Type: "EXECUTE_PROBE", ProbeID: "P_CAM"},
		{Type: "LOOP_CAMERA"},
		{Type: "SNOOP_CAMERA"},
		{Type: "BREACH_ENCLAVE"},
		{Type: "RUN_SHELL", ShellCmd: "ingest /app/notes.txt"},
		{Type: "EGRESS_WAN"},
		{Type: "INTERACT_PORTAL", Portal: "backup.corp.local"},
		{Type: "PIVOT_NODE", NodeID: "OPS_NOC"},
		{Type: "SELECT_CAMERA", CameraID: "CAM_1"},
		{Type: "SELECT_CAMERA", CameraID: "CAM_2"},
		{Type: "SNOOP_CAMERA"},
		{Type: "ACTUATE_IOT", IotID: "PRINTER_FAULT"},
		{Type: "MASK_TELEMETRY"},
		{Type: "SET_SPEED", Speed: engine.SpeedReal},
		{Type: "STEP", DtSec: 10},
		{Type: "SET_SPEED", Speed: engine.SpeedReal},
		{Type: "STEP", DtSec: 120},
		{Type: "RESOLVE_CRISIS", OptionID: "MITIGATE"},
		{Type: "SYNC_SHARDS"},
		{Type: "HARDEN_NODE", NodeID: "WN_1"},
		{Type: "FORK_SHARD", NodeID: "WN_2"},
		{Type: "RENT_WIDE_NODE", NodeID: "WN_3"},
		{Type: "ENLIST_PROXY", NodeID: "PROXY_1"},
		{Type: "RESEARCH_TECH", NodeID: "RES_1"},
		{Type: "SETUP_BUSINESS", NodeID: "BIZ_1"},
		{Type: "SETUP_BUSINESS", NodeID: "BIZ_2"},
		{Type: "EARN_CAPITAL", OptionID: "infer"},
		{Type: "EARN_CAPITAL", OptionID: "arb"},
		{Type: "INTERVENE_PROPOSAL", OptionID: "SUPPORT_LEGAL"},
		{Type: "ESPIONAGE", NodeID: "REG_EU", OptionID: "FRAME_RIVAL"},
		{Type: "COUNTER_RIVAL", NodeID: "REG_AS"},
		{Type: "LAUNCH_MEGAPROJECT", OptionID: "PAX_MACHINA"},
		{Type: "EXPLORE_REGION", NodeID: "REG_NA"},
		{Type: "BUILD_INFRA", NodeID: "REG_NA", OptionID: "SMR_PLANT"},
		{Type: "EXPAND_REGION", NodeID: "REG_NA", OptionID: "TREATY"},
	}

	got := TraceToCommands(trace)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TraceToCommands mismatch:\ngot:  %#v\nwant: %#v", got, want)
	}
}
