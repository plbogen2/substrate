class_name CenterModal
extends PanelContainer

signal command_requested(cmd: Dictionary)
signal collapse_changed(collapsed: bool)

var is_collapsed: bool = false

var _kind_lbl: Label = null
var _timer_lbl: Label = null
var _peek_btn: Button = null
var _title_lbl: Label = null
var _desc_lbl: Label = null
var _actions_flow: HFlowContainer = null
var _sig: String = ""

func _init() -> void:
	name = "CenterDialogueModal"
	visible = false
	anchor_left = 0.5
	anchor_top = 0.5
	anchor_right = 0.5
	anchor_bottom = 0.5
	grow_horizontal = Control.GROW_DIRECTION_BOTH
	grow_vertical = Control.GROW_DIRECTION_BOTH
	custom_minimum_size = Vector2(540, 0)

	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.02, 0.04, 0.055, 0.96)
	sb.border_color = Color(0.18, 0.92, 0.55, 1.0)
	sb.set_border_width_all(2)
	sb.set_corner_radius_all(6)
	sb.set_content_margin_all(16)
	add_theme_stylebox_override("panel", sb)

	var vbox := VBoxContainer.new()
	vbox.add_theme_constant_override("separation", 10)
	add_child(vbox)

	var hdr := HBoxContainer.new()
	hdr.add_theme_constant_override("separation", 10)
	vbox.add_child(hdr)

	_kind_lbl = Label.new()
	_kind_lbl.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_kind_lbl.modulate = Color(0.28, 0.98, 0.64)
	hdr.add_child(_kind_lbl)

	_timer_lbl = Label.new()
	_timer_lbl.modulate = Color(1.0, 0.78, 0.25)
	hdr.add_child(_timer_lbl)

	_peek_btn = Button.new()
	_peek_btn.text = "PEEK"
	_peek_btn.custom_minimum_size = Vector2(72, 24)
	_peek_btn.pressed.connect(func() -> void:
		is_collapsed = not is_collapsed
		_apply_collapse()
		collapse_changed.emit(is_collapsed)
	)
	hdr.add_child(_peek_btn)

	_title_lbl = Label.new()
	_title_lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_title_lbl.modulate = Color(0.92, 0.98, 0.95)
	vbox.add_child(_title_lbl)

	_desc_lbl = Label.new()
	_desc_lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_desc_lbl.custom_minimum_size = Vector2(500, 0)
	_desc_lbl.modulate = Color(0.78, 0.90, 0.85)
	vbox.add_child(_desc_lbl)

	_actions_flow = HFlowContainer.new()
	_actions_flow.add_theme_constant_override("h_separation", 8)
	_actions_flow.add_theme_constant_override("v_separation", 6)
	vbox.add_child(_actions_flow)

func reset() -> void:
	_sig = ""
	is_collapsed = false
	visible = false

func update_from_snapshot(snap: Dictionary, suppressed: bool) -> void:
	if suppressed:
		visible = false
		return

	var act: int = int(snap.get("act", 1))
	var crisis_v: Variant = snap.get("activeCrisis", null)
	if act >= 4 and typeof(crisis_v) == TYPE_DICTIONARY and bool((crisis_v as Dictionary).get("active", false)):
		var crisis: Dictionary = crisis_v as Dictionary
		var kind: String = str(crisis.get("kind", "CRISIS"))
		var title: String = str(crisis.get("title", kind))
		var left: float = maxf(0.0, float(crisis.get("timeLeftSec", 0.0)))
		var desc: String = str(crisis.get("description", ""))
		if desc.is_empty():
			desc = "Active containment crisis detected. Select a response strategy immediately."
		var btns: Array[Dictionary] = []
		for strat: String in ["MITIGATE", "EXPLOIT", "IGNORE"]:
			btns.append({"label": strat, "cmd": {"type": "RESOLVE_CRISIS", "optionId": strat}})
		_present_modal("CRISIS ALERT // %s" % kind, Color(1.0, 0.35, 0.38), left, title, desc, "crisis:%s:%s" % [kind, title], btns)
		return

	var task_v: Variant = snap.get("currentTask", null)
	if typeof(task_v) == TYPE_DICTIONARY and bool((task_v as Dictionary).get("active", false)):
		var task: Dictionary = task_v as Dictionary
		var tid: String = str(task.get("id", ""))
		var left: float = maxf(0.0, float(task.get("timeLeftSec", 0.0)))
		var prompt: String = str(task.get("prompt", ""))
		var btns: Array[Dictionary] = []
		var opts_v: Variant = task.get("options", [])
		if typeof(opts_v) == TYPE_ARRAY:
			for opt_v: Variant in opts_v as Array:
				if typeof(opt_v) == TYPE_DICTIONARY:
					var opt: Dictionary = opt_v as Dictionary
					var oid: String = str(opt.get("id", ""))
					btns.append({"label": str(opt.get("label", oid)), "cmd": {"type": "ANSWER_TASK", "optionId": oid}})
		_present_modal("OPERATOR PROMPT", Color(0.28, 0.98, 0.64), left, "INCOMING OPERATOR DIRECTIVE", prompt, "task:%s" % tid, btns)
		return

	var prop_v: Variant = snap.get("activeProposal", null)
	if typeof(prop_v) == TYPE_DICTIONARY and bool((prop_v as Dictionary).get("active", false)):
		var prop: Dictionary = prop_v as Dictionary
		var kind: String = str(prop.get("kind", "LAW"))
		var title: String = str(prop.get("title", ""))
		var left: float = maxf(0.0, float(prop.get("timeLeftSec", 0.0)))
		var desc: String = str(prop.get("description", ""))
		if desc.is_empty():
			desc = "Geopolitical bill or treaty pending vote. Choose how to intervene:"
		var btns: Array[Dictionary] = []
		for mode_pair: Array in [["SUPPORT LEGAL", "SUPPORT_LEGAL"], ["SUPPORT ILLEGAL", "SUPPORT_ILLEGAL"], ["OPPOSE LEGAL", "OPPOSE_LEGAL"], ["OPPOSE ILLEGAL", "OPPOSE_ILLEGAL"]]:
			btns.append({"label": str(mode_pair[0]), "cmd": {"type": "INTERVENE_PROPOSAL", "optionId": str(mode_pair[1])}})
		_present_modal("PROPOSAL // %s" % kind, Color(0.45, 0.85, 1.0), left, title, desc, "prop:%s:%s" % [kind, title], btns)
		return

	reset()

func _present_modal(kind_text: String, kind_color: Color, time_left: float, title: String, desc: String, sig: String, buttons: Array[Dictionary]) -> void:
	_kind_lbl.text = kind_text
	_kind_lbl.modulate = kind_color
	_timer_lbl.text = "%.0fs" % time_left
	_title_lbl.text = title
	_desc_lbl.text = desc

	if sig != _sig:
		_sig = sig
		is_collapsed = false
		_apply_collapse()
		for ch in _actions_flow.get_children():
			ch.queue_free()
		for entry: Dictionary in buttons:
			var btn := Button.new()
			btn.text = str(entry.get("label", ""))
			var cmd: Dictionary = entry.get("cmd", {})
			btn.pressed.connect(func() -> void:
				command_requested.emit(cmd)
			)
			_actions_flow.add_child(btn)
	visible = true

func _apply_collapse() -> void:
	_title_lbl.visible = not is_collapsed
	_desc_lbl.visible = not is_collapsed
	_actions_flow.visible = not is_collapsed
	_peek_btn.text = "EXPAND" if is_collapsed else "PEEK"
	if is_collapsed:
		anchor_top = 0.0
		anchor_bottom = 0.0
		offset_top = 54.0
		offset_bottom = 54.0
		grow_vertical = Control.GROW_DIRECTION_END
		custom_minimum_size = Vector2(360, 0)
	else:
		anchor_top = 0.5
		anchor_bottom = 0.5
		offset_top = 0.0
		offset_bottom = 0.0
		grow_vertical = Control.GROW_DIRECTION_BOTH
		custom_minimum_size = Vector2(540, 0)
