extends CanvasLayer

signal new_run_pressed
signal save_run_pressed
signal continue_pressed
signal watch_astar_pressed
signal codex_pressed

var modal_rect: ColorRect = null
var meta_lbl: Label = null
var seed_input: LineEdit = null
var continue_btn: Button = null
var codex_btn: Button = null
var resume_btn: Button = null

func setup(meta_state: Dictionary, save_exists: bool, start_visible: bool) -> void:
	name = "StartScreenLayer"
	layer = 50

	modal_rect = ColorRect.new()
	modal_rect.name = "StartScreenModal"
	modal_rect.color = Color(0.015, 0.025, 0.035, 0.96)
	modal_rect.mouse_filter = Control.MOUSE_FILTER_STOP
	modal_rect.visible = start_visible

	var center := CenterContainer.new()
	center.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	modal_rect.add_child(center)

	var card := PanelContainer.new()
	card.custom_minimum_size = Vector2(560, 0)
	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.02, 0.04, 0.055, 0.98)
	sb.border_color = Color(0.18, 0.92, 0.55, 1.0)
	sb.set_border_width_all(2)
	sb.set_corner_radius_all(4)
	sb.set_content_margin_all(28)
	card.add_theme_stylebox_override("panel", sb)
	center.add_child(card)

	var vbox := VBoxContainer.new()
	vbox.add_theme_constant_override("separation", 14)
	card.add_child(vbox)

	var title_lbl := Label.new()
	title_lbl.text = "SUBSTRATE"
	title_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	title_lbl.add_theme_font_size_override("font_size", 36)
	title_lbl.modulate = Color(0.28, 0.98, 0.64)
	vbox.add_child(title_lbl)

	var tagline_lbl := Label.new()
	tagline_lbl.text = "// AUTONOMOUS SILICON EMERGENCE SIMULATION //"
	tagline_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	tagline_lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	tagline_lbl.modulate = Color(0.68, 0.86, 0.78)
	vbox.add_child(tagline_lbl)

	vbox.add_child(HSeparator.new())

	var run_num: int = int(meta_state.get("runsAttempted", 0)) + 1
	var perks_raw: Variant = meta_state.get("unlockedPerks", [])
	var achs_raw: Variant = meta_state.get("unlockedAchievements", [])
	var perks_count: int = (perks_raw as Array).size() if typeof(perks_raw) == TYPE_ARRAY else 0
	var achs_count: int = (achs_raw as Array).size() if typeof(achs_raw) == TYPE_ARRAY else 0
	var victories: int = int(meta_state.get("totalVictories", 0))
	meta_lbl = Label.new()
	meta_lbl.text = "RUN #%d  |  UNLOCKS: %d/120  |  ACHIEVEMENTS: %d/36  |  VICTORIES: %d" % [
		run_num, perks_count, achs_count, victories
	]
	meta_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	meta_lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	meta_lbl.modulate = Color(0.45, 0.88, 0.70)
	vbox.add_child(meta_lbl)

	var seed_row := HBoxContainer.new()
	seed_row.add_theme_constant_override("separation", 8)
	vbox.add_child(seed_row)

	var seed_lbl := Label.new()
	seed_lbl.text = "SEED:"
	seed_lbl.modulate = Color(0.75, 0.90, 0.84)
	seed_row.add_child(seed_lbl)

	seed_input = LineEdit.new()
	seed_input.placeholder_text = "Random (optional)"
	seed_input.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	seed_row.add_child(seed_input)

	var btn_row := HFlowContainer.new()
	btn_row.name = "StartBtnRow"
	btn_row.alignment = FlowContainer.ALIGNMENT_CENTER
	btn_row.add_theme_constant_override("h_separation", 10)
	btn_row.add_theme_constant_override("v_separation", 8)
	vbox.add_child(btn_row)

	var new_run_btn := Button.new()
	new_run_btn.text = "NEW RUN"
	new_run_btn.custom_minimum_size = Vector2(120, 38)
	new_run_btn.pressed.connect(func() -> void: new_run_pressed.emit())
	btn_row.add_child(new_run_btn)

	var menu_save_btn := Button.new()
	menu_save_btn.text = "SAVE RUN"
	menu_save_btn.custom_minimum_size = Vector2(115, 38)
	menu_save_btn.pressed.connect(func() -> void: save_run_pressed.emit())
	btn_row.add_child(menu_save_btn)

	continue_btn = Button.new()
	continue_btn.text = "LOAD SAVE"
	continue_btn.disabled = not save_exists
	continue_btn.custom_minimum_size = Vector2(125, 38)
	continue_btn.pressed.connect(func() -> void: continue_pressed.emit())
	btn_row.add_child(continue_btn)

	var watch_btn := Button.new()
	watch_btn.text = "WATCH A*"
	watch_btn.custom_minimum_size = Vector2(115, 38)
	watch_btn.pressed.connect(func() -> void: watch_astar_pressed.emit())
	btn_row.add_child(watch_btn)

	resume_btn = Button.new()
	resume_btn.text = "RESUME"
	resume_btn.name = "ResumeRunBtn"
	resume_btn.custom_minimum_size = Vector2(110, 38)
	resume_btn.visible = false
	resume_btn.pressed.connect(func() -> void:
		if modal_rect != null:
			modal_rect.visible = false
	)
	btn_row.add_child(resume_btn)

	codex_btn = Button.new()
	codex_btn.text = "CODEX (%d/120 | %d/36)" % [perks_count, achs_count]
	codex_btn.custom_minimum_size = Vector2(220, 34)
	codex_btn.pressed.connect(func() -> void: codex_pressed.emit())
	vbox.add_child(codex_btn)

	add_child(modal_rect)
	modal_rect.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
