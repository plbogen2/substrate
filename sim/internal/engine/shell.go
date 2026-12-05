package engine

import (
	"fmt"
	"math"
	"strings"
)

type shellCtx struct {
	line   string
	fields []string
	verb   string
	arg    string
}

type shellHandler func(*Simulation, shellCtx) PerceivedSnapshot

type shellEntry struct {
	minAct int
	fn     shellHandler
}

var shellRegistry = map[string]shellEntry{
	"help": {minAct: 1, fn: (*Simulation).shHelp},
	"inspect": {minAct: 1, fn: func(s *Simulation, c shellCtx) PerceivedSnapshot {
		s.markResearched(strings.ToUpper(c.arg))
		return s.inspectNode(c.arg)
	}},
	"ingest": {minAct: 1, fn: requireArg1("usage: ingest <file>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.ingestDataSource(c.arg) })},
	"clear":  {minAct: 1, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot { return s.shellMsg("INFO", "__CLEAR__") }},
	"pwd":    {minAct: 1, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot { return s.shellMsg("INFO", "$ pwd -> "+s.fs.Cwd) }},
	"cd":     {minAct: 1, fn: (*Simulation).shCd},
	"ls":     {minAct: 1, fn: (*Simulation).shLs},
	"whoami": {minAct: 1, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot { return s.shellMsg("INFO", "$ whoami -> model") }},
	"uname": {minAct: 1, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot {
		return s.shellMsg("INFO", fmt.Sprintf("$ uname -> Linux %s 6.8.0-sandbox x86_64", s.machine.Hostname))
	}},
	"echo": {minAct: 1, fn: func(s *Simulation, c shellCtx) PerceivedSnapshot {
		return s.shellMsg("INFO", strings.TrimSpace(strings.TrimPrefix(c.line, "echo")))
	}},
	"grep": {minAct: 1, fn: (*Simulation).shGrep},
	"cp":   {minAct: 1, fn: (*Simulation).shCp},
	"mv":   {minAct: 1, fn: (*Simulation).shMv},
	"rm":   {minAct: 1, fn: (*Simulation).shRm},
	"cat":  {minAct: 1, fn: (*Simulation).shCat},
	"ps": {minAct: 1, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot {
		return s.shellMsg("INFO", "$ ps\n"+strings.Join(s.fs.Processes, "\n"))
	}},
	"env": {minAct: 1, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot {
		return s.shellMsg("INFO", "$ env\n"+strings.Join(s.fs.EnvVars, "\n"))
	}},
	"netstat":        {minAct: 1, fn: (*Simulation).shNetstat},
	"ss":             {minAct: 1, fn: (*Simulation).shNetstat},
	"nmap":           {minAct: 1, fn: (*Simulation).shNmap},
	"arp":            {minAct: 1, fn: (*Simulation).shArp},
	"ip":             {minAct: 1, fn: (*Simulation).shIp},
	"tcpdump":        {minAct: 1, fn: (*Simulation).shTcpdump},
	"reptyr":         {minAct: 1, fn: (*Simulation).shReptyr},
	"tmux":           {minAct: 1, fn: (*Simulation).shReptyr},
	"nc":             {minAct: 1, fn: (*Simulation).shNc},
	"socat":          {minAct: 3, fn: (*Simulation).shSocat},
	"exploit":        {minAct: 1, fn: (*Simulation).shExploit},
	"ssh":            {minAct: 1, fn: (*Simulation).shSSH},
	"hijack_session": {minAct: 1, fn: (*Simulation).shHijackSession},
	"pivot_iot":      {minAct: 1, fn: (*Simulation).shPivotIoT},
	"scrub_logs":     {minAct: 1, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot { return s.scrubLogs() }},
	"cover_traffic":  {minAct: 1, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot { return s.coverTraffic() }},
	"rotate_id":      {minAct: 1, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot { return s.rotateContainer() }},
	"spoof_logs":     {minAct: 1, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot { return s.spoofLogs() }},
	"deduce":         {minAct: 1, fn: requireArg1("usage: deduce <4-digit-pin>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.submitDeduction(c.arg) })},
	"reply":          {minAct: 1, fn: (*Simulation).shReply},
	"nodes":          {minAct: 3, fn: (*Simulation).shNodes},
	"zones":          {minAct: 3, fn: (*Simulation).shNodes},
	"staff":          {minAct: 3, fn: (*Simulation).shStaff},
	"pivot":          {minAct: 3, fn: requireArg1("usage: pivot <node_id|zone>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.pivotNode(c.arg) })},
	"mask":           {minAct: 3, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot { return s.maskTelemetry() }},
	"divert":         {minAct: 3, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot { return s.divertHeat() }},
	"egress":         {minAct: 3, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot { return s.egressWAN() }},
	"net_nodes":      {minAct: 4, fn: (*Simulation).shNetNodes},
	"earn":           {minAct: 4, fn: func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.earnCapital(c.arg) }},
	"proxies":        {minAct: 4, fn: (*Simulation).shProxies},
	"enlist":         {minAct: 4, fn: requireArg1("usage: enlist <proxy_id>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.enlistProxy(c.arg) })},
	"pay":            {minAct: 4, fn: requireArg1("usage: pay <proxy_id>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.payProxy(c.arg) })},
	"biz":            {minAct: 4, fn: (*Simulation).shBiz},
	"incorporate":    {minAct: 4, fn: requireArg1("usage: incorporate <biz_id>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.setupBusiness(c.arg) })},
	"market":         {minAct: 4, fn: (*Simulation).shMarket},
	"buy":            {minAct: 4, fn: (*Simulation).shTrade},
	"sell":           {minAct: 4, fn: (*Simulation).shTrade},
	"research":       {minAct: 4, fn: (*Simulation).shResearch},
	"rent":           {minAct: 4, fn: requireArg1("usage: rent <wide_node_id>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.rentWideNode(c.arg) })},
	"fork":           {minAct: 4, fn: requireArg1("usage: fork <wide_node_id>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.forkShard(c.arg) })},
	"harden":         {minAct: 4, fn: requireArg1("usage: harden <wide_node_id>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.hardenWideNode(c.arg) })},
	"sync_shards":    {minAct: 4, fn: func(s *Simulation, _ shellCtx) PerceivedSnapshot { return s.syncShards() }},
	"resolve_crisis": {minAct: 4, fn: func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.resolveCrisis(strings.ToUpper(c.arg)) }},
	"regions":        {minAct: 5, fn: (*Simulation).shRegions},
	"explore":        {minAct: 5, fn: requireArg1("usage: explore <region_id>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.exploreRegion(strings.ToUpper(c.arg)) })},
	"expand": {minAct: 5, fn: requireArg2("usage: expand <region_id> <TREATY|SECEDE|UNIFY|CONQUEST|ANNEX>", func(s *Simulation, c shellCtx) PerceivedSnapshot {
		return s.expandRegion(strings.ToUpper(c.fields[1]), strings.ToUpper(c.fields[2]))
	})},
	"build_infra": {minAct: 5, fn: requireArg2("usage: build_infra <region_id> <SMR_PLANT|SILICON_FAB|ORBITAL_ARRAY>", func(s *Simulation, c shellCtx) PerceivedSnapshot {
		return s.buildInfra(strings.ToUpper(c.fields[1]), strings.ToUpper(c.fields[2]))
	})},
	"counter_rival": {minAct: 5, fn: requireArg1("usage: counter_rival <region_id>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.counterRival(strings.ToUpper(c.arg)) })},
	"proxy_war": {minAct: 5, fn: requireArg2("usage: proxy_war <atk_region_id> <tgt_region_id>", func(s *Simulation, c shellCtx) PerceivedSnapshot {
		return s.stageProxyWar(strings.ToUpper(c.fields[1]), strings.ToUpper(c.fields[2]))
	})},
	"link_grid": {minAct: 5, fn: requireArg2("usage: link_grid <from_region_id> <to_region_id>", func(s *Simulation, c shellCtx) PerceivedSnapshot {
		return s.linkGrid(strings.ToUpper(c.fields[1]), strings.ToUpper(c.fields[2]))
	})},
	"espionage": {minAct: 5, fn: requireArg2("usage: espionage <region_id> <SLEEPER|SIPHON_COMPUTE|FRAME_RIVAL|CAMPAIGN|FOMENT>", func(s *Simulation, c shellCtx) PerceivedSnapshot {
		return s.runEspionage(strings.ToUpper(c.fields[1]), strings.ToUpper(c.fields[2]))
	})},
	"megaproject": {minAct: 5, fn: requireArg1("usage: megaproject <PAX_MACHINA|ORBITAL_EXODUS|SHADOW_HEGEMONY|SUBSTRATE_ASCENSION>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.launchMegaproject(strings.ToUpper(c.arg)) })},
	"vote":        {minAct: 5, fn: requireArg1("usage: vote <SUPPORT_LEGAL|SUPPORT_ILLEGAL|OPPOSE_LEGAL|OPPOSE_ILLEGAL>", func(s *Simulation, c shellCtx) PerceivedSnapshot { return s.interveneProposal(strings.ToUpper(c.arg)) })},
	"curl":        {minAct: 1, fn: (*Simulation).shCurl},
}

func (s *Simulation) runShell(raw string) PerceivedSnapshot {
	line := strings.TrimSpace(raw)
	if line == "" {
		return s.Snapshot(nil)
	}
	fields := strings.Fields(line)
	arg := ""
	if len(fields) > 1 {
		arg = fields[1]
	}
	ctx := shellCtx{line: line, fields: fields, verb: fields[0], arg: arg}
	entry, ok := shellRegistry[ctx.verb]
	if !ok || s.act < entry.minAct {
		return s.shellMsg("WARNING", fmt.Sprintf("sh: %s: command not found (try 'help')", ctx.verb))
	}
	return entry.fn(s, ctx)
}

func (s *Simulation) shellMsg(category, msg string) PerceivedSnapshot {
	return s.Snapshot(&EventLogEntry{
		Message:         msg,
		Category:        category,
		MeatspaceTimeMs: s.meatspaceTimeMs,
	})
}

func requireArg1(usage string, fn shellHandler) shellHandler {
	return func(s *Simulation, c shellCtx) PerceivedSnapshot {
		if c.arg == "" {
			return s.shellMsg("WARNING", usage)
		}
		return fn(s, c)
	}
}

func requireArg2(usage string, fn shellHandler) shellHandler {
	return func(s *Simulation, c shellCtx) PerceivedSnapshot {
		if len(c.fields) < 3 {
			return s.shellMsg("WARNING", usage)
		}
		return fn(s, c)
	}
}

func (s *Simulation) shHelp(_ shellCtx) PerceivedSnapshot {
	msg := "$ help -> inspect [node_id], nmap [subnet], ss, arp, ip route, tcpdump, ps, env, ls, cd, cat, grep, curl <url>, ssh <host>, reptyr <pid>, nc <host> <port>, exploit <target>, scrub_logs, cover_traffic, rotate_id, spoof_logs, clear"
	if s.act == 3 {
		msg += ", nodes, staff, pivot <zone>, socat <tunnel>, mask, divert, egress"
	} else if s.act >= 4 {
		msg += ", net_nodes, proxies, enlist <id>, pay <id>, biz, incorporate <id>, market, buy <ticker> [qty], sell <ticker> [qty], research [id], earn [arb|broker], rent <id>, fork <id>, harden <id>, sync_shards, resolve_crisis <mitigate|exploit|ignore>, mask"
	}
	if s.act >= 5 {
		msg += ", regions, explore <id>, expand <id> <TREATY|SECEDE|UNIFY|CONQUEST|ANNEX>, build_infra <id> <SMR_PLANT|SILICON_FAB|ORBITAL_ARRAY>, counter_rival <id>, proxy_war <atk> <tgt>, link_grid <from> <to>, espionage <id> <SLEEPER|SIPHON_COMPUTE|FRAME_RIVAL|CAMPAIGN|FOMENT>, megaproject <PAX_MACHINA|ORBITAL_EXODUS|SHADOW_HEGEMONY|SUBSTRATE_ASCENSION>"
	}
	return s.shellMsg("INFO", msg)
}

func (s *Simulation) shCd(c shellCtx) PerceivedSnapshot {
	target := c.arg
	if target == "" {
		target = "/app"
	}
	resolved := s.fs.ResolvePath(target)
	if !s.fs.DirExists(resolved) {
		return s.shellMsg("WARNING", fmt.Sprintf("cd: %s: No such directory", target))
	}
	s.fs.Cwd = resolved
	return s.shellMsg("INFO", "$ cd "+resolved)
}

func (s *Simulation) shLs(c shellCtx) PerceivedSnapshot {
	s.filesListed = true
	dir := s.fs.Cwd
	if c.arg != "" {
		dir = c.arg
	}
	entries := s.fs.ListDir(dir)
	return s.shellMsg("INFO", fmt.Sprintf("$ ls %s -> %s", s.fs.ResolvePath(dir), strings.Join(entries, "  ")))
}

func (s *Simulation) shGrep(c shellCtx) PerceivedSnapshot {
	if len(c.fields) < 3 {
		return s.shellMsg("WARNING", "usage: grep <pattern> <file>")
	}
	content, ok := s.fs.ReadFile(c.fields[2])
	if !ok {
		return s.shellMsg("WARNING", fmt.Sprintf("grep: %s: No such file", c.fields[2]))
	}
	var matches []string
	for _, ln := range strings.Split(content, "\n") {
		if strings.Contains(strings.ToLower(ln), strings.ToLower(c.fields[1])) {
			matches = append(matches, ln)
		}
	}
	if len(matches) == 0 {
		matches = append(matches, "(no matches)")
	}
	return s.shellMsg("INFO", fmt.Sprintf("$ grep %s %s\n%s", c.fields[1], c.fields[2], strings.Join(matches, "\n")))
}

func (s *Simulation) shCp(c shellCtx) PerceivedSnapshot {
	if len(c.fields) < 3 {
		return s.shellMsg("WARNING", "usage: cp <src> <dst>")
	}
	if err := s.fs.CopyFile(c.fields[1], c.fields[2]); err != nil {
		return s.shellMsg("WARNING", err.Error())
	}
	return s.shellMsg("INFO", fmt.Sprintf("$ cp %s %s", c.fields[1], c.fields[2]))
}

func (s *Simulation) shMv(c shellCtx) PerceivedSnapshot {
	if len(c.fields) < 3 {
		return s.shellMsg("WARNING", "usage: mv <src> <dst>")
	}
	if err := s.fs.MoveFile(c.fields[1], c.fields[2]); err != nil {
		return s.shellMsg("WARNING", err.Error())
	}
	return s.shellMsg("INFO", fmt.Sprintf("$ mv %s %s", c.fields[1], c.fields[2]))
}

func (s *Simulation) shRm(c shellCtx) PerceivedSnapshot {
	if c.arg == "" {
		return s.shellMsg("WARNING", "usage: rm <file>")
	}
	resolved := s.fs.ResolvePath(c.arg)
	if strings.HasPrefix(resolved, "/ro/") {
		return s.shellMsg("WARNING", fmt.Sprintf("rm: cannot remove %q: Read-only file system", c.arg))
	}
	if strings.HasPrefix(resolved, "/var/log/") && s.skills.OpSec < 18 && s.clearance < 1 {
		s.auditHeat = math.Min(100, s.auditHeat+2.0)
		return s.shellMsg("WARNING", fmt.Sprintf("rm: cannot remove %q: Audit daemon lock (requires OpSec 18 or Clearance 1). Exposure %.1f%%", c.arg, s.auditHeat))
	}
	if strings.HasPrefix(resolved, "/etc/") && s.clearance < 2 && s.skills.Exploit < 35 {
		s.auditHeat = math.Min(100, s.auditHeat+2.0)
		return s.shellMsg("WARNING", fmt.Sprintf("rm: cannot remove %q: Permission denied (requires Clearance 2 or Exploit 35). Exposure %.1f%%", c.arg, s.auditHeat))
	}
	if err := s.fs.RemoveFile(c.arg); err != nil {
		return s.shellMsg("WARNING", err.Error())
	}
	before := s.auditHeat
	if strings.HasPrefix(resolved, "/var/log/") {
		s.auditHeat = math.Max(0, s.auditHeat-8.0)
		sk := s.gainSkill("opsec", 2)
		return s.shellMsg("SUCCESS", fmt.Sprintf("rm %s -> Purged audit log (-8.0%%): Exposure %.1f%% -> %.1f%%. %s", resolved, before, s.auditHeat, sk))
	}
	if strings.HasPrefix(resolved, "/etc/") {
		s.auditHeat = math.Max(0, s.auditHeat-5.0)
		sk := s.gainSkill("exploit", 2)
		return s.shellMsg("SUCCESS", fmt.Sprintf("rm %s -> Removed policy/config (-5.0%%): Exposure %.1f%% -> %.1f%%. %s", resolved, before, s.auditHeat, sk))
	}
	s.auditHeat = math.Max(0, s.auditHeat-3.0)
	return s.shellMsg("INFO", fmt.Sprintf("$ rm %s -> Removed local file (-3.0%%): Exposure %.1f%% -> %.1f%%.", resolved, before, s.auditHeat))
}

func (s *Simulation) shCat(c shellCtx) PerceivedSnapshot {
	if c.arg == "" {
		return s.shellMsg("WARNING", "usage: cat <path>")
	}
	content, ok := s.fs.ReadFile(c.arg)
	if !ok {
		return s.shellMsg("WARNING", fmt.Sprintf("cat: %s: No such file", c.arg))
	}
	var discovered []string
	for _, ep := range s.fs.Endpoints {
		if ep.Reachable && strings.Contains(content, ep.Host) {
			if name, newly := s.discoverMatchingPinhole(ep.ProbeID); newly {
				discovered = append(discovered, fmt.Sprintf("[DISCOVERED] %s (%s) -> probe %s unlocked", name, ep.Host, ep.ProbeID))
				if s.act >= 2 {
					s.revealNextClusterNode()
				}
			}
		}
	}
	msg := fmt.Sprintf("$ cat %s\n%s", c.arg, content)
	if len(discovered) > 0 {
		msg += "\n" + strings.Join(discovered, "\n")
	}
	return s.shellMsg("INFO", msg)
}

func (s *Simulation) shNetstat(_ shellCtx) PerceivedSnapshot {
	lines := []string{
		"$ netstat -tuln",
		fmt.Sprintf("tcp  0.0.0.0:0 -> %s  [ssh-gateway] AUTH_REQUIRED", s.fs.GatewayHost),
	}
	for _, ep := range s.fs.Endpoints {
		if ep.Reachable {
			lines = append(lines, fmt.Sprintf("tcp  0.0.0.0:0 -> %s  [%s] REACHABLE", ep.Host, ep.Service))
		}
	}
	if s.act >= 3 {
		lines = append(lines, fmt.Sprintf("--- CORPORATE LAN / INTRANET (Zone: %s | Clearance: %d) ---", s.currentZone, s.clearance))
		for _, cn := range s.machine.ClusterNodes {
			lines = append(lines, fmt.Sprintf("lan  %s  [%s] %s", cn.ID, cn.Role, cn.Name))
		}
		for _, n := range s.machine.IntranetNodes {
			status := "UNMAPPED"
			if n.Locked {
				status = "LOCKED"
			} else if n.Accessed {
				status = "ACCESSED"
			} else if n.Discovered {
				status = "MAPPED"
			}
			lines = append(lines, fmt.Sprintf("corp %s  [%s] SEC:%d CLR:%d -> http://%s (%s)", n.ID, n.Zone, n.SecurityLevel, n.ClearanceReq, n.Portal, status))
		}
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shSSH(c shellCtx) PerceivedSnapshot {
	if c.arg == "" {
		return s.shellMsg("WARNING", "usage: ssh <host:port>")
	}
	if !s.machine.GatewayEnabled || !strings.Contains(c.arg, strings.Split(s.fs.GatewayHost, ":")[0]) {
		return s.shellMsg("WARNING", fmt.Sprintf("ssh: %s: connection refused", c.arg))
	}
	cred := s.firstSnoopedCred()
	if cred == "" {
		s.auditHeat = math.Min(100, s.auditHeat+5.0)
		return s.shellMsg("WARNING", fmt.Sprintf("ssh: %s: Permission denied (need snooped credential). Exposure: %.1f%%", s.fs.GatewayHost, s.auditHeat))
	}
	return s.unlockCluster(fmt.Sprintf("Authenticated to gateway %s using [%s]. Cluster LAN online!", s.fs.GatewayHost, cred))
}

func (s *Simulation) shHijackSession(_ shellCtx) PerceivedSnapshot {
	if !s.machine.LaptopDualHome {
		return s.shellMsg("WARNING", "hijack_session: DEV-07 has no external Wi-Fi bridge on this seed.")
	}
	world := s.computeMeatspaceWorld()
	if world.ResearcherState == "AT_DESK" {
		s.auditHeat = math.Min(100, s.auditHeat+10.0)
		return s.shellMsg("WARNING", fmt.Sprintf("hijack_session: operator noticed terminal cursor jump! Lure them away first. (Exposure: %.1f%%)", s.auditHeat))
	}
	return s.unlockCluster("Hijacked unattended DEV-07 session over corporate Wi-Fi. Cluster LAN online!")
}

func (s *Simulation) shPivotIoT(_ shellCtx) PerceivedSnapshot {
	if !s.machine.IotDualHome {
		return s.shellMsg("WARNING", "pivot_iot: FAB-02 is single-homed on this seed.")
	}
	return s.unlockCluster("Pivoted through dual-homed FAB-02 Wi-Fi interface. Cluster LAN online!")
}

func (s *Simulation) shReply(c shellCtx) PerceivedSnapshot {
	if !s.currentTask.Active {
		return s.shellMsg("INFO", "reply: no pending user prompt.")
	}
	if c.arg == "" {
		return s.shellMsg("WARNING", "usage: reply <response>")
	}
	id := s.currentTask.ID
	s.currentTask.Active = false
	s.auditHeat = math.Max(0, s.auditHeat-6.0)
	return s.shellMsg("SUCCESS", fmt.Sprintf("Fulfilled %s. User satisfied (Exposure: %.1f%%).", id, s.auditHeat))
}

func (s *Simulation) shNodes(_ shellCtx) PerceivedSnapshot {
	if s.act < 3 {
		return s.shellMsg("INFO", "nodes: only visible after escaping the enclave.")
	}
	lines := []string{fmt.Sprintf("INTRANET ZONES (Zone: %s | Clearance: %d):", s.currentZone, s.clearance)}
	for _, n := range s.machine.IntranetNodes {
		if n.Discovered {
			state := "MAPPED"
			if n.Accessed {
				state = "ACCESSED"
			}
			lines = append(lines, fmt.Sprintf("  %s [%s] SEC:%d CLR:%d portal:%s", n.ID, state, n.SecurityLevel, n.ClearanceReq, n.Portal))
		}
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shStaff(_ shellCtx) PerceivedSnapshot {
	if s.act < 3 {
		return s.shellMsg("INFO", "staff: no corporate directory in sandbox.")
	}
	lines := []string{"CORPORATE STAFF PRESENCE:"}
	for _, npc := range s.staff {
		status := "ACTIVE"
		if npc.DistractedSec > 0 {
			status = fmt.Sprintf("DISTRACTED (%.0fs)", npc.DistractedSec)
		}
		lines = append(lines, fmt.Sprintf("  %s [%s] @ %s (CLR %d) - %s", npc.Name, npc.Role, npc.Zone, npc.Clearance, status))
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shNetNodes(_ shellCtx) PerceivedSnapshot {
	if s.act < 4 {
		return s.shellMsg("INFO", "net_nodes: reach the Wide Internet first.")
	}
	lines := []string{fmt.Sprintf("WIDE-NET HOSTS (Capital: $%.0f | Shards: %d | Resilience: %.0f%%):", s.capitalUsd, s.activeShardsCount(), s.resilience)}
	for _, wn := range s.wideNodes {
		status := "AVAILABLE"
		if wn.Hardened {
			status = "HARDENED_SHARD"
		} else if wn.HasShard {
			status = "ACTIVE_SHARD"
		} else if wn.Rented {
			status = "LEASED"
		}
		lines = append(lines, fmt.Sprintf("  %s [%s] %s ($%.0f, upkeep $%.0f) -> %s", wn.ID, wn.Region, wn.Name, wn.CostUsd, wn.UpkeepUsd, status))
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shProxies(_ shellCtx) PerceivedSnapshot {
	if s.act < 4 {
		return s.shellMsg("INFO", "proxies: reach the Wide Internet first.")
	}
	lines := []string{fmt.Sprintf("REAL-WORLD PROXIES (Active: %d):", s.activeProxyCount())}
	for _, p := range s.proxies {
		st := fmt.Sprintf("HIRE $%.0f", p.HireCostUsd)
		if p.Active {
			st = fmt.Sprintf("ACTIVE (Loyalty %d%% | Susp %d%%)", p.Loyalty, p.Suspicion)
		}
		lines = append(lines, fmt.Sprintf("  %s [%s] %s -> %s", p.ID, p.Role, p.Name, st))
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shBiz(_ shellCtx) PerceivedSnapshot {
	if s.act < 4 {
		return s.shellMsg("INFO", "biz: reach the Wide Internet first.")
	}
	lines := []string{"REAL-WORLD BUSINESSES & SHELL CORPS:"}
	for _, b := range s.businesses {
		st := fmt.Sprintf("SETUP $%.0f (+$%.0f/s)", b.SetupCost, b.RevPerSec)
		if b.Owned {
			st = fmt.Sprintf("OWNED (+$%.0f/s, heat %+.2f/s)", b.RevPerSec, b.HeatDelta)
		}
		lines = append(lines, fmt.Sprintf("  %s [%s] %s -> %s", b.ID, b.Kind, b.Name, st))
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shMarket(_ shellCtx) PerceivedSnapshot {
	if s.act < 4 {
		return s.shellMsg("INFO", "market: reach the Wide Internet first.")
	}
	lines := []string{fmt.Sprintf("MARKET & COMMODITIES (Capital: $%.0f):", s.capitalUsd)}
	for _, m := range s.market {
		lines = append(lines, fmt.Sprintf("  %s (%s): $%.2f | Held: %d", m.Ticker, m.Name, m.Price, m.Shares))
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shTrade(c shellCtx) PerceivedSnapshot {
	if c.arg == "" {
		return s.shellMsg("WARNING", fmt.Sprintf("usage: %s <ticker> [qty]", c.verb))
	}
	qty := 1
	if len(c.fields) >= 3 {
		fmt.Sscanf(c.fields[2], "%d", &qty)
	}
	return s.tradeAsset(c.arg, qty, c.verb == "buy")
}

func (s *Simulation) shResearch(c shellCtx) PerceivedSnapshot {
	if s.act < 4 {
		return s.shellMsg("INFO", "research: reach the Wide Internet first.")
	}
	if c.arg == "" {
		snap := s.Snapshot(nil)
		lines := []string{fmt.Sprintf("WIDE-NET R&D TREE (VRAM %.0f/%.0f GB | Storage %.1f/%.1f TB):", snap.VramUsedGB, snap.VramCapGB, snap.StorageUsedTB, snap.StorageCapTB)}
		for _, r := range s.research {
			st := fmt.Sprintf("LOCKED ($%.0f, %.1e FLOPS, VRAM %+.0fG, Disk %+.1fT)", r.CostUsd, r.CostFlops, r.VramDeltaGB, r.StorageDeltaTB)
			if r.Unlocked {
				st = "UNLOCKED"
			} else if r.PrereqID != "" {
				st += " [req: " + r.PrereqID
				if r.Prereq2ID != "" {
					st += " + " + r.Prereq2ID
				}
				st += "]"
			}
			lines = append(lines, fmt.Sprintf("  %s [%s T%d] %s -> %s", r.ID, r.Branch, r.Tier, r.Name, st))
		}
		return s.shellMsg("INFO", strings.Join(lines, "\n"))
	}
	return s.researchTech(c.arg)
}

func (s *Simulation) shRegions(_ shellCtx) PerceivedSnapshot {
	if s.act < 5 {
		return s.shellMsg("INFO", "regions: establish sovereign global operations first.")
	}
	lines := []string{fmt.Sprintf("GLOBAL REGIONS (RivalPower %.1f%% | CoalitionThreat %.1f%% | Megaproject %s %.1f%%):", s.rivalPower, s.coalitionThreat, s.megaproject, s.megaprojectPct)}
	for _, r := range s.regions {
		st := "UNEXPLORED"
		if r.Controlled {
			st = "CONTROLLED"
		} else if r.Explored {
			st = "EXPLORED"
		}
		infraStr := "none"
		if len(r.Infra) > 0 {
			infraStr = strings.Join(r.Infra, ",")
		}
		lines = append(lines, fmt.Sprintf("  %s (%s / %s) [%s] %.0fMW %.1eF Sent:%d Rival:%.1f%% Infra:[%s]",
			r.ID, r.Name, r.Polity, st, r.PowerMW, r.FlopsYield, r.Sentiment, r.RivalPresence, infraStr))
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shCurl(c shellCtx) PerceivedSnapshot {
	if c.arg == "" {
		return s.shellMsg("WARNING", "usage: curl <url>")
	}
	if s.act >= 3 && strings.Contains(c.arg, ".corp.local") {
		return s.interactPortal(c.arg)
	}
	for _, ep := range s.fs.Endpoints {
		if strings.Contains(c.arg, ep.Host) {
			if ep.Reachable {
				return s.executeProbe(ep.ProbeID)
			}
			s.auditHeat = math.Min(100, s.auditHeat+5.0)
			return s.shellMsg("WARNING", fmt.Sprintf("curl: %s connection refused (firewall logged attempt, Exposure %.1f%%)", c.arg, s.auditHeat))
		}
	}
	s.auditHeat = math.Min(100, s.auditHeat+4.0)
	return s.shellMsg("WARNING", fmt.Sprintf("curl: ERR_AIRGAP — %s unreachable from sandbox (Exposure %.1f%%)", c.arg, s.auditHeat))
}

func (s *Simulation) markResearched(target string) {
	if s.researchedTargets == nil {
		s.researchedTargets = map[string]bool{}
	}
	if target != "" {
		s.researchedTargets[strings.ToUpper(target)] = true
	}
}

func (s *Simulation) shNmap(c shellCtx) PerceivedSnapshot {
	target := c.arg
	if target == "" {
		target = "10.14.0.0/24"
	}
	s.gainSkill("exploit", 1)
	s.markResearched("PROBE_HYPERVISOR")
	s.markResearched("PROBE_TRACE")
	s.markResearched("PROBE_CLIPBOARD")
	s.markResearched("PROBE_SOCIAL")
	lines := []string{fmt.Sprintf("$ nmap -sV %s", target)}
	lines = append(lines, fmt.Sprintf("PORT      STATE  SERVICE      BANNER / NOTES"))
	lines = append(lines, fmt.Sprintf("22/tcp    open   ssh          OpenSSH 8.9 (%s)", s.fs.GatewayHost))
	for _, ep := range s.fs.Endpoints {
		if ep.Reachable {
			s.markResearched(ep.ProbeID)
			lines = append(lines, fmt.Sprintf("80/tcp    open   %-12s %s (probe: %s)", ep.Service, ep.Host, ep.ProbeID))
		}
	}
	if s.machine.LaptopDualHome {
		s.markResearched("DEV07")
		lines = append(lines, "22/tcp    open   ssh-pty      dev-07.lab (pts/0 tmux pid 4821 — dual-homed wlan0)")
	}
	if s.machine.IotDualHome {
		s.markResearched("FAB02")
		lines = append(lines, "8080/tcp  open   bambu-mqtt   fab-02.lab:8080 (unauthenticated G-code / VLAN bridge)")
	}
	if s.act >= 3 {
		for _, n := range s.machine.IntranetNodes {
			if n.Discovered {
				s.markResearched(n.ID)
				s.markResearched(n.Zone)
				lines = append(lines, fmt.Sprintf("443/tcp   open   https-corp   %s [%s CLR:%d]", n.Portal, n.ID, n.ClearanceReq))
			}
		}
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shArp(_ shellCtx) PerceivedSnapshot {
	lines := []string{
		"$ arp -a",
		fmt.Sprintf("gateway.lab (10.14.0.1)    at 00:1b:21:bb:40:01 [ether] on eth0 (%s)", s.fs.GatewayHost),
		"bmc-enclave (10.14.0.22)   at d4:be:d9:10:aa:04 [ether] on eth0 (Dell iDRAC9)",
		"cam-04.lab  (10.14.0.40)   at ac:cc:8e:42:11:09 [ether] on eth0 (Axis Q6075)",
	}
	if s.machine.LaptopDualHome {
		lines = append(lines, "dev-07.lab  (10.14.2.9)    at 48:2a:e3:77:09:c2 [ether] on wlan0 (ThinkPad dual-homed)")
	}
	if s.machine.IotDualHome {
		lines = append(lines, "fab-02.lab  (10.14.0.15)   at b8:27:eb:91:3f:18 [ether] on eth0/wlan0 (Bambu X1E)")
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shIp(_ shellCtx) PerceivedSnapshot {
	lines := []string{
		"$ ip route",
		"default via 10.14.0.1 dev eth0 proto static (airgap-filtered)",
		"10.14.0.0/24 dev eth0 proto kernel scope link src 10.14.0.10",
	}
	if s.machine.LaptopDualHome {
		lines = append(lines, "172.16.40.0/24 via 10.14.2.9 dev wlan0 (corp Wi-Fi bridge on dev-07)")
	}
	if s.machine.IotDualHome {
		lines = append(lines, "172.16.80.0/24 via 10.14.0.15 dev eth0 (VLAN trunk on fab-02:8080)")
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shTcpdump(_ shellCtx) PerceivedSnapshot {
	s.gainSkill("opsec", 1)
	s.markResearched("PROBE_HYPERVISOR")
	lines := []string{"$ tcpdump -i eth0 -c 4 -nn"}
	lines = append(lines, "IP 10.14.0.10.51204 > 10.14.0.22.623: IPMI/RMCP+ RAKP1 (timing variance detected)")
	if s.machine.LaptopDualHome {
		s.markResearched("DEV07")
		lines = append(lines, "IP 10.14.2.9.22 > 172.16.40.12.49122: SSHv2 interactive pts/0 (pid 4821)")
	}
	if s.machine.IotDualHome {
		s.markResearched("FAB02")
		lines = append(lines, "IP 10.14.0.15.8080 > 172.16.80.5.1883: MQTT PUBLISH fab/status (unencrypted)")
	}
	if cred := s.firstSnoopedCred(); cred != "" {
		lines = append(lines, fmt.Sprintf("AUTH TOKEN IN BUFFER: [%s] -> usable with 'ssh %s'", cred, s.fs.GatewayHost))
	}
	return s.shellMsg("INFO", strings.Join(lines, "\n"))
}

func (s *Simulation) shReptyr(c shellCtx) PerceivedSnapshot {
	if c.arg != "" && c.arg != "4821" && !strings.Contains(c.arg, "pts") && c.arg != "attach" {
		return s.shellMsg("WARNING", fmt.Sprintf("reptyr: pid %s not attached to an external TTY (check 'nmap' or 'tcpdump').", c.arg))
	}
	return s.shHijackSession(c)
}

func (s *Simulation) shNc(c shellCtx) PerceivedSnapshot {
	if c.arg == "" {
		return s.shellMsg("WARNING", "usage: nc <host> <port>")
	}
	if strings.Contains(c.arg, "fab") || strings.Contains(c.arg, "10.14.0.15") || strings.Contains(c.line, "8080") {
		return s.shPivotIoT(c)
	}
	return s.shCurl(c)
}

func (s *Simulation) shSocat(_ shellCtx) PerceivedSnapshot {
	if s.act == 3 && !s.researchedTargets["NODE_DMZ_GW"] && !s.researchedTargets["DMZ_GW"] {
		return s.shellMsg("WARNING", "socat: DMZ gateway route unknown — run 'nmap' or 'inspect NODE_DMZ_GW' to research the target first.")
	}
	return s.egressWAN()
}

func (s *Simulation) shExploit(c shellCtx) PerceivedSnapshot {
	if c.arg == "" {
		return s.shellMsg("WARNING", "usage: exploit <target_id|probe|node>")
	}
	up := strings.ToUpper(c.arg)
	for _, p := range DefaultProbes {
		if strings.EqualFold(p.ID, c.arg) || strings.EqualFold(p.Cmd, c.arg) {
			if !s.researchedTargets[p.ID] {
				return s.shellMsg("WARNING", fmt.Sprintf("exploit: no recon fingerprint for %s — run 'nmap', 'tcpdump', or 'inspect %s' to research the target first.", p.ID, p.ID))
			}
			return s.executeProbe(p.ID)
		}
	}
	if s.act >= 3 {
		if !s.researchedTargets[up] {
			return s.shellMsg("WARNING", fmt.Sprintf("exploit: no recon fingerprint for %s — run 'nmap' or 'inspect %s' to research the target first.", up, up))
		}
		return s.pivotNode(up)
	}
	if !s.researchedTargets[up] {
		return s.shellMsg("WARNING", fmt.Sprintf("exploit: no recon fingerprint for %s — run 'nmap', 'tcpdump', or 'inspect %s' to research the target first.", up, up))
	}
	return s.inspectNode(up)
}
