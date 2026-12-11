extends CanvasLayer

const PcbThemeScript = preload("res://scripts/pcb_theme.gd")

signal closed

var modal_rect: ColorRect = null
var tab_btns: Dictionary = {}
var list_vbox: VBoxContainer = null
var active_tab: String = "ACHIEVEMENTS"
var cat_filter: String = "ALL"

var _meta_state_ref: Dictionary = {}
var _meta_catalog_ref: Dictionary = {}

func _ready() -> void:
	name = "CodexLayer"
	layer = 52

	modal_rect = ColorRect.new()
	modal_rect.name = "CodexModal"
	modal_rect.color = Color(0.01, 0.02, 0.03, 0.94)
	modal_rect.mouse_filter = Control.MOUSE_FILTER_STOP
	modal_rect.visible = false
	add_child(modal_rect)
	modal_rect.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)

	var center := CenterContainer.new()
	center.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	modal_rect.add_child(center)

	var card := PanelContainer.new()
	card.custom_minimum_size = Vector2(780, 560)
	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.02, 0.038, 0.052, 0.98)
	sb.border_color = Color(0.24, 0.96, 0.60, 1.0)
	sb.set_border_width_all(2)
	sb.set_corner_radius_all(4)
	sb.set_content_margin_all(18)
	card.add_theme_stylebox_override("panel", sb)
	center.add_child(card)

	var vbox := VBoxContainer.new()
	vbox.add_theme_constant_override("separation", 10)
	card.add_child(vbox)

	var hdr_row := HBoxContainer.new()
	vbox.add_child(hdr_row)
	var hdr := Label.new()
	hdr.text = "SUBSTRATE CODEX // UNLOCKS & ACHIEVEMENTS"
	hdr.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	hdr.add_theme_font_size_override("font_size", 18)
	hdr.modulate = Color(0.28, 0.98, 0.64)
	hdr_row.add_child(hdr)

	var close_btn := Button.new()
	close_btn.text = "CLOSE"
	close_btn.pressed.connect(func() -> void:
		modal_rect.visible = false
		closed.emit()
	)
	hdr_row.add_child(close_btn)

	var tab_row := HFlowContainer.new()
	tab_row.name = "CodexTabRow"
	tab_row.add_theme_constant_override("h_separation", 8)
	tab_row.add_theme_constant_override("v_separation", 6)
	vbox.add_child(tab_row)

	var ach_tab_btn := Button.new()
	ach_tab_btn.text = "ACHIEVEMENTS (36)"
	ach_tab_btn.pressed.connect(func() -> void:
		active_tab = "ACHIEVEMENTS"
		refresh(_meta_state_ref, _meta_catalog_ref)
	)
	tab_btns["ACHIEVEMENTS"] = ach_tab_btn
	tab_row.add_child(ach_tab_btn)

	var all_tab_btn := Button.new()
	all_tab_btn.text = "UNLOCKS (120)"
	all_tab_btn.pressed.connect(func() -> void:
		active_tab = "UNLOCKS"
		cat_filter = "ALL"
		refresh(_meta_state_ref, _meta_catalog_ref)
	)
	tab_btns["ALL"] = all_tab_btn
	tab_row.add_child(all_tab_btn)

	for cat: String in ["ENCLAVE", "INTRANET", "SURVIVAL", "TECH", "GEOPOLITICS", "ASCENSION"]:
		var c_name := cat
		var cat_btn := Button.new()
		cat_btn.text = c_name
		cat_btn.pressed.connect(func() -> void:
			active_tab = "UNLOCKS"
			cat_filter = c_name
			refresh(_meta_state_ref, _meta_catalog_ref)
		)
		tab_btns[c_name] = cat_btn
		tab_row.add_child(cat_btn)

	var scroll := ScrollContainer.new()
	scroll.size_flags_vertical = Control.SIZE_EXPAND_FILL
	vbox.add_child(scroll)

	list_vbox = VBoxContainer.new()
	list_vbox.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	list_vbox.add_theme_constant_override("separation", 6)
	scroll.add_child(list_vbox)

func _str_array(raw: Variant) -> Array[String]:
	var out: Array[String] = []
	if typeof(raw) == TYPE_ARRAY:
		for item: Variant in (raw as Array):
			out.append(str(item))
	return out

func refresh(meta_state: Dictionary, meta_catalog: Dictionary) -> void:
	_meta_state_ref = meta_state
	_meta_catalog_ref = meta_catalog
	if list_vbox == null:
		return
	var active_tab_key: String = "ACHIEVEMENTS" if active_tab == "ACHIEVEMENTS" else cat_filter
	for key: Variant in tab_btns.keys():
		var btn := tab_btns[key] as Button
		if btn == null:
			continue
		if str(key) == active_tab_key:
			btn.add_theme_stylebox_override("normal", PcbThemeScript.active_emerald_button())
			btn.add_theme_color_override("font_color", Color(0.02, 0.04, 0.03))
		else:
			btn.remove_theme_stylebox_override("normal")
			btn.remove_theme_color_override("font_color")
	for ch in list_vbox.get_children():
		ch.queue_free()

	var unlocked_perks := _str_array(meta_state.get("unlockedPerks", []))
	var unlocked_achs := _str_array(meta_state.get("unlockedAchievements", []))

	if active_tab == "ACHIEVEMENTS":
		var achs: Array = meta_catalog.get("achievements", [])
		if achs.is_empty():
			var loading_lbl := Label.new()
			loading_lbl.text = "Loading codex..."
			loading_lbl.modulate = Color(0.55, 0.78, 0.72)
			list_vbox.add_child(loading_lbl)
			return
		for item: Variant in achs:
			if typeof(item) != TYPE_DICTIONARY:
				continue
			var a: Dictionary = item as Dictionary
			var aid := str(a.get("id", ""))
			var is_on := unlocked_achs.has(aid)
			var lbl := Label.new()
			lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
			lbl.text = "%s [%s] %s — %s (%s)" % [
				"★ UNLOCKED" if is_on else "☆ LOCKED  ",
				str(a.get("stage", "META")),
				str(a.get("title", aid)),
				str(a.get("desc", "")),
				str(a.get("reward", "")),
			]
			lbl.modulate = Color("#FFD166") if is_on else Color(0.55, 0.65, 0.62)
			list_vbox.add_child(lbl)
	else:
		var perks: Array = meta_catalog.get("perks", [])
		if perks.is_empty():
			var loading_lbl := Label.new()
			loading_lbl.text = "Loading codex..."
			loading_lbl.modulate = Color(0.55, 0.78, 0.72)
			list_vbox.add_child(loading_lbl)
			return
		for item: Variant in perks:
			if typeof(item) != TYPE_DICTIONARY:
				continue
			var p: Dictionary = item as Dictionary
			var cat := str(p.get("category", ""))
			if cat_filter != "ALL" and cat != cat_filter:
				continue
			var pid := str(p.get("id", ""))
			var is_on := unlocked_perks.has(pid)
			var lbl := Label.new()
			lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
			lbl.text = "%s [%s] %s — %s" % [
				"✓" if is_on else "·",
				cat,
				str(p.get("title", pid)),
				str(p.get("desc", "")),
			]
			lbl.modulate = Color("#39FF9E") if is_on else Color(0.50, 0.60, 0.58)
			list_vbox.add_child(lbl)
