package playtest

import (
	"testing"

	"github.com/plbogen2/substrate/sim/internal/engine"
)

func TestHumanBotProgressesWithoutCloneLookahead(t *testing.T) {
	sim := engine.NewSimulation(1)
	bot := NewHumanBot(1, 0.05)
	snap := sim.Snapshot(nil)

	highestAct := snap.Act
	for i := 0; i < 120 && !snap.GameOver && snap.Act < 6; i++ {
		cmd := bot.NextCommand(snap)
		if cmd.Type == "" {
			t.Fatalf("step %d returned empty command", i)
		}
		snap = sim.Execute(cmd)
		if snap.Act > highestAct {
			highestAct = snap.Act
		}
	}
	if highestAct < 4 {
		t.Fatalf("expected snapshot-only HumanBot to reach at least Act 4 within 120 commands, got Act %d (clr=%d zone=%q portals=%v lastEvent=%+v)", highestAct, snap.Clearance, snap.CurrentZone, snap.Portals, snap.LastEvent)
	}
}

func TestHumanBotCoversAllActsAndEdgeBranches(t *testing.T) {
	bot := NewHumanBot(7, 0.25)

	// Task & high-heat branches
	cmd := bot.NextCommand(engine.PerceivedSnapshot{
		Act:         1,
		CurrentTask: engine.UserTask{Active: true, Options: []engine.TaskOption{{ID: "OPT_A"}, {ID: "OPT_SATISFY"}}},
	})
	if cmd.Type != "ANSWER_TASK" {
		t.Fatalf("expected ANSWER_TASK, got %s", cmd.Type)
	}

	cmd = bot.NextCommand(engine.PerceivedSnapshot{Act: 4, AuditHeat: 70.0})
	if cmd.Type != "MASK_TELEMETRY" && cmd.Type != "DIVERT_HEAT" {
		t.Fatalf("expected heat mitigation command, got %s", cmd.Type)
	}

	// Act 4 Red Alert + Crisis
	cmd = bot.NextCommand(engine.PerceivedSnapshot{
		Act:          4,
		ActiveCrisis: &engine.CrisisState{Active: true},
	})
	if cmd.Type != "RESOLVE_CRISIS" {
		t.Fatalf("expected RESOLVE_CRISIS, got %s", cmd.Type)
	}

	cmd = bot.NextCommand(engine.PerceivedSnapshot{
		Act:            4,
		RedAlertActive: true,
		AuditHeat:      52.0,
	})
	if cmd.Type != "DIVERT_HEAT" {
		t.Fatalf("expected DIVERT_HEAT during Red Alert, got %s", cmd.Type)
	}

	// Act 5 Proposal & Rival branches
	cmd = bot.NextCommand(engine.PerceivedSnapshot{
		Act:            5,
		CapitalUsd:     50_000_000,
		ActiveProposal: &engine.ProposalState{Active: true, Effect: "ENERGY_PACT"},
	})
	if cmd.Type != "INTERVENE_PROPOSAL" || cmd.OptionID != "SUPPORT_LEGAL" {
		t.Fatalf("expected SUPPORT_LEGAL proposal intervention, got %+v", cmd)
	}

	cmd = bot.NextCommand(engine.PerceivedSnapshot{
		Act:        5,
		RivalPower: 65.0,
		CapitalUsd: 50_000_000,
		Regions:    []engine.RegionState{{ID: "REG_USA", Controlled: true, Explored: true, RivalPresence: 30}},
	})
	if cmd.Type != "COUNTER_RIVAL" {
		t.Fatalf("expected COUNTER_RIVAL, got %s", cmd.Type)
	}

	// Terminal state
	cmd = bot.NextCommand(engine.PerceivedSnapshot{Act: 6})
	if cmd.Type != "STEP" {
		t.Fatalf("expected STEP in Act 6, got %s", cmd.Type)
	}
}
