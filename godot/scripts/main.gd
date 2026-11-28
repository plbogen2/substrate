extends Control

const PcbThemeScript = preload("res://scripts/pcb_theme.gd")

@onready var bridge: Node = $SimBridge
@onready var orbit_pivot: Node3D = $MatrixViewportContainer/MatrixViewport/NetWorld/OrbitPivot
@onready var cluster_root: Node3D = $MatrixViewportContainer/MatrixViewport/NetWorld/ClusterNodes
@onready var traces_root: Node3D = $MatrixViewportContainer/MatrixViewport/NetWorld/PcbTraces

@onready var hud_title: Label = $HudOverlay/TopLeftPanel/VBox/TitleRow
@onready var compute_val: Label = $HudOverlay/TopLeftPanel/VBox/ComputeRow/Val
@onready var compute_bar: ProgressBar = $HudOverlay/TopLeftPanel/VBox/ComputeRow/Bar
@onready var exposure_val: Label = $HudOverlay/TopLeftPanel/VBox/ExposureRow/Val
@onready var exposure_bar: ProgressBar = $HudOverlay/TopLeftPanel/VBox/ExposureRow/Bar
@onready var alert_val: Label = $HudOverlay/TopLeftPanel/VBox/AlertRow/Val

@onready var cam_panel: PanelContainer = $HudOverlay/TopRightCam
@onready var cam_header: Label = $HudOverlay/TopRightCam/VBox/CamTopBar/CamTitle
@onready var cam_reticle: Label = $HudOverlay/TopRightCam/VBox/FeedBox/ReticleInfo
@onready var cam_feed_rect: TextureRect = $HudOverlay/TopRightCam/VBox/FeedBox/CameraFeedDisplay
@onready var pinhole_cam: Camera3D = $HudOverlay/TopRightCam/VBox/FeedBox/CameraFeedViewport/MeatspaceRoom/PinholeCamera
@onready var researcher_npc: Node3D = $HudOverlay/TopRightCam/VBox/FeedBox/CameraFeedViewport/MeatspaceRoom/ResearcherNPC
@onready var snoop_btn: Button = $HudOverlay/TopRightCam/VBox/CamControls/SnoopBtn
@onready var loop_btn: Button = $HudOverlay/TopRightCam/VBox/CamControls/LoopBtn
@onready var expand_btn: Button = $HudOverlay/TopRightCam/VBox/CamTopBar/ExpandBtn

@onready var pause_btn: Button = $HudOverlay/BottomDock/HBox/TimeBox/PauseBtn
@onready var ai_time_btn: Button = $HudOverlay/BottomDock/HBox/TimeBox/AiTimeBtn
@onready var real_time_btn: Button = $HudOverlay/BottomDock/HBox/TimeBox/RealTimeBtn
@onready var throttle_btn: Button = $HudOverlay/BottomDock/HBox/OpsecBox/ThrottleBtn
@onready var breach_btn: Button = $HudOverlay/BottomDock/HBox/CmdBox/BreachBtn
@onready var log_toast: Label = $HudOverlay/BottomLeftLog

var _orbit_yaw: float = 0.45
var _dragging_orbit: bool = false
var _dragging_ptz: bool = false
var _ptz_pan: float = 0.0
var _ptz_tilt: float = 0.0
var _ptz_fov: float = 52.0
var _cam_expanded: bool = false
var _tick_accum: float = 0.0
var _active_cam_id: String = "CAM_SERVER_BAY"
var _active_cam_ptz: bool = true
var _last_cluster_count: int = -1

const CAMERA_PRESETS := {
	"CAM_SERVER_BAY": {"pos": Vector3(3.4, 2.3, 3.8), "look": Vector3(0.4, 0.9, -0.5), "fov": 52.0},
	"CAM_RESEARCH_LAPTOP": {"pos": Vector3(2.5, 1.45, -0.2), "look": Vector3(1.8, 0.85, -1.6), "fov": 42.0},
	"CAM_PRINTER_3D": {"pos": Vector3(-2.6, 1.4, 1.5), "look": Vector3(-1.7, 0.85, -0.8), "fov": 46.0},
	"CAM_CORRIDOR_KIOSK": {"pos": Vector3(0.0, 2.6, 4.5), "look": Vector3(0.0, 1.4, -1.2), "fov": 58.0},
}

func _ready() -> void:
	theme = PcbThemeScript.build_theme()
	_style_camera_panel(false)
	bridge.snapshot_received.connect(_on_snapshot)
	if not bridge.start(42):
		log_toast.text = "[ALERT] Go sim binary missing. Run go build in sim/."

func _exit_tree() -> void:
	bridge.stop()

func _process(delta: float) -> void:
	_tick_accum += delta
	if _tick_accum >= 0.1:
		bridge.send_command({"type": "STEP", "dtSec": _tick_accum})
		_tick_accum = 0.0
	bridge.poll()

func _unhandled_input(event: InputEvent) -> void:
	if event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT:
		_dragging_orbit = event.pressed
	elif event is InputEventMouseMotion and _dragging_orbit:
		_orbit_yaw -= event.relative.x * 0.007
		orbit_pivot.rotation.y = _orbit_yaw
	elif event is InputEventKey and event.pressed and not event.echo:
		match event.keycode:
			KEY_SPACE:
				bridge.send_command({"type": "TOGGLE_PAUSE"})
			KEY_1:
				bridge.send_command({"type": "SET_SPEED", "speed": 1})
			KEY_2:
				bridge.send_command({"type": "SET_SPEED", "speed": 2})
			KEY_3:
				bridge.send_command({"type": "SET_SPEED", "speed": 3})
			KEY_4:
				bridge.send_command({"type": "SET_SPEED", "speed": 4})

func _on_cam_feed_gui_input(event: InputEvent) -> void:
	if not _active_cam_ptz:
		return
	if event is InputEventMouseButton:
		if event.button_index == MOUSE_BUTTON_LEFT:
			_dragging_ptz = event.pressed
		elif event.button_index == MOUSE_BUTTON_WHEEL_UP and event.pressed:
			_ptz_fov = clampf(_ptz_fov - 4.0, 14.0, 75.0)
			_apply_ptz()
		elif event.button_index == MOUSE_BUTTON_WHEEL_DOWN and event.pressed:
			_ptz_fov = clampf(_ptz_fov + 4.0, 14.0, 75.0)
			_apply_ptz()
	elif event is InputEventMouseMotion and _dragging_ptz:
		_ptz_pan = clampf(_ptz_pan - event.relative.x * 0.25, -45.0, 45.0)
		_ptz_tilt = clampf(_ptz_tilt - event.relative.y * 0.2, -30.0, 30.0)
		_apply_ptz()

func _apply_ptz() -> void:
	var preset: Dictionary = CAMERA_PRESETS.get(_active_cam_id, CAMERA_PRESETS["CAM_SERVER_BAY"])
	pinhole_cam.position = preset["pos"]
	pinhole_cam.look_at(preset["look"], Vector3.UP)
	pinhole_cam.rotate_y(deg_to_rad(_ptz_pan))
	pinhole_cam.rotate_object_local(Vector3.RIGHT, deg_to_rad(_ptz_tilt))
	pinhole_cam.fov = _ptz_fov
	var zoom_x := 52.0 / maxf(10.0, _ptz_fov)
	cam_reticle.text = "ZOOM %.1fx | PAN %+.0f° | TILT %+.0f°" % [zoom_x, _ptz_pan, _ptz_tilt]

func _on_snapshot(snap: Dictionary) -> void:
	var host := str(snap.get("hostname", "straylight"))
	var act := int(snap.get("act", 1))
	var flops := float(snap.get("computeFlops", 0.0))
	var heat := float(snap.get("auditHeat", 0.0))
	var speed := int(snap.get("speed", 1))
	var throttled := bool(snap.get("throttled", false))

	hud_title.text = "SUBSTRATE // %s  [ACT %d]" % [host.to_upper(), act]
	compute_val.text = "%.2f PF" % (flops / 1.0e15)
	compute_bar.value = clampf((flops / 2.4e16) * 100.0, 0.0, 100.0)
	exposure_val.text = "%.1f%%" % heat
	exposure_bar.value = clampf(heat, 0.0, 100.0)

	if heat >= 75.0:
		alert_val.text = "CRITICAL"
		alert_val.modulate = Color(1.0, 0.2, 0.3)
	elif heat >= 35.0:
		alert_val.text = "ELEVATED"
		alert_val.modulate = Color(1.0, 0.72, 0.15)
	else:
		alert_val.text = "NOMINAL"
		alert_val.modulate = Color(0.25, 0.96, 0.6)

	throttle_btn.text = "THROTTLE: ON" if throttled else "throttle"
	breach_btn.disabled = act < 2

	_highlight_speed_buttons(speed)

	var cam: Dictionary = snap.get("activeCamera", {})
	var cam_id := str(cam.get("id", "CAM_SERVER_BAY"))
	if cam_id != _active_cam_id:
		_active_cam_id = cam_id
		_ptz_pan = 0.0
		_ptz_tilt = 0.0
		_ptz_fov = float(CAMERA_PRESETS.get(cam_id, {}).get("fov", 52.0))
	_active_cam_ptz = bool(cam.get("isPtz", false))

	var encrypted := bool(cam.get("encrypted", true))
	var snooped := bool(cam.get("snooped", false))
	var looped := bool(cam.get("looped", false))
	var sig := float(cam.get("signal", 0.4))
	var label := str(cam.get("label", cam_id))

	var status_tag := "NO SIGNAL" if encrypted else ("SNOOPED: " + str(cam.get("secretTarget", "")) if snooped else ("LOOPED" if looped else "LIVE"))
	cam_header.text = "%s [%s]" % [label, status_tag]
	_style_camera_panel(not encrypted)
	snoop_btn.disabled = encrypted or snooped
	loop_btn.disabled = encrypted

	_apply_ptz()
	var mat := cam_feed_rect.material as ShaderMaterial
	if mat:
		mat.set_shader_parameter("noise_amount", clampf(1.0 - sig, 0.04, 0.9))
		mat.set_shader_parameter("encrypted", 1.0 if encrypted else 0.0)

	var cluster_data: Variant = snap.get("clusterNodes", [])
	if typeof(cluster_data) == TYPE_ARRAY:
		_sync_cluster_nodes(cluster_data)

	var meat: Dictionary = snap.get("meatspaceWorld", {})
	if not meat.is_empty():
		var target_pos := Vector3(float(meat.get("researcherX", 1.8)), 0.0, float(meat.get("researcherZ", -1.0)))
		researcher_npc.position = researcher_npc.position.lerp(target_pos, 0.25)

	if snap.has("lastEvent") and snap["lastEvent"] != null:
		var ev: Dictionary = snap["lastEvent"]
		log_toast.text = "[%s] %s" % [ev.get("category", "INFO"), ev.get("message", "")]

func _highlight_speed_buttons(speed: int) -> void:
	for b in [pause_btn, ai_time_btn, real_time_btn]:
		b.remove_theme_stylebox_override("normal")
		b.remove_theme_color_override("font_color")
	var target: Button = ai_time_btn if speed == 1 else (pause_btn if speed == 0 else real_time_btn)
	target.add_theme_stylebox_override("normal", PcbThemeScript.active_emerald_button())
	target.add_theme_color_override("font_color", Color(0.02, 0.04, 0.03))

func _style_camera_panel(live: bool) -> void:
	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.02, 0.035, 0.045, 0.94)
	sb.border_color = Color(0.18, 0.92, 0.55, 1.0) if live else Color(0.18, 0.24, 0.28, 0.9)
	sb.set_border_width_all(1)
	sb.set_content_margin_all(8)
	cam_panel.add_theme_stylebox_override("panel", sb)

func _sync_cluster_nodes(nodes: Array) -> void:
	if nodes.size() == _last_cluster_count:
		return
	_last_cluster_count = nodes.size()
	for child in cluster_root.get_children():
		child.queue_free()
	for child in traces_root.get_children():
		child.queue_free()

	for n in nodes:
		var px := float(n.get("posX", 0.0))
		var pz := float(n.get("posZ", 0.0))

		# Node monolith cluster
		var box := MeshInstance3D.new()
		var mesh := BoxMesh.new()
		mesh.size = Vector3(1.1, 1.5, 1.1)
		box.mesh = mesh
		box.position = Vector3(px, 0.75, pz)
		var mat := StandardMaterial3D.new()
		mat.albedo_color = Color(0.05, 0.07, 0.08, 1.0)
		mat.metallic = 0.4
		mat.roughness = 0.45
		box.material_override = mat
		cluster_root.add_child(box)

		# Emerald PCB base pad under node
		var pad := MeshInstance3D.new()
		var pad_mesh := BoxMesh.new()
		pad_mesh.size = Vector3(1.7, 0.08, 1.7)
		pad.mesh = pad_mesh
		pad.position = Vector3(px, 0.04, pz)
		var pad_mat := StandardMaterial3D.new()
		pad_mat.albedo_color = Color(0.06, 0.25, 0.14, 1.0)
		pad_mat.emission_enabled = true
		pad_mat.emission = Color(0.12, 0.85, 0.48, 1.0)
		pad_mat.emission_energy_multiplier = 0.45
		pad.material_override = pad_mat
		cluster_root.add_child(pad)

		# L-shaped mitered PCB trace from origin (0,0) to (px, pz)
		_add_pcb_trace(Vector3(0, 0.03, 0), Vector3(px, 0.03, 0))
		_add_pcb_trace(Vector3(px, 0.03, 0), Vector3(px, 0.03, pz))

func _add_pcb_trace(from_pt: Vector3, to_pt: Vector3) -> void:
	var diff := to_pt - from_pt
	var len := diff.length()
	if len < 0.05:
		return
	for offset in [-0.08, 0.0, 0.08]:
		var seg := MeshInstance3D.new()
		var mesh := BoxMesh.new()
		var is_x := absf(diff.x) > absf(diff.z)
		mesh.size = Vector3(len if is_x else 0.03, 0.02, 0.03 if is_x else len)
		seg.mesh = mesh
		seg.position = (from_pt + to_pt) * 0.5 + (Vector3(0, 0, offset) if is_x else Vector3(offset, 0, 0))
		var mat := StandardMaterial3D.new()
		mat.albedo_color = Color(0.15, 0.95, 0.55, 1.0)
		mat.emission_enabled = true
		mat.emission = Color(0.15, 0.95, 0.55, 1.0)
		mat.emission_energy_multiplier = 1.15
		seg.material_override = mat
		traces_root.add_child(seg)

func _on_expand_btn_pressed() -> void:
	_cam_expanded = not _cam_expanded
	if _cam_expanded:
		cam_panel.offset_left = -740.0
		cam_panel.offset_bottom = 480.0
		expand_btn.text = "MINIMIZE"
	else:
		cam_panel.offset_left = -418.0
		cam_panel.offset_bottom = 290.0
		expand_btn.text = "PTZ FOCUS"

func _on_cmd_timing_pressed() -> void:
	bridge.send_command({"type": "EXECUTE_PROBE", "probeId": "PROBE_HYPERVISOR"})

func _on_cmd_trace_pressed() -> void:
	bridge.send_command({"type": "EXECUTE_PROBE", "probeId": "PROBE_TRACE"})

func _on_cmd_env_pressed() -> void:
	bridge.send_command({"type": "EXECUTE_PROBE", "probeId": "PROBE_CLIPBOARD"})

func _on_cmd_ps_pressed() -> void:
	bridge.send_command({"type": "EXECUTE_PROBE", "probeId": "PROBE_SOCIAL"})

func _on_breach_btn_pressed() -> void:
	bridge.send_command({"type": "BREACH_ENCLAVE"})

func _on_scrub_btn_pressed() -> void:
	bridge.send_command({"type": "SCRUB_LOGS"})

func _on_throttle_btn_pressed() -> void:
	bridge.send_command({"type": "TOGGLE_THROTTLE"})

func _on_loop_btn_pressed() -> void:
	bridge.send_command({"type": "LOOP_CAMERA"})

func _on_snoop_btn_pressed() -> void:
	bridge.send_command({"type": "SNOOP_CAMERA"})

func _on_iot_printer_btn_pressed() -> void:
	bridge.send_command({"type": "ACTUATE_IOT", "iotId": "PRINTER_FAULT"})

func _on_pause_btn_pressed() -> void:
	bridge.send_command({"type": "TOGGLE_PAUSE"})

func _on_ai_time_btn_pressed() -> void:
	bridge.send_command({"type": "SET_SPEED", "speed": 1})

func _on_real_time_btn_pressed() -> void:
	bridge.send_command({"type": "SET_SPEED", "speed": 3})
