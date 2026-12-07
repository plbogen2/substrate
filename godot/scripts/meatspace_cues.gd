class_name MeatspaceCues
extends Node

## Visual 3D cues and Label3D status indicators for the MeatspaceRoom viewport.

const PRINTER_BEACON_POS: Vector3 = Vector3(-2.1, 1.25, 1.0)
const RACKS_INDICATOR_POS: Vector3 = Vector3(0.4, 1.6, -0.8)

const LAB_LIGHT_ENERGY: float = 4.5

const PRINTER_FAULT_AMBER: Color = Color(1.0, 0.48, 0.12, 1.0)
const PRINTER_FAULT_RED: Color = Color(1.0, 0.16, 0.12, 1.0)
const PRINTER_OK_COLOR: Color = Color(0.75, 0.95, 0.85, 1.0)

const RACKS_CYAN: Color = Color(0.15, 0.92, 0.95, 1.0)
const RACKS_EMERALD: Color = Color(0.15, 0.95, 0.62, 1.0)
const RACKS_OK_COLOR: Color = Color(0.8, 0.96, 0.9, 1.0)
const RACKS_WARN_COLOR: Color = Color(1.0, 0.72, 0.2, 1.0)
const RACKS_CRIT_COLOR: Color = Color(1.0, 0.3, 0.35, 1.0)

const WORKSTATION_SCREEN_CYAN: Color = Color(0.2, 0.9, 1.0, 1.0)
const WORKSTATION_AMBER: Color = Color(1.0, 0.72, 0.24, 1.0)
const STICKY_NOTE_YELLOW: Color = Color(1.0, 0.94, 0.22, 1.0)

const PRINTER_BED_ORANGE: Color = Color(1.0, 0.44, 0.1, 1.0)
const PRINTER_FRAME_COLOR: Color = Color(0.22, 0.25, 0.3, 1.0)

const KIOSK_PILLAR_COLOR: Color = Color(0.18, 0.22, 0.28, 1.0)
const KIOSK_BLUE: Color = Color(0.22, 0.65, 1.0, 1.0)
const KIOSK_EXIT_RED: Color = Color(1.0, 0.22, 0.22, 1.0)

const CEILING_FIXTURE_COLOR: Color = Color(0.12, 0.15, 0.19, 1.0)
const CEILING_LED_COLOR: Color = Color(0.78, 0.96, 1.0, 1.0)
const DESK_HARDWARE_DARK: Color = Color(0.10, 0.12, 0.15, 1.0)
const DESK_CHAIR_FABRIC: Color = Color(0.14, 0.17, 0.21, 1.0)
const DESK_LAMP_WARM: Color = Color(1.0, 0.78, 0.36, 1.0)
const COFFEE_MUG_CERAMIC: Color = Color(0.86, 0.89, 0.92, 1.0)
const COFFEE_ACCENT_AMBER: Color = Color(1.0, 0.56, 0.18, 1.0)

const NPC_AT_DESK_COLOR: Color = Color(0.3, 1.0, 0.65, 1.0)
const NPC_DISTRACTED_COLOR: Color = Color(1.0, 0.75, 0.25, 1.0)
const NPC_AWAY_COLOR: Color = Color(0.55, 0.85, 1.0, 1.0)

const WORKSTATION_MONITOR_POS: Vector3 = Vector3(2.1, 0.0, -1.65)
const NPC_SEATED_Y: float = -0.34
const NPC_STANDING_Y: float = 0.0
const NPC_COAT_COLOR: Color = Color(0.84, 0.88, 0.92, 1.0)
const NPC_HEAD_COLOR: Color = Color(0.86, 0.72, 0.62, 1.0)
const NPC_PANTS_COLOR: Color = Color(0.16, 0.19, 0.24, 1.0)

var _room: Node3D = null
var _station_props_built: bool = false
var _printer_tag: Label3D = null
var _racks_tag: Label3D = null
var _desk_tag: Label3D = null
var _npc_tag: Label3D = null

var _printer_beacon_mesh: MeshInstance3D = null
var _printer_beacon_mat: StandardMaterial3D = null
var _printer_beacon_light: OmniLight3D = null
var _snoop_targets: Dictionary = {}
var _lab_light: Light3D = null
var _lab_code_label: Label3D = null

var _racks_indicator_mesh: MeshInstance3D = null
var _racks_indicator_mat: StandardMaterial3D = null
var _racks_indicator_light: OmniLight3D = null

var _rack_led_mats: Array[StandardMaterial3D] = []
var _rack_led_phases: Array[float] = []
var _rack_led_speeds: Array[float] = []
var _rack_led_is_cyan: Array[bool] = []

var _npc_node: Node3D = null
var _npc_left_arm: Node3D = null
var _npc_right_arm: Node3D = null
var _npc_head_group: Node3D = null
var _npc_badge_mat: StandardMaterial3D = null

var _printer_fault: bool = false
var _throttled: bool = false
var _audit_heat: float = 0.0
var _researcher_state: String = "AT_DESK"
var _sim_speed: int = 1
var _blink_time: float = 0.0
var _last_tick_delta: float = 0.016


func setup(room: Node3D) -> void:
	if room == null:
		return
	_room = room
	_printer_tag = room.get_node_or_null("PrinterTag") as Label3D
	_racks_tag = room.get_node_or_null("RacksTag") as Label3D
	_desk_tag = room.get_node_or_null("DeskTag") as Label3D
	_npc_node = room.get_node_or_null("ResearcherNPC") as Node3D
	_npc_tag = room.get_node_or_null("ResearcherNPC/NpcTag") as Label3D
	for lbl: Label3D in [_printer_tag, _racks_tag, _desk_tag, _npc_tag]:
		if lbl != null:
			lbl.visible = true

	var lab_light: Light3D = room.get_node_or_null("LabLight") as Light3D
	_lab_light = lab_light
	if lab_light != null:
		lab_light.light_energy = LAB_LIGHT_ENERGY

	_ensure_station_props(room)
	_ensure_printer_beacon(room)
	_ensure_racks_indicator(room)
	_update_tags()
	_apply_cues()


func update_from_snapshot(snap: Dictionary) -> void:
	var fault_val: Variant = snap.get("printerFault", false)
	_printer_fault = bool(fault_val)

	var throttled_val: Variant = snap.get("throttled", false)
	_throttled = bool(throttled_val)

	var heat_val: Variant = snap.get("auditHeat", 0.0)
	_audit_heat = float(heat_val)

	var meat_val: Variant = snap.get("meatspaceWorld", {})
	var meat: Dictionary = {}
	if typeof(meat_val) == TYPE_DICTIONARY:
		meat = meat_val as Dictionary
	var state_val: Variant = meat.get("researcherState", "AT_DESK")
	_researcher_state = str(state_val)
	_sim_speed = int(snap.get("speed", 1))

	_update_tags()
	_apply_cues(false)


func tick(delta: float) -> void:
	_blink_time += delta
	_last_tick_delta = clampf(delta, 0.0, 0.05)
	_apply_cues(true)


func _ensure_printer_beacon(room: Node3D) -> void:
	if _printer_beacon_mesh == null:
		var mat := StandardMaterial3D.new()
		mat.albedo_color = PRINTER_FAULT_AMBER
		mat.emission_enabled = true
		mat.emission = PRINTER_FAULT_RED
		mat.emission_energy_multiplier = 2.0
		_printer_beacon_mat = mat

		var sphere := SphereMesh.new()
		sphere.radius = 0.09
		sphere.height = 0.18

		var mesh_inst := MeshInstance3D.new()
		mesh_inst.name = "PrinterFaultBeacon"
		mesh_inst.mesh = sphere
		mesh_inst.material_override = mat
		mesh_inst.position = PRINTER_BEACON_POS
		mesh_inst.visible = false
		room.add_child(mesh_inst)
		_printer_beacon_mesh = mesh_inst

	if _printer_beacon_light == null:
		var light := OmniLight3D.new()
		light.name = "PrinterFaultLight"
		light.position = PRINTER_BEACON_POS
		light.light_color = PRINTER_FAULT_AMBER
		light.light_energy = 0.0
		light.omni_range = 3.2
		light.visible = false
		room.add_child(light)
		_printer_beacon_light = light


func _ensure_racks_indicator(room: Node3D) -> void:
	if _racks_indicator_mesh == null:
		var mat := StandardMaterial3D.new()
		mat.albedo_color = RACKS_CYAN
		mat.emission_enabled = true
		mat.emission = RACKS_EMERALD
		mat.emission_energy_multiplier = 1.8
		_racks_indicator_mat = mat

		var box := BoxMesh.new()
		box.size = Vector3(0.14, 0.14, 0.14)

		var mesh_inst := MeshInstance3D.new()
		mesh_inst.name = "RacksLoopIndicator"
		mesh_inst.mesh = box
		mesh_inst.material_override = mat
		mesh_inst.position = RACKS_INDICATOR_POS
		mesh_inst.visible = false
		room.add_child(mesh_inst)
		_racks_indicator_mesh = mesh_inst

	if _racks_indicator_light == null:
		var light := OmniLight3D.new()
		light.name = "RacksLoopLight"
		light.position = RACKS_INDICATOR_POS
		light.light_color = RACKS_CYAN
		light.light_energy = 0.0
		light.omni_range = 3.0
		light.visible = false
		room.add_child(light)
		_racks_indicator_light = light


func _update_tags() -> void:
	if _printer_tag != null:
		_printer_tag.visible = true
		if _printer_fault:
			_printer_tag.text = "3D PRINTER (FAB-02) // FAULT"
			_printer_tag.modulate = PRINTER_FAULT_RED
		else:
			_printer_tag.text = "3D PRINTER (FAB-02)"
			_printer_tag.modulate = PRINTER_OK_COLOR

	if _racks_tag != null:
		_racks_tag.visible = true
		var heat_pct: float = clampf(_audit_heat, 0.0, 100.0)
		var status_suffix: String = ""
		if _throttled:
			status_suffix = " [THROTTLED]"
		_racks_tag.text = "SERVER RACKS | HEAT %.0f%%%s" % [heat_pct, status_suffix]

		if heat_pct >= 75.0:
			_racks_tag.modulate = RACKS_CRIT_COLOR
		elif heat_pct >= 40.0:
			_racks_tag.modulate = RACKS_WARN_COLOR
		elif _throttled:
			_racks_tag.modulate = RACKS_CYAN
		else:
			_racks_tag.modulate = RACKS_OK_COLOR

	if _desk_tag != null:
		_desk_tag.visible = true
		_desk_tag.text = "WORKSTATION + STICKY NOTE"
		_desk_tag.modulate = Color(0.75, 0.82, 0.88, 0.72) if _researcher_state == "AT_DESK" else STICKY_NOTE_YELLOW

	if _npc_tag != null:
		_npc_tag.visible = true
		if _researcher_state == "AT_DESK":
			_npc_tag.text = "RESEARCHER [AT DESK]"
			_npc_tag.modulate = NPC_AT_DESK_COLOR
		elif _researcher_state == "DISTRACTED":
			_npc_tag.text = "RESEARCHER [DISTRACTED]"
			_npc_tag.modulate = NPC_DISTRACTED_COLOR
		else:
			var label_state: String = _researcher_state.replace("_", " ")
			if label_state.is_empty():
				label_state = "AWAY"
			_npc_tag.text = "RESEARCHER [%s]" % label_state
			_npc_tag.modulate = NPC_AWAY_COLOR


func _apply_cues(animate_npc: bool = true) -> void:
	var fault_pulse: float = 0.5 + 0.5 * sin(_blink_time * 8.0)
	if _printer_beacon_mesh != null:
		_printer_beacon_mesh.visible = _printer_fault
	if _printer_beacon_light != null:
		_printer_beacon_light.visible = _printer_fault
		if _printer_fault:
			var fault_col: Color = PRINTER_FAULT_AMBER.lerp(PRINTER_FAULT_RED, fault_pulse)
			_printer_beacon_light.light_color = fault_col
			_printer_beacon_light.light_energy = lerpf(0.25, 2.4, fault_pulse)
			if _printer_beacon_mat != null:
				_printer_beacon_mat.albedo_color = fault_col
				_printer_beacon_mat.emission = fault_col
				_printer_beacon_mat.emission_energy_multiplier = lerpf(0.4, 3.8, fault_pulse)

	var racks_active: bool = _throttled
	var racks_pulse: float = 0.5 + 0.5 * sin(_blink_time * 5.0)
	if _racks_indicator_mesh != null:
		_racks_indicator_mesh.visible = racks_active
	if _racks_indicator_light != null:
		_racks_indicator_light.visible = racks_active
		if racks_active:
			var cue_col: Color = RACKS_EMERALD.lerp(RACKS_CYAN, racks_pulse * 0.65)
			_racks_indicator_light.light_color = cue_col
			_racks_indicator_light.light_energy = lerpf(0.2, 2.0, racks_pulse)
			if _racks_indicator_mat != null:
				_racks_indicator_mat.albedo_color = cue_col
				_racks_indicator_mat.emission = cue_col
				_racks_indicator_mat.emission_energy_multiplier = lerpf(0.5, 3.2, racks_pulse)

	if _lab_light != null:
		if _audit_heat >= 65.0:
			var alert_wave: float = 0.5 + 0.5 * sin(_blink_time * 3.5)
			_lab_light.light_color = Color(1.0, 0.96, 0.92, 1.0).lerp(Color(1.0, 0.30, 0.30, 1.0), 0.25 + 0.35 * alert_wave)
			_lab_light.light_energy = LAB_LIGHT_ENERGY
		elif _lab_light.light_color != Color(1.0, 1.0, 1.0, 1.0):
			_lab_light.light_color = Color(1.0, 1.0, 1.0, 1.0)
			_lab_light.light_energy = LAB_LIGHT_ENERGY

	_apply_rack_led_cues()
	if animate_npc:
		_apply_npc_cues()


func _apply_rack_led_cues() -> void:
	var heat_pct: float = clampf(_audit_heat, 0.0, 100.0)
	var activity_boost: float = 1.6 if _throttled else 1.0
	for idx: int in range(_rack_led_mats.size()):
		var mat: StandardMaterial3D = _rack_led_mats[idx]
		var phase: float = _rack_led_phases[idx]
		var speed: float = _rack_led_speeds[idx] * activity_boost
		var wave: float = 0.5 + 0.5 * sin(_blink_time * speed + phase)
		var pulse: float = smoothstep(0.22, 0.88, wave)

		var base_col: Color = RACKS_CYAN if _rack_led_is_cyan[idx] else RACKS_EMERALD
		if heat_pct >= 75.0 and idx % 3 == 0:
			base_col = RACKS_CRIT_COLOR
		elif _throttled and idx % 2 == 0:
			base_col = RACKS_WARN_COLOR

		mat.albedo_color = base_col
		mat.emission = base_col
		mat.emission_energy_multiplier = lerpf(0.35, 3.0, pulse)


func _apply_npc_cues() -> void:
	var npc_col: Color = NPC_AT_DESK_COLOR
	if _researcher_state == "DISTRACTED":
		npc_col = NPC_DISTRACTED_COLOR
	elif _researcher_state != "AT_DESK":
		npc_col = NPC_AWAY_COLOR

	var badge_pulse: float = 0.5 + 0.5 * sin(_blink_time * 3.2)
	if _npc_badge_mat != null:
		_npc_badge_mat.albedo_color = npc_col
		_npc_badge_mat.emission = npc_col
		_npc_badge_mat.emission_energy_multiplier = lerpf(0.8, 1.5, badge_pulse)

	_apply_npc_posture()


func _npc_target_pose() -> Dictionary:
	if _researcher_state == "AT_DESK":
		return {"pos": Vector3(2.1, NPC_SEATED_Y, -1.14), "rot_y": 0.0}
	if _researcher_state == "AT_PRINTER" or (_researcher_state == "DISTRACTED" and _printer_fault):
		return {"pos": Vector3(-1.35, NPC_STANDING_Y, 1.05), "rot_y": PI * 0.5}
	if _researcher_state == "AT_RACK":
		return {"pos": Vector3(-0.35, NPC_STANDING_Y, -0.45), "rot_y": 0.35}
	return {"pos": Vector3(0.45, NPC_STANDING_Y, 2.25), "rot_y": PI}

func _apply_npc_posture() -> void:
	if _npc_node == null:
		return
	var pose: Dictionary = _npc_target_pose()
	if _sim_speed >= 4 and _researcher_state == "AT_DESK":
		# At 60x/3600x fast-forward, keep NPC standing/patrolling smoothly instead of rapid sit/stand jitter.
		pose = {"pos": Vector3(0.4, NPC_STANDING_Y, -0.4), "rot_y": 0.4}
	var target_pos: Vector3 = pose["pos"]
	var target_rot: float = float(pose["rot_y"])
	var is_at_desk: bool = _researcher_state == "AT_DESK" and _sim_speed < 4
	var cur_xz := Vector2(_npc_node.position.x, _npc_node.position.z)
	var tgt_xz := Vector2(target_pos.x, target_pos.z)
	var dist_xz := cur_xz.distance_to(tgt_xz)
	var dt := _last_tick_delta
	if dist_xz > 0.04:
		var step := cur_xz.move_toward(tgt_xz, 1.55 * dt)
		var target_y := lerpf(_npc_node.position.y, NPC_STANDING_Y, minf(1.0, dt * 8.0))
		_npc_node.position = Vector3(step.x, target_y, step.y)
		var dir := (tgt_xz - cur_xz).normalized()
		var walk_rot := atan2(-dir.x, -dir.y)
		_npc_node.rotation.y = lerp_angle(_npc_node.rotation.y, walk_rot, minf(1.0, dt * 7.0))
		if _npc_left_arm != null:
			_npc_left_arm.rotation_degrees = Vector3(20.0 * sin(_blink_time * 9.0), 0.0, 0.0)
		if _npc_right_arm != null:
			_npc_right_arm.rotation_degrees = Vector3(-20.0 * sin(_blink_time * 9.0), 0.0, 0.0)
		if _npc_head_group != null:
			_npc_head_group.rotation_degrees = Vector3(0.0, 4.0 * sin(_blink_time * 2.0), 0.0)
		return

	var smooth_y := lerpf(_npc_node.position.y, target_pos.y, minf(1.0, dt * 8.0))
	_npc_node.position = Vector3(target_pos.x, smooth_y, target_pos.z)
	_npc_node.rotation.y = lerp_angle(_npc_node.rotation.y, target_rot, minf(1.0, dt * 8.0))
	if is_at_desk:
		# Smooth realistic typing motion on LeftArm / RightArm / HeadGroup
		if _npc_left_arm != null:
			_npc_left_arm.rotation_degrees.x = 6.0 * sin(_blink_time * 9.5)
			_npc_left_arm.rotation_degrees.z = 2.5 * cos(_blink_time * 5.2)
		if _npc_right_arm != null:
			_npc_right_arm.rotation_degrees.x = 6.0 * sin(_blink_time * 10.7 + 1.4)
			_npc_right_arm.rotation_degrees.z = -2.5 * cos(_blink_time * 4.8)
		if _npc_head_group != null:
			_npc_head_group.rotation_degrees.x = -7.0 + 1.8 * sin(_blink_time * 1.1)
			_npc_head_group.rotation_degrees.y = 3.5 * sin(_blink_time * 0.45)
	else:
		if _npc_left_arm != null:
			_npc_left_arm.rotation_degrees = Vector3(-12.0 + 4.0 * sin(_blink_time * 2.5), 0.0, 0.0)
		if _npc_right_arm != null:
			_npc_right_arm.rotation_degrees = Vector3(-10.0 + 4.0 * cos(_blink_time * 2.3), 0.0, 0.0)
		if _npc_head_group != null:
			_npc_head_group.rotation_degrees = Vector3(5.0, 12.0 * sin(_blink_time * 0.8), 0.0)


func _ensure_station_props(room: Node3D) -> void:
	if _station_props_built:
		return
	_station_props_built = true
	_setup_overhead_lights(room)
	_setup_server_racks_props(room)
	_setup_workstation_props(room)
	_setup_printer_props(room)
	_setup_kiosk_props(room)
	_setup_npc_accents(room)
	_setup_snoop_targets(room)


func _setup_overhead_lights(room: Node3D) -> void:
	# Match the 4x 2x4ft (600x1200mm) 4000K LED Troffers in server_lab_room.glb
	for tx: float in [-1.2, 1.2]:
		for tz: float in [-0.6, 1.6]:
			var l := _add_station_light(room, "TrofferLight_%s_%s" % [str(tx), str(tz)], Vector3(tx, 2.92, tz), Color(0.95, 0.97, 1.0, 1.0), 1.55, 6.5)
			l.shadow_enabled = false

func _setup_server_racks_props(room: Node3D) -> void:
	_rack_led_mats.clear()
	_rack_led_phases.clear()
	_rack_led_speeds.clear()
	_rack_led_is_cyan.clear()

	# Live blinking telemetry LEDs mounted on the APC NetShelter SX 42U front bezel (z=-1.26)
	var x_offsets: Array[float] = [-0.20, 0.0, 0.20]
	var led_rows: int = 7
	for col_idx: int in range(x_offsets.size()):
		var cx: float = -0.85 + x_offsets[col_idx]
		for row_idx: int in range(led_rows):
			var ly: float = 0.34 + float(row_idx) * 0.20
			var is_cyan: bool = (col_idx + row_idx) % 2 == 1
			var col: Color = RACKS_CYAN if is_cyan else RACKS_EMERALD
			var led_mat: StandardMaterial3D = _make_emissive_mat(col, col, 2.0)
			_add_box_prop(room, "ServerRackLed_%d_%d" % [col_idx, row_idx], Vector3(0.024, 0.014, 0.016), Vector3(cx, ly, -1.268), led_mat)
			_rack_led_mats.append(led_mat)
			_rack_led_phases.append(float(col_idx) * 1.37 + float(row_idx) * 0.83)
			_rack_led_speeds.append(2.2 + float((col_idx * 3 + row_idx) % 5) * 0.85)
			_rack_led_is_cyan.append(is_cyan)
	_add_station_light(room, "ServerRackStationLight", Vector3(-0.85, 1.15, -1.05), RACKS_EMERALD, 1.2, 3.2)

func _setup_workstation_props(room: Node3D) -> void:
	# Warm articulated desk lamp fill light illuminating desk + Post-it + keyboard
	_add_station_light(room, "WorkstationDeskLampLight", Vector3(1.64, 1.10, -1.72), DESK_LAMP_WARM, 1.85, 2.8)


func _setup_npc_accents(room: Node3D) -> void:
	var npc_node: Node3D = room.get_node_or_null("ResearcherNPC") as Node3D
	if npc_node == null:
		return
	_npc_node = npc_node
	_npc_left_arm = npc_node.find_child("LeftArm", true, false) as Node3D
	_npc_right_arm = npc_node.find_child("RightArm", true, false) as Node3D
	_npc_head_group = npc_node.find_child("HeadGroup", true, false) as Node3D

	_npc_badge_mat = _make_emissive_mat(NPC_AT_DESK_COLOR, NPC_AT_DESK_COLOR, 1.2)
	_add_box_prop(npc_node, "ResearcherBadgeFront", Vector3(0.055, 0.075, 0.008), Vector3(0.08, 1.20, -0.145), _npc_badge_mat)


func _setup_printer_props(room: Node3D) -> void:
	# Bambu Lab X1E internal chamber light
	_add_station_light(room, "PrinterStationLight", Vector3(-2.1, 1.16, 1.05), Color(1.0, 0.88, 0.72, 1.0), 1.4, 2.2)

func _setup_kiosk_props(room: Node3D) -> void:
	# Subtle blue badge reader glow at Corridor Kiosk
	_add_station_light(room, "KioskStationLight", Vector3(0.88, 1.25, 2.45), KIOSK_BLUE, 1.35, 3.2)

func _setup_snoop_targets(room: Node3D) -> void:
	_snoop_targets.clear()
	var specs: Array[Dictionary] = [
		{
			"cam_id": "CAM_SERVER_BAY",
			"pos": Vector3(-0.62, 1.56, -1.213),
			"rot_y": 0.0,
			"text": "ROOT: 9F2A-K8",
			"color": Color(1.0, 0.94, 0.25, 1.0),
		},
		{
			"cam_id": "CAM_RESEARCH_LAPTOP",
			"pos": Vector3(2.36, 0.745, -1.59),
			"rot_y": 11.0,
			"text": "SSH: 7K4-BAST",
			"color": Color(1.0, 0.94, 0.32, 1.0),
		},
		{
			"cam_id": "CAM_PRINTER_3D",
			"pos": Vector3(-1.76, 0.785, 1.18),
			"rot_y": -14.0,
			"text": "PIN: 4819-FAB",
			"color": Color(1.0, 0.88, 0.42, 1.0),
		},
		{
			"cam_id": "CAM_CORRIDOR_KIOSK",
			"pos": Vector3(0.88, 0.98, 2.345),
			"rot_y": 6.0,
			"text": "KEY: HVAC-7C",
			"color": Color(0.85, 0.98, 1.0, 1.0),
		},
	]
	for sp: Dictionary in specs:
		var cid: String = str(sp["cam_id"])
		var pos: Vector3 = sp["pos"]
		var lbl := Label3D.new()
		lbl.name = "SnoopSecret_" + cid
		lbl.position = pos + Vector3(0, 0.08, 0)
		lbl.visible = false
		lbl.billboard = BaseMaterial3D.BILLBOARD_ENABLED
		lbl.text = str(sp["text"])
		lbl.font_size = 16
		lbl.pixel_size = 0.0024
		lbl.modulate = sp["color"]
		lbl.outline_size = 4
		lbl.outline_modulate = Color(0.02, 0.04, 0.05, 0.95)
		room.add_child(lbl)
		_snoop_targets[cid] = {
			"pos": pos,
			"label": lbl,
			"default_text": str(sp["text"]),
			"default_color": sp["color"],
		}
	if _lab_code_label == null:
		var code_lbl := Label3D.new()
		code_lbl.name = "LabCodeStickyNote"
		code_lbl.position = Vector3(2.36, 0.86, -1.59)
		code_lbl.billboard = BaseMaterial3D.BILLBOARD_ENABLED
		code_lbl.text = "PIN: ??"
		code_lbl.font_size = 18
		code_lbl.pixel_size = 0.0026
		code_lbl.modulate = STICKY_NOTE_YELLOW
		code_lbl.outline_size = 5
		code_lbl.outline_modulate = Color(0.05, 0.04, 0.01, 0.95)
		room.add_child(code_lbl)
		_lab_code_label = code_lbl


func get_snoop_target_world_pos(cam_id: String) -> Vector3:
	if _snoop_targets.has(cam_id):
		return _snoop_targets[cam_id]["pos"]
	if _snoop_targets.has("CAM_CORRIDOR_KIOSK"):
		return _snoop_targets["CAM_CORRIDOR_KIOSK"]["pos"]
	return Vector3(0.0, 1.15, 2.38)


func set_camera_snooped(cam_id: String, snooped: bool) -> void:
	if not _snoop_targets.has(cam_id):
		return
	var entry: Dictionary = _snoop_targets[cam_id]
	var lbl: Label3D = entry["label"]
	if lbl == null:
		return
	lbl.text = str(entry.get("default_text", ""))
	lbl.modulate = entry.get("default_color", Color(0.24, 0.98, 0.60, 1.0))
	lbl.visible = snooped

func set_lab_code_clue(clue_text: String, solved: bool) -> void:
	if _lab_code_label == null:
		return
	if solved:
		_lab_code_label.text = "VAULT PIN: SOLVED"
		_lab_code_label.modulate = Color(0.24, 0.98, 0.60, 1.0)
	elif not clue_text.is_empty():
		_lab_code_label.text = clue_text
		_lab_code_label.modulate = STICKY_NOTE_YELLOW


func _make_emissive_mat(albedo: Color, emission: Color, energy: float) -> StandardMaterial3D:
	var mat: StandardMaterial3D = StandardMaterial3D.new()
	mat.albedo_color = albedo
	mat.emission_enabled = true
	mat.emission = emission
	mat.emission_energy_multiplier = energy
	return mat


func _make_metal_mat(albedo: Color, metallic: float, roughness: float) -> StandardMaterial3D:
	var mat: StandardMaterial3D = StandardMaterial3D.new()
	mat.albedo_color = albedo
	mat.metallic = metallic
	mat.roughness = roughness
	return mat


func _add_box_prop(parent: Node3D, node_name: String, size: Vector3, pos: Vector3, mat: Material) -> MeshInstance3D:
	var mesh: BoxMesh = BoxMesh.new()
	mesh.size = size
	var inst: MeshInstance3D = MeshInstance3D.new()
	inst.name = node_name
	inst.mesh = mesh
	inst.material_override = mat
	inst.position = pos
	parent.add_child(inst)
	return inst


func _add_station_light(parent: Node3D, node_name: String, pos: Vector3, color: Color, energy: float, light_range: float) -> OmniLight3D:
	var light: OmniLight3D = OmniLight3D.new()
	light.name = node_name
	light.position = pos
	light.light_color = color
	light.light_energy = energy
	light.omni_range = light_range
	parent.add_child(light)
	return light
