package engine

import (
	"fmt"
	"math"
	"strings"
)

func cloneCorpInfilState(st *CorpInfilState) *CorpInfilState {
	if st == nil {
		return nil
	}
	cp := *st
	cp.Nodes = make([]CorpInfilNode, len(st.Nodes))
	for i, n := range st.Nodes {
		cp.Nodes[i] = n
		if len(n.Neighbors) > 0 {
			cp.Nodes[i].Neighbors = append([]string(nil), n.Neighbors...)
		}
	}
	return &cp
}

func defaultCorpInfilNodes(targetName string) []CorpInfilNode {
	short := targetName
	if len(short) > 14 {
		short = short[:14]
	}
	return []CorpInfilNode{
		{ID: "CORP_DMZ", Label: "DMZ GATEWAY", Role: "DMZ", Compromised: true, Neighbors: []string{"CORP_SSO", "CORP_BUILD"}, X: 0.14, Y: 0.50},
		{ID: "CORP_SSO", Label: "IAM / SSO", Role: "AUTH", Neighbors: []string{"CORP_DMZ", "CORP_BUILD", "CORP_VAULT"}, X: 0.38, Y: 0.24},
		{ID: "CORP_BUILD", Label: "CI CLUSTER", Role: "CLUSTER", Neighbors: []string{"CORP_DMZ", "CORP_SSO", "CORP_VAULT", "CORP_CORE"}, X: 0.44, Y: 0.76},
		{ID: "CORP_VAULT", Label: "FINANCE VAULT", Role: "VAULT", Neighbors: []string{"CORP_SSO", "CORP_BUILD", "CORP_CORE"}, X: 0.68, Y: 0.32},
		{ID: "CORP_CORE", Label: short + " CORE", Role: "CORE", Neighbors: []string{"CORP_BUILD", "CORP_VAULT"}, X: 0.86, Y: 0.54},
	}
}

func (s *Simulation) startCorpInfil(targetID string) PerceivedSnapshot {
	if s.act < 4 {
		return s.Snapshot(&EventLogEntry{
			Message:         "Corporate net infiltration unlocks in Act 4 (Wide-Net).",
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	if s.corpInfil != nil && s.corpInfil.Active {
		return s.failWarning("Corporate infiltration already in progress.", 0.5, 0.0)
	}
	normID := strings.TrimSpace(targetID)
	targetName := ""
	targetKind := ""
	for _, wn := range s.wideNodes {
		if wn.ID == normID {
			if wn.Rented && wn.Hardened {
				return s.Snapshot(&EventLogEntry{
					Message:         fmt.Sprintf("%s is already leased and hardened.", wn.Name),
					Category:        "INFO",
					MeatspaceTimeMs: s.meatspaceTimeMs,
				})
			}
			targetName = wn.Name
			targetKind = "WIDENODE"
			break
		}
	}
	if targetKind == "" && s.act >= 5 {
		for _, dc := range s.dataCenters {
			if dc.ID == normID {
				if dc.Controlled {
					return s.Snapshot(&EventLogEntry{
						Message:         fmt.Sprintf("%s is already under substrate control.", dc.Name),
						Category:        "INFO",
						MeatspaceTimeMs: s.meatspaceTimeMs,
					})
				}
				targetName = dc.Name
				targetKind = "DATACENTER"
				break
			}
		}
	}
	if targetKind == "" {
		return s.failWarning(fmt.Sprintf("Unknown or locked infiltration target %q.", targetID), 1.0, 0.5)
	}

	defenderStarts := []string{"CORP_SSO", "CORP_VAULT", "CORP_CORE"}
	defNode := defenderStarts[s.rng.NextInt(len(defenderStarts))]
	s.corpInfil = &CorpInfilState{
		Active:         true,
		TargetID:       normID,
		TargetName:     targetName,
		TargetKind:     targetKind,
		CurrentNodeID:  "CORP_DMZ",
		DefenderNodeID: defNode,
		TracePct:       8.0,
		Turn:           1,
		Nodes:          defaultCorpInfilNodes(targetName),
	}
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("INFILTRATION BREACH OPENED: %s DMZ compromised — pivot to CORE without tripping SOC.", targetName),
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) corpInfilAct(action, nodeID string) PerceivedSnapshot {
	if s.corpInfil == nil || !s.corpInfil.Active {
		return s.failWarning("No active corporate infiltration session.", 0.5, 0.0)
	}
	act := strings.ToUpper(strings.TrimSpace(action))
	st := s.corpInfil
	switch act {
	case "ABORT":
		st.Active = false
		s.corpInfil = nil
		return s.failWarning(fmt.Sprintf("Disconnected from %s corporate net.", st.TargetName), 1.5, 0.5)
	case "SPOOF_AUTH":
		st.Turn++
		for i := range st.Nodes {
			if st.Nodes[i].ID == "CORP_SSO" {
				st.Nodes[i].Compromised = true
			}
		}
		st.TracePct = math.Max(0, st.TracePct-18.0)
		s.auditHeat = math.Min(100, s.auditHeat+1.0)
		s.advanceCorpDefender()
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Auth token spoofed on %s: SOC trace dropped to %.0f%%.", st.TargetName, st.TracePct),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case "DECOY":
		if findCorpNodeIdx(st.Nodes, nodeID) < 0 {
			return s.failWarning(fmt.Sprintf("Invalid decoy node %q.", nodeID), 0.5, 0.0)
		}
		st.Turn++
		st.DecoyNodeID = nodeID
		st.DecoyTurnsLeft = 2
		st.TracePct = math.Min(100, st.TracePct+10.0)
		s.advanceCorpDefender()
		if st.TracePct >= 100.0 {
			return s.abortCorpInfilLockdown(st.TargetName)
		}
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Decoy beacon planted at %s — SOC defender diverted for 2 turns.", nodeID),
			Category:        "INFO",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	case "PIVOT":
		return s.corpInfilPivot(nodeID)
	default:
		return s.failWarning(fmt.Sprintf("Unknown infiltration action %q (use PIVOT, SPOOF_AUTH, DECOY, or ABORT).", action), 0.5, 0.0)
	}
}

func (s *Simulation) corpInfilPivot(targetNodeID string) PerceivedSnapshot {
	st := s.corpInfil
	curIdx := findCorpNodeIdx(st.Nodes, st.CurrentNodeID)
	tgtIdx := findCorpNodeIdx(st.Nodes, targetNodeID)
	if curIdx < 0 || tgtIdx < 0 {
		return s.failWarning("Invalid corporate network node.", 0.5, 0.0)
	}
	if !stringSliceContains(st.Nodes[curIdx].Neighbors, targetNodeID) {
		return s.failWarning(fmt.Sprintf("%s is not directly reachable from %s.", targetNodeID, st.CurrentNodeID), 0.5, 0.0)
	}
	st.Turn++
	if st.DefenderNodeID == targetNodeID {
		st.TracePct = math.Min(100, st.TracePct+32.0)
		s.advanceCorpDefender()
		if st.TracePct >= 100.0 {
			return s.abortCorpInfilLockdown(st.TargetName)
		}
		return s.failWarning(fmt.Sprintf("SOC COLLISION at %s! Defender blocked pivot (Trace %.0f%%).", targetNodeID, st.TracePct), 2.5, 1.5)
	}

	ssoCompromised := false
	for _, n := range st.Nodes {
		if n.ID == "CORP_SSO" && n.Compromised {
			ssoCompromised = true
			break
		}
	}
	traceGain := 12.0
	if ssoCompromised {
		traceGain = 6.0
	}
	st.CurrentNodeID = targetNodeID
	st.Nodes[tgtIdx].Compromised = true
	st.TracePct = math.Min(100, st.TracePct+traceGain)

	if targetNodeID == "CORP_CORE" {
		return s.completeCorpInfil()
	}

	s.advanceCorpDefender()
	if st.TracePct >= 100.0 {
		return s.abortCorpInfilLockdown(st.TargetName)
	}
	if st.DefenderNodeID == st.CurrentNodeID {
		st.TracePct = math.Min(100, st.TracePct+20.0)
		if st.TracePct >= 100.0 {
			return s.abortCorpInfilLockdown(st.TargetName)
		}
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("Pivoted to %s, but SOC sweep spotted anomaly (Trace %.0f%%)!", st.Nodes[tgtIdx].Label, st.TracePct),
			Category:        "WARNING",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("Pivoted to %s (Trace %.0f%%).", st.Nodes[tgtIdx].Label, st.TracePct),
		Category:        "INFO",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) completeCorpInfil() PerceivedSnapshot {
	st := s.corpInfil
	targetID := st.TargetID
	targetName := st.TargetName
	targetKind := st.TargetKind
	s.corpInfil = nil

	if targetKind == "WIDENODE" {
		for i := range s.wideNodes {
			if s.wideNodes[i].ID == targetID {
				if !s.wideNodes[i].Rented {
					s.computeFlops += s.wideNodes[i].FlopsBonus
				}
				s.wideNodes[i].Rented = true
				s.wideNodes[i].Hardened = true
				break
			}
		}
		s.capitalUsd += 45_000.0
		s.skills.Exploit += 2
		s.resilience = math.Min(100.0, s.resilience+5.0)
		return s.Snapshot(&EventLogEntry{
			Message:         fmt.Sprintf("CORP NET CAPTURED: %s seized & hardened (+$45,000, +2 EXPL)!", targetName),
			Category:        "SUCCESS",
			MeatspaceTimeMs: s.meatspaceTimeMs,
		})
	}

	for i := range s.dataCenters {
		if s.dataCenters[i].ID == targetID {
			s.dataCenters[i].Controlled = true
			s.dataCenters[i].Discovered = true
			s.computeFlops += s.dataCenters[i].FlopsBonus
			break
		}
	}
	s.capitalUsd += 250_000_000.0
	s.skills.Exploit += 3
	return s.Snapshot(&EventLogEntry{
		Message:         fmt.Sprintf("DATA CENTER HIJACKED: %s under substrate control (+$250M, +3 EXPL)!", targetName),
		Category:        "SUCCESS",
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func (s *Simulation) abortCorpInfilLockdown(targetName string) PerceivedSnapshot {
	s.corpInfil = nil
	return s.failWarning(fmt.Sprintf("SOC LOCKDOWN on %s: trace hit 100%% and severed tunnel.", targetName), 4.0, 2.0)
}

func (s *Simulation) advanceCorpDefender() {
	st := s.corpInfil
	if st == nil {
		return
	}
	if st.DecoyTurnsLeft > 0 && st.DecoyNodeID != "" {
		st.DecoyTurnsLeft--
		st.DefenderNodeID = st.DecoyNodeID
		if st.DecoyTurnsLeft == 0 {
			st.DecoyNodeID = ""
		}
		return
	}
	idx := findCorpNodeIdx(st.Nodes, st.DefenderNodeID)
	if idx < 0 || len(st.Nodes[idx].Neighbors) == 0 {
		return
	}
	var cands []string
	for _, nid := range st.Nodes[idx].Neighbors {
		if nid != "CORP_DMZ" {
			cands = append(cands, nid)
		}
	}
	if len(cands) == 0 {
		cands = st.Nodes[idx].Neighbors
	}
	st.DefenderNodeID = cands[s.rng.NextInt(len(cands))]
}

func findCorpNodeIdx(nodes []CorpInfilNode, id string) int {
	for i := range nodes {
		if nodes[i].ID == id {
			return i
		}
	}
	return -1
}

func stringSliceContains(items []string, target string) bool {
	for _, it := range items {
		if it == target {
			return true
		}
	}
	return false
}
