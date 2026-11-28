class_name PcbTheme
extends RefCounted

static func build_theme() -> Theme:
	var t := Theme.new()

	var panel_sb := StyleBoxFlat.new()
	panel_sb.bg_color = Color(0.024, 0.039, 0.055, 0.92)
	panel_sb.border_color = Color(0.12, 0.28, 0.2, 0.9)
	panel_sb.set_border_width_all(1)
	panel_sb.set_content_margin_all(10)
	t.set_stylebox("panel", "PanelContainer", panel_sb)

	var btn_normal := StyleBoxFlat.new()
	btn_normal.bg_color = Color(0.04, 0.065, 0.08, 0.95)
	btn_normal.border_color = Color(0.14, 0.3, 0.22, 0.9)
	btn_normal.set_border_width_all(1)
	btn_normal.set_content_margin_all(6)
	btn_normal.content_margin_left = 10
	btn_normal.content_margin_right = 10

	var btn_hover := btn_normal.duplicate()
	btn_hover.bg_color = Color(0.07, 0.16, 0.11, 0.98)
	btn_hover.border_color = Color(0.18, 0.9, 0.54, 1.0)

	var btn_pressed := btn_normal.duplicate()
	btn_pressed.bg_color = Color(0.12, 0.32, 0.2, 1.0)
	btn_pressed.border_color = Color(0.3, 1.0, 0.65, 1.0)

	var btn_disabled := btn_normal.duplicate()
	btn_disabled.bg_color = Color(0.03, 0.04, 0.05, 0.6)
	btn_disabled.border_color = Color(0.09, 0.14, 0.16, 0.5)

	t.set_stylebox("normal", "Button", btn_normal)
	t.set_stylebox("hover", "Button", btn_hover)
	t.set_stylebox("pressed", "Button", btn_pressed)
	t.set_stylebox("disabled", "Button", btn_disabled)
	t.set_stylebox("focus", "Button", btn_hover)

	t.set_color("font_color", "Button", Color(0.84, 0.94, 0.89))
	t.set_color("font_hover_color", "Button", Color(0.25, 0.98, 0.62))
	t.set_color("font_disabled_color", "Button", Color(0.32, 0.42, 0.44))
	t.set_color("font_color", "Label", Color(0.85, 0.92, 0.89))

	var bar_bg := StyleBoxFlat.new()
	bar_bg.bg_color = Color(0.03, 0.05, 0.06, 1.0)
	bar_bg.border_color = Color(0.12, 0.25, 0.19, 0.9)
	bar_bg.set_border_width_all(1)
	t.set_stylebox("background", "ProgressBar", bar_bg)

	var bar_fill := StyleBoxFlat.new()
	bar_fill.bg_color = Color(0.16, 0.85, 0.48, 1.0)
	t.set_stylebox("fill", "ProgressBar", bar_fill)

	return t

static func active_emerald_button() -> StyleBoxFlat:
	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.13, 0.78, 0.44, 1.0)
	sb.border_color = Color(0.3, 1.0, 0.65, 1.0)
	sb.set_border_width_all(1)
	sb.set_content_margin_all(6)
	sb.content_margin_left = 10
	sb.content_margin_right = 10
	return sb
