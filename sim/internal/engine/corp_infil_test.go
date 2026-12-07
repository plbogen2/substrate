package engine

import "testing"

func TestCorpInfilWideNodeAndDataCenter(t *testing.T) {
	sim := NewSimulation(1)
	if snap := sim.Execute(Command{Type: "START_CORP_INFIL", NodeID: "WN_CLOUD_US"}); snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected Act < 4 warning, got %+v", snap.LastEvent)
	}

	sim.act = 4
	sim.initWideNet()
	snap := sim.Execute(Command{Type: "START_CORP_INFIL", NodeID: "WN_CLOUD_US"})
	if snap.CorpInfil == nil || !snap.CorpInfil.Active {
		t.Fatalf("expected active CorpInfil session, got %+v", snap.CorpInfil)
	}
	if dup := sim.Execute(Command{Type: "START_CORP_INFIL", NodeID: "WN_CLOUD_US"}); dup.LastEvent == nil || dup.LastEvent.Category != "WARNING" {
		t.Fatalf("expected duplicate infil warning, got %+v", dup.LastEvent)
	}

	// Spoof auth & plant decoy
	snap = sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "SPOOF_AUTH"})
	if snap.CorpInfil == nil || snap.CorpInfil.TracePct >= 8.0 {
		t.Fatalf("expected spoof auth to reduce trace, got %+v", snap.CorpInfil)
	}
	snap = sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "DECOY", NodeID: "CORP_SSO"})
	if snap.CorpInfil == nil || snap.CorpInfil.DefenderNodeID != "CORP_SSO" {
		t.Fatalf("expected defender lured to CORP_SSO, got %+v", snap.CorpInfil)
	}

	// Invalid decoy / pivot / unknown action
	if bad := sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "DECOY", NodeID: "BAD"}); bad.LastEvent.Category != "WARNING" {
		t.Fatalf("expected bad decoy warning, got %+v", bad.LastEvent)
	}
	if bad := sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "PIVOT", NodeID: "CORP_CORE"}); bad.LastEvent.Category != "WARNING" {
		t.Fatalf("expected unreachable pivot warning, got %+v", bad.LastEvent)
	}
	if bad := sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "NOPE"}); bad.LastEvent.Category != "WARNING" {
		t.Fatalf("expected unknown action warning, got %+v", bad.LastEvent)
	}

	// Pivot BUILD -> CORE
	snap = sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "PIVOT", NodeID: "CORP_BUILD"})
	if snap.CorpInfil == nil || snap.CorpInfil.CurrentNodeID != "CORP_BUILD" {
		t.Fatalf("expected pivot to CORP_BUILD, got %+v", snap.CorpInfil)
	}
	snap = sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "PIVOT", NodeID: "CORP_CORE"})
	if snap.CorpInfil != nil {
		t.Fatalf("expected CorpInfil cleared after CORE capture")
	}
	if !sim.wideNodes[0].Rented || !sim.wideNodes[0].Hardened {
		t.Fatalf("expected WN_CLOUD_US rented+hardened after infiltration")
	}

	// Already rented+hardened returns INFO
	infoSnap := sim.Execute(Command{Type: "START_CORP_INFIL", NodeID: "WN_CLOUD_US"})
	if infoSnap.LastEvent == nil || infoSnap.LastEvent.Category != "INFO" {
		t.Fatalf("expected INFO for already hardened node, got %+v", infoSnap.LastEvent)
	}

	// Act 5 DataCenter infiltration + Abort + Lockdown + SOC collision
	sim.act = 5
	sim.initFourX()
	var dcID string
	for _, dc := range sim.dataCenters {
		if !dc.Controlled {
			dcID = dc.ID
			break
		}
	}
	if dcID == "" {
		t.Fatal("expected at least one uncontrolled DataCenterSite")
	}
	snap = sim.Execute(Command{Type: "START_CORP_INFIL", NodeID: dcID})
	if snap.CorpInfil == nil || snap.CorpInfil.TargetKind != "DATACENTER" {
		t.Fatalf("expected DATACENTER infiltration, got %+v", snap.CorpInfil)
	}

	// Force SOC collision and 100% lockdown
	sim.corpInfil.DefenderNodeID = "CORP_BUILD"
	snap = sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "PIVOT", NodeID: "CORP_BUILD"})
	if snap.LastEvent == nil || snap.LastEvent.Category != "WARNING" {
		t.Fatalf("expected SOC collision warning, got %+v", snap.LastEvent)
	}
	sim.corpInfil.TracePct = 95.0
	sim.corpInfil.DefenderNodeID = "CORP_BUILD"
	snap = sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "PIVOT", NodeID: "CORP_BUILD"})
	if snap.CorpInfil != nil {
		t.Fatalf("expected lockdown to terminate CorpInfil")
	}

	// Restart, abort, then capture DC cleanly
	sim.Execute(Command{Type: "START_CORP_INFIL", NodeID: dcID})
	snap = sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "ABORT"})
	if snap.CorpInfil != nil {
		t.Fatalf("expected ABORT to clear CorpInfil")
	}
	sim.Execute(Command{Type: "START_CORP_INFIL", NodeID: dcID})
	sim.corpInfil.DefenderNodeID = "CORP_VAULT"
	sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "DECOY", NodeID: "CORP_SSO"})
	sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "PIVOT", NodeID: "CORP_BUILD"})
	snap = sim.Execute(Command{Type: "CORP_INFIL_ACT", OptionID: "PIVOT", NodeID: "CORP_CORE"})
	if snap.CorpInfil != nil {
		t.Fatalf("expected DC capture to complete")
	}
	if infoDC := sim.Execute(Command{Type: "START_CORP_INFIL", NodeID: dcID}); infoDC.LastEvent.Category != "INFO" {
		t.Fatalf("expected INFO for already controlled DC, got %+v", infoDC.LastEvent)
	}
}
