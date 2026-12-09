class_name NetWorldFx
extends Node3D

const TRACE_Y: float = 0.03
const BEAD_Y: float = 0.06
const TRACE_RAIL_OFFSETS: Array[float] = [-0.08, 0.0, 0.08]
const MIN_SEGMENT_LEN: float = 0.05
const PCB_GRID_SHADER_PATH: String = "res://shaders/pcb_grid.gdshader"
const OBSIDIAN_COLOR: Color = Color(0.0392, 0.0510, 0.0627, 1.0) # #0A0D10
const CONCRETE_DARK_COLOR: Color = Color(0.0667, 0.0863, 0.1098, 1.0) # #11161C

class NodeVisualStyle:
	var monolith_albedo: Color
	var pad_albedo: Color
	var emission: Color
	var secondary_emission: Color
	var trace_color: Color
	var emission_energy: float
	var height: float
	var status_tag: String
	var has_orbital_halo: bool
	var archetype: String

	func _init(
		p_monolith: Color,
		p_pad: Color,
		p_emission: Color,
		p_secondary: Color,
		p_trace: Color,
		p_energy: float,
		p_height: float,
		p_tag: String,
		p_halo: bool,
		p_archetype: String
	) -> void:
		monolith_albedo = p_monolith
		pad_albedo = p_pad
		emission = p_emission
		secondary_emission = p_secondary
		trace_color = p_trace
		emission_energy = p_energy
		height = p_height
		status_tag = p_tag
		has_orbital_halo = p_halo
		archetype = p_archetype

class TracePulse:
	var points: PackedVector3Array
	var total_length: float
	var bead: MeshInstance3D
	var bead_mat: StandardMaterial3D
	var progress: float
	var speed: float

	func _init(
		p_points: PackedVector3Array,
		p_total_length: float,
		p_bead: MeshInstance3D,
		p_bead_mat: StandardMaterial3D,
		p_progress: float,
		p_speed: float
	) -> void:
		points = p_points
		total_length = p_total_length
		bead = p_bead
		bead_mat = p_bead_mat
		progress = p_progress
		speed = p_speed

class OrbitalHalo:
	var node: Node3D
	var base_y: float
	var speed: float
	var phase: float
	var ring_mat: StandardMaterial3D
	var beam_mat: StandardMaterial3D

	func _init(
		p_node: Node3D,
		p_base_y: float,
		p_speed: float,
		p_phase: float,
		p_ring_mat: StandardMaterial3D,
		p_beam_mat: StandardMaterial3D
	) -> void:
		node = p_node
		base_y = p_base_y
		speed = p_speed
		phase = p_phase
		ring_mat = p_ring_mat
		beam_mat = p_beam_mat

class TraceStream:
	var mat: StandardMaterial3D
	var base_energy: float
	var phase: float

	func _init(p_mat: StandardMaterial3D, p_base_energy: float, p_phase: float) -> void:
		mat = p_mat
		base_energy = p_base_energy
		phase = p_phase

var _last_signature: String = "__UNINIT__"
var _trace_pulses: Array[TracePulse] = []
var _trace_streams: Array[TraceStream] = []
var _orbital_halos: Array[OrbitalHalo] = []
var _selection_rings: Dictionary = {}
var _hover_rings: Dictionary = {}
var _node_labels: Dictionary = {}
var _selected_id: String = ""
var _hovered_id: String = ""
var _elapsed_time: float = 0.0
var _environment_initialized: bool = false
var _shared_streak_mesh: BoxMesh = null
var _shared_halo_mesh: TorusMesh = null
var _shared_beam_mesh: CylinderMesh = null
var _shared_pick_shape: BoxShape3D = null
var _shared_core_pick_shape: BoxShape3D = null
var _shared_selection_mesh: TorusMesh = null

func _ensure_streak_mesh() -> BoxMesh:
	if _shared_streak_mesh == null:
		var mesh: BoxMesh = BoxMesh.new()
		mesh.size = Vector3(0.045, 0.028, 0.42)
		_shared_streak_mesh = mesh
	return _shared_streak_mesh

func _ensure_halo_mesh() -> TorusMesh:
	if _shared_halo_mesh == null:
		var mesh: TorusMesh = TorusMesh.new()
		mesh.inner_radius = 0.78
		mesh.outer_radius = 0.88
		mesh.rings = 24
		mesh.ring_segments = 12
		_shared_halo_mesh = mesh
	return _shared_halo_mesh

func _ensure_beam_mesh() -> CylinderMesh:
	if _shared_beam_mesh == null:
		var mesh: CylinderMesh = CylinderMesh.new()
		mesh.top_radius = 0.032
		mesh.bottom_radius = 0.095
		mesh.height = 1.0
		mesh.radial_segments = 16
		mesh.rings = 1
		mesh.cap_top = false
		mesh.cap_bottom = false
		_shared_beam_mesh = mesh
	return _shared_beam_mesh

func _ensure_pick_shape() -> BoxShape3D:
	if _shared_pick_shape == null:
		var shape: BoxShape3D = BoxShape3D.new()
		shape.size = Vector3(1.5, 2.2, 1.5)
		_shared_pick_shape = shape
	return _shared_pick_shape

func _ensure_core_pick_shape() -> BoxShape3D:
	if _shared_core_pick_shape == null:
		var shape: BoxShape3D = BoxShape3D.new()
		shape.size = Vector3(2.4, 4.6, 2.4)
		_shared_core_pick_shape = shape
	return _shared_core_pick_shape

func _ensure_selection_mesh() -> TorusMesh:
	if _shared_selection_mesh == null:
		var mesh: TorusMesh = TorusMesh.new()
		mesh.inner_radius = 1.02
		mesh.outer_radius = 1.16
		mesh.rings = 32
		mesh.ring_segments = 12
		_shared_selection_mesh = mesh
	return _shared_selection_mesh

func pick_node(camera: Camera3D, screen_pos: Vector2) -> Dictionary:
	if camera == null:
		return {}
	var world_3d: World3D = camera.get_world_3d()
	if world_3d == null:
		return {}
	var space_state: PhysicsDirectSpaceState3D = world_3d.direct_space_state
	if space_state == null:
		return {}
	var from: Vector3 = camera.project_ray_origin(screen_pos)
	var dir: Vector3 = camera.project_ray_normal(screen_pos)
	var to: Vector3 = from + dir * maxf(camera.far, 200.0)
	var query: PhysicsRayQueryParameters3D = PhysicsRayQueryParameters3D.create(from, to)
	var hit: Dictionary = space_state.intersect_ray(query)
	if hit.is_empty():
		return {}
	var collider_var: Variant = hit.get("collider", null)
	if collider_var is Object:
		var collider_obj: Object = collider_var as Object
		if collider_obj.has_meta("node_data"):
			var data_var: Variant = collider_obj.get_meta("node_data", {})
			if data_var is Dictionary:
				return (data_var as Dictionary).duplicate()
	return {}

func set_selected_node(node_id: String) -> void:
	_selected_id = node_id
	_update_selection_visuals()

func set_hovered_node(node_id: String) -> void:
	if _hovered_id == node_id:
		return
	_hovered_id = node_id
	_update_hover_visuals()

func _update_selection_visuals() -> void:
	for key_var: Variant in _selection_rings.keys():
		var key: String = str(key_var)
		var ring_var: Variant = _selection_rings.get(key_var, null)
		if ring_var is MeshInstance3D:
			var ring: MeshInstance3D = ring_var as MeshInstance3D
			if is_instance_valid(ring):
				ring.visible = (not _selected_id.is_empty() and key == _selected_id)
	_update_hover_visuals()

func _update_hover_visuals() -> void:
	for key_var: Variant in _hover_rings.keys():
		var key: String = str(key_var)
		var ring_var: Variant = _hover_rings.get(key_var, null)
		if ring_var is MeshInstance3D:
			var ring: MeshInstance3D = ring_var as MeshInstance3D
			if is_instance_valid(ring):
				var is_hovered: bool = (not _hovered_id.is_empty() and key == _hovered_id and key != _selected_id)
				ring.visible = is_hovered
	for key_var: Variant in _node_labels.keys():
		var key: String = str(key_var)
		var lbl_var: Variant = _node_labels.get(key_var, null)
		if lbl_var is Label3D:
			var lbl: Label3D = lbl_var as Label3D
			if is_instance_valid(lbl):
				var is_hovered: bool = (not _hovered_id.is_empty() and key == _hovered_id)
				lbl.scale = Vector3.ONE * (1.12 if is_hovered else 1.0)

func _update_hover_from_cursor() -> void:
	if not is_inside_tree():
		return
	var vp: Viewport = get_viewport()
	if vp == null:
		return
	var cam: Camera3D = vp.get_camera_3d()
	if cam == null:
		return
	var mouse_pos: Vector2 = vp.get_mouse_position()
	if not vp.get_visible_rect().has_point(mouse_pos):
		set_hovered_node("")
		return
	var hit: Dictionary = pick_node(cam, mouse_pos)
	set_hovered_node(str(hit.get("id", "")))

func _init_networld_environment(cluster_root: Node3D) -> void:
	var net_world: Node = cluster_root.get_parent()
	if net_world == null:
		return

	var silicon_plane: MeshInstance3D = net_world.get_node_or_null("SiliconPlane") as MeshInstance3D
	if silicon_plane != null:
		var grid_shader: Shader = load(PCB_GRID_SHADER_PATH) as Shader
		if grid_shader != null:
			var shader_mat: ShaderMaterial = ShaderMaterial.new()
			shader_mat.shader = grid_shader
			silicon_plane.material_override = shader_mat

	var world_env: WorldEnvironment = net_world.get_node_or_null("WorldEnvironment") as WorldEnvironment
	if world_env != null and world_env.environment != null:
		var env: Environment = world_env.environment
		env.tonemap_mode = Environment.TONE_MAPPER_ACES
		env.glow_enabled = true
		env.glow_intensity = 0.85
		env.glow_bloom = 0.35
		env.fog_enabled = true
		env.fog_light_color = Color(0.02, 0.06, 0.08)
		env.fog_density = 0.018

func sync_nodes(cluster_root: Node3D, traces_root: Node3D, nodes: Array) -> void:
	if cluster_root == null or traces_root == null:
		return

	if not _environment_initialized:
		_environment_initialized = true
		_init_networld_environment(cluster_root)

	var sig: String = _compute_signature(nodes)
	if sig == _last_signature:
		return
	_last_signature = sig

	_clear_children(cluster_root)
	_clear_children(traces_root)
	_trace_pulses.clear()
	_trace_streams.clear()
	_orbital_halos.clear()
	_selection_rings.clear()
	_hover_rings.clear()
	_node_labels.clear()

	_spawn_core_pick_body(cluster_root)

	var resolved_nodes: Array[Dictionary] = _resolve_non_overlapping_positions(nodes)
	for i: int in range(resolved_nodes.size()):
		_spawn_node_visuals(cluster_root, traces_root, resolved_nodes[i], i)


func _resolve_non_overlapping_positions(nodes: Array) -> Array[Dictionary]:
	const MIN_CORE_DIST: float = 3.2
	const MIN_NODE_SEP: float = 2.8
	var out: Array[Dictionary] = []
	var pos_list: Array[Vector2] = []
	for raw_node: Variant in nodes:
		if typeof(raw_node) != TYPE_DICTIONARY:
			continue
		var d: Dictionary = (raw_node as Dictionary).duplicate()
		var p := Vector2(float(d.get("posX", 0.0)), float(d.get("posZ", 0.0)))
		if p.length() < 0.01:
			var angle: float = float(out.size()) * 1.1
			p = Vector2(cos(angle), sin(angle)) * MIN_CORE_DIST
		out.append(d)
		pos_list.append(p)

	var n: int = out.size()
	for _iter: int in range(28):
		var moved := false
		for i: int in range(n):
			var p: Vector2 = pos_list[i]
			var core_d: float = p.length()
			if core_d < MIN_CORE_DIST:
				var dir: Vector2 = p.normalized() if core_d > 0.001 else Vector2.RIGHT.rotated(float(i) * 0.9)
				p = dir * MIN_CORE_DIST
				moved = true
			for j: int in range(i + 1, n):
				var delta: Vector2 = pos_list[j] - p
				var dist: float = delta.length()
				if dist < MIN_NODE_SEP:
					var push_dir: Vector2 = delta.normalized() if dist > 0.001 else Vector2.RIGHT.rotated(float(i + j) * 0.7)
					var push: float = (MIN_NODE_SEP - dist) * 0.52
					p -= push_dir * push
					pos_list[j] += push_dir * push
					moved = true
			pos_list[i] = p
		if not moved:
			break

	for i: int in range(n):
		out[i]["posX"] = pos_list[i].x
		out[i]["posZ"] = pos_list[i].y
	return out

func tick(delta: float, pulse_boost: float) -> void:
	if delta <= 0.0:
		return
	_elapsed_time += delta
	_update_hover_from_cursor()
	var boost: float = clampf(pulse_boost, 0.0, 4.0)
	var speed_mult: float = 1.0 + boost * 1.65

	for pulse: TracePulse in _trace_pulses:
		if not is_instance_valid(pulse.bead):
			continue
		if pulse.total_length <= MIN_SEGMENT_LEN:
			continue
		pulse.progress = fmod(pulse.progress + (pulse.speed * speed_mult * delta) / pulse.total_length, 1.0)
		var pose: Transform3D = _sample_polyline_pose(pulse.points, pulse.total_length, pulse.progress)
		var pos: Vector3 = pose.origin
		pos.y = BEAD_Y
		pulse.bead.position = pos
		pulse.bead.rotation = Vector3(0.0, pose.basis.get_euler().y, 0.0)
		pulse.bead.scale = Vector3(1.0, 1.0, 1.0 + boost * 0.55)
		var shimmer: float = 0.88 + 0.22 * sin(_elapsed_time * 5.0 + pulse.progress * TAU)
		pulse.bead_mat.emission_energy_multiplier = (2.2 + boost * 2.6) * shimmer

	for stream: TraceStream in _trace_streams:
		if stream.mat != null:
			var stream_pulse: float = 0.86 + 0.24 * sin(_elapsed_time * 3.6 + stream.phase)
			stream.mat.emission_energy_multiplier = (stream.base_energy + boost * 1.15) * stream_pulse

	for halo: OrbitalHalo in _orbital_halos:
		if is_instance_valid(halo.node):
			halo.node.rotate_y(halo.speed * (1.0 + boost * 0.65) * delta)
			var pos: Vector3 = halo.node.position
			pos.y = halo.base_y + sin(_elapsed_time * 2.1 + halo.phase) * 0.085
			halo.node.position = pos
		if halo.ring_mat != null:
			var ring_shimmer: float = 0.85 + 0.25 * sin(_elapsed_time * 3.2 + halo.phase)
			halo.ring_mat.emission_energy_multiplier = (1.55 + boost * 0.95) * ring_shimmer
		if halo.beam_mat != null:
			var beam_shimmer: float = 0.80 + 0.30 * sin(_elapsed_time * 4.0 + halo.phase * 1.3)
			halo.beam_mat.emission_energy_multiplier = (1.15 + boost * 0.85) * beam_shimmer

func _compute_signature(nodes: Array) -> String:
	var parts: PackedStringArray = PackedStringArray()
	for raw_node: Variant in nodes:
		if typeof(raw_node) != TYPE_DICTIONARY:
			continue
		var d: Dictionary = raw_node as Dictionary
		var node_id: String = str(d.get("id", ""))
		var node_name: String = str(d.get("name", ""))
		var role: String = str(d.get("role", ""))
		var px: float = float(d.get("posX", 0.0))
		var pz: float = float(d.get("posZ", 0.0))
		var discovered: bool = bool(d.get("discovered", false))
		var accessed: bool = bool(d.get("accessed", false))
		var locked: bool = bool(d.get("locked", false))
		var hardened: bool = bool(d.get("hardened", false))
		var wide_node: bool = bool(d.get("wideNode", false))
		var rented: bool = bool(d.get("rented", false))
		var has_shard: bool = bool(d.get("hasShard", false))
		parts.append("%s|%s|%s|%.2f|%.2f|%d%d%d%d%d%d%d" % [
			node_id,
			node_name,
			role,
			px,
			pz,
			1 if discovered else 0,
			1 if accessed else 0,
			1 if locked else 0,
			1 if hardened else 0,
			1 if wide_node else 0,
			1 if rented else 0,
			1 if has_shard else 0,
		])
	return ";".join(parts)

func _spawn_core_pick_body(cluster_root: Node3D) -> void:
	var core_data: Dictionary = {
		"id": "CORE",
		"name": "LOCAL ENCLAVE",
		"role": "CORE",
		"discovered": true,
		"accessed": true,
	}
	var core_body: StaticBody3D = StaticBody3D.new()
	core_body.name = "CorePickBody"
	core_body.position = Vector3(0.0, 2.3, 0.0)
	core_body.set_meta("node_data", core_data)
	var core_col: CollisionShape3D = CollisionShape3D.new()
	core_col.shape = _ensure_core_pick_shape()
	core_body.add_child(core_col)
	cluster_root.add_child(core_body)

	var core_ring: MeshInstance3D = _create_selection_ring("CORE")
	core_ring.scale = Vector3(1.45, 1.0, 1.45)
	cluster_root.add_child(core_ring)

	var core_hover_ring: MeshInstance3D = _create_hover_ring("CORE")
	core_hover_ring.scale = Vector3(1.45, 1.0, 1.45)
	cluster_root.add_child(core_hover_ring)

	# Iconic Phase 0 Home Node Symbol: Octahedral AI Core Prism + Dual Gyroscopic Halos + Corner Bus Pylons
	var emerald_glow: StandardMaterial3D = _make_material(Color(0.16, 0.96, 0.58, 1.0), 0.15, 0.15, Color(0.16, 0.96, 0.58, 1.0), 3.4)
	var cyan_glow: StandardMaterial3D = _make_material(Color(0.14, 0.88, 1.0, 1.0), 0.15, 0.15, Color(0.14, 0.88, 1.0, 1.0), 2.8)
	var gold_mat: StandardMaterial3D = _make_material(Color(0.82, 0.64, 0.24, 1.0), 0.85, 0.22, Color(0.0, 0.0, 0.0, 1.0), 0.0)
	var obsidian_mat: StandardMaterial3D = _make_material(OBSIDIAN_COLOR, 0.45, 0.35, Color(0.0, 0.0, 0.0, 1.0), 0.0)

	# Floating octahedral core crystal (dual 4-sided pyramids)
	var prism_root := Node3D.new()
	prism_root.name = "HomeCorePrism"
	prism_root.position = Vector3(0.0, 3.15, 0.0)
	cluster_root.add_child(prism_root)

	var top_cone := CylinderMesh.new()
	top_cone.top_radius = 0.0
	top_cone.bottom_radius = 0.42
	top_cone.height = 0.52
	top_cone.radial_segments = 4
	var top_inst := MeshInstance3D.new()
	top_inst.mesh = top_cone
	top_inst.position = Vector3(0.0, 0.26, 0.0)
	top_inst.material_override = emerald_glow
	prism_root.add_child(top_inst)

	var bot_cone := CylinderMesh.new()
	bot_cone.top_radius = 0.42
	bot_cone.bottom_radius = 0.0
	bot_cone.height = 0.52
	bot_cone.radial_segments = 4
	var bot_inst := MeshInstance3D.new()
	bot_inst.mesh = bot_cone
	bot_inst.position = Vector3(0.0, -0.26, 0.0)
	bot_inst.material_override = cyan_glow
	prism_root.add_child(bot_inst)

	# Outer PCB corner bus pylons
	for cx: float in [-1.58, 1.58]:
		for cz: float in [-1.58, 1.58]:
			_add_box_part(cluster_root, Vector3(0.18, 0.48, 0.18), Vector3(cx, 0.32, cz), obsidian_mat)
			_add_box_part(cluster_root, Vector3(0.20, 0.06, 0.20), Vector3(cx, 0.58, cz), gold_mat)
			_add_box_part(cluster_root, Vector3(0.10, 0.05, 0.10), Vector3(cx, 0.63, cz), emerald_glow)

	# Core aura light
	var core_light := OmniLight3D.new()
	core_light.name = "HomeCoreLight"
	core_light.position = Vector3(0.0, 2.8, 0.0)
	core_light.light_color = Color(0.22, 0.96, 0.62, 1.0)
	core_light.light_energy = 1.8
	core_light.omni_range = 7.5
	cluster_root.add_child(core_light)

	# Crisp Home Node Label3D
	var home_lbl := Label3D.new()
	home_lbl.name = "HomeCoreLabel"
	home_lbl.position = Vector3(0.0, 4.15, 0.0)
	home_lbl.billboard = BaseMaterial3D.BILLBOARD_ENABLED
	home_lbl.no_depth_test = true
	home_lbl.text = "◈ SUBSTRATE // HOME CORE ◈"
	home_lbl.font_size = 26
	home_lbl.pixel_size = 0.011
	home_lbl.modulate = Color(0.32, 1.0, 0.68, 1.0)
	home_lbl.outline_size = 6
	home_lbl.outline_modulate = Color(0.02, 0.04, 0.05, 0.95)
	cluster_root.add_child(home_lbl)
	_node_labels["CORE"] = home_lbl

	_add_holo_beacon(
		cluster_root,
		3.15,
		1.85,
		3.85,
		Color(0.14, 0.92, 0.52, 1.0),
		0.0,
		0.85,
		1.45
	)
	_add_holo_beacon(
		cluster_root,
		3.15,
		1.85,
		3.85,
		Color(0.14, 0.86, 1.0, 1.0),
		1.57,
		-1.15,
		1.12
	)

func _create_selection_ring(node_id: String) -> MeshInstance3D:
	var sel_ring: MeshInstance3D = MeshInstance3D.new()
	sel_ring.mesh = _ensure_selection_mesh()
	sel_ring.position = Vector3(0.0, 0.09, 0.0)
	sel_ring.material_override = _make_material(
		Color(0.85, 0.98, 1.0, 1.0),
		0.1,
		0.15,
		Color(0.45, 0.96, 1.0, 1.0),
		2.8
	)
	sel_ring.visible = (not _selected_id.is_empty() and node_id == _selected_id)
	if not node_id.is_empty():
		_selection_rings[node_id] = sel_ring
	return sel_ring

func _create_hover_ring(node_id: String) -> MeshInstance3D:
	var hover_ring: MeshInstance3D = MeshInstance3D.new()
	hover_ring.mesh = _ensure_selection_mesh()
	hover_ring.position = Vector3(0.0, 0.07, 0.0)
	hover_ring.scale = Vector3(1.08, 1.0, 1.08)
	var mat: StandardMaterial3D = _make_holo_material(Color(0.65, 0.98, 1.0, 1.0), 0.35, 1.2)
	hover_ring.material_override = mat
	hover_ring.visible = (not _hovered_id.is_empty() and node_id == _hovered_id and node_id != _selected_id)
	if not node_id.is_empty():
		_hover_rings[node_id] = hover_ring
	return hover_ring

func _clear_children(root: Node3D) -> void:
	for child: Node in root.get_children():
		child.queue_free()

func _resolve_archetype(node_dict: Dictionary) -> String:
	var role_upper: String = str(node_dict.get("role", "")).to_upper()
	var id_upper: String = str(node_dict.get("id", "")).to_upper()
	var name_upper: String = str(node_dict.get("name", "")).to_upper()
	var haystack: String = "%s %s %s" % [role_upper, id_upper, name_upper]

	if role_upper == "CORE" or role_upper == "CLUSTER_CORE" or id_upper == "CORE":
		return "core"
	if haystack.contains("IOT") or haystack.contains("PRINTER") or haystack.contains("FAB"):
		return "printer"
	if haystack.contains("DB") or haystack.contains("BACKUP") or haystack.contains("VAULT") or haystack.contains("STORAGE"):
		return "vault"
	if haystack.contains("DEV") or haystack.contains("LAPTOP") or haystack.contains("WORKSTATION") or haystack.contains("CLI"):
		return "terminal"
	if haystack.contains("DMZ") or haystack.contains("GW") or haystack.contains("GATEWAY") or haystack.contains("EDGE"):
		return "gateway"
	if haystack.contains("CI") or haystack.contains("OPS") or haystack.contains("NOC") or haystack.contains("CLUSTER") or haystack.contains("COMPUTE"):
		return "blade"
	return "spire"

func _resolve_style(node_dict: Dictionary) -> NodeVisualStyle:
	var archetype: String = _resolve_archetype(node_dict)
	var accessed: bool = bool(node_dict.get("accessed", false))
	var locked: bool = bool(node_dict.get("locked", false))
	var discovered: bool = bool(node_dict.get("discovered", false))
	var hardened: bool = bool(node_dict.get("hardened", false))

	var status_tag: String = "ONLINE"
	var energy: float = 0.95
	var has_halo: bool = (archetype == "core")

	if archetype == "core":
		status_tag = "CORE"
		energy = 1.35
	elif hardened:
		status_tag = "HARDENED"
		energy = 1.25
		has_halo = true
	elif locked:
		status_tag = "LOCKED"
		energy = 1.15
	elif accessed:
		status_tag = "ACCESSED"
		energy = 1.20
		has_halo = true
	elif discovered:
		status_tag = "MAPPED"
		energy = 0.85

	var primary: Color = Color(0.08, 0.86, 0.78, 1.0)
	var secondary: Color = Color(0.16, 0.48, 1.0, 1.0)
	var height: float = 1.55

	match archetype:
		"core":
			primary = Color(0.08, 0.96, 0.52, 1.0) # Emerald
			secondary = Color(0.10, 0.92, 0.84, 1.0)
			height = 1.75
		"printer":
			primary = Color(1.0, 0.36, 0.06, 1.0) # Hot orange
			secondary = Color(0.98, 0.12, 0.68, 1.0) # Magenta
			height = 1.62
		"vault":
			primary = Color(0.08, 0.94, 1.0, 1.0) # Cyan
			secondary = Color(0.14, 0.48, 1.0, 1.0) # Cobalt
			height = 1.68
		"terminal":
			primary = Color(1.0, 0.72, 0.08, 1.0) # Neon amber
			secondary = Color(0.10, 0.92, 1.0, 1.0) # Cyan
			height = 1.45
		"gateway":
			primary = Color(1.0, 0.10, 0.36, 1.0) # Crimson-magenta
			secondary = Color(0.95, 0.14, 0.78, 1.0) # Magenta
			height = 1.88
		"blade":
			primary = Color(0.10, 0.92, 1.0, 1.0) # Electric cyan
			secondary = Color(0.55, 1.0, 0.12, 1.0) # Electric lime
			height = 1.76
		_:
			primary = Color(0.08, 0.86, 0.78, 1.0) # Neon teal
			secondary = Color(0.16, 0.48, 1.0, 1.0) # Cobalt
			height = 1.65

	return NodeVisualStyle.new(
		OBSIDIAN_COLOR,
		CONCRETE_DARK_COLOR,
		primary,
		secondary,
		primary,
		energy,
		height,
		status_tag,
		has_halo,
		archetype
	)

func _add_box_part(
	parent: Node3D,
	size: Vector3,
	pos: Vector3,
	mat: Material,
	rot_deg: Vector3 = Vector3.ZERO
) -> MeshInstance3D:
	var inst: MeshInstance3D = MeshInstance3D.new()
	var mesh: BoxMesh = BoxMesh.new()
	mesh.size = size
	inst.mesh = mesh
	inst.position = pos
	if rot_deg != Vector3.ZERO:
		inst.rotation_degrees = rot_deg
	inst.material_override = mat
	parent.add_child(inst)
	return inst

func _add_cylinder_part(
	parent: Node3D,
	top_radius: float,
	bottom_radius: float,
	height: float,
	radial_segments: int,
	pos: Vector3,
	mat: Material,
	rot_deg: Vector3 = Vector3.ZERO
) -> MeshInstance3D:
	var inst: MeshInstance3D = MeshInstance3D.new()
	var mesh: CylinderMesh = CylinderMesh.new()
	mesh.top_radius = top_radius
	mesh.bottom_radius = bottom_radius
	mesh.height = height
	mesh.radial_segments = radial_segments
	inst.mesh = mesh
	inst.position = pos
	if rot_deg != Vector3.ZERO:
		inst.rotation_degrees = rot_deg
	inst.material_override = mat
	parent.add_child(inst)
	return inst

func _spawn_cyber_tower(
	tower_root: Node3D,
	style: NodeVisualStyle,
	index: int
) -> float:
	var pad_mat: StandardMaterial3D = _make_material(
		style.pad_albedo,
		0.30,
		0.55,
		style.emission,
		style.emission_energy * 0.28
	)
	var body_mat: StandardMaterial3D = _make_material(
		style.monolith_albedo,
		0.62,
		0.32,
		style.emission,
		style.emission_energy * 0.08
	)
	var glow_mat: StandardMaterial3D = _make_material(
		style.emission,
		0.12,
		0.18,
		style.emission,
		style.emission_energy * 1.45
	)
	var accent_mat: StandardMaterial3D = _make_material(
		style.secondary_emission,
		0.12,
		0.18,
		style.secondary_emission,
		style.emission_energy * 1.35
	)

	var label_y: float = 2.35
	match style.archetype:
		"core":
			label_y = _build_core_silhouette(tower_root, pad_mat, body_mat, glow_mat, accent_mat, style, index)
		"printer":
			label_y = _build_printer_silhouette(tower_root, pad_mat, body_mat, glow_mat, accent_mat)
		"vault":
			label_y = _build_vault_silhouette(tower_root, pad_mat, body_mat, glow_mat, accent_mat)
		"terminal":
			label_y = _build_terminal_silhouette(tower_root, pad_mat, body_mat, glow_mat, accent_mat)
		"gateway":
			label_y = _build_gateway_silhouette(tower_root, pad_mat, body_mat, glow_mat, accent_mat)
		"blade":
			label_y = _build_blade_silhouette(tower_root, pad_mat, body_mat, glow_mat, accent_mat)
		_:
			label_y = _build_spire_silhouette(tower_root, pad_mat, body_mat, glow_mat, accent_mat)

	if style.has_orbital_halo and style.archetype != "core":
		var phase: float = float(index) * 0.85
		var speed: float = 0.65 + fmod(float(index) * 0.19, 0.45)
		_add_holo_beacon(tower_root, label_y - 0.85, label_y - 0.55, 1.85, style.emission, phase, speed, 0.92)

	return label_y

func _build_core_silhouette(
	root: Node3D,
	pad_mat: Material,
	body_mat: Material,
	glow_mat: Material,
	accent_mat: Material,
	style: NodeVisualStyle,
	index: int
) -> float:
	# Stepped brutalist ziggurat plinth
	_add_box_part(root, Vector3(1.90, 0.10, 1.90), Vector3(0.0, 0.05, 0.0), pad_mat)
	_add_box_part(root, Vector3(1.52, 0.12, 1.52), Vector3(0.0, 0.16, 0.0), body_mat)
	_add_box_part(root, Vector3(1.18, 0.12, 1.18), Vector3(0.0, 0.28, 0.0), pad_mat)
	_add_box_part(root, Vector3(1.24, 0.03, 1.24), Vector3(0.0, 0.345, 0.0), glow_mat)

	# Triple obsidian monoliths + sharp emerald slits
	_add_box_part(root, Vector3(0.42, 1.66, 0.42), Vector3(0.24, 1.19, 0.18), body_mat)
	_add_box_part(root, Vector3(0.06, 1.56, 0.46), Vector3(0.24, 1.19, 0.18), glow_mat)

	_add_box_part(root, Vector3(0.46, 1.28, 0.46), Vector3(-0.26, 1.00, -0.20), body_mat)
	_add_box_part(root, Vector3(0.50, 1.16, 0.06), Vector3(-0.26, 1.00, -0.20), accent_mat)

	_add_box_part(root, Vector3(0.36, 0.92, 0.36), Vector3(-0.24, 0.82, 0.26), body_mat)
	_add_box_part(root, Vector3(0.05, 0.82, 0.40), Vector3(-0.24, 0.82, 0.26), glow_mat)

	# Rotating emerald holo-ring + vertical data beam
	var phase: float = float(index) * 0.85
	var speed: float = 0.72 + fmod(float(index) * 0.17, 0.40)
	_add_holo_beacon(root, 1.48, 2.02, 2.4, style.emission, phase, speed, 1.08)
	return 2.78

func _build_printer_silhouette(
	root: Node3D,
	pad_mat: Material,
	body_mat: Material,
	glow_mat: Material,
	accent_mat: Material
) -> float:
	# Heavy stepped brutalist base + glowing hot-bed slab
	_add_box_part(root, Vector3(1.72, 0.09, 1.72), Vector3(0.0, 0.045, 0.0), pad_mat)
	_add_box_part(root, Vector3(1.38, 0.14, 1.38), Vector3(0.0, 0.16, 0.0), body_mat)
	_add_box_part(root, Vector3(0.84, 0.06, 0.84), Vector3(0.0, 0.26, 0.14), glow_mat)
	# Workpiece / calibration block on the hot-bed
	_add_box_part(root, Vector3(0.28, 0.18, 0.28), Vector3(0.0, 0.38, 0.14), body_mat)
	_add_box_part(root, Vector3(0.30, 0.04, 0.30), Vector3(0.0, 0.48, 0.14), accent_mat)

	# Cantilevered C-frame gantry (back column + side buttresses + top cantilever arm)
	_add_box_part(root, Vector3(1.12, 1.38, 0.34), Vector3(0.0, 0.92, -0.44), body_mat)
	_add_box_part(root, Vector3(0.14, 1.24, 0.48), Vector3(-0.46, 0.86, -0.34), pad_mat)
	_add_box_part(root, Vector3(0.14, 1.24, 0.48), Vector3(0.46, 0.86, -0.34), pad_mat)
	_add_box_part(root, Vector3(1.12, 0.24, 1.22), Vector3(0.0, 1.54, 0.00), body_mat)
	_add_box_part(root, Vector3(1.16, 0.04, 1.26), Vector3(0.0, 1.67, 0.00), glow_mat)

	# Dual neon-orange / magenta gantry rails + cross carriage
	_add_box_part(root, Vector3(0.06, 0.06, 1.16), Vector3(-0.34, 1.39, 0.02), glow_mat)
	_add_box_part(root, Vector3(0.06, 0.06, 1.16), Vector3(0.34, 1.39, 0.02), accent_mat)
	_add_box_part(root, Vector3(0.88, 0.07, 0.14), Vector3(0.0, 1.33, 0.14), accent_mat)

	# Suspended pyramidal/cone print-head nozzle
	_add_box_part(root, Vector3(0.28, 0.18, 0.28), Vector3(0.0, 1.21, 0.14), body_mat)
	_add_cylinder_part(root, 0.15, 0.02, 0.28, 4, Vector3(0.0, 0.98, 0.14), glow_mat, Vector3(0.0, 45.0, 0.0))
	_add_cylinder_part(root, 0.025, 0.01, 0.18, 6, Vector3(0.0, 0.75, 0.14), accent_mat)
	return 2.20

func _build_vault_silhouette(
	root: Node3D,
	pad_mat: Material,
	body_mat: Material,
	glow_mat: Material,
	accent_mat: Material
) -> float:
	# Heavy plinth
	_add_box_part(root, Vector3(1.74, 0.09, 1.74), Vector3(0.0, 0.045, 0.0), pad_mat)
	_add_box_part(root, Vector3(1.44, 0.10, 1.44), Vector3(0.0, 0.14, 0.0), body_mat)

	# Octagonal bunker silo
	_add_cylinder_part(root, 0.56, 0.62, 1.44, 8, Vector3(0.0, 0.91, 0.0), body_mat)

	# 3 stacked glowing neon-cyan platter rings
	_add_cylinder_part(root, 0.65, 0.65, 0.065, 8, Vector3(0.0, 0.50, 0.0), glow_mat)
	_add_cylinder_part(root, 0.63, 0.63, 0.065, 8, Vector3(0.0, 0.92, 0.0), glow_mat)
	_add_cylinder_part(root, 0.61, 0.61, 0.065, 8, Vector3(0.0, 1.34, 0.0), glow_mat)

	# 4 brutalist corner buttresses
	var buttress_offsets: Array[Vector2] = [
		Vector2(-0.48, -0.48),
		Vector2(0.48, -0.48),
		Vector2(-0.48, 0.48),
		Vector2(0.48, 0.48),
	]
	for off: Vector2 in buttress_offsets:
		_add_box_part(root, Vector3(0.22, 1.32, 0.22), Vector3(off.x, 0.84, off.y), pad_mat)
		_add_box_part(root, Vector3(0.06, 1.24, 0.06), Vector3(off.x * 1.15, 0.84, off.y * 1.15), accent_mat)

	# Armored cap lid
	_add_cylinder_part(root, 0.40, 0.58, 0.18, 8, Vector3(0.0, 1.72, 0.0), body_mat)
	_add_cylinder_part(root, 0.24, 0.24, 0.05, 8, Vector3(0.0, 1.83, 0.0), glow_mat)
	return 2.30

func _build_terminal_silhouette(
	root: Node3D,
	pad_mat: Material,
	body_mat: Material,
	glow_mat: Material,
	accent_mat: Material
) -> float:
	# Wide stepped plinth + angled console deck
	_add_box_part(root, Vector3(1.78, 0.08, 1.66), Vector3(0.0, 0.04, 0.0), pad_mat)
	_add_box_part(root, Vector3(1.44, 0.22, 1.30), Vector3(0.0, 0.19, 0.0), body_mat)
	_add_box_part(root, Vector3(1.18, 0.12, 0.54), Vector3(0.0, 0.34, 0.32), pad_mat, Vector3(12.0, 0.0, 0.0))
	_add_box_part(root, Vector3(0.98, 0.04, 0.18), Vector3(0.0, 0.40, 0.34), accent_mat, Vector3(12.0, 0.0, 0.0))

	# Heavy rear spine
	_add_box_part(root, Vector3(0.76, 0.72, 0.42), Vector3(0.0, 0.62, -0.34), body_mat)

	# Angled monolithic screen slab (rotation_degrees.x = -25)
	var screen_pivot: Node3D = Node3D.new()
	screen_pivot.position = Vector3(0.0, 0.96, -0.08)
	screen_pivot.rotation_degrees = Vector3(-25.0, 0.0, 0.0)
	root.add_child(screen_pivot)

	_add_box_part(screen_pivot, Vector3(1.26, 0.90, 0.18), Vector3.ZERO, body_mat)
	_add_box_part(screen_pivot, Vector3(1.08, 0.70, 0.04), Vector3(0.0, 0.0, 0.095), glow_mat)
	_add_box_part(screen_pivot, Vector3(1.30, 0.045, 0.22), Vector3(0.0, 0.47, 0.0), accent_mat)
	return 2.08

func _build_gateway_silhouette(
	root: Node3D,
	pad_mat: Material,
	body_mat: Material,
	glow_mat: Material,
	accent_mat: Material
) -> float:
	# Wide threshold plinth
	_add_box_part(root, Vector3(1.84, 0.09, 1.52), Vector3(0.0, 0.045, 0.0), pad_mat)
	_add_box_part(root, Vector3(1.54, 0.10, 1.12), Vector3(0.0, 0.14, 0.0), body_mat)

	# Twin tall monolithic pylons
	_add_box_part(root, Vector3(0.38, 1.68, 0.60), Vector3(-0.56, 1.03, 0.0), body_mat)
	_add_box_part(root, Vector3(0.38, 1.68, 0.60), Vector3(0.56, 1.03, 0.0), body_mat)
	_add_box_part(root, Vector3(0.06, 1.56, 0.64), Vector3(-0.76, 1.03, 0.0), accent_mat)
	_add_box_part(root, Vector3(0.06, 1.56, 0.64), Vector3(0.76, 1.03, 0.0), accent_mat)

	# Heavy brutalist lintel bridging the pylons
	_add_box_part(root, Vector3(1.66, 0.28, 0.68), Vector3(0.0, 1.94, 0.0), body_mat)
	_add_box_part(root, Vector3(1.70, 0.05, 0.72), Vector3(0.0, 2.10, 0.0), accent_mat)

	# Glowing neon-crimson/magenta energy barrier bars
	var bar_heights: Array[float] = [0.50, 0.84, 1.18, 1.52]
	for by: float in bar_heights:
		_add_box_part(root, Vector3(0.76, 0.055, 0.08), Vector3(0.0, by, 0.0), glow_mat)
	_add_box_part(root, Vector3(0.045, 1.48, 0.06), Vector3(-0.18, 1.01, 0.0), accent_mat)
	_add_box_part(root, Vector3(0.045, 1.48, 0.06), Vector3(0.18, 1.01, 0.0), accent_mat)
	return 2.58

func _build_blade_silhouette(
	root: Node3D,
	pad_mat: Material,
	body_mat: Material,
	glow_mat: Material,
	accent_mat: Material
) -> float:
	# Base plinth
	_add_box_part(root, Vector3(1.78, 0.09, 1.66), Vector3(0.0, 0.045, 0.0), pad_mat)
	_add_box_part(root, Vector3(1.46, 0.11, 1.34), Vector3(0.0, 0.145, 0.0), body_mat)

	# 4 staggered thin vertical brutalist slabs
	var blade_specs: Array[Vector4] = [
		Vector4(-0.45, 1.32, -0.10, 0.0),
		Vector4(-0.15, 1.64, 0.08, 1.0),
		Vector4(0.15, 1.48, -0.06, 0.0),
		Vector4(0.45, 1.76, 0.10, 1.0),
	]
	for spec: Vector4 in blade_specs:
		var bx: float = spec.x
		var bh: float = spec.y
		var bz: float = spec.z
		var use_accent: bool = spec.w > 0.5
		_add_box_part(root, Vector3(0.16, bh, 0.96), Vector3(bx, 0.20 + bh * 0.5, bz), body_mat)
		_add_box_part(root, Vector3(0.18, 0.045, 0.98), Vector3(bx, 0.20 + bh + 0.02, bz), accent_mat if use_accent else glow_mat)

	# Horizontal electric-cyan / electric-lime bus bars piercing all 4 slabs
	_add_box_part(root, Vector3(1.26, 0.07, 0.14), Vector3(0.0, 0.62, 0.0), glow_mat)
	_add_box_part(root, Vector3(1.30, 0.07, 0.14), Vector3(0.0, 1.04, 0.0), accent_mat)
	_add_box_part(root, Vector3(1.26, 0.07, 0.14), Vector3(0.0, 1.44, 0.0), glow_mat)
	return 2.46

func _build_spire_silhouette(
	root: Node3D,
	pad_mat: Material,
	body_mat: Material,
	glow_mat: Material,
	accent_mat: Material
) -> float:
	# Tiered plinth
	_add_box_part(root, Vector3(1.70, 0.09, 1.70), Vector3(0.0, 0.045, 0.0), pad_mat)
	_add_box_part(root, Vector3(1.32, 0.12, 1.32), Vector3(0.0, 0.15, 0.0), body_mat)

	# Tiered brutalist monolith
	_add_box_part(root, Vector3(0.96, 0.68, 0.96), Vector3(0.0, 0.55, 0.0), body_mat)
	_add_box_part(root, Vector3(1.02, 0.045, 1.02), Vector3(0.0, 0.90, 0.0), glow_mat)
	_add_box_part(root, Vector3(0.74, 0.56, 0.74), Vector3(0.0, 1.19, 0.0), body_mat)
	_add_box_part(root, Vector3(0.80, 0.04, 0.80), Vector3(0.0, 1.48, 0.0), accent_mat)
	_add_box_part(root, Vector3(0.50, 0.44, 0.50), Vector3(0.0, 1.71, 0.0), body_mat)

	# Glowing vertical neon-teal light slits
	_add_box_part(root, Vector3(0.10, 1.56, 1.00), Vector3(0.0, 1.02, 0.0), glow_mat)
	_add_box_part(root, Vector3(1.00, 1.56, 0.10), Vector3(0.0, 1.02, 0.0), glow_mat)

	# Spire finial needle + beacon tip
	_add_cylinder_part(root, 0.015, 0.045, 0.34, 6, Vector3(0.0, 2.09, 0.0), body_mat)
	_add_box_part(root, Vector3(0.09, 0.09, 0.09), Vector3(0.0, 2.28, 0.0), glow_mat)
	return 2.58

func _add_holo_beacon(
	parent: Node3D,
	ring_y: float,
	beam_base_y: float,
	beam_height: float,
	color: Color,
	phase: float,
	speed: float,
	ring_scale: float
) -> void:
	var halo_pivot: Node3D = Node3D.new()
	halo_pivot.position = Vector3(0.0, ring_y, 0.0)
	halo_pivot.rotation.y = phase
	parent.add_child(halo_pivot)

	var ring_mat: StandardMaterial3D = _make_holo_material(color, 0.72, 1.55)
	var halo_mesh_inst: MeshInstance3D = MeshInstance3D.new()
	halo_mesh_inst.mesh = _ensure_halo_mesh()
	halo_mesh_inst.rotation_degrees = Vector3(14.0, 0.0, -9.0)
	halo_mesh_inst.scale = Vector3(ring_scale, 1.0, ring_scale)
	halo_mesh_inst.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	halo_mesh_inst.material_override = ring_mat
	halo_pivot.add_child(halo_mesh_inst)

	var beam_mat: StandardMaterial3D = _make_holo_material(color, 0.24, 1.15)
	var beam_inst: MeshInstance3D = MeshInstance3D.new()
	beam_inst.mesh = _ensure_beam_mesh()
	beam_inst.position = Vector3(0.0, beam_base_y + beam_height * 0.5, 0.0)
	beam_inst.scale = Vector3(ring_scale, beam_height, ring_scale)
	beam_inst.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	beam_inst.material_override = beam_mat
	parent.add_child(beam_inst)

	_orbital_halos.append(OrbitalHalo.new(halo_pivot, ring_y, speed, phase, ring_mat, beam_mat))

func _spawn_node_visuals(
	cluster_root: Node3D,
	traces_root: Node3D,
	node_dict: Dictionary,
	index: int
) -> void:
	var px: float = float(node_dict.get("posX", 0.0))
	var pz: float = float(node_dict.get("posZ", 0.0))
	var node_id: String = str(node_dict.get("id", ""))
	var node_name: String = str(node_dict.get("name", ""))
	var display_id: String = node_id if not node_id.is_empty() else (node_name if not node_name.is_empty() else "NODE-%d" % index)

	var tower_root: Node3D = Node3D.new()
	tower_root.position = Vector3(px, 0.0, pz)
	cluster_root.add_child(tower_root)

	var style: NodeVisualStyle = _resolve_style(node_dict)
	var label_y: float = _spawn_cyber_tower(tower_root, style, index)

	# Physics pick collider for 3D raycasting
	var body: StaticBody3D = StaticBody3D.new()
	body.name = "PickBody"
	body.set_meta("node_data", node_dict.duplicate())
	var col: CollisionShape3D = CollisionShape3D.new()
	col.shape = _ensure_pick_shape()
	col.position = Vector3(0.0, 1.1, 0.0)
	body.add_child(col)
	tower_root.add_child(body)

	# Selection & hover highlight rings
	var sel_ring: MeshInstance3D = _create_selection_ring(node_id)
	tower_root.add_child(sel_ring)
	var hover_ring: MeshInstance3D = _create_hover_ring(node_id)
	tower_root.add_child(hover_ring)

	# Floating Label3D above tower antenna
	var label: Label3D = Label3D.new()
	label.text = "%s\n[%s]" % [display_id.to_upper(), style.status_tag]
	label.position = Vector3(0.0, label_y, 0.0)
	label.billboard = BaseMaterial3D.BILLBOARD_ENABLED
	label.no_depth_test = true
	label.font_size = 34
	label.pixel_size = 0.0085
	label.modulate = style.emission.lightened(0.25)
	label.outline_modulate = Color(0.02, 0.03, 0.04, 0.95)
	label.outline_size = 8
	tower_root.add_child(label)
	if not node_id.is_empty():
		_node_labels[node_id] = label

	# L-shaped mitered PCB traces from (0, 0.03, 0) to (px, 0.03, pz)
	var origin_pt: Vector3 = Vector3(0.0, TRACE_Y, 0.0)
	var corner_pt: Vector3 = Vector3(px, TRACE_Y, 0.0)
	var target_pt: Vector3 = Vector3(px, TRACE_Y, pz)

	var trace_base_energy: float = style.emission_energy * 1.15
	var trace_mat: StandardMaterial3D = _make_material(
		style.trace_color,
		0.15,
		0.35,
		style.trace_color,
		trace_base_energy
	)
	_add_pcb_trace_segment(traces_root, origin_pt, corner_pt, trace_mat)
	_add_pcb_trace_segment(traces_root, corner_pt, target_pt, trace_mat)
	_trace_streams.append(TraceStream.new(trace_mat, trace_base_energy, float(index) * 0.65))

	var path_points: PackedVector3Array = _build_polyline(origin_pt, corner_pt, target_pt)
	var total_len: float = _polyline_length(path_points)
	if total_len > MIN_SEGMENT_LEN:
		var streak: MeshInstance3D = MeshInstance3D.new()
		streak.mesh = _ensure_streak_mesh()
		var streak_mat: StandardMaterial3D = _make_material(
			style.emission.lightened(0.40),
			0.1,
			0.18,
			style.emission,
			2.2
		)
		streak.material_override = streak_mat
		var initial_progress: float = fmod(float(index) * 0.23, 1.0)
		var initial_pose: Transform3D = _sample_polyline_pose(path_points, total_len, initial_progress)
		var initial_pos: Vector3 = initial_pose.origin
		initial_pos.y = BEAD_Y
		streak.position = initial_pos
		streak.rotation = Vector3(0.0, initial_pose.basis.get_euler().y, 0.0)
		traces_root.add_child(streak)
		var pulse_speed: float = 2.4 + fmod(float(index) * 0.37, 1.2)
		_trace_pulses.append(TracePulse.new(path_points, total_len, streak, streak_mat, initial_progress, pulse_speed))

func _add_pcb_trace_segment(
	traces_root: Node3D,
	from_pt: Vector3,
	to_pt: Vector3,
	trace_mat: StandardMaterial3D
) -> void:
	var diff: Vector3 = to_pt - from_pt
	var seg_len: float = diff.length()
	if seg_len < MIN_SEGMENT_LEN:
		return
	var is_x: bool = absf(diff.x) > absf(diff.z)
	for offset: float in TRACE_RAIL_OFFSETS:
		var seg: MeshInstance3D = MeshInstance3D.new()
		var mesh: BoxMesh = BoxMesh.new()
		mesh.size = Vector3(seg_len if is_x else 0.026, 0.018, 0.026 if is_x else seg_len)
		seg.mesh = mesh
		var lateral: Vector3 = Vector3(0.0, 0.0, offset) if is_x else Vector3(offset, 0.0, 0.0)
		seg.position = (from_pt + to_pt) * 0.5 + lateral
		seg.material_override = trace_mat
		traces_root.add_child(seg)

func _build_polyline(p0: Vector3, p1: Vector3, p2: Vector3) -> PackedVector3Array:
	var pts: PackedVector3Array = PackedVector3Array()
	pts.append(p0)
	if p0.distance_to(p1) >= MIN_SEGMENT_LEN:
		pts.append(p1)
	if pts[pts.size() - 1].distance_to(p2) >= MIN_SEGMENT_LEN:
		pts.append(p2)
	return pts

func _polyline_length(pts: PackedVector3Array) -> float:
	var total: float = 0.0
	for i: int in range(pts.size() - 1):
		total += pts[i].distance_to(pts[i + 1])
	return total

func _sample_polyline_pose(pts: PackedVector3Array, total_len: float, t: float) -> Transform3D:
	if pts.size() == 0:
		return Transform3D.IDENTITY
	if pts.size() == 1 or total_len <= MIN_SEGMENT_LEN:
		return Transform3D(Basis.IDENTITY, pts[0])
	var target_dist: float = clampf(t, 0.0, 1.0) * total_len
	var accum: float = 0.0
	for i: int in range(pts.size() - 1):
		var a: Vector3 = pts[i]
		var b: Vector3 = pts[i + 1]
		var seg_len: float = a.distance_to(b)
		if accum + seg_len >= target_dist and seg_len > 0.0:
			var local_t: float = (target_dist - accum) / seg_len
			var pos: Vector3 = a.lerp(b, local_t)
			var dir: Vector3 = (b - a).normalized()
			var yaw: float = atan2(dir.x, dir.z)
			return Transform3D(Basis(Vector3.UP, yaw), pos)
		accum += seg_len
	var last_dir: Vector3 = (pts[pts.size() - 1] - pts[pts.size() - 2]).normalized()
	return Transform3D(Basis(Vector3.UP, atan2(last_dir.x, last_dir.z)), pts[pts.size() - 1])

func _make_material(
	albedo: Color,
	metallic_val: float,
	roughness_val: float,
	emission_color: Color,
	emission_energy: float
) -> StandardMaterial3D:
	var mat: StandardMaterial3D = StandardMaterial3D.new()
	mat.albedo_color = albedo
	mat.metallic = metallic_val
	mat.roughness = roughness_val
	if emission_energy > 0.0:
		mat.emission_enabled = true
		mat.emission = emission_color
		mat.emission_energy_multiplier = emission_energy
	return mat

func _make_holo_material(
	color: Color,
	alpha: float,
	emission_energy: float
) -> StandardMaterial3D:
	var mat: StandardMaterial3D = StandardMaterial3D.new()
	mat.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	mat.blend_mode = BaseMaterial3D.BLEND_MODE_ADD
	mat.cull_mode = BaseMaterial3D.CULL_DISABLED
	mat.albedo_color = Color(color.r, color.g, color.b, alpha)
	mat.metallic = 0.0
	mat.roughness = 0.15
	mat.emission_enabled = true
	mat.emission = color
	mat.emission_energy_multiplier = emission_energy
	return mat
