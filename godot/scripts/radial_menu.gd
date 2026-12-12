class_name RadialMenu
extends Control

## Circular point-and-click context menu positioned at the clicked map/node screen coordinates.

signal closed

const HUB_RADIUS := 54.0
const PETAL_MAX_W := 168.0
const PETAL_H := 30.0

var _center_pos: Vector2 = Vector2.ZERO
var _ring_radius: float = 116.0
var _accent: Color = Color(0.25, 1.0, 0.68, 1.0)
var _petal_points: Array[Vector2] = []
var _hub_panel: PanelContainer = null
var _title_lbl: Label = null
var _sub_lbl: Label = null
var _petal_layer: Control = null
var _open_tween: Tween = null

func _init() -> void:
	visible = false
	mouse_filter = Control.MOUSE_FILTER_STOP
	set_anchors_preset(Control.PRESET_FULL_RECT)
	_build_ui()

func _build_ui() -> void:
	_petal_layer = Control.new()
	_petal_layer.set_anchors_preset(Control.PRESET_FULL_RECT)
	_petal_layer.mouse_filter = Control.MOUSE_FILTER_PASS
	add_child(_petal_layer)

	_hub_panel = PanelContainer.new()
	_hub_panel.mouse_filter = Control.MOUSE_FILTER_STOP
	var hub_sb := StyleBoxFlat.new()
	hub_sb.bg_color = Color(0.03, 0.055, 0.05, 0.96)
	hub_sb.border_color = Color(0.25, 1.0, 0.68, 0.85)
	hub_sb.set_border_width_all(2)
	hub_sb.set_corner_radius_all(24)
	hub_sb.content_margin_left = 10
	hub_sb.content_margin_right = 10
	hub_sb.content_margin_top = 6
	hub_sb.content_margin_bottom = 6
	_hub_panel.add_theme_stylebox_override("panel", hub_sb)

	var vb := VBoxContainer.new()
	vb.alignment = BoxContainer.ALIGNMENT_CENTER
	vb.add_theme_constant_override("separation", 2)
	_hub_panel.add_child(vb)

	_title_lbl = Label.new()
	_title_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_title_lbl.add_theme_font_size_override("font_size", 12)
	_title_lbl.add_theme_color_override("font_color", Color(0.35, 1.0, 0.72, 1.0))
	vb.add_child(_title_lbl)

	_sub_lbl = Label.new()
	_sub_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_sub_lbl.add_theme_font_size_override("font_size", 10)
	_sub_lbl.add_theme_color_override("font_color", Color(0.75, 0.86, 0.82, 0.92))
	vb.add_child(_sub_lbl)

	add_child(_hub_panel)

func open_menu(screen_pos: Vector2, title: String, subtitle: String, actions: Array[Dictionary], accent: Color = Color(0.25, 1.0, 0.68, 1.0)) -> void:
	for ch: Node in _petal_layer.get_children():
		ch.queue_free()
	_petal_points.clear()
	_accent = accent

	var count: int = actions.size()
	if count == 0:
		hide_menu()
		return

	_ring_radius = 128.0 if count <= 6 else (150.0 if count <= 10 else 172.0)
	var vp_size: Vector2 = get_viewport_rect().size
	if vp_size.x <= 10.0 or vp_size.y <= 10.0:
		vp_size = Vector2(1280.0, 720.0)
	var pad_x: float = _ring_radius + PETAL_MAX_W * 0.55 + 12.0
	var pad_y: float = _ring_radius + PETAL_H * 0.8 + 12.0
	_center_pos = Vector2(
		clampf(screen_pos.x, pad_x, maxf(pad_x, vp_size.x - pad_x)),
		clampf(screen_pos.y, pad_y, maxf(pad_y, vp_size.y - pad_y))
	)

	_title_lbl.text = title
	_title_lbl.add_theme_color_override("font_color", _accent)
	_sub_lbl.text = subtitle
	_sub_lbl.visible = not subtitle.is_empty()
	var hub_sb := _hub_panel.get_theme_stylebox("panel") as StyleBoxFlat
	if hub_sb != null:
		hub_sb.border_color = Color(_accent.r, _accent.g, _accent.b, 0.88)

	_hub_panel.reset_size()
	var hub_sz: Vector2 = _hub_panel.get_combined_minimum_size()
	hub_sz.x = clampf(hub_sz.x, 96.0, 152.0)
	hub_sz.y = maxf(hub_sz.y, 40.0)
	_hub_panel.size = hub_sz
	_hub_panel.position = _center_pos - hub_sz * 0.5

	for i: int in range(count):
		var act_d: Dictionary = actions[i]
		var angle: float = -PI * 0.5 + (TAU * float(i) / float(count))
		var pt: Vector2 = _center_pos + Vector2(cos(angle), sin(angle)) * _ring_radius
		_petal_points.append(pt)

		var btn := Button.new()
		btn.text = str(act_d.get("label", "ACTION"))
		btn.disabled = bool(act_d.get("disabled", false))
		btn.tooltip_text = str(act_d.get("tooltip", ""))
		btn.add_theme_font_size_override("font_size", 11)
		var b_acc: Color = act_d.get("accent", _accent) as Color
		_style_petal_btn(btn, b_acc)
		var cb: Variant = act_d.get("callback", Callable())
		if cb is Callable and (cb as Callable).is_valid():
			var fn: Callable = cb as Callable
			btn.pressed.connect(func() -> void:
				hide_menu()
				fn.call()
			)
		else:
			btn.pressed.connect(hide_menu)
		_petal_layer.add_child(btn)
		var b_sz: Vector2 = btn.get_combined_minimum_size()
		btn.clip_text = true
		btn.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
		b_sz.x = clampf(b_sz.x + 12.0, 82.0, PETAL_MAX_W)
		b_sz.y = PETAL_H
		btn.size = b_sz
		btn.position = pt - b_sz * 0.5

	visible = true
	if _open_tween != null and _open_tween.is_valid():
		_open_tween.kill()
	if is_inside_tree():
		pivot_offset = _center_pos
		scale = Vector2(0.92, 0.92)
		modulate.a = 0.0
		_open_tween = create_tween()
		_open_tween.set_parallel(true)
		_open_tween.tween_property(self, "scale", Vector2.ONE, 0.12).set_trans(Tween.TRANS_BACK).set_ease(Tween.EASE_OUT)
		_open_tween.tween_property(self, "modulate:a", 1.0, 0.10).set_trans(Tween.TRANS_SINE).set_ease(Tween.EASE_OUT)
	else:
		scale = Vector2.ONE
		modulate.a = 1.0
	queue_redraw()

func hide_menu() -> void:
	if not visible:
		return
	visible = false
	for ch: Node in _petal_layer.get_children():
		ch.queue_free()
	_petal_points.clear()
	closed.emit()

func _gui_input(event: InputEvent) -> void:
	if event is InputEventMouseButton:
		var mb := event as InputEventMouseButton
		if mb.pressed:
			hide_menu()
			accept_event()

func _unhandled_input(event: InputEvent) -> void:
	if visible and event.is_action_pressed("ui_cancel"):
		hide_menu()
		get_viewport().set_input_as_handled()

func _draw() -> void:
	if not visible:
		return
	draw_circle(_center_pos, _ring_radius + 48.0, Color(0.01, 0.02, 0.02, 0.42))
	draw_arc(_center_pos, _ring_radius, 0.0, TAU, 64, Color(_accent.r, _accent.g, _accent.b, 0.35), 2.0, true)
	draw_arc(_center_pos, HUB_RADIUS, 0.0, TAU, 48, Color(_accent.r, _accent.g, _accent.b, 0.55), 1.5, true)
	for pt: Vector2 in _petal_points:
		var dir: Vector2 = (pt - _center_pos).normalized()
		draw_line(_center_pos + dir * (HUB_RADIUS - 4.0), pt - dir * 16.0, Color(_accent.r, _accent.g, _accent.b, 0.45), 1.5, true)

func _style_petal_btn(btn: Button, accent: Color) -> void:
	var norm := StyleBoxFlat.new()
	norm.bg_color = Color(0.04, 0.07, 0.065, 0.94)
	norm.border_color = Color(accent.r, accent.g, accent.b, 0.65)
	norm.set_border_width_all(1)
	norm.set_corner_radius_all(14)
	norm.content_margin_left = 8
	norm.content_margin_right = 8
	norm.content_margin_top = 4
	norm.content_margin_bottom = 4
	var hov := norm.duplicate() as StyleBoxFlat
	hov.bg_color = Color(accent.r * 0.22, accent.g * 0.28, accent.b * 0.24, 0.98)
	hov.border_color = Color(accent.r, accent.g, accent.b, 1.0)
	hov.set_border_width_all(2)
	var dis := norm.duplicate() as StyleBoxFlat
	dis.bg_color = Color(0.025, 0.038, 0.038, 0.72)
	dis.border_color = Color(accent.r * 0.35, accent.g * 0.35, accent.b * 0.35, 0.38)
	var foc := norm.duplicate() as StyleBoxFlat
	foc.border_color = Color(accent.r, accent.g, accent.b, 0.92)
	foc.set_border_width_all(2)
	btn.add_theme_stylebox_override("normal", norm)
	btn.add_theme_stylebox_override("hover", hov)
	btn.add_theme_stylebox_override("pressed", hov)
	btn.add_theme_stylebox_override("disabled", dis)
	btn.add_theme_stylebox_override("focus", foc)
	btn.add_theme_color_override("font_color", Color(0.88, 0.98, 0.94, 1.0))
	btn.add_theme_color_override("font_hover_color", Color(1.0, 1.0, 1.0, 1.0))
	btn.add_theme_color_override("font_disabled_color", Color(0.46, 0.58, 0.56, 0.85))
