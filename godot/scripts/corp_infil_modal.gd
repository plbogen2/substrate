class_name CorpInfilModal
extends PanelContainer

signal action_requested(action: String, node_id: String)

var _state: Dictionary = {}
var _decoy_targeting: bool = false
var _last_sig: String = ""

var _title_lbl: Label = null
var _meta_lbl: Label = null
var _trace_bar: ProgressBar = null
var _trace_lbl: Label = null
var _hint_lbl: Label = null
var _graph_edit: GraphEdit = null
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
	offset_left = -320.0
	offset_top = -245.0
	offset_right = 320.0
	offset_bottom = 245.0
	custom_minimum_size = Vector2(640, 490)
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
	_hint_lbl.text = "Select a connected node in the GraphEdit to pivot toward CORE. Avoid the red SOC defender!"
	vb.add_child(_hint_lbl)

	_graph_edit = GraphEdit.new()
	_graph_edit.size_flags_vertical = Control.SIZE_EXPAND_FILL
	_graph_edit.custom_minimum_size = Vector2(600, 290)
	_graph_edit.show_grid = false
	_graph_edit.minimap_enabled = false
	_graph_edit.show_zoom_buttons = false
	_graph_edit.show_grid_buttons = false
	_graph_edit.show_minimap_button = false
	_graph_edit.show_arrange_button = false
	_graph_edit.right_disconnects = false
	_graph_edit.node_selected.connect(_on_graph_node_selected)
	vb.add_child(_graph_edit)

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

func update_state(raw: Variant) -> void:
	if typeof(raw) != TYPE_DICTIONARY:
		visible = false
		_state = {}
		_last_sig = ""
		_decoy_targeting = false
		return
	var st: Dictionary = raw as Dictionary
	if not bool(st.get("active", false)):
		visible = false
		_state = {}
		_last_sig = ""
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
	_rebuild_graph_nodes()

func _update_hint() -> void:
	if _hint_lbl == null:
		return
	if _decoy_targeting:
		_hint_lbl.text = "DECOY MODE: Click ANY corporate node to lure the SOC defender there for 2 turns."
		_hint_lbl.modulate = Color(1.0, 0.82, 0.28)
		return
	var decoy_turns := int(_state.get("decoyTurnsLeft", 0))
	if decoy_turns > 0:
		_hint_lbl.text = "Decoy active (%dT left). Click a reachable node to pivot toward CORE!" % decoy_turns
		_hint_lbl.modulate = Color(0.45, 0.92, 1.0)
	else:
		_hint_lbl.text = "Click a connected node to pivot toward CORE. Avoid the red SOC defender!"
		_hint_lbl.modulate = Color(0.78, 0.90, 0.86)

func _rebuild_graph_nodes() -> void:
	if _graph_edit == null or _state.is_empty():
		return
	var nodes_v: Variant = _state.get("nodes", [])
	if typeof(nodes_v) != TYPE_ARRAY:
		return
	var cur_id := str(_state.get("currentNodeId", "CORP_DMZ"))
	var def_id := str(_state.get("defenderNodeId", ""))
	var decoy_id := str(_state.get("decoyNodeId", ""))
	var sig := "%s|%s|%s|%d" % [cur_id, def_id, decoy_id, int(_state.get("turn", 1))]
	if sig == _last_sig:
		return
	_last_sig = sig

	_graph_edit.clear_connections()
	for ch in _graph_edit.get_children():
		if ch is GraphNode:
			_graph_edit.remove_child(ch)
			ch.queue_free()

	var nodes: Array = nodes_v as Array
	var cur_nbrs: Array = []
	for n_v: Variant in nodes:
		if typeof(n_v) == TYPE_DICTIONARY and str((n_v as Dictionary).get("id", "")) == cur_id:
			var nb_v: Variant = (n_v as Dictionary).get("neighbors", [])
			if typeof(nb_v) == TYPE_ARRAY:
				cur_nbrs = nb_v as Array
			break

	for n_v: Variant in nodes:
		if typeof(n_v) != TYPE_DICTIONARY:
			continue
		var nd: Dictionary = n_v as Dictionary
		var nid := str(nd.get("id", ""))
		var lbl := str(nd.get("label", nid))
		var role := str(nd.get("role", ""))
		var comp := bool(nd.get("compromised", false))
		var reachable := cur_nbrs.has(nid)

		var gn := GraphNode.new()
		gn.name = nid
		gn.title = lbl
		gn.draggable = false
		gn.position_offset = Vector2(float(nd.get("x", 0.5)) * 450.0, float(nd.get("y", 0.5)) * 210.0)

		var status_lbl := Label.new()
		var tags: Array[String] = []
		if nid == cur_id:
			tags.append("YOU")
		elif reachable:
			tags.append("PIVOT")
		if nid == def_id:
			tags.append("SOC")
		if nid == decoy_id:
			tags.append("DECOY")
		if comp and nid != cur_id:
			tags.append("OWNED")
		status_lbl.text = role if tags.is_empty() else ("%s • %s" % [role, " ".join(tags)])
		gn.add_child(status_lbl)

		var port_col := Color(0.35, 0.96, 1.0) if nid == cur_id else (Color(1.0, 0.30, 0.35) if nid == def_id else (Color(0.24, 0.98, 0.60) if comp else Color(0.42, 0.72, 0.66)))
		gn.set_slot(0, true, 0, port_col, true, 0, port_col)
		var gsb := StyleBoxFlat.new()
		gsb.bg_color = Color(0.06, 0.24, 0.28, 0.95) if nid == cur_id else (Color(0.05, 0.18, 0.12, 0.95) if comp else Color(0.03, 0.08, 0.11, 0.95))
		gsb.border_color = port_col
		gsb.set_border_width_all(2)
		gsb.set_corner_radius_all(4)
		gsb.set_content_margin_all(6)
		gn.add_theme_stylebox_override("panel", gsb)
		_graph_edit.add_child(gn)

	var drawn: Dictionary = {}
	for n_v: Variant in nodes:
		if typeof(n_v) != TYPE_DICTIONARY:
			continue
		var nd: Dictionary = n_v as Dictionary
		var a := str(nd.get("id", ""))
		var nbrs: Variant = nd.get("neighbors", [])
		if typeof(nbrs) != TYPE_ARRAY:
			continue
		for b_v: Variant in (nbrs as Array):
			var b := str(b_v)
			var key := ("%s|%s" % [a, b]) if a < b else ("%s|%s" % [b, a])
			if drawn.has(key):
				continue
			drawn[key] = true
			_graph_edit.connect_node(a, 0, b, 0)

func _on_graph_node_selected(node: Node) -> void:
	if node == null:
		return
	var nid := str(node.name)
	if nid.is_empty():
		return
	if _decoy_targeting:
		_decoy_targeting = false
		action_requested.emit("DECOY", nid)
	else:
		action_requested.emit("PIVOT", nid)
