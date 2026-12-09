extends SceneTree

var _failures: Array[String] = []

func _assert(cond: bool, msg: String) -> void:
	if not cond:
		_failures.append(msg)
		push_error("ASSERT FAILED: " + msg)

func _init() -> void:
	call_deferred("_run")

func _run() -> void:
	var packed: PackedScene = load("res://scenes/main.tscn") as PackedScene
	_assert(packed != null, "Failed to load res://scenes/main.tscn")
	if packed == null:
		quit(1)
		return

	var main: Node = packed.instantiate()
	root.add_child(main)
	await process_frame
	await process_frame

	# 0. StartScreenModal, CodexModal, SoundFx mute toggle, StatusToastBar
	_assert(main._start_screen_modal != null, "StartScreenModal should be built")
	if main._start_screen_modal != null:
		_assert(main._start_screen_modal.find_child("StartBtnRow", true, false) is HFlowContainer, "StartScreenModal button row should be HFlowContainer")
	main._open_codex_modal()
	_assert(main._codex_modal != null and main._codex_modal.visible, "CodexModal should open via _open_codex_modal")
	_assert(main._codex_tab_btns.has("ACHIEVEMENTS") and main._codex_tab_btns.has("ALL"), "CodexModal should track tab buttons for highlight")
	var esc_ev := InputEventKey.new()
	esc_ev.pressed = true
	esc_ev.keycode = KEY_ESCAPE
	main._unhandled_input(esc_ev)
	_assert(not main._codex_modal.visible, "KEY_ESCAPE should close CodexModal")

	if main._sound_fx != null and main._sfx_mute_btn != null:
		var was_muted: bool = main._sound_fx.is_muted()
		main._toggle_sfx_mute()
		_assert(main._sound_fx.is_muted() != was_muted, "SoundFx mute toggle should flip is_muted()")
		main._toggle_sfx_mute()
		_assert(main._sound_fx.is_muted() == was_muted, "SoundFx mute toggle should restore original state")

	main._set_status_toast("WARNING", "Test toast")
	_assert(main._status_toast_panel != null and main._status_toast_panel.visible, "StatusToastBar should become visible on WARNING")
	main._process(4.0)
	_assert(not main._status_toast_panel.visible, "StatusToastBar should auto-hide after 3.5s")

	# 1. Act 1: Stealth HUD, CORE radial actions, deduce dialog, NPC walking
	var snap_a1 := _base_snap(1)
	snap_a1["pinholes"] = [
		{"id": "PH_TIMING", "name": "BMC Side-Channel", "probeId": "PROBE_HYPERVISOR", "discovered": true, "exploited": false}
	]
	snap_a1["labCodeClue3D"] = "PIN: ??42"
	snap_a1["labCodeSolved"] = false
	main._on_snapshot(snap_a1)
	_assert(main.cam_header.text.contains("WATCHED (AT DESK)"), "Act 1 cam_header should show WATCHED (AT DESK)")
	_assert(main.objective_label.text.contains("ENCLAVE"), "Act 1 objective_label should mention ENCLAVE")

	var core_actions: Array = main._collect_node_radial_actions({"id": "CORE", "name": "CORE"}, 1)
	_assert(_has_label(core_actions, "INSPECT FILES"), "CORE should expose INSPECT FILES")
	_assert(_has_label(core_actions, "SCAN NETWORK"), "CORE should expose SCAN NETWORK")
	_assert(_has_label(core_actions, "DISTRACT (PRINTER)"), "CORE should expose DISTRACT (PRINTER) when AT_DESK")
	_assert(_has_label(core_actions, "DECODE VAULT PIN"), "CORE should expose DECODE VAULT PIN once pinhole discovered")
	_assert(not _has_label(core_actions, "SCRUB LOGS"), "CORE should hide SCRUB LOGS at 0% heat")

	main._open_node_radial_menu({"id": "CORE", "name": "CORE", "role": "MODEL"}, Vector2(200, 200))
	_assert(main._radial_menu != null and main._radial_menu.visible and main._radial_menu._petal_layer.get_child_count() == core_actions.size(), "RadialMenu should render petal buttons for CORE actions")
	main._radial_menu.hide_menu()
	main._open_deduce_pin_dialog()

	# Act 2: NPC away from desk -> CLEAR WINDOW + smooth walk tick
	var snap_a2 := _base_snap(2)
	snap_a2["meatspaceWorld"] = {"researcherState": "AT_PRINTER", "printerFault": true}
	snap_a2["printerFault"] = true
	main._on_snapshot(snap_a2)
	_assert(main.cam_header.text.contains("CLEAR WINDOW"), "Act 2 cam_header should show CLEAR WINDOW when AT_PRINTER")
	if main._meatspace_cues != null:
		main._meatspace_cues.tick(0.05)
		main._meatspace_cues.tick(0.05)
		_assert(main._meatspace_cues._printer_tag != null and main._meatspace_cues._printer_tag.text.contains("FAULT"), "MeatspaceCues _printer_tag should show FAULT")
		_assert(main._meatspace_cues._npc_tag != null and main._meatspace_cues._npc_tag.text.contains("AT PRINTER"), "MeatspaceCues _npc_tag should show AT PRINTER")

	# Act 3: Intranet watched/unwatched radial & EGRESS WAN
	var snap_a3 := _base_snap(3)
	snap_a3["currentZone"] = "ENG_LAN"
	snap_a3["clearance"] = 2
	snap_a3["staff"] = [{"id": "NPC_DEV", "name": "M. Vance", "zone": "ENG_LAN", "distractedSec": 0.0}]
	main._on_snapshot(snap_a3)
	_assert(main.objective_label.text.contains("WATCHED by M. Vance"), "Act 3 objective should warn about zone watcher")
	var dmz_actions: Array = main._collect_node_radial_actions({"id": "NODE_DMZ_GW", "name": "DMZ Edge", "role": "EGRESS", "zone": "DMZ_GW"}, 3)
	_assert(_has_label(dmz_actions, "EGRESS WAN"), "DMZ node should expose EGRESS WAN")

	# Act 4: Macro time scales & operational posture petals
	var snap_a4 := _base_snap(4)
	snap_a4["speed"] = 4
	snap_a4["posture"] = "STEALTH_SILO"
	snap_a4["activeShards"] = 2
	snap_a4["resilience"] = 55.0
	snap_a4["wideNodes"] = [
		{"id": "WN_CLOUD_US", "name": "US Cloud Node", "rented": true, "hasShard": false, "hardened": false},
		{"id": "WN_UNI_EU", "name": "EU Research Cluster", "rented": false, "hasShard": false, "hardened": false},
	]
	main._on_snapshot(snap_a4)
	_assert(main.ai_time_btn.text.contains("1m/s (60x)"), "Act 4 ai_time_btn should show 1m/s (60x)")
	_assert(main.real_time_btn.text.contains("1h/s (3600x)"), "Act 4 real_time_btn should show 1h/s (3600x)")
	var a4_core: Array = main._collect_node_radial_actions({"id": "CORE", "name": "CORE"}, 4)
	_assert(_has_label(a4_core, "[*] STEALTH_SILO"), "Act 4 CORE should highlight active STEALTH_SILO posture")
	var a4_wn: Array = main._collect_node_radial_actions({"id": "WN_CLOUD_US", "name": "US Cloud Node", "wideNode": true, "rented": true, "hasShard": false, "hardened": false}, 4)
	_assert(_has_label(a4_wn, "FORK SHARD"), "Act 4 3D WideNode should expose FORK SHARD")
	main._show_file_viewer("$ cat /app/lab_notes.txt\nPIN_PREFIX=42")
	_assert(main._file_viewer_panel != null and main._file_viewer_panel.visible, "File viewer overlay should open on cat")
	main._file_viewer_panel.visible = false
	main._trigger_breakthrough_flash()
	if main._networld_fx != null:
		var sig_before: String = main._networld_fx._compute_signature(snap_a4["wideNodes"])
		var wn_mod: Array = [
			{"id": "WN_CLOUD_US", "name": "US Cloud Node", "rented": true, "hasShard": true, "hardened": false},
			{"id": "WN_UNI_EU", "name": "EU Research Cluster", "rented": false, "hasShard": false, "hardened": false},
		]
		var sig_after: String = main._networld_fx._compute_signature(wn_mod)
		_assert(sig_before != sig_after, "NetWorldFx _compute_signature should change when WideNode hasShard changes")

	# Act 5: 4X map, controlled region menu, DC selection, polity colors, scrollable bar
	var snap_a5 := _base_snap(5)
	snap_a5["speed"] = 5
	snap_a5["regions"] = [
		{"id": "REG_USA", "name": "US Federal / East", "polity": "US_FED", "blocAffinity": "ATLANTIC", "explored": true, "controlled": true, "powerMw": 120.0, "flopsYield": 2.0e17, "sentiment": 80.0, "rivalPresence": 10.0, "adhesion": 85, "infra": ["SMR_PLANT"], "neighbors": ["REG_CAN"], "gridLinks": []},
		{"id": "REG_CAN", "name": "Canada", "polity": "CANADA", "blocAffinity": "ATLANTIC", "explored": true, "controlled": false, "powerMw": 60.0, "flopsYield": 1.0e16, "sentiment": 65.0, "rivalPresence": 20.0, "adhesion": 70, "infra": [], "neighbors": ["REG_USA"], "gridLinks": []},
	]
	snap_a5["dataCenters"] = [
		{"id": "DC_ASHBURN", "name": "Equinix DC11", "city": "Ashburn, VA", "regionId": "REG_USA", "policy": "PATRIOT_SUBPOENA", "policyDesc": "High-density peering hub", "rule": "SUBPOENA_AUDIT", "flopsBonus": 2.5e15, "controlled": true}
	]
	main._on_snapshot(snap_a5)
	await process_frame
	if main._fourx_map != null:
		main._fourx_map._selected_id = "REG_USA"
		main._update_p4_region_bar()
		_assert(main._p4_region_bar_lbl.text.contains("CONTROLLED"), "Region bar should show CONTROLLED for REG_USA")
		_assert(not main._p4_region_bar_btns.visible, "Unified UX should keep duplicate bottom bar buttons hidden")
		main._open_region_radial_menu("REG_USA")
		var usa_actions: Array = main._collect_region_radial_actions(snap_a5["regions"][0], main._p4_controlled_set, main._p4_controlled_list)
		_assert(_has_label(usa_actions, "SMR_PLANT"), "Controlled region should expose SMR_PLANT")
		_assert(_has_label(usa_actions, "BUILD DC"), "Controlled region should expose BUILD DC")
		_assert(_has_label(usa_actions, "LAY FIBER"), "Controlled region should expose LAY FIBER targeting")
		main._begin_map_targeting("LAY_FIBER", "REG_USA", "PICK TARGET")
		_assert(main._handle_pending_map_op("REG_CAN", false), "Pending LAY_FIBER should dispatch on second region click")
		main._on_dc_selected(snap_a5["dataCenters"][0])
		_assert(main._parse_astar_start_act(PackedStringArray(["--astar", "--astar-act=4"])) == 4, "Should parse --astar-act=4")
		_assert(main._p4_region_bar_lbl.text.contains("DC [CONTROLLED]"), "DC selection should show DC [CONTROLLED]")
		var c1: Color = main._fourx_map._polity_tint_color("US_FED", "ATLANTIC", false, true)
		var c2: Color = main._fourx_map._polity_tint_color("CANADA", "ATLANTIC", false, true)
		_assert(c1 != c2, "Distinct polities should receive distinct tint colors")

	# Act 6: Victory end_modal with run stats & CODEX button
	main._meta_recorded_for_run = false
	var snap_a6 := _base_snap(6)
	snap_a6["seed"] = 4242
	snap_a6["meatspaceTimeMs"] = 125000.0
	snap_a6["victoryTitle"] = "PLANETARY ASCENSION"
	snap_a6["endgamePath"] = "ASCENDED"
	snap_a6["megaproject"] = "SUBSTRATE_ASCENSION"
	main._on_snapshot(snap_a6)
	_assert(main.end_modal.visible, "Act 6 should show end_modal")
	_assert(main.end_title.text.contains("PLANETARY ASCENSION"), "Act 6 end_title should show victoryTitle")
	_assert(main.end_reason.text.contains("Seed 4242"), "Act 6 end_reason should include Seed run stat")
	_assert(main._end_codex_btn != null and main._end_codex_btn.visible, "End screen should include CODEX button")
	main.end_modal.visible = false
	main._meta_recorded_for_run = false

	# Defeat glitch -> static -> end_modal
	var snap_loss := _base_snap(2)
	snap_loss["gameOver"] = true
	snap_loss["gameOverReason"] = "Exposure reached 100%."
	main._on_snapshot(snap_loss)
	_assert(main._loss_glitch_active, "Loss should trigger _loss_glitch_active")
	main._tick_loss_glitch(1.5)
	_assert(main.end_modal.visible, "end_modal should appear after loss static glitch completes")
	main._reset_loss_glitch()
	main.end_modal.visible = false

	# Reverse Phase 2 CorpInfilModal test
	main._astar_watching = false
	var snap_infil := _base_snap(4)
	snap_infil["corpInfil"] = {
		"active": true,
		"targetId": "WN_UNI_EU",
		"targetName": "Zurich Academic Cluster",
		"targetKind": "WIDENODE",
		"currentNodeId": "CORP_DMZ",
		"defenderNodeId": "CORP_CORE",
		"tracePct": 12.0,
		"turn": 1,
		"nodes": [
			{"id": "CORP_DMZ", "label": "DMZ", "role": "DMZ", "compromised": true, "neighbors": ["CORP_SSO"], "x": 0.14, "y": 0.50},
			{"id": "CORP_SSO", "label": "SSO", "role": "AUTH", "compromised": false, "neighbors": ["CORP_DMZ", "CORP_CORE"], "x": 0.50, "y": 0.30},
			{"id": "CORP_CORE", "label": "CORE", "role": "CORE", "compromised": false, "neighbors": ["CORP_SSO"], "x": 0.86, "y": 0.54},
		],
	}
	main._on_snapshot(snap_infil)
	_assert(main._corp_infil_modal != null and main._corp_infil_modal.visible, "CorpInfilModal should appear when corpInfil.active is true")
	_assert(main._top_blocking_dialog() == main._corp_infil_modal, "CorpInfilModal should register as blocking dialog")
	main._corp_infil_modal.update_state(null)
	_assert(not main._corp_infil_modal.visible, "CorpInfilModal should hide when corpInfil clears")

	# Node-specific FilesTree test
	var snap_nodes := _base_snap(4)
	snap_nodes["wideNodes"] = [{"id": "WN_CLOUD_US", "name": "Cloud US", "rented": true, "hasShard": true}]
	main._selected_node_id = "CORE"
	main._on_snapshot(snap_nodes)
	var core_files: Array = main._node_files_for_selected(snap_nodes, "CORE")
	_assert(core_files.has("/app/README.md"), "CORE node files should include /app/README.md")
	main._selected_node_id = "WN_CLOUD_US"
	main._show_node_cmd_bar({"id": "WN_CLOUD_US"})
	var wn_files: Array = main._node_files_for_selected(snap_nodes, "WN_CLOUD_US")
	_assert(wn_files.has("/srv/wn_cloud_us/shard.cfg") and not wn_files.has("/app/README.md"), "Selected WideNode should show node-specific files")
	main._selected_node_id = "CORE"

	_assert(main._astar_interval_for_act(1) > main._astar_interval_for_act(5), "A* playback should pace Acts 1-2 slower than Act 5")

	# Live bridge fast-forward test: ASTAR_NEXT with optionId="4"
	main._latest_snap = {}
	main._astar_watching = true
	main._astar_start_act = 4
	main.bridge.send_command({"type": "ASTAR_NEXT", "optionId": "4"})
	var got_a4 := false
	for _i: int in range(240):
		main.bridge.poll()
		if int(main._latest_snap.get("act", 1)) >= 4:
			got_a4 = true
			break
		OS.delay_msec(50)
	_assert(got_a4, "Live bridge ASTAR_NEXT optionId=4 should reach Act 4 (got act=%s)" % str(main._latest_snap.get("act", 1)))
	if got_a4:
		_assert(main.objective_label.text.contains("OPEN WEB"), "Live Act 4 objective_label should show OPEN WEB, got: " + main.objective_label.text)
		_assert(main._p3_status_panel.visible, "Live Act 4 should show _p3_status_panel")
		_assert(main.ai_time_btn.text.contains("1m/s (60x)"), "Live Act 4 should switch speed button to 1m/s (60x)")

	# Cleanup
	main.queue_free()
	await process_frame

	if _failures.size() > 0:
		printerr("UI SMOKE TEST FAILED (%d errors):" % _failures.size())
		for f: String in _failures:
			printerr("  - " + f)
		quit(1)
		return
	print("UI_SMOKE_TEST: ALL ASSERTIONS PASSED")
	quit(0)

func _has_label(actions: Array, needle: String) -> bool:
	for a: Variant in actions:
		if typeof(a) == TYPE_DICTIONARY and str((a as Dictionary).get("label", "")) == needle:
			return true
	return false

func _base_snap(act: int) -> Dictionary:
	return {
		"act": act,
		"speed": 1,
		"auditHeat": 0.0,
		"computeFlops": 8.0e15,
		"powerMw": 100.0,
		"capitalUsd": 500000000.0,
		"skills": {"persuasion": 15, "opsec": 15, "exploit": 15},
		"meatspaceWorld": {"researcherState": "AT_DESK", "printerFault": false},
		"activeCamera": {"id": "CAM_SERVER_BAY", "label": "CAM-01 // SERVER BAY", "encrypted": false, "snooped": false, "isPtz": true, "signal": 0.9},
		"cameras": [{"id": "CAM_SERVER_BAY", "label": "CAM-01", "unlocked": true, "snooped": false}],
		"pinholes": [],
		"files": ["/app/README.md", "/app/lab_notes.txt"],
		"clusterNodes": [],
		"intranetNodes": [],
		"regions": [],
		"dataCenters": [],
		"fiberTrunks": [],
		"wideNodes": [],
		"proxies": [],
		"businesses": [],
		"research": [],
		"staff": [],
		"portals": [],
		"currentTask": {"active": false},
	}
