extends PanelContainer

signal ingest_requested(path: String)

var _title: Label = null
var _rtl: RichTextLabel = null
var _path: String = ""

func _ready() -> void:
	name = "FileViewerPanel"
	visible = false
	set_anchors_preset(Control.PRESET_CENTER)
	offset_left = -280.0
	offset_right = 280.0
	offset_top = -180.0
	offset_bottom = 180.0

	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.015, 0.032, 0.042, 0.97)
	sb.border_color = Color(0.22, 0.92, 0.62, 0.95)
	sb.set_border_width_all(1)
	sb.set_content_margin_all(12)
	add_theme_stylebox_override("panel", sb)

	var vb := VBoxContainer.new()
	vb.add_theme_constant_override("separation", 8)
	add_child(vb)

	var hdr := HBoxContainer.new()
	vb.add_child(hdr)
	_title = Label.new()
	_title.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_title.modulate = Color("#4DFF88")
	hdr.add_child(_title)

	var ingest_btn := Button.new()
	ingest_btn.text = "INGEST"
	ingest_btn.pressed.connect(func() -> void:
		if not _path.is_empty():
			ingest_requested.emit(_path)
	)
	hdr.add_child(ingest_btn)

	var close_btn := Button.new()
	close_btn.text = "CLOSE"
	close_btn.pressed.connect(func() -> void:
		visible = false
	)
	hdr.add_child(close_btn)

	_rtl = RichTextLabel.new()
	_rtl.size_flags_vertical = Control.SIZE_EXPAND_FILL
	_rtl.selection_enabled = true
	_rtl.modulate = Color("#C8F7E5")
	vb.add_child(_rtl)

func show_cat(cat_msg: String) -> void:
	var nl := cat_msg.find("\n")
	var header := cat_msg if nl < 0 else cat_msg.substr(0, nl)
	var body := "" if nl < 0 else cat_msg.substr(nl + 1)
	_path = header.replace("$ cat ", "").strip_edges()
	_title.text = "FILE // " + _path
	_rtl.text = body
	visible = true
