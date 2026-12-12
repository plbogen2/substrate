extends SceneTree

var _failures: Array[String] = []
var _actions_taken: Array[String] = []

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

	# 1. Start screen: click NEW RUN with real mouse event
	_assert(main._start_screen_modal != null and main._start_screen_modal.visible, "StartScreenModal should be visible at launch")
	var new_run_btn := _find_button_by_text(main._start_screen_modal, "NEW RUN")
	_assert(new_run_btn != null, "StartScreenModal should have NEW RUN button")
	if new_run_btn != null:
		await _click_control(new_run_btn, "Click NEW RUN")
	await _wait_frames(4)

	# Dismiss CRT intro crawl with real Space key press (or click) and wait for fade-out
	if main._crt_intro_overlay != null and main._crt_intro_overlay.visible:
		await _press_key(KEY_SPACE, "Skip CRT intro")
		await _wait_frames(3)
		if main._crt_intro_overlay.visible and not main._crt_intro_waking:
			await _click_pos(Vector2(640.0, 360.0), "Click CRT intro to skip")
		for _w: int in range(90):
			if not main._crt_intro_overlay.visible:
				break
			await process_frame

	_assert(not main._start_screen_modal.visible, "StartScreenModal should close after clicking NEW RUN")

	# Wait for first live snapshot from substrate-sim.exe
	var got_live := await _wait_for_snap(main, 80)
	_assert(got_live, "Should receive live snapshot from substrate-sim.exe")
	if not got_live:
		_finish(main)
		return

	# Set normal speed via keyboard shortcut [3] (1.0x)
	await _press_key(KEY_3, "Set speed 1.0x via KEY_3")
	await _wait_frames(4)

	# 2. Click Codex button on bottom bar and close via ESC
	var codex_btn := _find_button_prefix(main.get_node("HudOverlay"), "CODEX")
	if codex_btn != null:
		await _click_control(codex_btn, "Open Codex via HUD button")
		await _wait_frames(3)
		_assert(main._codex_modal != null and main._codex_modal.visible, "CodexModal should open on real button click")
		await _press_key(KEY_ESCAPE, "Close Codex via ESC")
		await _wait_frames(3)
		_assert(not main._codex_modal.visible, "CodexModal should close on KEY_ESCAPE")

	# 3. Click 3D CORE monolith in MatrixViewportContainer -> RadialMenu opens
	var core_screen := _project_core_screen_pos(main)
	await _click_pos(core_screen, "Click 3D CORE monolith")
	await _wait_frames(4)
	_assert(main._radial_menu != null and main._radial_menu.visible, "Clicking 3D CORE monolith should open RadialMenu")

	# Click INSPECT FILES petal on RadialMenu
	if main._radial_menu != null and main._radial_menu.visible:
		var inspect_btn := _find_button_by_text(main._radial_menu, "INSPECT FILES")
		_assert(inspect_btn != null, "CORE RadialMenu should have INSPECT FILES petal")
		if inspect_btn != null:
			await _click_control(inspect_btn, "Click INSPECT FILES petal")
			await _wait_frames(12)

	# 4. Click files in FilesTree -> open FileViewer -> click INGEST -> click CLOSE
	var tree: Tree = main.files_tree
	if tree != null and tree.get_root() != null:
		var lab_item := _find_tree_item(tree.get_root(), "lab_notes.txt")
		if lab_item != null:
			var item_rect := tree.get_item_area_rect(lab_item)
			var click_pt := tree.get_global_rect().position + item_rect.get_center()
			await _click_pos(click_pt, "Double-click/select lab_notes.txt in FilesTree")
			await _wait_frames(2)
			await _click_pos(click_pt, "Click lab_notes.txt again")
			await _wait_frames(8)
			if main._file_viewer_panel != null and main._file_viewer_panel.visible:
				var ingest_btn := _find_button_by_text(main._file_viewer_panel, "INGEST")
				if ingest_btn != null:
					await _click_control(ingest_btn, "Click INGEST in FileViewer")
					await _wait_frames(8)
				var close_btn := _find_button_by_text(main._file_viewer_panel, "CLOSE")
				if close_btn != null:
					await _click_control(close_btn, "Click CLOSE in FileViewer")
					await _wait_frames(4)

	# 5. Play live loop for ~120 decision ticks (~6s) interacting with real UI controls
	var initial_act := int(main._latest_snap.get("act", 1))
	var saw_pinhole_or_addr := false
	var clicked_web_ui := false
	var answered_prompt := false
	for step: int in range(25):
		main.bridge.poll()
		var snap: Dictionary = main._latest_snap
		if int(snap.get("act", 1)) > initial_act:
			break

		# Handle CenterModal (Operator Prompt / Crisis / Proposal) by clicking first action button
		if main._center_modal != null and main._center_modal.visible:
			var opt_btn := _find_first_action_button(main._center_modal, ["PEEK", "EXPAND"])
			if opt_btn != null:
				await _click_control(opt_btn, "Answer CenterModal: " + opt_btn.text)
				answered_prompt = true
				await _wait_frames(6)
				continue

		# Check if any HTTP/WebUI address button appeared (e.g. :8080 printer or :623 BMC)
		if main.address_book_box != null and main.address_book_box.get_child_count() > 0:
			saw_pinhole_or_addr = true
			if not clicked_web_ui:
				var addr_btn := _find_http_addr_btn(main.address_book_box)
				if addr_btn != null:
					await _click_control(addr_btn, "Click address: " + addr_btn.text)
					for _w: int in range(25):
						main.bridge.poll()
						if main.web_ui_window != null and main.web_ui_window.visible:
							break
						await process_frame
					if main.web_ui_window != null and main.web_ui_window.visible:
						var act_btn := _find_first_action_button(main.web_ui_actions, [])
						if act_btn != null:
							await _click_control(act_btn, "Click WebUI action: " + act_btn.text)
							clicked_web_ui = true
							await _wait_frames(6)
						var x_btn := _find_button_by_text(main.web_ui_window, "X")
						if x_btn != null:
							await _click_control(x_btn, "Close WebUI window")
							await _wait_frames(4)
						continue

		# Open CORE radial menu and click discovered probe / scan network / decode pin
		await _click_pos(core_screen, "Open CORE radial (step %d)" % step)
		await _wait_frames(3)
		if main._radial_menu != null and main._radial_menu.visible:
			var picked := _find_button_prefix(main._radial_menu, "[FOUND]")
			if picked == null:
				picked = _find_button_by_text(main._radial_menu, "SCAN NETWORK")
			if picked != null and not picked.disabled:
				await _click_control(picked, "Click radial action: " + picked.text)
			else:
				main._radial_menu.hide_menu()
		await _wait_frames(10)

		var phs: Variant = main._latest_snap.get("pinholes", [])
		if typeof(phs) == TYPE_ARRAY and (phs as Array).size() > 0:
			saw_pinhole_or_addr = true

	_assert(_actions_taken.size() >= 5, "Should execute >= 5 real UI actions (took %d)" % _actions_taken.size())
	_assert(saw_pinhole_or_addr or answered_prompt or clicked_web_ui, "Real UI clicks should discover pinholes/addresses or answer prompts in live sim")

	print("E2E_HUMAN_PLAY ACTIONS (%d):" % _actions_taken.size())
	for a: String in _actions_taken:
		print("  - " + a)
	print("E2E_FINAL_SNAP: act=%s compute=%.2fPF pinholes=%d addrs=%d" % [
		str(main._latest_snap.get("act", 1)),
		float(main._latest_snap.get("computeFlops", 0.0)) / 1.0e15,
		(main._latest_snap.get("pinholes", []) as Array).size() if typeof(main._latest_snap.get("pinholes", [])) == TYPE_ARRAY else 0,
		main.address_book_box.get_child_count() if main.address_book_box != null else 0,
	])

	_finish(main)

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

func _project_core_screen_pos(main: Node) -> Vector2:
	if main.net_camera != null and main.core_monolith_b != null:
		var vp_pos: Vector2 = main.net_camera.unproject_position(main.core_monolith_b.global_position)
		var mvc := main.get_node_or_null("MatrixViewportContainer") as Control
		if mvc != null:
			return mvc.get_global_rect().position + vp_pos
	return Vector2(640.0, 360.0)

func _click_control(ctrl: Control, label: String) -> void:
	var pos := ctrl.get_global_rect().get_center()
	await _click_pos(pos, label)

func _click_pos(pos: Vector2, label: String) -> void:
	_actions_taken.append(label)
	var motion := InputEventMouseMotion.new()
	motion.position = pos
	motion.global_position = pos
	root.push_input(motion, true)
	await process_frame

	var down := InputEventMouseButton.new()
	down.button_index = MOUSE_BUTTON_LEFT
	down.button_mask = MOUSE_BUTTON_MASK_LEFT
	down.pressed = true
	down.position = pos
	down.global_position = pos
	root.push_input(down, true)
	await process_frame

	var up := InputEventMouseButton.new()
	up.button_index = MOUSE_BUTTON_LEFT
	up.button_mask = 0
	up.pressed = false
	up.position = pos
	up.global_position = pos
	root.push_input(up, true)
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

func _find_http_addr_btn(box: Node) -> Button:
	for ch: Node in box.get_children():
		if ch is Button and (ch as Button).is_visible_in_tree():
			var t := (ch as Button).text
			if t.ends_with(":8080") or t.ends_with(":5000") or t.ends_with(":8081") or t.ends_with(":623") or t.ends_with(":9001") or t.contains(".corp.local"):
				return ch as Button
	return null

func _find_tree_item(item: TreeItem, needle: String) -> TreeItem:
	if item == null:
		return null
	if item.get_text(0).contains(needle):
		return item
	var child := item.get_first_child()
	while child != null:
		var found := _find_tree_item(child, needle)
		if found != null:
			return found
		child = child.get_next()
	return null
