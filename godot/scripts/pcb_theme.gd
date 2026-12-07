class_name PcbTheme
extends RefCounted

const OBSIDIAN_PANEL_BG: Color = Color(0.015, 0.023, 0.034, 0.94)
const OBSIDIAN_BTN_BG: Color = Color(0.028, 0.044, 0.058, 0.96)
const OBSIDIAN_BTN_HOVER_BG: Color = Color(0.052, 0.135, 0.120, 0.98)
const OBSIDIAN_BTN_PRESS_BG: Color = Color(0.090, 0.255, 0.190, 1.0)
const OBSIDIAN_BTN_DISABLED_BG: Color = Color(0.018, 0.026, 0.034, 0.65)
const OBSIDIAN_INPUT_BG: Color = Color(0.012, 0.019, 0.028, 0.98)
const OBSIDIAN_TRACK_BG: Color = Color(0.016, 0.026, 0.036, 0.96)

const BORDER_EMERALD_DIM: Color = Color(0.11, 0.34, 0.28, 0.92)
const BORDER_EMERALD_CYAN: Color = Color(0.16, 0.52, 0.44, 0.95)
const BORDER_BRIGHT_CYAN: Color = Color(0.20, 0.94, 0.72, 1.0)
const BORDER_ACTIVE_EMERALD: Color = Color(0.32, 1.0, 0.70, 1.0)
const BORDER_DISABLED: Color = Color(0.08, 0.13, 0.16, 0.55)

static func build_theme() -> Theme:
	var t: Theme = Theme.new()

	var mono: SystemFont = SystemFont.new()
	mono.font_names = PackedStringArray(["Cascadia Mono", "Consolas", "DejaVu Sans Mono", "monospace"])
	t.default_font = mono
	t.default_font_size = 13

	# PanelContainer & PopupPanel: deep obsidian-glass with crisp emerald/cyan border and drop shadow
	var panel_sb: StyleBoxFlat = _make_panel_style(OBSIDIAN_PANEL_BG, BORDER_EMERALD_CYAN)
	var popup_sb: StyleBoxFlat = _make_panel_style(OBSIDIAN_PANEL_BG, BORDER_EMERALD_CYAN)
	t.set_stylebox("panel", "PanelContainer", panel_sb)
	t.set_stylebox("panel", "PopupPanel", popup_sb)

	# Button: normal / hover / pressed / disabled / focus
	var btn_normal: StyleBoxFlat = _make_button_style(OBSIDIAN_BTN_BG, BORDER_EMERALD_DIM)
	var btn_hover: StyleBoxFlat = _make_button_style(OBSIDIAN_BTN_HOVER_BG, BORDER_BRIGHT_CYAN)
	var btn_pressed: StyleBoxFlat = _make_button_style(OBSIDIAN_BTN_PRESS_BG, BORDER_ACTIVE_EMERALD)
	var btn_disabled: StyleBoxFlat = _make_button_style(OBSIDIAN_BTN_DISABLED_BG, BORDER_DISABLED)
	var btn_focus: StyleBoxFlat = _make_button_style(OBSIDIAN_BTN_BG, Color(0.22, 0.76, 0.62, 0.92))

	t.set_stylebox("normal", "Button", btn_normal)
	t.set_stylebox("hover", "Button", btn_hover)
	t.set_stylebox("pressed", "Button", btn_pressed)
	t.set_stylebox("disabled", "Button", btn_disabled)
	t.set_stylebox("focus", "Button", btn_focus)

	t.set_color("font_color", "Button", Color(0.86, 0.96, 0.92))
	t.set_color("font_hover_color", "Button", Color(0.28, 0.98, 0.74))
	t.set_color("font_pressed_color", "Button", Color(0.92, 1.0, 0.96))
	t.set_color("font_disabled_color", "Button", Color(0.50, 0.62, 0.64))
	t.set_color("font_color", "Label", Color(0.86, 0.94, 0.91))

	# TabBar: crisp top-rounded obsidian-glass tabs with emerald/cyan highlight
	var tab_unselected: StyleBoxFlat = _make_tab_style(OBSIDIAN_BTN_BG, BORDER_EMERALD_DIM, 1)
	var tab_hovered: StyleBoxFlat = _make_tab_style(OBSIDIAN_BTN_HOVER_BG, BORDER_EMERALD_CYAN, 1)
	var tab_selected: StyleBoxFlat = _make_tab_style(OBSIDIAN_BTN_PRESS_BG, BORDER_BRIGHT_CYAN, 1)
	tab_selected.border_width_top = 2
	var tab_disabled: StyleBoxFlat = _make_tab_style(OBSIDIAN_BTN_DISABLED_BG, BORDER_DISABLED, 1)

	t.set_stylebox("tab_unselected", "TabBar", tab_unselected)
	t.set_stylebox("tab_hovered", "TabBar", tab_hovered)
	t.set_stylebox("tab_selected", "TabBar", tab_selected)
	t.set_stylebox("tab_disabled", "TabBar", tab_disabled)
	t.set_stylebox("tab_focus", "TabBar", tab_hovered)
	t.set_color("font_unselected_color", "TabBar", Color(0.64, 0.78, 0.75))
	t.set_color("font_hovered_color", "TabBar", Color(0.28, 0.98, 0.74))
	t.set_color("font_selected_color", "TabBar", Color(0.90, 1.0, 0.95))
	t.set_color("font_disabled_color", "TabBar", Color(0.48, 0.60, 0.62))
	t.set_constant("h_separation", "TabBar", 4)

	# LineEdit
	var input_normal: StyleBoxFlat = _make_flat(OBSIDIAN_INPUT_BG, BORDER_EMERALD_DIM, 4, 8, 7)
	var input_focus: StyleBoxFlat = _make_flat(OBSIDIAN_INPUT_BG, BORDER_BRIGHT_CYAN, 4, 8, 7)
	t.set_stylebox("normal", "LineEdit", input_normal)
	t.set_stylebox("focus", "LineEdit", input_focus)
	t.set_color("font_color", "LineEdit", Color(0.90, 0.98, 0.95))
	t.set_color("font_placeholder_color", "LineEdit", Color(0.52, 0.66, 0.63))

	# ProgressBar: deep obsidian track + crisp emerald/cyan fill
	var bar_bg: StyleBoxFlat = _make_flat(OBSIDIAN_TRACK_BG, BORDER_EMERALD_CYAN, 3, 2, 2)
	var bar_fill: StyleBoxFlat = _make_flat(Color(0.14, 0.86, 0.58, 1.0), BORDER_ACTIVE_EMERALD, 3, 0, 0)
	t.set_stylebox("background", "ProgressBar", bar_bg)
	t.set_stylebox("fill", "ProgressBar", bar_fill)

	# Tree
	var tree_bg: StyleBoxFlat = _make_flat(OBSIDIAN_INPUT_BG, BORDER_EMERALD_DIM, 4, 6, 6)
	t.set_stylebox("panel", "Tree", tree_bg)
	t.set_color("font_color", "Tree", Color(0.80, 0.92, 0.88))
	t.set_color("font_selected_color", "Tree", Color(0.28, 0.98, 0.72))

	# RichTextLabel
	var rtl_bg: StyleBoxFlat = _make_flat(Color(0.011, 0.018, 0.026, 0.96), BORDER_EMERALD_DIM, 4, 8, 8)
	t.set_stylebox("normal", "RichTextLabel", rtl_bg)
	t.set_constant("line_separation", "RichTextLabel", 4)

	# VScrollBar & HScrollBar
	var sb_track: StyleBoxFlat = _make_flat(OBSIDIAN_TRACK_BG, Color(0.0, 0.0, 0.0, 0.0), 3, 4, 0, 0)
	var sb_grab: StyleBoxFlat = _make_flat(Color(0.16, 0.56, 0.42, 0.85), Color(0.0, 0.0, 0.0, 0.0), 3, 0, 0, 0)
	var sb_grab_hi: StyleBoxFlat = _make_flat(Color(0.24, 0.94, 0.68, 1.0), Color(0.0, 0.0, 0.0, 0.0), 3, 0, 0, 0)
	for sb_type: String in ["VScrollBar", "HScrollBar"]:
		t.set_stylebox("scroll", sb_type, sb_track)
		t.set_stylebox("grabber", sb_type, sb_grab)
		t.set_stylebox("grabber_highlight", sb_type, sb_grab_hi)
		t.set_stylebox("grabber_pressed", sb_type, sb_grab_hi)

	# CheckBox & OptionButton
	for cb_type: String in ["CheckBox", "OptionButton"]:
		t.set_stylebox("normal", cb_type, btn_normal)
		t.set_stylebox("hover", cb_type, btn_hover)
		t.set_stylebox("pressed", cb_type, btn_pressed)
		t.set_stylebox("disabled", cb_type, btn_disabled)
		t.set_stylebox("focus", cb_type, btn_focus)
		t.set_color("font_color", cb_type, Color(0.86, 0.96, 0.92))
		t.set_color("font_hover_color", cb_type, Color(0.28, 0.98, 0.74))
		t.set_color("font_pressed_color", cb_type, Color(0.92, 1.0, 0.96))
		t.set_color("font_disabled_color", cb_type, Color(0.50, 0.62, 0.64))

	# PopupMenu
	var pop_sep: StyleBoxFlat = _make_flat(BORDER_EMERALD_DIM, BORDER_EMERALD_DIM, 0, 0, 0, 0)
	pop_sep.content_margin_top = 1.0
	pop_sep.content_margin_bottom = 1.0
	t.set_stylebox("panel", "PopupMenu", popup_sb)
	t.set_stylebox("hover", "PopupMenu", btn_hover)
	t.set_stylebox("separator", "PopupMenu", pop_sep)
	t.set_color("font_color", "PopupMenu", Color(0.86, 0.96, 0.92))
	t.set_color("font_hover_color", "PopupMenu", Color(0.28, 0.98, 0.74))
	t.set_color("font_disabled_color", "PopupMenu", Color(0.50, 0.62, 0.64))
	t.set_color("font_accelerator_color", "PopupMenu", Color(0.52, 0.70, 0.66))

	# TooltipPanel & TooltipLabel
	var tip_sb: StyleBoxFlat = _make_panel_style(Color(0.015, 0.028, 0.040, 0.97), BORDER_EMERALD_CYAN)
	tip_sb.content_margin_left = 10.0
	tip_sb.content_margin_right = 10.0
	tip_sb.content_margin_top = 6.0
	tip_sb.content_margin_bottom = 6.0
	t.set_stylebox("panel", "TooltipPanel", tip_sb)
	t.set_color("font_color", "TooltipLabel", Color(0.88, 0.96, 0.93))

	return t


static func active_emerald_button() -> StyleBoxFlat:
	return _make_button_style(Color(0.11, 0.72, 0.48, 1.0), BORDER_ACTIVE_EMERALD)


static func _make_panel_style(bg: Color, border: Color) -> StyleBoxFlat:
	var sb: StyleBoxFlat = _make_flat(bg, border, 5, 12, 12)
	sb.shadow_color = Color(0.0, 0.0, 0.0, 0.55)
	sb.shadow_size = 6
	sb.shadow_offset = Vector2(0.0, 2.0)
	return sb


static func _make_button_style(bg: Color, border: Color) -> StyleBoxFlat:
	var sb: StyleBoxFlat = _make_flat(bg, border, 4, 12, 6, 1)
	sb.border_width_left = 2
	sb.border_width_bottom = 2
	return sb


static func _make_flat(
	bg: Color,
	border: Color,
	corner_radius: int,
	margin_x: int,
	margin_y: int,
	border_width: int = 1
) -> StyleBoxFlat:
	var sb: StyleBoxFlat = StyleBoxFlat.new()
	sb.bg_color = bg
	sb.border_color = border
	sb.set_border_width_all(border_width)
	sb.set_corner_radius_all(corner_radius)
	sb.content_margin_left = float(margin_x)
	sb.content_margin_right = float(margin_x)
	sb.content_margin_top = float(margin_y)
	sb.content_margin_bottom = float(margin_y)
	return sb


static func _make_tab_style(bg: Color, border: Color, border_width: int) -> StyleBoxFlat:
	var sb: StyleBoxFlat = _make_flat(bg, border, 0, 14, 6, border_width)
	sb.corner_radius_top_left = 4
	sb.corner_radius_top_right = 4
	return sb
