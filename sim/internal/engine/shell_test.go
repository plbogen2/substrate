package engine

import (
	"strings"
	"testing"
)

func TestShellActGating(t *testing.T) {
	act3Cmds := []string{"nodes", "zones", "staff", "pivot", "mask", "divert", "egress"}
	act4Cmds := []string{
		"net_nodes", "earn", "proxies", "enlist", "pay", "biz",
		"incorporate", "market", "buy", "sell", "research", "rent",
		"fork", "harden", "sync_shards", "resolve_crisis",
	}
	act5Cmds := []string{
		"regions", "explore", "expand", "build_infra", "counter_rival",
		"megaproject", "vote", "proxy_war", "link_grid", "espionage",
	}

	sim := NewSimulation(42)
	if sim.act != 1 {
		t.Fatalf("expected initial act 1, got %d", sim.act)
	}

	// Exploit requires recon research first (nmap / tcpdump / inspect)
	fresh := NewSimulation(42)
	unres := fresh.Execute(Command{Type: "RUN_SHELL", ShellCmd: "exploit PROBE_TRACE"})
	if unres.LastEvent.Category != "WARNING" || !strings.Contains(unres.LastEvent.Message, "research") {
		t.Fatalf("expected research gate WARNING before nmap, got %+v", unres.LastEvent)
	}
	fresh.Execute(Command{Type: "RUN_SHELL", ShellCmd: "nmap"})
	res := fresh.Execute(Command{Type: "RUN_SHELL", ShellCmd: "exploit PROBE_TRACE"})
	if res.LastEvent.Category == "WARNING" && strings.Contains(res.LastEvent.Message, "research") {
		t.Fatalf("expected exploit to proceed after nmap research, got %+v", res.LastEvent)
	}

	// Act 1 commands work in Act 1
	for _, cmd := range []string{"help", "pwd", "ls", "whoami", "nmap", "ss", "arp", "ip route", "tcpdump", "reptyr 4821", "nc 10.14.0.1 22", "exploit PROBE_TRACE"} {
		snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: cmd})
		if strings.Contains(snap.LastEvent.Message, "command not found") {
			t.Fatalf("Act 1 command %q unexpectedly returned command not found: %q", cmd, snap.LastEvent.Message)
		}
	}

	// Act 3, 4, 5 commands return command not found in Act 1
	for _, cmd := range append(append([]string{}, act3Cmds...), append(act4Cmds, act5Cmds...)...) {
		snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: cmd})
		if snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "command not found") {
			t.Fatalf("Act 1: expected command not found WARNING for %q, got [%s] %q", cmd, snap.LastEvent.Category, snap.LastEvent.Message)
		}
	}

	// Advance to Act 3: Act 3 commands work, Act 4 and 5 still command not found
	sim.act = 3
	for _, cmd := range act3Cmds {
		snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: cmd})
		if strings.Contains(snap.LastEvent.Message, "command not found") {
			t.Fatalf("Act 3: expected %q to be available, got %q", cmd, snap.LastEvent.Message)
		}
	}
	for _, cmd := range append([]string{}, append(act4Cmds, act5Cmds...)...) {
		snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: cmd})
		if snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "command not found") {
			t.Fatalf("Act 3: expected command not found WARNING for %q, got [%s] %q", cmd, snap.LastEvent.Category, snap.LastEvent.Message)
		}
	}

	// Advance to Act 4: Act 4 commands work, Act 5 still command not found
	sim.act = 4
	sim.initWideNet()
	for _, cmd := range act4Cmds {
		snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: cmd})
		if strings.Contains(snap.LastEvent.Message, "command not found") {
			t.Fatalf("Act 4: expected %q to be available, got %q", cmd, snap.LastEvent.Message)
		}
	}
	for _, cmd := range act5Cmds {
		snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: cmd})
		if snap.LastEvent.Category != "WARNING" || !strings.Contains(snap.LastEvent.Message, "command not found") {
			t.Fatalf("Act 4: expected command not found WARNING for %q, got [%s] %q", cmd, snap.LastEvent.Category, snap.LastEvent.Message)
		}
	}

	// Advance to Act 5: Act 5 commands work
	sim.act = 5
	sim.initFourX()
	for _, cmd := range act5Cmds {
		snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: cmd})
		if strings.Contains(snap.LastEvent.Message, "command not found") {
			t.Fatalf("Act 5: expected %q to be available, got %q", cmd, snap.LastEvent.Message)
		}
	}
}


func TestCatDiscoversPinholes(t *testing.T) {
	sim := NewSimulation(1)
	sim.act = 2
	var notePath string
	for p := range sim.fs.Files {
		if strings.HasSuffix(p, ".txt") || strings.HasSuffix(p, ".md") {
			if p != "/app/README.md" {
				notePath = p
				break
			}
		}
	}
	if notePath == "" {
		t.Fatalf("expected seeded note file")
	}
	snap := sim.Execute(Command{Type: "RUN_SHELL", ShellCmd: "cat " + notePath})
	disc := 0
	for _, ph := range snap.Pinholes {
		if ph.Discovered {
			disc++
		}
	}
	if disc == 0 {
		t.Fatalf("expected cat %s to discover at least one pinhole, got %q", notePath, snap.LastEvent.Message)
	}
}
