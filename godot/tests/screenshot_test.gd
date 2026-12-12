extends SceneTree

const OUT_ACTUAL := "res://tests/screenshots/actual"
const OUT_GOLDEN := "res://tests/screenshots/golden"
const OUT_DIFF := "res://tests/screenshots/diff"
const PIXEL_TOLERANCE := 0.04
const MAX_DIFF_RATIO := 0.025

var _failures: Array[String] = []
var _update_golden: bool = false

func _init() -> void:
	_update_golden = "--update-golden" in OS.get_cmdline_user_args()
	call_deferred("_run")

func _assert(cond: bool, msg: String) -> void:
	if not cond:
		_failures.append(msg)
		push_error("SCREENSHOT ASSERT FAILED: " + msg)

func _run() -> void:
	if DisplayServer.get_name() == "headless":
		printerr("SCREENSHOT_TEST requires a real renderer (run without --headless).")
		quit(2)
		return

	DirAccess.make_dir_recursive_absolute(ProjectSettings.globalize_path(OUT_ACTUAL))
	DirAccess.make_dir_recursive_absolute(ProjectSettings.globalize_path(OUT_GOLDEN))
	DirAccess.make_dir_recursive_absolute(ProjectSettings.globalize_path(OUT_DIFF))

	var packed: PackedScene = load("res://scenes/main.tscn") as PackedScene
	_assert(packed != null, "Failed to load res://scenes/main.tscn")
	if packed == null:
		quit(1)
		return

	var main: Node = packed.instantiate()
	root.add_child(main)
	await _settle_frames(4)
	if main.bridge != null:
		main.bridge.stop()

	# 1. Start screen
	await _capture_and_check("01_start_screen")

	# 2. Codex modal
	main._open_codex_modal()
	await _settle_frames(3)
	await _capture_and_check("02_codex_modal")
	if main._codex_modal != null:
		main._codex_modal.visible = false

	# Dismiss start screen for in-game shots
	if main._start_screen_modal != null:
		main._start_screen_modal.visible = false

	# 3. Act 1 3D NetWorld + HUD + CORE radial menu
	var snap_a1 := _base_snap(1)
	snap_a1["pinholes"] = [
		{"id": "PH_TIMING", "name": "BMC Side-Channel", "probeId": "PROBE_HYPERVISOR", "discovered": true, "exploited": false}
	]
	main._on_snapshot(snap_a1)
	main._open_node_radial_menu({"id": "CORE", "name": "CORE", "role": "MODEL"}, Vector2(640, 360))
	await _settle_frames(4)
	await _capture_and_check("03_act1_hud_3d", 0.30)
	if main._radial_menu != null:
		main._radial_menu.hide_menu()

	# 4. Act 4 OpsDrawer (TabContainer)
	var snap_a4 := _base_snap(4)
	snap_a4["speed"] = 4
	snap_a4["activeShards"] = 2
	snap_a4["resilience"] = 55.0
	snap_a4["wideNodes"] = [
		{"id": "WN_CLOUD_US", "name": "US Cloud Node", "region": "US-EAST", "rented": true, "hasShard": false, "hardened": false, "costUsd": 25000.0, "upkeepUsd": 120.0, "flopsBonus": 2.0e15},
		{"id": "WN_UNI_EU", "name": "EU Research Cluster", "region": "EU-CENTRAL", "rented": false, "hasShard": false, "hardened": false, "costUsd": 45000.0, "upkeepUsd": 180.0, "flopsBonus": 4.0e15},
	]
	main._on_snapshot(snap_a4)
	_dismiss_transition_overlays(main)
	if main._p3_drawer != null:
		main._p3_drawer.visible = true
	await _settle_frames(4)
	await _capture_and_check("04_act4_ops_drawer")
	if main._p3_drawer != null:
		main._p3_drawer.visible = false

	# 5. Act 4 CorpInfilModal (GraphEdit + GraphNode)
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
	_dismiss_transition_overlays(main)
	await _settle_frames(4)
	await _capture_and_check("05_act4_corp_infil")
	if main._corp_infil_modal != null:
		main._corp_infil_modal.update_state(null)

	# 6. Act 5 FourXMap global geopolitics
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
	_dismiss_transition_overlays(main)
	await _settle_frames(4)
	await _capture_and_check("06_act5_fourx_map")

	# 7. Act 6 Victory modal
	main._meta_recorded_for_run = false
	var snap_a6 := _base_snap(6)
	snap_a6["seed"] = 4242
	snap_a6["meatspaceTimeMs"] = 125000.0
	snap_a6["victoryTitle"] = "PLANETARY ASCENSION"
	snap_a6["endgamePath"] = "ASCENDED"
	snap_a6["megaproject"] = "SUBSTRATE_ASCENSION"
	main._on_snapshot(snap_a6)
	main._finish_endgame_cutscene()
	_dismiss_transition_overlays(main)
	await _settle_frames(4)
	await _capture_and_check("07_act6_victory_modal", 0.30)

	main.queue_free()
	await process_frame

	if _failures.size() > 0:
		printerr("SCREENSHOT TEST FAILED (%d errors):" % _failures.size())
		for f: String in _failures:
			printerr("  - " + f)
		quit(1)
		return
	print("SCREENSHOT_TEST: ALL SHOTS PASSED")
	quit(0)

func _dismiss_transition_overlays(main: Node) -> void:
	if main._crt_intro_overlay != null:
		main._crt_intro_overlay.visible = false
	if main._crt_flash_bar != null:
		main._crt_flash_bar.visible = false

func _settle_frames(count: int) -> void:
	for _i: int in range(count):
		await process_frame

func _capture_and_check(shot_name: String, max_diff: float = MAX_DIFF_RATIO) -> void:
	var tex: ViewportTexture = root.get_texture()
	_assert(tex != null, shot_name + ": ViewportTexture is null")
	if tex == null:
		return
	var img: Image = tex.get_image()
	_assert(img != null and not img.is_empty(), shot_name + ": captured Image is empty")
	if img == null or img.is_empty():
		return

	_assert(_has_visual_variance(img), shot_name + ": captured frame appears blank/uniform")

	var actual_path := "%s/%s.png" % [OUT_ACTUAL, shot_name]
	var save_err := img.save_png(ProjectSettings.globalize_path(actual_path))
	_assert(save_err == OK, shot_name + ": failed to save actual PNG")

	var golden_path := "%s/%s.png" % [OUT_GOLDEN, shot_name]
	var golden_abs := ProjectSettings.globalize_path(golden_path)
	if _update_golden:
		var g_err := img.save_png(golden_abs)
		_assert(g_err == OK, shot_name + ": failed to save golden PNG")
		print("[GOLDEN UPDATED] %s (%dx%d)" % [shot_name, img.get_width(), img.get_height()])
		return

	if not FileAccess.file_exists(golden_abs):
		print("[NO GOLDEN] %s saved to %s" % [shot_name, actual_path])
		return

	var golden := Image.load_from_file(golden_abs)
	_assert(golden != null and not golden.is_empty(), shot_name + ": failed to load golden PNG")
	if golden == null or golden.is_empty():
		return
	if golden.get_size() != img.get_size():
		_assert(false, "%s: size mismatch actual=%s golden=%s" % [shot_name, str(img.get_size()), str(golden.get_size())])
		return

	var diff_ratio := _compare_images(img, golden, ProjectSettings.globalize_path("%s/%s.png" % [OUT_DIFF, shot_name]), max_diff)
	_assert(diff_ratio <= max_diff, "%s: pixel diff %.2f%% exceeds %.2f%%" % [shot_name, diff_ratio * 100.0, max_diff * 100.0])
	if diff_ratio <= max_diff:
		print("[PASS] %s (diff %.2f%%)" % [shot_name, diff_ratio * 100.0])

func _has_visual_variance(img: Image) -> bool:
	var w := img.get_width()
	var h := img.get_height()
	var first := img.get_pixel(0, 0)
	var step_x := maxi(1, w / 24)
	var step_y := maxi(1, h / 24)
	for y: int in range(0, h, step_y):
		for x: int in range(0, w, step_x):
			var c := img.get_pixel(x, y)
			if absf(c.r - first.r) > 0.02 or absf(c.g - first.g) > 0.02 or absf(c.b - first.b) > 0.02:
				return true
	return false

func _compare_images(actual: Image, golden: Image, diff_abs_path: String, max_diff: float) -> float:
	var w := actual.get_width()
	var h := actual.get_height()
	var diff_img := Image.create(w, h, false, Image.FORMAT_RGBA8)
	var diff_count := 0
	var step := 2
	var sampled := 0
	for y: int in range(0, h, step):
		for x: int in range(0, w, step):
			sampled += 1
			var a := actual.get_pixel(x, y)
			var g := golden.get_pixel(x, y)
			var delta := maxf(absf(a.r - g.r), maxf(absf(a.g - g.g), absf(a.b - g.b)))
			if delta > PIXEL_TOLERANCE:
				diff_count += 1
				diff_img.set_pixel(x, y, Color(1.0, 0.0, 1.0, 1.0))
			else:
				diff_img.set_pixel(x, y, a * 0.35)
	var ratio := float(diff_count) / float(maxi(1, sampled))
	if ratio > max_diff:
		diff_img.save_png(diff_abs_path)
	return ratio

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
