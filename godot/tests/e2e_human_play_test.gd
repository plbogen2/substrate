extends SceneTree

const MAX_STEPS := 270

var _failures: Array[String] = []
var _actions_taken: Array[String] = []
var _pin_prefix: String = ""
var _ingested_files: Dictionary = {}
var _pivoted_nodes: Dictionary = {}
var _opened_portals: Dictionary = {}
var _ran_ls: bool = false
var _ran_scan: bool = false
var _last_distract_step: int = -100
var _last_breach_step: int = -100
var _last_research_step: int = -100
var _last_scrub_step: int = -100
var _research_try_idx: int = 0

func _init() -> void:
	Input.use_accumulated_input = false
	call_deferred("_run")

func _assert(cond: bool, msg: String) -> void:
	if not cond:
		_failures.append(msg)
		push_error("E2E ASSERT FAILED: " + msg)

func _run() -> void:
	var packed: PackedScene = load("res://scenes/main.tscn") as PackedScene
	_assert(packed != null, "Failed to load res://scenes/main.tscn")
	if packed == null:
		quit(1)
		return

	var main: Node = packed.instantiate()
	root.add_child(main)
	await _wait_frames(6)

	# 1. Start screen: enter deterministic seed 101 and click NEW RUN
	if main._start_seed_input != null:
		main._start_seed_input.text = "101"
	var new_run_btn := _find_button_by_text(main._start_screen_modal, "NEW RUN")
	_assert(new_run_btn != null, "StartScreenModal should have NEW RUN button")
	if new_run_btn != null:
		await _click_control(new_run_btn, "Click NEW RUN")
	await _wait_frames(4)

	# Skip CRT intro
	if main._crt_intro_overlay != null and main._crt_intro_overlay.visible:
		await _press_key(KEY_SPACE, "Skip CRT intro")
		await _wait_frames(3)
		if main._crt_intro_overlay.visible and not main._crt_intro_waking:
			await _click_pos(Vector2(640.0, 360.0), "Click CRT intro")
		for _w: int in range(90):
			if not main._crt_intro_overlay.visible:
				break
			await process_frame

	if not await _wait_for_snap(main, 90):
		_assert(false, "Timed out waiting for live snapshot from substrate-sim.exe")
		_finish(main)
		return

	# Set 1.0x speed for Acts 1-3
	await _press_key(KEY_3, "Set speed 1.0x [3]")
	await _wait_frames(3)

	var max_act_reached := 1
	var ops_opened := false
	var infil_interacted := false
	var directives_enabled := false
	var mega_launched := false

	for step: int in range(MAX_STEPS):
		if main.bridge != null:
			main.bridge.poll()
		await _dismiss_any_transition_crawl(main)

		var snap: Dictionary = main._latest_snap
		var act := int(snap.get("act", 1))
		if step > 0 and step % 10 == 0:
			print("E2E_HEARTBEAT: step=%d act=%d actions=%d res=%.0f%% cap=%.0f red=%s(%.0fs) res_id=%s" % [step, act, _actions_taken.size(), float(snap.get("resilience", 0.0)), float(snap.get("capitalUsd", 0.0)), str(bool(snap.get("redAlertActive", false))), float(snap.get("redAlertSecLeft", 0.0)), str(snap.get("activeResearchId", ""))])
		if act > max_act_reached:
			print("E2E_ACT_ADVANCE: reached Act %d at step %d (%d actions)" % [act, step, _actions_taken.size()])
			_pivoted_nodes.clear()
		max_act_reached = maxi(max_act_reached, act)

		if bool(snap.get("gameOver", false)):
			print("E2E_GAME_OVER at act=%d step=%d reason=%s" % [act, step, str(snap.get("gameOverReason", ""))])
			break

		if act >= 6 or (main.end_modal != null and main.end_modal.visible) or main._cutscene_active:
			if main._cutscene_active:
				main._finish_endgame_cutscene()
				await _wait_frames(3)
			break

		# Handle CenterModal (Operator Prompt / Crisis / Proposal)
		if main._center_modal != null and main._center_modal.visible:
			var opt_btn := _find_first_action_button(main._center_modal, ["PEEK", "EXPAND"])
			if opt_btn != null:
				var opt_lbl := opt_btn.text
				await _click_control(opt_btn, "CenterModal: " + opt_lbl)
				for _cw: int in range(25):
					if main.bridge != null:
						main.bridge.poll()
					if not main._center_modal.visible:
						break
					await process_frame
				if main._center_modal.visible:
					var alt_btn := _find_button_by_text(main._center_modal, "IGNORE")
					if alt_btn == null:
						alt_btn = _find_first_action_button(main._center_modal, ["PEEK", "EXPAND", opt_lbl, "EXPLOIT"])
					if alt_btn != null:
						await _click_control(alt_btn, "CenterModal(alt): " + alt_btn.text)
						await _wait_frames(8)
				continue

		# Handle CorpInfilModal (GraphEdit reverse infiltration)
		if main._corp_infil_modal != null and main._corp_infil_modal.visible:
			infil_interacted = true
			var acted := await _step_corp_infil(main._corp_infil_modal)
			if acted:
				await _wait_frames(8)
				continue

		# Handle FileViewerPanel if open
		if main._file_viewer_panel != null and main._file_viewer_panel.visible:
			_extract_pin_prefix(main._file_viewer_panel)
			var ingest_btn := _find_button_by_text(main._file_viewer_panel, "INGEST")
			if ingest_btn != null and not ingest_btn.disabled:
				await _click_control(ingest_btn, "FileViewer: INGEST")
				await _wait_frames(6)
			var close_btn := _find_button_by_text(main._file_viewer_panel, "CLOSE")
			if close_btn != null:
				await _click_control(close_btn, "FileViewer: CLOSE")
				await _wait_frames(4)
			continue

		# Handle WebUI window if open
		if main.web_ui_window != null and main.web_ui_window.visible:
			var web_act := _find_first_action_button(main.web_ui_actions, [])
			if web_act != null:
				await _click_control(web_act, "WebUI: " + web_act.text)
				await _wait_frames(6)
			var x_btn := _find_button_by_text(main.web_ui_window, "X")
			if x_btn != null:
				await _click_control(x_btn, "WebUI: X")
				await _wait_frames(4)
			continue

		# Acts 1-3: File inspection (Acts 1-2), camera snoop, CORE & discovered nodes
		if act <= 3:
			# 0. Scrub heat if elevated
			if float(snap.get("auditHeat", 0.0)) >= 55.0:
				var core_p := _project_node_screen_pos(main, "CORE")
				await _click_pos(core_p, "Click CORE to scrub heat")
				await _wait_frames(3)
				if main._radial_menu != null and main._radial_menu.visible:
					var scrub := _find_button_by_text(main._radial_menu, "SCRUB LOGS")
					if scrub == null:
						scrub = _find_button_by_text(main._radial_menu, "COVER TRAFFIC")
					if scrub != null and not scrub.disabled:
						await _click_control(scrub, "CORE -> " + scrub.text)
						await _wait_frames(8)
						continue
					main._radial_menu.hide_menu()

			# 1. Inspect any un-ingested file in FilesTree (Acts 1-2)
			if act <= 2 and await _try_click_next_file(main):
				continue

			# 2. If camera is unencrypted & not snooped, try clicking snoop target on cam_feed_rect
			if not main._active_cam_encrypted and not main._active_cam_snooped:
				if await _try_snoop_camera(main):
					continue

			# 3. In Acts 2-3, pivot/open-portal/egress on 3D cluster/intranet nodes first
			if act >= 2:
				if await _try_act2_3_node_action(main, snap):
					continue

			# 4. Open CORE radial menu and pick highest-priority action
			var core_pos := _project_node_screen_pos(main, "CORE")
			await _click_pos(core_pos, "Click CORE (act %d)" % act)
			await _wait_frames(3)
			if main._radial_menu != null and main._radial_menu.visible:
				var picked := _pick_core_radial_action(main, act, step)
				if picked != null:
					var lbl := picked.text
					await _click_control(picked, "CORE -> " + lbl)
					await _wait_frames(4)
					if lbl == "DECODE VAULT PIN":
						await _solve_pin_dialog(main, snap)
					elif lbl == "INSPECT FILES":
						_ran_ls = true
					elif lbl == "SCAN NETWORK":
						_ran_scan = true
					elif lbl == "DISTRACT (PRINTER)":
						_last_distract_step = step
					elif lbl == "BREACH ENCLAVE":
						_last_breach_step = step
					await _wait_frames(8)
					continue
				main._radial_menu.hide_menu()

		# Act 4: Manage heat/posture, open OpsDrawer, lease/fork/harden/enlist/research
		elif act == 4:
			var heat4 := float(snap.get("auditHeat", 0.0))
			var posture4 := str(snap.get("posture", "BALANCED"))
			var red_alert := bool(snap.get("redAlertActive", false))
			var scrub_thresh := 88.0 if red_alert else 60.0
			if (heat4 >= scrub_thresh and step - _last_scrub_step >= 2) or posture4 != "STEALTH_SILO":
				var core4 := _project_node_screen_pos(main, "CORE")
				await _click_pos(core4, "Click CORE (Act 4 heat=%.0f%%)" % heat4)
				await _wait_frames(3)
				if main._radial_menu != null and main._radial_menu.visible:
					var sbtn: Button = null
					if posture4 != "STEALTH_SILO":
						sbtn = _find_button_by_text(main._radial_menu, "STEALTH_SILO")
					if sbtn == null and heat4 >= scrub_thresh:
						sbtn = _find_button_by_text(main._radial_menu, "SCRUB LOGS")
					if sbtn == null and heat4 >= scrub_thresh:
						sbtn = _find_button_by_text(main._radial_menu, "COVER TRAFFIC")
					if sbtn != null and not sbtn.disabled:
						_last_scrub_step = step
						await _click_control(sbtn, "CORE -> " + sbtn.text)
						await _wait_frames(8)
						continue
					main._radial_menu.hide_menu()
			var want_spd := 4 if heat4 < 65.0 else 3
			var target_speed_key := KEY_4 if want_spd == 4 else KEY_3
			if int(snap.get("speed", 1)) != want_spd:
				await _press_key(target_speed_key, "Set Act 4 speed %d" % want_spd)
			if main._p3_drawer != null and not main._p3_drawer.visible:
				var drawer_btn := main._p3_drawer_btn as Button
				if drawer_btn != null and drawer_btn.is_visible_in_tree():
					await _click_control(drawer_btn, "Open WIDE-NET OPS")
					ops_opened = true
					await _wait_frames(6)
			if main._p3_drawer != null and main._p3_drawer.visible:
				if await _step_ops_drawer(main._p3_drawer, snap, step):
					await _wait_frames(10)
					continue

		# Act 5: Enable Auto directives on FourXMap & launch Megaproject
		elif act == 5:
			var want5 := 5 if mega_launched else 4
			if int(snap.get("speed", 1)) != want5:
				await _press_key(KEY_5 if want5 == 5 else KEY_4, "Set Act 5 speed %d" % want5)
			if not directives_enabled and main._world_map_panel != null and main._world_map_panel.is_visible_in_tree():
				for btn_v: Variant in [main._dir_survey_btn, main._dir_expand_btn, main._dir_counter_btn]:
					if btn_v is Button and not (btn_v as Button).text.ends_with(": ON"):
						await _click_control(btn_v as Button, "Enable " + (btn_v as Button).text)
						await _wait_frames(4)
				directives_enabled = true
			if not mega_launched and main._p3_drawer != null:
				if not main._p3_drawer.visible and main._p3_drawer_btn != null:
					await _click_control(main._p3_drawer_btn, "Open GLOBAL OPS")
					await _wait_frames(5)
				if main._p3_drawer.visible:
					main._p3_drawer.select_tab("fourx")
					await _wait_frames(4)
					var launch_btn := _find_button_prefix(main._p3_drawer, "LAUNCH:")
					if launch_btn != null and not launch_btn.disabled:
						await _click_control(launch_btn, "Click " + launch_btn.text)
						mega_launched = true
						await _wait_frames(6)
						var close_x := _find_button_by_text(main._p3_drawer, "X")
						if close_x != null:
							await _click_control(close_x, "Close GLOBAL OPS")
							await _wait_frames(4)
						continue

		await _wait_frames(12)

	var res_unl := 0
	for r_v: Variant in main._latest_snap.get("research", []):
		if typeof(r_v) == TYPE_DICTIONARY and bool((r_v as Dictionary).get("unlocked", false)):
			res_unl += 1
	print("E2E_FULL_RUN SUMMARY: max_act=%d actions=%d ops_opened=%s infil=%s directives=%s mega=%s cap=%.0f shards=%d res=%.0f%% pf=%.1f res_unl=%d res_id=%s(%.0f%%)" % [
		max_act_reached, _actions_taken.size(), str(ops_opened), str(infil_interacted), str(directives_enabled), str(mega_launched),
		float(main._latest_snap.get("capitalUsd", 0.0)),
		int(main._latest_snap.get("activeShards", 0)),
		float(main._latest_snap.get("resilience", 0.0)),
		float(main._latest_snap.get("computeFlops", 0.0)) / 1.0e15,
		res_unl,
		str(main._latest_snap.get("activeResearchId", "")),
		float(main._latest_snap.get("activeResearchPct", 0.0)),
	])
	for i: int in range(mini(75, _actions_taken.size())):
		print("  [%02d] %s" % [i + 1, _actions_taken[i]])
	print("  --- LAST 20 ACTIONS ---")
	var tail_start := maxi(0, _actions_taken.size() - 20)
	for i: int in range(tail_start, _actions_taken.size()):
		print("  [%02d] %s" % [i + 1, _actions_taken[i]])

	_assert(max_act_reached >= 2, "Real UI playthrough should progress beyond Act 1 (reached Act %d)" % max_act_reached)
	_finish(main)

func _dismiss_any_transition_crawl(main: Node) -> void:
	if main._crt_intro_overlay != null and main._crt_intro_overlay.visible and not main._crt_intro_waking:
		await _press_key(KEY_SPACE, "Skip transition crawl")
		for _w: int in range(45):
			if not main._crt_intro_overlay.visible:
				break
			await process_frame

func _try_click_next_file(main: Node) -> bool:
	var tree: Tree = main.files_tree
	if tree == null or not tree.is_visible_in_tree() or tree.get_root() == null:
		return false
	var target := _find_uningested_tree_item(tree.get_root())
	if target == null:
		return false
	var fname := target.get_text(0)
	_ingested_files[fname] = true
	var rect := tree.get_item_area_rect(target)
	var pt := tree.get_global_rect().position + rect.get_center()
	await _click_pos(pt, "Select file: " + fname)
	await _wait_frames(2)
	await _click_pos(pt, "Open file: " + fname)
	await _wait_frames(8)
	return true

func _find_uningested_tree_item(item: TreeItem) -> TreeItem:
	if item == null:
		return null
	var meta: Variant = item.get_metadata(0)
	var txt := item.get_text(0)
	if meta != null and not str(meta).is_empty() and not txt.begins_with("[LOCKED") and not _ingested_files.has(txt):
		return item
	var ch := item.get_first_child()
	while ch != null:
		var found := _find_uningested_tree_item(ch)
		if found != null:
			return found
		ch = ch.get_next()
	return null

func _extract_pin_prefix(panel: Control) -> void:
	_extract_pin_prefix_rec(panel)

func _extract_pin_prefix_rec(node: Node) -> void:
	for ch: Node in node.get_children():
		if ch is TextEdit or ch is RichTextLabel or ch is Label:
			var txt := ""
			if ch is TextEdit:
				txt = (ch as TextEdit).text
			elif ch is RichTextLabel:
				txt = (ch as RichTextLabel).text
			elif ch is Label:
				txt = (ch as Label).text
			var re := RegEx.new()
			re.compile("(?i)(?:PIN prefix:|PIN_PREFIX=)\\s*(\\d{2})")
			var m := re.search(txt)
			if m != null:
				_pin_prefix = m.get_string(1)
		_extract_pin_prefix_rec(ch)

func _try_snoop_camera(main: Node) -> bool:
	var cam_rect: Control = main.cam_feed_rect
	if cam_rect == null or not cam_rect.is_visible_in_tree():
		return false
	var r := cam_rect.get_global_rect()
	for gy: float in [0.35, 0.5, 0.65, 0.8]:
		for gx: float in [0.25, 0.45, 0.65, 0.85]:
			var local_pt := Vector2(r.size.x * gx, r.size.y * gy)
			if main._is_pos_on_snoop_target(local_pt):
				await _click_pos(r.position + local_pt, "Snoop camera password")
				await _wait_frames(8)
				return true
	return false

func _pick_core_radial_action(main: Node, act: int, step: int) -> Button:
	var menu: Control = main._radial_menu
	var b := _find_button_prefix(menu, "DECODE VAULT PIN")
	if b != null and not b.disabled:
		return b
	b = _find_button_prefix(menu, "[FOUND]")
	if b != null and not b.disabled:
		return b
	if not _ran_ls:
		b = _find_button_by_text(menu, "INSPECT FILES")
		if b != null and not b.disabled:
			return b
	if not _ran_scan:
		b = _find_button_by_text(menu, "SCAN NETWORK")
		if b != null and not b.disabled:
			return b
	if act == 2 and step - _last_breach_step >= 8:
		b = _find_button_by_text(menu, "BREACH ENCLAVE")
		if b != null and not b.disabled:
			return b
	if step - _last_distract_step >= 8:
		b = _find_button_by_text(menu, "DISTRACT (PRINTER)")
		if b != null and not b.disabled:
			return b
	b = _find_button_by_text(menu, "SCRUB LOGS")
	if b != null and not b.disabled:
		return b
	b = _find_button_by_text(menu, "SCAN NETWORK")
	if b != null and not b.disabled:
		return b
	return null

func _solve_pin_dialog(main: Node, snap: Dictionary) -> void:
	for ch: Node in main.get_children():
		if ch is ConfirmationDialog and (ch as ConfirmationDialog).visible:
			var dlg := ch as ConfirmationDialog
			var clue_3d := str(snap.get("labCodeClue3D", ""))
			var suffix := clue_3d.substr(clue_3d.length() - 2, 2) if clue_3d.length() >= 2 else "42"
			var prefix := _pin_prefix if _pin_prefix.length() == 2 else "42"
			var le := _find_line_edit(dlg)
			if le != null:
				le.text = prefix + suffix
			var ok_btn := dlg.get_ok_button()
			if ok_btn != null:
				var vp: Viewport = ok_btn.get_viewport()
				var pos := ok_btn.get_global_rect().get_center()
				await _click_pos_in_vp(vp, pos, "Submit Vault PIN: " + prefix + suffix)
			if is_instance_valid(dlg) and dlg.visible:
				dlg.confirmed.emit()
				dlg.hide()
				dlg.queue_free()
			return

func _try_act2_3_node_action(main: Node, snap: Dictionary) -> bool:
	var act := int(snap.get("act", 1))
	var key := "intranetNodes" if act >= 3 else "clusterNodes"
	var nodes_v: Variant = snap.get(key, [])
	if typeof(nodes_v) != TYPE_ARRAY:
		return false
	var nodes: Array = nodes_v as Array
	# Priority 1: EGRESS WAN on DMZ/EGRESS node in Act 3 once clearance >= 3
	var clr := int(snap.get("clearance", 0))
	var cur_zone := str(snap.get("currentZone", ""))
	if act >= 3 and clr >= 3:
		for n_v: Variant in nodes:
			if typeof(n_v) != TYPE_DICTIONARY:
				continue
			var nd: Dictionary = n_v
			var nid := str(nd.get("id", ""))
			var role := str(nd.get("role", ""))
			var zone := str(nd.get("zone", ""))
			if nid == "NODE_DMZ_GW" or nid == "DMZ_GW" or role == "EGRESS" or zone == "DMZ_GW":
				if cur_zone != "DMZ_GW" and not _pivoted_nodes.has(nid):
					if await _click_node_and_pick(main, nid, ["PIVOT"]):
						_pivoted_nodes[nid] = true
						return true
				if await _click_node_and_pick(main, nid, ["EGRESS WAN"]):
					return true
	# Priority 2: OPEN PORTAL on nodes with unvisited portal
	for n_v: Variant in nodes:
		if typeof(n_v) != TYPE_DICTIONARY:
			continue
		var nd: Dictionary = n_v
		var nid := str(nd.get("id", ""))
		var portal := str(nd.get("portal", ""))
		if not portal.is_empty() and not _opened_portals.has(portal):
			if await _click_node_and_pick(main, nid, ["OPEN PORTAL"]):
				_opened_portals[portal] = true
				return true
	# Priority 3: PIVOT to unvisited nodes
	for n_v: Variant in nodes:
		if typeof(n_v) != TYPE_DICTIONARY:
			continue
		var nd: Dictionary = n_v
		var nid := str(nd.get("id", ""))
		if nid.is_empty() or _pivoted_nodes.has(nid):
			continue
		if await _click_node_and_pick(main, nid, ["PIVOT"]):
			_pivoted_nodes[nid] = true
			return true
	return false

func _click_node_and_pick(main: Node, nid: String, labels: Array[String]) -> bool:
	var pos := _project_node_screen_pos(main, nid)
	await _click_pos(pos, "Click 3D node: " + nid)
	await _wait_frames(3)
	if main._radial_menu != null and main._radial_menu.visible:
		for lbl: String in labels:
			var btn := _find_button_by_text(main._radial_menu, lbl)
			if btn != null and not btn.disabled:
				await _click_control(btn, "%s -> %s" % [nid, btn.text])
				await _wait_frames(8)
				return true
		main._radial_menu.hide_menu()
	else:
		_pivoted_nodes[nid] = true
	return false

func _step_ops_drawer(drawer: Node, snap: Dictionary, step: int) -> bool:
	var cap := float(snap.get("capitalUsd", 0.0))
	if cap < 40000.0:
		for earn_lbl: String in ["BROKER", "ARB", "EARN"]:
			var ebtn := _find_button_by_text(drawer, earn_lbl)
			if ebtn != null and not ebtn.disabled:
				await _click_control(ebtn, "OpsDrawer: " + earn_lbl)
				return true
	var active_res := str(snap.get("activeResearchId", ""))
	if active_res.is_empty() and step - _last_research_step >= 2:
		drawer.select_tab("research")
		await _wait_frames(3)
		var rbtns := _find_all_buttons_prefix(drawer, "RESEARCH")
		if not rbtns.is_empty():
			var idx := _research_try_idx % rbtns.size()
			_research_try_idx += 1
			_last_research_step = step
			await _click_control(rbtns[idx], "OpsDrawer[research]: RESEARCH #%d" % idx)
			return true
	var shards := int(snap.get("activeShards", 1))
	var res := float(snap.get("resilience", 0.0))
	if shards >= 4 and res >= 80.0 and cap < 150000.0:
		var b_btn := _find_button_by_text(drawer, "BROKER")
		if b_btn != null and not b_btn.disabled:
			await _click_control(b_btn, "OpsDrawer: BROKER")
			return true
	var owned_biz := 0
	for b_v: Variant in snap.get("businesses", []):
		if typeof(b_v) == TYPE_DICTIONARY and bool((b_v as Dictionary).get("owned", false)):
			owned_biz += 1
	var active_px := 0
	for p_v: Variant in snap.get("proxies", []):
		if typeof(p_v) == TYPE_DICTIONARY and bool((p_v as Dictionary).get("active", false)):
			active_px += 1
	for tid: String in ["hosts", "biz", "proxies", "research"]:
		drawer.select_tab(tid)
		await _wait_frames(3)
		var prefixes: Array = ["FORK SHARD", "LEASE", "HARDEN"]
		if owned_biz < 1:
			prefixes.append("INCORPORATE")
		if active_px < 1:
			prefixes.append("ENLIST")
		for prefix_v: Variant in prefixes:
			var btn := _find_button_prefix(drawer, str(prefix_v))
			if btn != null and not btn.disabled:
				await _click_control(btn, "OpsDrawer[%s]: %s" % [tid, btn.text])
				return true
	var earn := _find_button_by_text(drawer, "BROKER")
	if earn == null:
		earn = _find_button_by_text(drawer, "EARN")
	if earn != null and not earn.disabled:
		await _click_control(earn, "OpsDrawer: " + earn.text)
		return true
	return false

func _step_corp_infil(modal: Node) -> bool:
	var btn := _find_button_prefix(modal, "SPOOF")
	if btn != null and not btn.disabled:
		await _click_control(btn, "CorpInfil: " + btn.text)
		return true
	return false

func _project_node_screen_pos(main: Node, node_id: String) -> Vector2:
	if main.net_camera != null:
		var world_pos := Vector3.ZERO
		if node_id == "CORE" and main.core_monolith_b != null:
			world_pos = main.core_monolith_b.global_position
		elif main.cluster_root != null:
			var found_body := _find_pick_body(main.cluster_root, node_id)
			if found_body != null:
				world_pos = found_body.global_position
		var vp_pos: Vector2 = main.net_camera.unproject_position(world_pos)
		var mvc := main.get_node_or_null("MatrixViewportContainer") as Control
		if mvc != null:
			return mvc.get_global_rect().position + vp_pos
	return Vector2(640.0, 360.0)

func _find_pick_body(root_3d: Node, node_id: String) -> Node3D:
	for ch: Node in root_3d.get_children():
		if ch is Node3D and ch.has_meta("node_data"):
			var nd: Variant = ch.get_meta("node_data")
			if typeof(nd) == TYPE_DICTIONARY and str((nd as Dictionary).get("id", "")) == node_id:
				return ch as Node3D
		var nested := _find_pick_body(ch, node_id)
		if nested != null:
			return nested
	return null

func _finish(main: Node) -> void:
	if main.bridge != null:
		main.bridge.stop()
	main.queue_free()
	await process_frame
	if _failures.size() > 0:
		printerr("E2E HUMAN PLAY TEST FAILED (%d errors):" % _failures.size())
		for f: String in _failures:
			printerr("  - " + f)
		quit(1)
		return
	print("E2E_HUMAN_PLAY_TEST: ALL ASSERTIONS PASSED")
	quit(0)

func _wait_frames(n: int) -> void:
	for _i: int in range(n):
		await process_frame

func _wait_for_snap(main: Node, max_frames: int) -> bool:
	for _i: int in range(max_frames):
		if main.bridge != null:
			main.bridge.poll()
		if not main._latest_snap.is_empty():
			return true
		await process_frame
	return false

func _click_control(ctrl: Control, label: String) -> void:
	if not is_instance_valid(ctrl):
		return
	var p: Node = ctrl.get_parent()
	while p != null:
		if p is ScrollContainer:
			(p as ScrollContainer).ensure_control_visible(ctrl)
			await _wait_frames(2)
			if not is_instance_valid(ctrl):
				return
		p = p.get_parent()
	await _click_pos(ctrl.get_global_rect().get_center(), label)

func _click_pos(pos: Vector2, label: String) -> void:
	await _click_pos_in_vp(root, pos, label)

func _click_pos_in_vp(vp: Viewport, pos: Vector2, label: String) -> void:
	_actions_taken.append(label)
	var motion := InputEventMouseMotion.new()
	motion.position = pos
	motion.global_position = pos
	vp.push_input(motion, true)
	await process_frame

	var down := InputEventMouseButton.new()
	down.button_index = MOUSE_BUTTON_LEFT
	down.button_mask = MOUSE_BUTTON_MASK_LEFT
	down.pressed = true
	down.position = pos
	down.global_position = pos
	vp.push_input(down, true)
	await process_frame

	var up := InputEventMouseButton.new()
	up.button_index = MOUSE_BUTTON_LEFT
	up.button_mask = 0
	up.pressed = false
	up.position = pos
	up.global_position = pos
	vp.push_input(up, true)
	await process_frame

func _press_key(keycode: Key, label: String) -> void:
	_actions_taken.append(label)
	var down := InputEventKey.new()
	down.keycode = keycode
	down.pressed = true
	root.push_input(down, true)
	await process_frame

	var up := InputEventKey.new()
	up.keycode = keycode
	up.pressed = false
	root.push_input(up, true)
	await process_frame

func _find_line_edit(root_node: Node) -> LineEdit:
	if root_node == null:
		return null
	for ch: Node in root_node.get_children():
		if ch is LineEdit and (ch as LineEdit).is_visible_in_tree():
			return ch as LineEdit
		var found := _find_line_edit(ch)
		if found != null:
			return found
	return null

func _find_button_by_text(root_node: Node, exact: String) -> Button:
	if root_node == null:
		return null
	for ch: Node in root_node.get_children():
		if ch is Button and (ch as Button).is_visible_in_tree() and (ch as Button).text == exact:
			return ch as Button
		var found := _find_button_by_text(ch, exact)
		if found != null:
			return found
	return null

func _find_all_buttons_prefix(root_node: Node, prefix: String) -> Array[Button]:
	var out: Array[Button] = []
	if root_node == null:
		return out
	for ch: Node in root_node.get_children():
		if ch is Button and (ch as Button).is_visible_in_tree() and not (ch as Button).disabled and (ch as Button).text.begins_with(prefix):
			out.append(ch as Button)
		out.append_array(_find_all_buttons_prefix(ch, prefix))
	return out

func _find_button_prefix(root_node: Node, prefix: String) -> Button:
	if root_node == null:
		return null
	for ch: Node in root_node.get_children():
		if ch is Button and (ch as Button).is_visible_in_tree() and (ch as Button).text.begins_with(prefix):
			return ch as Button
		var found := _find_button_prefix(ch, prefix)
		if found != null:
			return found
	return null

func _find_first_action_button(root_node: Node, exclude: Array[String]) -> Button:
	if root_node == null:
		return null
	for ch: Node in root_node.get_children():
		if ch is Button and (ch as Button).is_visible_in_tree() and not (ch as Button).disabled:
			if not ((ch as Button).text in exclude):
				return ch as Button
		var found := _find_first_action_button(ch, exclude)
		if found != null:
			return found
	return null
