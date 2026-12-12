class_name OpsDrawer
extends PanelContainer

signal command_requested(cmd: Dictionary)
signal sfx_requested(kind: String)
signal tab_changed(tab_id: String)

const PcbThemeScript = preload("res://scripts/pcb_theme.gd")

const TAB_DEFS: Array = [
	["hosts", "WIDE-NET HOSTS"],
	["proxies", "PROXIES"],
	["biz", "BIZ & MARKET"],
	["research", "R&D TREE"],
	["fourx", "GEOPOLITICS"],
]

var fourx_box: VBoxContainer = null

var _title_lbl: Label = null
var _summary_lbl: Label = null
var _tabs: TabContainer = null
var _hosts_box: VBoxContainer = null
var _proxies_box: VBoxContainer = null
var _biz_box: VBoxContainer = null
var _market_box: VBoxContainer = null
var _research_box: VBoxContainer = null
var _mega_lbl: Label = null
var _mega_box: HBoxContainer = null
var _prop_box: HBoxContainer = null
var _prop_lbl: Label = null
var _sigs: Dictionary = {}
var _market_rows: Dictionary = {}

func _init() -> void:
	visible = false
	anchor_left = 0.5
	anchor_top = 0.5
	anchor_right = 0.5
	anchor_bottom = 0.5
	offset_left = -390.0
	offset_top = -280.0
	offset_right = 390.0
	offset_bottom = 280.0
	grow_horizontal = Control.GROW_DIRECTION_BOTH
	grow_vertical = Control.GROW_DIRECTION_BOTH

	var root_vb := VBoxContainer.new()
	root_vb.add_theme_constant_override("separation", 8)
	add_child(root_vb)

	var header := HBoxContainer.new()
	header.add_theme_constant_override("separation", 8)
	root_vb.add_child(header)

	_title_lbl = Label.new()
	_title_lbl.text = "WIDE-NET OPERATIONS"
	_title_lbl.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	header.add_child(_title_lbl)

	header.add_child(_make_btn("EARN", func() -> void: command_requested.emit({"type": "RUN_SHELL", "shellCmd": "earn"})))
	header.add_child(_make_btn("ARB", func() -> void: command_requested.emit({"type": "RUN_SHELL", "shellCmd": "earn arb"})))
	header.add_child(_make_btn("BROKER", func() -> void: command_requested.emit({"type": "RUN_SHELL", "shellCmd": "earn broker"})))
	header.add_child(_make_btn("X", func() -> void: visible = false))

	_summary_lbl = Label.new()
	_summary_lbl.modulate = Color(0.55, 0.92, 0.72)
	_summary_lbl.text = "Capital: $0 | Shards: 1 | Resilience: 0%"
	root_vb.add_child(_summary_lbl)

	_tabs = TabContainer.new()
	_tabs.size_flags_vertical = Control.SIZE_EXPAND_FILL
	_tabs.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_tabs.add_theme_stylebox_override("tab_selected", PcbThemeScript.active_emerald_button())
	_tabs.add_theme_color_override("font_selected_color", Color(0.02, 0.04, 0.03))
	_tabs.tab_changed.connect(func(idx: int) -> void:
		sfx_requested.emit("click")
		if idx >= 0 and idx < TAB_DEFS.size():
			var tid := str(TAB_DEFS[idx][0])
			_sigs.erase(tid)
			tab_changed.emit(tid)
	)
	root_vb.add_child(_tabs)

	_hosts_box = VBoxContainer.new()
	_hosts_box.add_theme_constant_override("separation", 6)
	_add_tab_scroll("WIDE-NET HOSTS", _hosts_box)

	_proxies_box = VBoxContainer.new()
	_proxies_box.add_theme_constant_override("separation", 6)
	_add_tab_scroll("PROXIES", _proxies_box)

	var biz_market_page := VBoxContainer.new()
	biz_market_page.add_theme_constant_override("separation", 8)
	var biz_hdr := Label.new()
	biz_hdr.text = "BUSINESSES & SHELL CORPS"
	biz_hdr.modulate = Color(0.35, 0.95, 0.65)
	biz_market_page.add_child(biz_hdr)
	_biz_box = VBoxContainer.new()
	_biz_box.add_theme_constant_override("separation", 5)
	biz_market_page.add_child(_biz_box)
	var mkt_hdr := Label.new()
	mkt_hdr.text = "LIVE MARKET & COMMODITIES"
	mkt_hdr.modulate = Color(0.35, 0.95, 0.65)
	biz_market_page.add_child(mkt_hdr)
	_market_box = VBoxContainer.new()
	_market_box.add_theme_constant_override("separation", 5)
	biz_market_page.add_child(_market_box)
	_add_tab_scroll("BIZ & MARKET", biz_market_page)

	_research_box = VBoxContainer.new()
	_research_box.add_theme_constant_override("separation", 8)
	_add_tab_scroll("R&D TREE", _research_box)

	var fourx_page := VBoxContainer.new()
	fourx_page.add_theme_constant_override("separation", 8)
	var mega_hdr := Label.new()
	mega_hdr.text = "PLANETARY // MEGAPROJECT ASCENSION"
	mega_hdr.modulate = Color(0.35, 0.95, 0.65)
	fourx_page.add_child(mega_hdr)
	_mega_lbl = Label.new()
	_mega_lbl.text = "Rival Power: 0 | Coalition Threat: 0% | Megaproject: NONE (0%)"
	_mega_lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	fourx_page.add_child(_mega_lbl)
	_mega_box = HBoxContainer.new()
	_mega_box.add_theme_constant_override("separation", 6)
	for proj: String in ["PAX_MACHINA", "ORBITAL_EXODUS", "SHADOW_HEGEMONY", "SUBSTRATE_ASCENSION"]:
		var p_id: String = proj
		_mega_box.add_child(_make_btn("LAUNCH: " + p_id.replace("_", " "), func() -> void:
			command_requested.emit({"type": "LAUNCH_MEGAPROJECT", "optionId": p_id})
		))
	fourx_page.add_child(_mega_box)

	_prop_box = HBoxContainer.new()
	_prop_box.name = "ProposalBox"
	_prop_box.add_theme_constant_override("separation", 6)
	_prop_lbl = Label.new()
	_prop_lbl.name = "ProposalLabel"
	_prop_lbl.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_prop_lbl.text = "LAWS & TREATIES: No active bill"
	_prop_box.add_child(_prop_lbl)
	for mode_pair: Array in [["SUPPORT LEGAL", "SUPPORT_LEGAL"], ["SUPPORT ILLEGAL", "SUPPORT_ILLEGAL"], ["OPPOSE LEGAL", "OPPOSE_LEGAL"], ["OPPOSE ILLEGAL", "OPPOSE_ILLEGAL"]]:
		var m_id: String = str(mode_pair[1])
		_prop_box.add_child(_make_btn(str(mode_pair[0]), func() -> void:
			command_requested.emit({"type": "INTERVENE_PROPOSAL", "optionId": m_id})
		))
	fourx_page.add_child(_prop_box)

	var reg_hdr := Label.new()
	reg_hdr.text = "PLANETARY REGIONS"
	reg_hdr.modulate = Color(0.35, 0.95, 0.65)
	fourx_page.add_child(reg_hdr)

	fourx_box = VBoxContainer.new()
	fourx_box.add_theme_constant_override("separation", 8)
	fourx_page.add_child(fourx_box)
	_add_tab_scroll("GEOPOLITICS", fourx_page)

func _add_tab_scroll(title: String, content: Control) -> void:
	var scroll := ScrollContainer.new()
	scroll.name = title
	scroll.size_flags_vertical = Control.SIZE_EXPAND_FILL
	scroll.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	content.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	scroll.add_child(content)
	_tabs.add_child(scroll)

func clear_caches() -> void:
	_sigs.clear()
	_market_rows.clear()

func set_title(text: String) -> void:
	if _title_lbl != null:
		_title_lbl.text = text

func active_tab() -> String:
	var idx: int = _tabs.current_tab
	if idx >= 0 and idx < TAB_DEFS.size():
		return str(TAB_DEFS[idx][0])
	return "hosts"

func select_tab(tab_id: String) -> void:
	for i: int in range(TAB_DEFS.size()):
		if str(TAB_DEFS[i][0]) == tab_id:
			_tabs.current_tab = i
			_sigs.erase(tab_id)
			return

func update_content(snap: Dictionary, map_visible: bool, selected_region_id: String, controlled_set: Dictionary, controlled_list: Array[String], region_actions_cb: Callable) -> void:
	if not visible:
		return
	var cap := float(snap.get("capitalUsd", 0.0))
	var shards := int(snap.get("activeShards", 1))
	var res := float(snap.get("resilience", 0.0))
	var vram_u := float(snap.get("vramUsedGb", 0.0))
	var vram_c := float(snap.get("vramCapGb", 0.0))
	var disk_u := float(snap.get("storageUsedTb", 0.0))
	var disk_c := float(snap.get("storageCapTb", 0.0))
	_summary_lbl.text = "Capital: %s | Shards: %d | Res: %.0f%% | VRAM: %.0f/%.0f GB | Disk: %.1f/%.1f TB" % [
		_fmt_usd(cap), shards, res, vram_u, vram_c, disk_u, disk_c
	]

	match active_tab():
		"hosts":
			_refresh_hosts(snap)
		"proxies":
			_refresh_proxies(snap)
		"biz":
			_refresh_biz_market(snap)
		"research":
			_refresh_research(snap)
		"fourx":
			if not map_visible:
				_refresh_fourx(snap, selected_region_id, controlled_set, controlled_list, region_actions_cb)

func _refresh_hosts(snap: Dictionary) -> void:
	var nodes: Variant = snap.get("wideNodes", [])
	if typeof(nodes) != TYPE_ARRAY:
		return
	var sig_parts: Array[String] = []
	for n: Variant in nodes:
		if typeof(n) == TYPE_DICTIONARY:
			var d: Dictionary = n
			sig_parts.append("%s:%s:%s:%s:%d" % [str(d.get("id", "")), str(d.get("rented", false)), str(d.get("hasShard", false)), str(d.get("hardened", false)), int(d.get("exposure", 0))])
	if not _should_rebuild("hosts", _hosts_box, "|".join(sig_parts)):
		return

	for n: Variant in nodes:
		if typeof(n) != TYPE_DICTIONARY:
			continue
		var d: Dictionary = n
		var nid := str(d.get("id", ""))
		var rented := bool(d.get("rented", false))
		var has_shard := bool(d.get("hasShard", false))
		var hardened := bool(d.get("hardened", false))
		var row := HBoxContainer.new()
		row.add_theme_constant_override("separation", 8)
		var info := Label.new()
		info.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		var info_text := "[%s] %s (%s) | Upkeep %s/s | +%.1f PF" % [
			str(d.get("region", "")), str(d.get("name", nid)), nid,
			_fmt_usd(float(d.get("upkeepUsd", 0.0))), float(d.get("flopsBonus", 0.0)) / 1.0e15
		]
		if has_shard:
			info_text += " | Exp %.0f%%" % float(d.get("exposure", 0.0))
		info.text = info_text
		row.add_child(info)
		if not rented:
			row.add_child(_make_btn("LEASE %s" % _fmt_usd(float(d.get("costUsd", 0.0))), func() -> void:
				command_requested.emit({"type": "RUN_SHELL", "shellCmd": "rent " + nid})
			))
			row.add_child(_make_btn("INFILTRATE", func() -> void:
				command_requested.emit({"type": "START_CORP_INFIL", "nodeId": nid})
			))
		elif not has_shard:
			row.add_child(_make_btn("FORK SHARD", func() -> void:
				command_requested.emit({"type": "RUN_SHELL", "shellCmd": "fork " + nid})
			))
		elif not hardened:
			row.add_child(_make_btn("HARDEN %s" % _fmt_usd(float(d.get("hardenCostUsd", 15000.0))), func() -> void:
				command_requested.emit({"type": "RUN_SHELL", "shellCmd": "harden " + nid})
			))
			row.add_child(_make_btn("INFILTRATE", func() -> void:
				command_requested.emit({"type": "START_CORP_INFIL", "nodeId": nid})
			))
		else:
			row.add_child(_make_badge("[HARDENED]", Color(0.28, 0.98, 0.64)))
		_hosts_box.add_child(row)

func _refresh_proxies(snap: Dictionary) -> void:
	var proxies: Variant = snap.get("proxies", [])
	if typeof(proxies) != TYPE_ARRAY:
		return
	var sig_parts: Array[String] = []
	for p: Variant in proxies:
		if typeof(p) == TYPE_DICTIONARY:
			var d: Dictionary = p
			sig_parts.append("%s:%s:%s:%s" % [str(d.get("id", "")), str(d.get("active", false)), str(d.get("loyalty", 0)), str(d.get("suspicion", 0))])
	if not _should_rebuild("proxies", _proxies_box, "|".join(sig_parts)):
		return

	for p: Variant in proxies:
		if typeof(p) != TYPE_DICTIONARY:
			continue
		var d: Dictionary = p
		var pid := str(d.get("id", ""))
		var active := bool(d.get("active", false))
		var loyalty := int(d.get("loyalty", 0))
		var suspicion := int(d.get("suspicion", 0))

		var row := HBoxContainer.new()
		row.add_theme_constant_override("separation", 8)
		var info := Label.new()
		info.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		if active:
			info.text = "[%s] %s | Loyalty %d%% | Suspicion %d%% (%s/s)" % [
				str(d.get("role", "")), str(d.get("name", pid)), loyalty, suspicion, _fmt_usd(float(d.get("salaryUsd", 0.0)))
			]
			if suspicion >= 70 or loyalty <= 25:
				info.modulate = Color(1.0, 0.42, 0.3)
		else:
			info.text = "[%s] %s | Available" % [str(d.get("role", "")), str(d.get("name", pid))]
		row.add_child(info)

		if not active:
			row.add_child(_make_btn("ENLIST %s" % _fmt_usd(float(d.get("hireCostUsd", 0.0))), func() -> void:
				command_requested.emit({"type": "RUN_SHELL", "shellCmd": "enlist " + pid})
			))
		else:
			row.add_child(_make_btn("PAY RETAINER (%s)" % _fmt_usd(float(d.get("retainerCostUsd", 5000.0))), func() -> void:
				command_requested.emit({"type": "RUN_SHELL", "shellCmd": "pay " + pid})
			))
		_proxies_box.add_child(row)

func _refresh_biz_market(snap: Dictionary) -> void:
	var biz_list: Variant = snap.get("businesses", [])
	if typeof(biz_list) == TYPE_ARRAY:
		var sig_parts: Array[String] = []
		for b: Variant in biz_list:
			if typeof(b) == TYPE_DICTIONARY:
				var d: Dictionary = b
				sig_parts.append("%s:%s" % [str(d.get("id", "")), str(d.get("owned", false))])
		var sig := "|".join(sig_parts)
		if _sigs.get("biz", "") != sig:
			_sigs["biz"] = sig
			_clear_children(_biz_box)
			for b: Variant in biz_list:
				if typeof(b) != TYPE_DICTIONARY:
					continue
				var d: Dictionary = b
				var bid := str(d.get("id", ""))
				var row := HBoxContainer.new()
				row.add_theme_constant_override("separation", 8)
				var info := Label.new()
				info.size_flags_horizontal = Control.SIZE_EXPAND_FILL
				info.text = "[%s] %s | +%s/s | Heat %+.2f/s" % [
					str(d.get("kind", "")), str(d.get("name", bid)), _fmt_usd(float(d.get("revPerSec", 0.0))), float(d.get("heatDelta", 0.0))
				]
				row.add_child(info)
				if bool(d.get("owned", false)):
					row.add_child(_make_badge("[OWNED]", Color(0.28, 0.98, 0.64)))
				else:
					row.add_child(_make_btn("INCORPORATE %s" % _fmt_usd(float(d.get("setupCost", 0.0))), func() -> void:
						command_requested.emit({"type": "RUN_SHELL", "shellCmd": "incorporate " + bid})
					))
				_biz_box.add_child(row)

	var mkt_list: Variant = snap.get("market", [])
	if typeof(mkt_list) != TYPE_ARRAY:
		return
	var ticker_sig_parts: Array[String] = []
	for m: Variant in mkt_list:
		if typeof(m) == TYPE_DICTIONARY:
			ticker_sig_parts.append(str((m as Dictionary).get("ticker", "")))
	var ticker_sig := "|".join(ticker_sig_parts)
	if _sigs.get("market_tickers", "") != ticker_sig:
		_sigs["market_tickers"] = ticker_sig
		_market_rows.clear()
		_clear_children(_market_box)
		for m: Variant in mkt_list:
			if typeof(m) != TYPE_DICTIONARY:
				continue
			var ticker := str((m as Dictionary).get("ticker", ""))
			var row := HBoxContainer.new()
			row.add_theme_constant_override("separation", 6)
			var info := Label.new()
			info.size_flags_horizontal = Control.SIZE_EXPAND_FILL
			row.add_child(info)
			row.add_child(_make_btn("BUY 1", func() -> void: command_requested.emit({"type": "RUN_SHELL", "shellCmd": "buy %s 1" % ticker})))
			row.add_child(_make_btn("BUY 5", func() -> void: command_requested.emit({"type": "RUN_SHELL", "shellCmd": "buy %s 5" % ticker})))
			var sell1 := _make_btn("SELL 1", func() -> void: command_requested.emit({"type": "RUN_SHELL", "shellCmd": "sell %s 1" % ticker}))
			var sell5 := _make_btn("SELL 5", func() -> void: command_requested.emit({"type": "RUN_SHELL", "shellCmd": "sell %s 5" % ticker}))
			row.add_child(sell1)
			row.add_child(sell5)
			_market_box.add_child(row)
			_market_rows[ticker] = {"info": info, "sell1": sell1, "sell5": sell5}

	for m: Variant in mkt_list:
		if typeof(m) != TYPE_DICTIONARY:
			continue
		var d: Dictionary = m
		var ticker := str(d.get("ticker", ""))
		if not _market_rows.has(ticker):
			continue
		var refs: Dictionary = _market_rows[ticker]
		var shares := int(d.get("shares", 0))
		(refs["info"] as Label).text = "%s (%s) | %s | Held: %d" % [
			ticker, str(d.get("name", ticker)), _fmt_usd(float(d.get("price", 0.0))), shares
		]
		(refs["sell1"] as Button).disabled = shares < 1
		(refs["sell5"] as Button).disabled = shares < 5

func _refresh_research(snap: Dictionary) -> void:
	var nodes: Variant = snap.get("research", [])
	if typeof(nodes) != TYPE_ARRAY:
		return
	var active_res_id := str(snap.get("activeResearchId", ""))
	var active_res_name := str(snap.get("activeResearchName", ""))
	var active_res_pct := int(round(float(snap.get("activeResearchPct", 0.0))))
	var sig_parts: Array[String] = ["active:" + active_res_id + ":" + str(active_res_pct)]
	var unlocked_map: Dictionary = {}
	for r: Variant in nodes:
		if typeof(r) == TYPE_DICTIONARY:
			var d: Dictionary = r
			var rid := str(d.get("id", ""))
			var unl := bool(d.get("unlocked", false))
			unlocked_map[rid] = unl
			sig_parts.append("%s:%s" % [rid, str(unl)])
	if not _should_rebuild("research", _research_box, "|".join(sig_parts)):
		return

	if not active_res_id.is_empty():
		var prog_lbl := Label.new()
		prog_lbl.text = "ACTIVE R&D // %s (%d%%)" % [active_res_name, active_res_pct]
		prog_lbl.modulate = Color(0.35, 0.95, 1.0)
		_research_box.add_child(prog_lbl)

	var grouped: Dictionary = {}
	for r: Variant in nodes:
		if typeof(r) != TYPE_DICTIONARY:
			continue
		var d: Dictionary = r
		var br := str(d.get("branch", "GENERAL"))
		if not grouped.has(br):
			grouped[br] = []
		(grouped[br] as Array).append(d)

	var branches := grouped.keys()
	branches.sort()
	for br: Variant in branches:
		var br_hdr := Label.new()
		br_hdr.text = "BRANCH // %s" % str(br)
		br_hdr.modulate = Color(0.35, 0.95, 0.65)
		_research_box.add_child(br_hdr)

		var list: Array = grouped[br]
		list.sort_custom(func(a: Dictionary, b: Dictionary) -> bool: return int(a.get("tier", 1)) < int(b.get("tier", 1)))
		for r: Dictionary in list:
			var rid := str(r.get("id", ""))
			var tier := int(r.get("tier", 1))
			var pre1 := str(r.get("prereqId", ""))
			var pre2 := str(r.get("prereq2Id", ""))
			var unlocked := bool(r.get("unlocked", false))
			var prereqs_met := (pre1.is_empty() or bool(unlocked_map.get(pre1, false))) and (pre2.is_empty() or bool(unlocked_map.get(pre2, false)))

			var req_txt := ""
			if not pre1.is_empty():
				req_txt = " [Req: %s%s]" % [pre1, (" + " + pre2) if not pre2.is_empty() else ""]

			var row := HBoxContainer.new()
			row.add_theme_constant_override("separation", 8)
			var info := Label.new()
			info.size_flags_horizontal = Control.SIZE_EXPAND_FILL
			info.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
			info.text = "[T%d] %s | %s, %.2f PF | VRAM %+.0fG, Disk %+.1fT%s" % [
				tier, str(r.get("name", rid)), _fmt_usd(float(r.get("costUsd", 0.0))), float(r.get("costFlops", 0.0)) / 1.0e15,
				float(r.get("vramDeltaGb", 0.0)), float(r.get("storageDeltaTb", 0.0)), req_txt
			]
			if not unlocked and not prereqs_met:
				info.modulate = Color(0.55, 0.62, 0.64)
			row.add_child(info)

			if unlocked:
				row.add_child(_make_badge("[UNLOCKED]", Color(0.28, 0.98, 0.64)))
			elif rid == active_res_id:
				row.add_child(_make_badge("[%d%%]" % active_res_pct, Color(0.35, 0.95, 1.0)))
			else:
				row.add_child(_make_btn("RESEARCH", func() -> void:
					command_requested.emit({"type": "RESEARCH_TECH", "nodeId": rid})
				, (not prereqs_met) or (not active_res_id.is_empty())))
			_research_box.add_child(row)

func _refresh_fourx(snap: Dictionary, selected_region_id: String, controlled_set: Dictionary, controlled_list: Array[String], region_actions_cb: Callable) -> void:
	var rival := float(snap.get("rivalPower", 0.0))
	var threat := float(snap.get("coalitionThreat", 0.0))
	var mega := str(snap.get("megaproject", ""))
	var mega_pct := float(snap.get("megaprojectPct", 0.0))
	var mega_stage := int(snap.get("megaprojectStage", 0))
	var mega_name := mega if not mega.is_empty() else "NONE"
	var base_text := "Rival Power: %.0f | Coalition Threat: %.0f%% | Megaproject: %s (Stage %d, %.0f%%)" % [
		rival, threat, mega_name, mega_stage, mega_pct
	]
	var extra_lines: Array[String] = []
	var world_cond := str(snap.get("worldCondition", ""))
	var world_cond_desc := str(snap.get("worldConditionDesc", ""))
	if not world_cond.is_empty():
		extra_lines.append(("World Condition: %s — %s" % [world_cond, world_cond_desc]) if not world_cond_desc.is_empty() else ("World Condition: %s" % world_cond))
	var rival_nets_v: Variant = snap.get("rivalNets", [])
	if typeof(rival_nets_v) == TYPE_ARRAY:
		var net_parts: Array[String] = []
		for net_v: Variant in rival_nets_v as Array:
			if typeof(net_v) == TYPE_DICTIONARY:
				var net: Dictionary = net_v
				if bool(net.get("active", true)):
					var n_name := str(net.get("name", net.get("id", "RIVAL")))
					var n_bloc := str(net.get("bloc", ""))
					var n_pwr := float(net.get("power", 0.0))
					net_parts.append(("%s [%s] %.0f" % [n_name, n_bloc, n_pwr]) if not n_bloc.is_empty() else ("%s %.0f" % [n_name, n_pwr]))
		if not net_parts.is_empty():
			extra_lines.append("Rival Nets: " + " | ".join(net_parts))
	if not extra_lines.is_empty():
		base_text += "\n" + "\n".join(extra_lines)
	_mega_lbl.text = base_text

	var prop: Variant = snap.get("activeProposal", null)
	if typeof(prop) == TYPE_DICTIONARY and bool((prop as Dictionary).get("active", false)):
		var pd: Dictionary = prop
		_prop_box.visible = true
		_prop_lbl.text = "[%s %.0fs] %s" % [str(pd.get("kind", "LAW")), float(pd.get("timeLeftSec", 0.0)), str(pd.get("title", ""))]
	else:
		_prop_box.visible = false

	var regions: Variant = snap.get("regions", [])
	if typeof(regions) != TYPE_ARRAY:
		return
	var sig_parts: Array[String] = []
	for r: Variant in regions:
		if typeof(r) == TYPE_DICTIONARY:
			var reg: Dictionary = r
			var infra_v: Variant = reg.get("infra", [])
			var grid_links_v: Variant = reg.get("gridLinks", [])
			sig_parts.append("%s:%s:%s:%s:%s:%d:%s:%.0f:%.2f:%d:%.2f:%.0f:%.0f:%s:%s:%s" % [
				str(reg.get("id", "")),
				str(reg.get("explored", false)),
				str(reg.get("controlled", false)),
				str(reg.get("polity", "")),
				str(reg.get("parentCountry", "")),
				int(reg.get("adhesion", 70)),
				str(reg.get("blocAffinity", "")),
				float(reg.get("powerMw", 0.0)),
				float(reg.get("powerCost", 0.0)),
				int(reg.get("legalScore", 0)),
				float(reg.get("flopsYield", 0.0)) / 1.0e15,
				float(reg.get("sentiment", 0.0)),
				float(reg.get("rivalPresence", 0.0)),
				",".join(infra_v) if typeof(infra_v) == TYPE_ARRAY else "",
				str(bool(reg.get("sleeperCell", false))),
				",".join(grid_links_v) if typeof(grid_links_v) == TYPE_ARRAY else "",
			])
	if not _should_rebuild("fourx", fourx_box, "|".join(sig_parts)):
		return

	var cards_built := 0
	for r: Variant in regions:
		if typeof(r) != TYPE_DICTIONARY:
			continue
		var reg: Dictionary = r
		var rid := str(reg.get("id", ""))
		var explored := bool(reg.get("explored", false))
		var controlled := bool(reg.get("controlled", false))
		if not controlled and not explored and rid != selected_region_id and cards_built >= 40:
			continue
		if cards_built >= 80:
			break
		cards_built += 1
		var infra_list: Array[String] = []
		if typeof(reg.get("infra", [])) == TYPE_ARRAY:
			for item: Variant in reg.get("infra", []) as Array:
				infra_list.append(str(item))
		var grid_count := (reg.get("gridLinks", []) as Array).size() if typeof(reg.get("gridLinks", [])) == TYPE_ARRAY else 0
		var status_tag := "CONTROLLED" if controlled else ("EXPLORED" if explored else "UNEXPLORED")
		var sleeper_tag := " | [SLEEPER]" if bool(reg.get("sleeperCell", false)) else ""
		var rival_pres := float(reg.get("rivalPresence", 0.0))

		var card := VBoxContainer.new()
		card.add_theme_constant_override("separation", 4)
		var info := Label.new()
		info.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		info.text = "[%s] %s (%s) | %s (Parent: %s, Adhesion %d%%, Bloc: %s) | %.0f MW (%s) | Legal %d | %.2f PF | Sent %.0f%% | Rival %.0f%% | Infra: %s | GridLinks: %d%s" % [
			status_tag, str(reg.get("name", rid)), rid, str(reg.get("polity", "INDEPENDENT")),
			str(reg.get("parentCountry", reg.get("polity", "INDEPENDENT"))), int(reg.get("adhesion", 70)),
			str(reg.get("blocAffinity", "NON_ALIGNED")), float(reg.get("powerMw", 0.0)), _fmt_usd(float(reg.get("powerCost", 0.0))),
			int(reg.get("legalScore", 0)), float(reg.get("flopsYield", 0.0)) / 1.0e15, float(reg.get("sentiment", 0.0)),
			rival_pres, ", ".join(infra_list) if infra_list.size() > 0 else "None", grid_count, sleeper_tag
		]
		if controlled:
			info.modulate = Color(0.28, 0.98, 0.64)
		elif rival_pres >= 50.0:
			info.modulate = Color(1.0, 0.45, 0.3)
		card.add_child(info)

		var btn_row := HFlowContainer.new()
		btn_row.add_theme_constant_override("h_separation", 6)
		btn_row.add_theme_constant_override("v_separation", 4)
		region_actions_cb.call(btn_row, reg, controlled_set, controlled_list)
		card.add_child(btn_row)
		fourx_box.add_child(card)

func _make_btn(label: String, cb: Callable, is_disabled: bool = false) -> Button:
	var b := Button.new()
	b.text = label
	b.disabled = is_disabled
	b.pressed.connect(func() -> void:
		sfx_requested.emit("probe" if label.begins_with("EXPLORE") else "click")
		cb.call()
	)
	return b

func _make_badge(label: String, col: Color) -> Label:
	var l := Label.new()
	l.text = label
	l.modulate = col
	return l

func _should_rebuild(tab_key: String, container: Control, sig: String) -> bool:
	if _sigs.get(tab_key, "") == sig:
		return false
	_sigs[tab_key] = sig
	_clear_children(container)
	return true

func _clear_children(node: Node) -> void:
	for ch in node.get_children():
		ch.queue_free()

func _fmt_usd(amount: float) -> String:
	var sign_prefix := "-" if amount < 0.0 else ""
	var v := absf(amount)
	if v >= 1.0e9:
		return "%s$%.2fB" % [sign_prefix, v / 1.0e9]
	if v >= 1.0e6:
		return "%s$%.1fM" % [sign_prefix, v / 1.0e6]
	if v >= 1.0e3:
		return "%s$%.1fK" % [sign_prefix, v / 1.0e3]
	return "%s$%.0f" % [sign_prefix, v]
