class_name CorpInfilModal
extends PanelContainer

signal action_requested(action: String, node_id: String)

var _state: Dictionary = {}
var _decoy_targeting: bool = false
var _anim_t: float = 0.0

var _title_lbl: Label = null
var _meta_lbl: Label = null
var _trace_bar: ProgressBar = null
var _trace_lbl: Label = null
var _hint_lbl: Label = null
var _graph_canvas: Control = null
var _spoof_btn: Button = null
var _decoy_btn: Button = null
var _abort_btn: Button = null

func _ready() -> void:
	name = "CorpInfilModal"
	visible = false
	anchors_preset = Control.PRESET_CENTER
	anchor_left = 0.5
	anchor_top = 0.5
	anchor_right = 0.5
	anchor_bottom = 0.5
	offset_left = -300.0
	offset_top = -230.0
	offset_right = 300.0
	offset_bottom = 230.0
	custom_minimum_size = Vector2(600, 460)
	mouse_filter = Control.MOUSE_FILTER_STOP

	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.02, 0.04, 0.055, 0.97)
	sb.border_color = Color(0.22, 0.95, 0.65, 0.92)
	sb.set_border_width_all(2)
	sb.set_corner_radius_all(6)
	sb.set_content_margin_all(14)
	add_theme_stylebox_override("panel", sb)

	var vb := VBoxContainer.new()
	vb.add_theme_constant_override("separation", 10)
	add_child(vb)

	var hdr := HBoxContainer.new()
	hdr.add_theme_constant_override("separation", 10)
	vb.add_child(hdr)

	_title_lbl = Label.new()
	_title_lbl.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_title_lbl.modulate = Color(0.32, 0.98, 0.72)
	_title_lbl.text = "REVERSE INFILTRATION // CORP NET"
	hdr.add_child(_title_lbl)

	_meta_lbl = Label.new()
	_meta_lbl.modulate = Color(0.75, 0.88, 0.85)
	_meta_lbl.text = "TURN 1"
	hdr.add_child(_meta_lbl)

	var trace_row := HBoxContainer.new()
	trace_row.add_theme_constant_override("separation", 8)
	vb.add_child(trace_row)

	var t_key := Label.new()
	t_key.text = "SOC TRACE"
	trace_row.add_child(t_key)

	_trace_bar = ProgressBar.new()
	_trace_bar.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_trace_bar.custom_minimum_size = Vector2(0, 14)
	_trace_bar.show_percentage = false
	_trace_bar.max_value = 100.0
	trace_row.add_child(_trace_bar)

	_trace_lbl = Label.new()
	_trace_lbl.custom_minimum_size = Vector2(56, 0)
	_trace_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
	trace_row.add_child(_trace_lbl)

	_hint_lbl = Label.new()
	_hint_lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_hint_lbl.modulate = Color(0.78, 0.90, 0.86)
	_hint_lbl.text = "Click a glowing adjacent node to pivot toward CORE. Avoid the red SOC defender!"
	vb.add_child(_hint_lbl)

	_graph_canvas = Control.new()
	_graph_canvas.size_flags_vertical = Control.SIZE_EXPAND_FILL
	_graph_canvas.custom_minimum_size = Vector2(560, 260)
	_graph_canvas.mouse_filter = Control.MOUSE_FILTER_STOP
	_graph_canvas.draw.connect(_draw_graph)
	_graph_canvas.gui_input.connect(_on_graph_input)
	vb.add_child(_graph_canvas)

	var btn_row := HBoxContainer.new()
	btn_row.add_theme_constant_override("separation", 10)
	vb.add_child(btn_row)

	_spoof_btn = Button.new()
	_spoof_btn.text = "SPOOF AUTH (-18% TRACE)"
	_spoof_btn.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_spoof_btn.pressed.connect(func() -> void:
		_decoy_targeting = false
		action_requested.emit("SPOOF_AUTH", "")
	)
	btn_row.add_child(_spoof_btn)

	_decoy_btn = Button.new()
	_decoy_btn.text = "PLANT DECOY (2T)"
	_decoy_btn.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_decoy_btn.pressed.connect(func() -> void:
		_decoy_targeting = not _decoy_targeting
		_update_hint()
		_graph_canvas.queue_redraw()
	)
	btn_row.add_child(_decoy_btn)

	_abort_btn = Button.new()
	_abort_btn.text = "ABORT"
	_abort_btn.modulate = Color(1.0, 0.55, 0.55)
	_abort_btn.pressed.connect(func() -> void:
		_decoy_targeting = false
		action_requested.emit("ABORT", "")
	)
	btn_row.add_child(_abort_btn)

func _process(delta: float) -> void:
	if not visible:
		return
	_anim_t += delta
	if _graph_canvas != null:
		_graph_canvas.queue_redraw()

func update_state(raw: Variant) -> void:
	if typeof(raw) != TYPE_DICTIONARY:
		visible = false
		_state = {}
		_decoy_targeting = false
		return
	var st: Dictionary = raw as Dictionary
	if not bool(st.get("active", false)):
		visible = false
		_state = {}
		_decoy_targeting = false
		return
	_state = st
	_decoy_targeting = false
	visible = true

	var t_name := str(st.get("targetName", st.get("targetId", "CORP NET")))
	var t_kind := str(st.get("targetKind", "WIDENODE"))
	var turn := int(st.get("turn", 1))
	var trace := float(st.get("tracePct", 0.0))

	_title_lbl.text = "REVERSE INFILTRATION // %s (%s)" % [t_name.to_upper(), t_kind]
	_meta_lbl.text = "TURN %d" % turn
	_trace_bar.value = clampf(trace, 0.0, 100.0)
	_trace_lbl.text = "%.0f%%" % trace
	if trace >= 75.0:
		_trace_lbl.modulate = Color(1.0, 0.28, 0.32)
	elif trace >= 45.0:
		_trace_lbl.modulate = Color(1.0, 0.78, 0.22)
	else:
		_trace_lbl.modulate = Color(0.28, 0.98, 0.65)
	_update_hint()
	if _graph_canvas != null:
		_graph_canvas.queue_redraw()

func _update_hint() -> void:
	if _hint_lbl == null:
		return
	if _decoy_targeting:
		_hint_lbl.text = "DECOY MODE: Click ANY corporate node to lure the SOC defender there for 2 turns."
		_hint_lbl.modulate = Color(1.0, 0.82, 0.28)
		return
	var decoy_turns := int(_state.get("decoyTurnsLeft", 0))
	if decoy_turns > 0:
		_hint_lbl.text = "Decoy active (%dT left). Click a glowing adjacent node to pivot toward CORE!" % decoy_turns
		_hint_lbl.modulate = Color(0.45, 0.92, 1.0)
	else:
		_hint_lbl.text = "Click a glowing adjacent node to pivot toward CORE. Avoid the red SOC defender!"
		_hint_lbl.modulate = Color(0.78, 0.90, 0.86)

func _node_screen_pos(n: Dictionary, sz: Vector2) -> Vector2:
	var pad := Vector2(56.0, 40.0)
	var usable := sz - pad * 2.0
	return pad + Vector2(float(n.get("x", 0.5)) * usable.x, float(n.get("y", 0.5)) * usable.y)

func _draw_graph() -> void:
	if _state.is_empty() or _graph_canvas == null:
		return
	var sz := _graph_canvas.size
	_graph_canvas.draw_rect(Rect2(Vector2.ZERO, sz), Color(0.012, 0.024, 0.036, 0.96), true)
	_graph_canvas.draw_rect(Rect2(Vector2.ZERO, sz), Color(0.14, 0.42, 0.34, 0.75), false, 1.0)

	var nodes_v: Variant = _state.get("nodes", [])
	if typeof(nodes_v) != TYPE_ARRAY:
		return
	var nodes: Array = nodes_v as Array
	var by_id: Dictionary = {}
	var pos_by_id: Dictionary = {}
	for n_v: Variant in nodes:
		if typeof(n_v) == TYPE_DICTIONARY:
			var nd: Dictionary = n_v as Dictionary
			var nid := str(nd.get("id", ""))
			by_id[nid] = nd
			pos_by_id[nid] = _node_screen_pos(nd, sz)

	var cur_id := str(_state.get("currentNodeId", "CORP_DMZ"))
	var def_id := str(_state.get("defenderNodeId", ""))
	var decoy_id := str(_state.get("decoyNodeId", ""))
	var cur_node: Dictionary = by_id.get(cur_id, {})
	var cur_nbrs: Variant = cur_node.get("neighbors", [])

	# Draw edges
	var drawn_edges: Dictionary = {}
	for n_v: Variant in nodes:
		if typeof(n_v) != TYPE_DICTIONARY:
			continue
		var nd: Dictionary = n_v as Dictionary
		var a := str(nd.get("id", ""))
		var pa: Vector2 = pos_by_id.get(a, Vector2.ZERO)
		var nbrs: Variant = nd.get("neighbors", [])
		if typeof(nbrs) != TYPE_ARRAY:
			continue
		for b_v: Variant in (nbrs as Array):
			var b := str(b_v)
			var key := ("%s|%s" % [a, b]) if a < b else ("%s|%s" % [b, a])
			if drawn_edges.has(key) or not pos_by_id.has(b):
				continue
			drawn_edges[key] = true
			var pb: Vector2 = pos_by_id[b]
			var active_edge := (a == cur_id or b == cur_id)
			var col := Color(0.22, 0.85, 0.72, 0.75) if active_edge else Color(0.14, 0.36, 0.32, 0.55)
			_graph_canvas.draw_line(pa, pb, col, 2.2 if active_edge else 1.4, true)

	# Draw nodes
	var font := ThemeDB.fallback_font
	for n_v: Variant in nodes:
		if typeof(n_v) != TYPE_DICTIONARY:
			continue
		var nd: Dictionary = n_v as Dictionary
		var nid := str(nd.get("id", ""))
		var lbl := str(nd.get("label", nid))
		var role := str(nd.get("role", ""))
		var comp := bool(nd.get("compromised", false))
		var p: Vector2 = pos_by_id.get(nid, Vector2.ZERO)
		var reachable := typeof(cur_nbrs) == TYPE_ARRAY and (cur_nbrs as Array).has(nid)

		var fill := Color(0.06, 0.14, 0.16, 1.0)
		var border := Color(0.28, 0.62, 0.56, 0.9)
		if role == "CORE":
			fill = Color(0.16, 0.12, 0.04, 1.0)
			border = Color(1.0, 0.82, 0.25, 1.0)
		if comp:
			fill = Color(0.05, 0.24, 0.15, 1.0)
			border = Color(0.24, 0.98, 0.60, 1.0)
		if nid == cur_id:
			fill = Color(0.08, 0.34, 0.38, 1.0)
			border = Color(0.35, 0.96, 1.0, 1.0)

		if reachable or _decoy_targeting:
			var pulse := 0.55 + 0.45 * sin(_anim_t * 5.0)
			var ring_col := Color(1.0, 0.82, 0.25, pulse) if _decoy_targeting else Color(0.32, 0.96, 0.88, pulse)
			_graph_canvas.draw_arc(p, 25.0, 0.0, TAU, 28, ring_col, 2.0, true)

		_graph_canvas.draw_circle(p, 19.0, fill)
		_graph_canvas.draw_arc(p, 19.0, 0.0, TAU, 28, border, 2.2, true)

		if nid == def_id:
			var dpulse := 0.65 + 0.35 * sin(_anim_t * 8.0)
			_graph_canvas.draw_arc(p, 29.0, 0.0, TAU, 28, Color(1.0, 0.24, 0.28, dpulse), 2.5, true)
			_graph_canvas.draw_string(font, p + Vector2(-16, -24), "[SOC]", HORIZONTAL_ALIGNMENT_LEFT, -1, 11, Color(1.0, 0.35, 0.38))

		if nid == decoy_id:
			_graph_canvas.draw_string(font, p + Vector2(-20, 34), "[DECOY]", HORIZONTAL_ALIGNMENT_LEFT, -1, 10, Color(1.0, 0.82, 0.25))

		_graph_canvas.draw_string(font, p + Vector2(-46, 32 if nid != decoy_id else 45), lbl, HORIZONTAL_ALIGNMENT_CENTER, 92, 11, Color(0.88, 0.96, 0.92))

func _on_graph_input(event: InputEvent) -> void:
	if not (event is InputEventMouseButton):
		return
	var mb := event as InputEventMouseButton
	if not mb.pressed or mb.button_index != MOUSE_BUTTON_LEFT:
		return
	var nodes_v: Variant = _state.get("nodes", [])
	if typeof(nodes_v) != TYPE_ARRAY:
		return
	var sz := _graph_canvas.size
	for n_v: Variant in (nodes_v as Array):
		if typeof(n_v) != TYPE_DICTIONARY:
			continue
		var nd: Dictionary = n_v as Dictionary
		var nid := str(nd.get("id", ""))
		var p := _node_screen_pos(nd, sz)
		if mb.position.distance_to(p) <= 28.0:
			if _decoy_targeting:
				_decoy_targeting = false
				action_requested.emit("DECOY", nid)
			else:
				action_requested.emit("PIVOT", nid)
			return
