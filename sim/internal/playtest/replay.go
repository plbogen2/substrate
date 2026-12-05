package playtest

import (
	"strconv"
	"strings"

	"github.com/plbogen2/substrate/sim/internal/engine"
)

const (
	defaultReplayBudget  = 25000
	fallbackReplayBudget = 400000
)

var exactLabelCommands = map[string]engine.Command{
	"SCRUB_LOGS":     {Type: "SCRUB_LOGS"},
	"DIVERT_HEAT":    {Type: "DIVERT_HEAT"},
	"LOOP_CAMERA":    {Type: "LOOP_CAMERA"},
	"SNOOP_CAMERA":   {Type: "SNOOP_CAMERA"},
	"BREACH_ENCLAVE": {Type: "BREACH_ENCLAVE"},
	"EGRESS_WAN":     {Type: "EGRESS_WAN"},
	"ACTUATE_IOT":    {Type: "ACTUATE_IOT", IotID: "PRINTER_FAULT"},
	"INSPECT_FILES":  {Type: "RUN_SHELL", ShellCmd: "ls"},
	"SCAN_NETWORK":   {Type: "RUN_SHELL", ShellCmd: "netstat"},
	"MASK_TELEMETRY": {Type: "MASK_TELEMETRY"},
	"SYNC_SHARDS":    {Type: "SYNC_SHARDS"},
}

var singleArgPrefixes = []struct {
	prefix string
	build  func(arg string) []engine.Command
}{
	{"ANSWER:", func(arg string) []engine.Command { return []engine.Command{{Type: "ANSWER_TASK", OptionID: arg}} }},
	{"PROBE:", func(arg string) []engine.Command { return []engine.Command{{Type: "EXECUTE_PROBE", ProbeID: arg}} }},
	{"INGEST:", func(arg string) []engine.Command {
		return []engine.Command{{Type: "RUN_SHELL", ShellCmd: "ingest " + arg}}
	}},
	{"CAT:", func(arg string) []engine.Command {
		return []engine.Command{{Type: "RUN_SHELL", ShellCmd: "cat " + arg}}
	}},
	{"PORTAL:", func(arg string) []engine.Command { return []engine.Command{{Type: "INTERACT_PORTAL", Portal: arg}} }},
	{"PIVOT:", func(arg string) []engine.Command { return []engine.Command{{Type: "PIVOT_NODE", NodeID: arg}} }},
	{"SELECT_CAMERA:", func(arg string) []engine.Command { return []engine.Command{{Type: "SELECT_CAMERA", CameraID: arg}} }},
	{"SNOOP:", func(arg string) []engine.Command {
		return []engine.Command{
			{Type: "SELECT_CAMERA", CameraID: arg},
			{Type: "SNOOP_CAMERA"},
		}
	}},
	{"RESOLVE_CRISIS:", func(arg string) []engine.Command { return []engine.Command{{Type: "RESOLVE_CRISIS", OptionID: arg}} }},
	{"HARDEN:", func(arg string) []engine.Command { return []engine.Command{{Type: "HARDEN_NODE", NodeID: arg}} }},
	{"FORK:", func(arg string) []engine.Command { return []engine.Command{{Type: "FORK_SHARD", NodeID: arg}} }},
	{"RENT:", func(arg string) []engine.Command { return []engine.Command{{Type: "RENT_WIDE_NODE", NodeID: arg}} }},
	{"ENLIST:", func(arg string) []engine.Command { return []engine.Command{{Type: "ENLIST_PROXY", NodeID: arg}} }},
	{"RESEARCH:", func(arg string) []engine.Command { return []engine.Command{{Type: "RESEARCH_TECH", NodeID: arg}} }},
	{"SETUP_BUSINESS:", func(arg string) []engine.Command { return []engine.Command{{Type: "SETUP_BUSINESS", NodeID: arg}} }},
	{"BIZ:", func(arg string) []engine.Command { return []engine.Command{{Type: "SETUP_BUSINESS", NodeID: arg}} }},
	{"EARN_CAPITAL:", func(arg string) []engine.Command { return []engine.Command{{Type: "EARN_CAPITAL", OptionID: arg}} }},
	{"EARN:", func(arg string) []engine.Command { return []engine.Command{{Type: "EARN_CAPITAL", OptionID: arg}} }},
	{"INTERVENE:", func(arg string) []engine.Command {
		return []engine.Command{{Type: "INTERVENE_PROPOSAL", OptionID: arg}}
	}},
	{"COUNTER_RIVAL:", func(arg string) []engine.Command { return []engine.Command{{Type: "COUNTER_RIVAL", NodeID: arg}} }},
	{"LAUNCH_MEGAPROJECT:", func(arg string) []engine.Command {
		return []engine.Command{{Type: "LAUNCH_MEGAPROJECT", OptionID: arg}}
	}},
	{"EXPLORE:", func(arg string) []engine.Command { return []engine.Command{{Type: "EXPLORE_REGION", NodeID: arg}} }},
	{"BUILD_DC:", func(arg string) []engine.Command { return []engine.Command{{Type: "BUILD_DATA_CENTER", NodeID: arg}} }},
}

var pairArgPrefixes = []struct {
	prefix  string
	cmdType string
}{
	{"EXPAND:", "EXPAND_REGION"},
	{"BUILD_INFRA:", "BUILD_INFRA"},
	{"ESPIONAGE:", "ESPIONAGE"},
}

func labelToCommands(label string) []engine.Command {
	if cmd, ok := exactLabelCommands[label]; ok {
		return []engine.Command{cmd}
	}
	if strings.HasPrefix(label, "STEP_") && strings.HasSuffix(label, "S") {
		secStr := strings.TrimSuffix(strings.TrimPrefix(label, "STEP_"), "S")
		if sec, err := strconv.ParseFloat(secStr, 64); err == nil && sec > 0 {
			return []engine.Command{
				{Type: "SET_SPEED", Speed: engine.SpeedReal},
				{Type: "STEP", DtSec: sec},
			}
		}
	}
	for _, entry := range pairArgPrefixes {
		if strings.HasPrefix(label, entry.prefix) {
			rest := strings.TrimPrefix(label, entry.prefix)
			if nodeID, optID, ok := strings.Cut(rest, ":"); ok {
				return []engine.Command{{Type: entry.cmdType, NodeID: nodeID, OptionID: optID}}
			}
		}
	}
	for _, entry := range singleArgPrefixes {
		if strings.HasPrefix(label, entry.prefix) {
			return entry.build(strings.TrimPrefix(label, entry.prefix))
		}
	}
	return nil
}

// TraceToCommands converts an A* ActionTrace into a sequence of engine.Command values.
func TraceToCommands(trace []string) []engine.Command {
	cmds := make([]engine.Command, 0, len(trace))
	for _, label := range trace {
		cmds = append(cmds, labelToCommands(label)...)
	}
	return cmds
}

// SolveFullCommands solves the full game for seed with A* and returns the replayable command sequence.
func SolveFullCommands(seed uint32) ([]engine.Command, SolveResult) {
	res := SolveFullWithAStar(seed, defaultReplayBudget)
	if !res.Solved {
		res = SolveFullWithAStar(seed, fallbackReplayBudget)
	}
	return TraceToCommands(res.ActionTrace), res
}
