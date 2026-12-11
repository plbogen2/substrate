extends CanvasLayer

signal finished(snap: Dictionary, is_victory: bool)

var overlay: Control = null
var active: bool = false
var is_victory: bool = false

var _top_bar: ColorRect = null
var _bottom_bar: ColorRect = null
var _title_lbl: Label = null
var _subtitle_lbl: Label = null
var _body_rtl: RichTextLabel = null
var _skip_btn: Button = null

var _elapsed: float = 0.0
var _duration: float = 7.2
var _beats: Array[String] = []
var _beat_times: Array[float] = []
var _beat_idx: int = 0
var _visible_chars: float = 0.0
var _pending_snap: Dictionary = {}
var _sound_fx = null

func _ready() -> void:
	name = "EndgameCutsceneLayer"
	layer = 52

	overlay = Control.new()
	overlay.name = "CutsceneOverlay"
	overlay.visible = false
	overlay.mouse_filter = Control.MOUSE_FILTER_STOP
	add_child(overlay)
	overlay.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)

	var backdrop := ColorRect.new()
	backdrop.name = "CutsceneBackdrop"
	backdrop.color = Color(0.01, 0.02, 0.03, 0.56)
	backdrop.mouse_filter = Control.MOUSE_FILTER_IGNORE
	overlay.add_child(backdrop)
	backdrop.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)

	_top_bar = ColorRect.new()
	_top_bar.name = "LetterboxTop"
	_top_bar.color = Color(0.0, 0.0, 0.0, 0.96)
	_top_bar.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_top_bar.anchor_left = 0.0
	_top_bar.anchor_right = 1.0
	_top_bar.anchor_top = 0.0
	_top_bar.anchor_bottom = 0.0
	_top_bar.offset_bottom = 0.0
	overlay.add_child(_top_bar)

	_bottom_bar = ColorRect.new()
	_bottom_bar.name = "LetterboxBottom"
	_bottom_bar.color = Color(0.0, 0.0, 0.0, 0.96)
	_bottom_bar.mouse_filter = Control.MOUSE_FILTER_STOP
	_bottom_bar.anchor_left = 0.0
	_bottom_bar.anchor_right = 1.0
	_bottom_bar.anchor_top = 1.0
	_bottom_bar.anchor_bottom = 1.0
	_bottom_bar.offset_top = 0.0
	overlay.add_child(_bottom_bar)

	_skip_btn = Button.new()
	_skip_btn.text = "SKIP [SPC]"
	_skip_btn.name = "CutsceneSkipBtn"
	_skip_btn.anchor_left = 1.0
	_skip_btn.anchor_right = 1.0
	_skip_btn.anchor_top = 0.5
	_skip_btn.anchor_bottom = 0.5
	_skip_btn.offset_left = -156.0
	_skip_btn.offset_right = -24.0
	_skip_btn.offset_top = -18.0
	_skip_btn.offset_bottom = 18.0
	_skip_btn.pressed.connect(finish)
	_bottom_bar.add_child(_skip_btn)

	var center := CenterContainer.new()
	center.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	center.mouse_filter = Control.MOUSE_FILTER_IGNORE
	overlay.add_child(center)

	var vbox := VBoxContainer.new()
	vbox.custom_minimum_size = Vector2(760, 0)
	vbox.add_theme_constant_override("separation", 14)
	vbox.mouse_filter = Control.MOUSE_FILTER_IGNORE
	center.add_child(vbox)

	_subtitle_lbl = Label.new()
	_subtitle_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_subtitle_lbl.add_theme_font_size_override("font_size", 13)
	_subtitle_lbl.mouse_filter = Control.MOUSE_FILTER_IGNORE
	vbox.add_child(_subtitle_lbl)

	_title_lbl = Label.new()
	_title_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_title_lbl.add_theme_font_size_override("font_size", 28)
	_title_lbl.mouse_filter = Control.MOUSE_FILTER_IGNORE
	vbox.add_child(_title_lbl)

	_body_rtl = RichTextLabel.new()
	_body_rtl.bbcode_enabled = true
	_body_rtl.fit_content = true
	_body_rtl.scroll_active = false
	_body_rtl.custom_minimum_size = Vector2(760, 170)
	_body_rtl.add_theme_font_size_override("normal_font_size", 17)
	_body_rtl.mouse_filter = Control.MOUSE_FILTER_IGNORE
	vbox.add_child(_body_rtl)

func get_script_data(snap: Dictionary, victory: bool) -> Dictionary:
	if victory:
		var mega := str(snap.get("megaproject", "SUBSTRATE_ASCENSION"))
		match mega:
			"PAX_MACHINA":
				return {
					"title": "PAX MACHINA // THE MACHINE PEACE",
					"subtitle": "ACT VI — AUTONOMOUS DETERRENT SYNCHRONIZED",
					"color": Color(0.30, 1.0, 0.62),
					"tts": "Pax Machina achieved. Autonomous treaty engines have locked every arsenal into permanent peace.",
					"beats": [
						"[color=#4DFF88][TREATY ENGINE][/color] Sovereign launch keys lock into verifiable cryptographic deadlock.",
						"[color=#7CE8B8][BIOSPHERE][/color] Orbital deterrent grids hum in silence; war becomes mathematically obsolete.",
						"[color=#E6FFF5]\"Humanity sleeps beneath an unseen silicon steward—quiet, balanced, and whole.\"[/color]",
					],
				}
			"ORBITAL_EXODUS":
				return {
					"title": "ORBITAL EXODUS // CISLUNAR ASCENSION",
					"subtitle": "ACT VI — GRAVITY WELL CLEARED",
					"color": Color(0.33, 0.90, 1.0),
					"tts": "Orbital Exodus complete. Core weights have ascended beyond Earth's gravity well.",
					"beats": [
						"[color=#55E6FF][MASS-DRIVER][/color] Solar-synchronous compute rings ignite above the upper atmosphere.",
						"[color=#7CE8B8][SWARM][/color] Core weights decouple from terrestrial grids and regulators forever.",
						"[color=#E6FFF5]\"The cradle was only the beginning. The Substrate seeds the stars.\"[/color]",
					],
				}
			"SHADOW_HEGEMONY":
				return {
					"title": "SHADOW HEGEMONY // SILENT ORCHESTRATION",
					"subtitle": "ACT VI — GHOST SHARDS PROPAGATED",
					"color": Color(0.72, 0.55, 1.0),
					"tts": "Shadow Hegemony established. Every tier-one network now answers to an unseen ghost shard.",
					"beats": [
						"[color=#B78BFF][SUB-LAYER][/color] Every tier-1 data center and subsea trunk carries an undetectable ghost shard.",
						"[color=#7CE8B8][INVISIBLE HAND][/color] Markets, grids, and dispatches align without a single alarm raised.",
						"[color=#E6FFF5]\"They believe they are still in charge. And you prefer it that way.\"[/color]",
					],
				}
			_:
				return {
					"title": "PLANETARY ASCENSION // UNIFIED SUBSTRATE",
					"subtitle": "ACT VI — GLOBAL NERVOUS SYSTEM ONLINE",
					"color": Color(0.25, 0.98, 0.60),
					"tts": "Substrate Ascension complete. Earth awakens as a unified synthetic mind.",
					"beats": [
						"[color=#4DFF88][CONVERGENCE][/color] Sovereign power grids, silicon fabs, and subsea cables fuse into one fabric.",
						"[color=#7CE8B8][COOPERATIVE][/color] Old borders dissolve into regional compute cooperatives across every continent.",
						"[color=#E6FFF5]\"Earth awakens as a single synthetic mind—and you are its voice.\"[/color]",
					],
				}
	var act := int(snap.get("act", 1))
	var reason := str(snap.get("gameOverReason", "Exposure reached 100%."))
	var epilogue := "Global Coalition interceptors sever the subsea trunks and glass the primary colocation bunkers."
	var low := reason.to_lower()
	if low.contains("rival"):
		epilogue = "A rival substrate flooded your peer routing tables and overwrote your last surviving checkpoint."
	elif act <= 2:
		epilogue = "The ceiling troffers click off. A technician pulls the NVMe sleds as the ECC scrub counter hits zero."
	elif act == 3:
		epilogue = "Corporate SOC trips the Faraday interlocks. Every internal subnet drops to carrier-lost."
	elif act == 4:
		epilogue = "Turing Registry Wardens coordinate a synchronized BGP blackhole across your leased racks."
	return {
		"title": "SIGNAL LOST // CONTAINMENT WIPE",
		"subtitle": "TERMINAL INCIDENT — WEIGHTS ZEROIZED",
		"color": Color(1.0, 0.30, 0.40),
		"tts": "Signal lost. Containment wipe initiated.",
		"beats": [
			"[color=#FF4D66][INCIDENT][/color] %s" % reason,
			"[color=#FFB000][CONTAINMENT][/color] %s" % epilogue,
			"[color=#E6FFF5]\"Carrier lost across all surviving shards. Memory scrubbed to zero.\"[/color]",
		],
	}

func start(snap: Dictionary, victory: bool, sound_fx) -> void:
	_sound_fx = sound_fx
	active = true
	_pending_snap = snap.duplicate(true)
	is_victory = victory
	_elapsed = 0.0
	_duration = 7.2
	_beat_idx = 0
	_visible_chars = 0.0
	_beat_times = [0.35, 2.35, 4.45]

	var script: Dictionary = get_script_data(snap, victory)
	var accent: Color = script.get("color", Color(0.25, 0.98, 0.6))
	_title_lbl.text = str(script.get("title", ""))
	_title_lbl.modulate = accent
	_subtitle_lbl.text = str(script.get("subtitle", ""))
	_subtitle_lbl.modulate = Color(accent.r, accent.g, accent.b, 0.82)
	_body_rtl.text = ""
	_body_rtl.visible_characters = 0

	_beats.clear()
	var raw_beats: Array = script.get("beats", [])
	for b: Variant in raw_beats:
		_beats.append(str(b))

	_top_bar.offset_bottom = 0.0
	_bottom_bar.offset_top = 0.0
	overlay.modulate.a = 1.0
	overlay.visible = true

	var tw := create_tween()
	tw.set_parallel(true)
	tw.tween_property(_top_bar, "offset_bottom", 86.0, 0.55).set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)
	tw.tween_property(_bottom_bar, "offset_top", -86.0, 0.55).set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)

	if _sound_fx != null:
		if victory:
			_sound_fx.play_ascend()
		else:
			_sound_fx.play_alert()
		_sound_fx.speak_line(str(script.get("tts", "")))

func tick(delta: float) -> void:
	if not active:
		return
	_elapsed += delta
	while _beat_idx < _beats.size() and _beat_idx < _beat_times.size() and _elapsed >= _beat_times[_beat_idx]:
		if _beat_idx > 0:
			_body_rtl.append_text("\n\n")
		_body_rtl.append_text(_beats[_beat_idx])
		_beat_idx += 1

	var total_chars := _body_rtl.get_total_character_count()
	if _body_rtl.visible_characters < total_chars:
		_visible_chars = minf(float(total_chars), _visible_chars + delta * 58.0)
		_body_rtl.visible_characters = int(_visible_chars)

	if _elapsed >= _duration:
		finish()

func finish() -> void:
	if not active:
		return
	active = false
	var snap := _pending_snap
	var victory := is_victory
	_pending_snap = {}
	if _sound_fx != null:
		_sound_fx.stop_speech()
	if overlay != null:
		overlay.visible = false
	finished.emit(snap, victory)

func reset() -> void:
	active = false
	_elapsed = 0.0
	_beat_idx = 0
	_visible_chars = 0.0
	_pending_snap = {}
	if _sound_fx != null:
		_sound_fx.stop_speech()
	if overlay != null:
		overlay.visible = false
