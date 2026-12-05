import bpy
import bmesh
import math
import os
from mathutils import Vector, Euler

OUT_PATH = r"C:\Users\plbog\github\substrate\godot\assets\models\server_lab_room.glb"
NPC_OUT_PATH = r"C:\Users\plbog\github\substrate\godot\assets\models\researcher.glb"
TEX_DIR = r"C:\Users\plbog\github\substrate\godot\assets\textures"

def reset_scene():
    bpy.ops.wm.read_factory_settings(use_empty=True)
    scene = bpy.context.scene
    scene.unit_settings.system = 'METRIC'
    scene.unit_settings.scale_length = 1.0

def get_or_create_collection(name):
    if name in bpy.data.collections:
        return bpy.data.collections[name]
    col = bpy.data.collections.new(name)
    bpy.context.scene.collection.children.link(col)
    return col

def load_img(filename, colorspace="sRGB"):
    path = os.path.join(TEX_DIR, filename)
    img = bpy.data.images.load(path, check_existing=True)
    img.colorspace_settings.name = colorspace
    return img

def make_tex_mat(name, albedo_file=None, roughness_file=None, emissive_file=None, base_color=(0.5,0.5,0.5), metallic=0.0, roughness=0.5, emission=None, emission_strength=1.0, alpha=1.0):
    if name in bpy.data.materials:
        return bpy.data.materials[name]
    mat = bpy.data.materials.new(name=name)
    mat.use_nodes = True
    nodes = mat.node_tree.nodes
    links = mat.node_tree.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (500, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (180, 0)
    bsdf.inputs["Base Color"].default_value = (*base_color[:3], 1.0)
    bsdf.inputs["Metallic"].default_value = metallic
    bsdf.inputs["Roughness"].default_value = roughness

    if alpha < 1.0:
        bsdf.inputs["Alpha"].default_value = alpha
        if hasattr(mat, "blend_method"):
            mat.blend_method = "BLEND"

    if albedo_file:
        tex = nodes.new("ShaderNodeTexImage")
        tex.location = (-220, 180)
        tex.image = load_img(albedo_file, "sRGB")
        links.new(tex.outputs["Color"], bsdf.inputs["Base Color"])

    if roughness_file:
        rtex = nodes.new("ShaderNodeTexImage")
        rtex.location = (-220, -60)
        rtex.image = load_img(roughness_file, "Non-Color")
        links.new(rtex.outputs["Color"], bsdf.inputs["Roughness"])

    if emissive_file:
        etex = nodes.new("ShaderNodeTexImage")
        etex.location = (-220, -300)
        etex.image = load_img(emissive_file, "sRGB")
        links.new(etex.outputs["Color"], bsdf.inputs["Emission Color"])
        bsdf.inputs["Emission Strength"].default_value = emission_strength
    elif emission is not None:
        bsdf.inputs["Emission Color"].default_value = (*emission[:3], 1.0)
        bsdf.inputs["Emission Strength"].default_value = emission_strength

    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
    return mat

def uv_box_project(bm):
    uv_layer = bm.loops.layers.uv.verify()
    for f in bm.faces:
        n = f.normal
        ax, ay, az = abs(n.x), abs(n.y), abs(n.z)
        pts = []
        for loop in f.loops:
            v = loop.vert.co
            if az >= ax and az >= ay:
                pts.append((v.x, v.y))
            elif ay >= ax and ay >= az:
                pts.append((v.x, v.z))
            else:
                pts.append((v.y, v.z))
        xs = [p[0] for p in pts]
        ys = [p[1] for p in pts]
        min_x, max_x = min(xs), max(xs)
        min_y, max_y = min(ys), max(ys)
        dx = max(max_x - min_x, 1e-5)
        dy = max(max_y - min_y, 1e-5)
        for loop, (px, py) in zip(f.loops, pts):
            loop[uv_layer].uv = ((px - min_x) / dx, (py - min_y) / dy)

def add_box(name, size, loc, mat, rot=(0, 0, 0), bevel=0.0, col=None):
    mesh = bpy.data.meshes.new(name + "_mesh")
    bm = bmesh.new()
    bmesh.ops.create_cube(bm, size=1.0)
    bmesh.ops.scale(bm, vec=size, verts=bm.verts)
    if bevel > 0.0:
        bmesh.ops.bevel(bm, geom=bm.edges[:], offset=bevel, segments=2, affect='EDGES')
    uv_box_project(bm)
    bm.to_mesh(mesh)
    bm.free()

    obj = bpy.data.objects.new(name, mesh)
    obj.location = loc
    obj.rotation_euler = rot
    if mat:
        obj.data.materials.append(mat)
    (col or bpy.context.scene.collection).objects.link(obj)
    return obj

def add_cyl(name, radius, depth, loc, mat, rot=(0, 0, 0), segs=24, col=None):
    mesh = bpy.data.meshes.new(name + "_mesh")
    bm = bmesh.new()
    bmesh.ops.create_cone(bm, cap_ends=True, cap_tris=False, segments=segs, radius1=radius, radius2=radius, depth=depth)
    uv_box_project(bm)
    bm.to_mesh(mesh)
    bm.free()

    obj = bpy.data.objects.new(name, mesh)
    obj.location = loc
    obj.rotation_euler = rot
    if mat:
        obj.data.materials.append(mat)
    (col or bpy.context.scene.collection).objects.link(obj)
    return obj

def add_sphere(name, radius, loc, mat, segs=24, rings=14, half=False, scale=(1,1,1), rot=(0, 0, 0), col=None):
    mesh = bpy.data.meshes.new(name + "_mesh")
    bm = bmesh.new()
    bmesh.ops.create_uvsphere(bm, u_segments=segs, v_segments=rings, radius=radius)
    if half:
        to_del = [v for v in bm.verts if v.co.z > 0.001]
        bmesh.ops.delete(bm, geom=to_del, context='VERTS')
    bmesh.ops.scale(bm, vec=scale, verts=bm.verts)
    uv_box_project(bm)
    bm.to_mesh(mesh)
    bm.free()

    obj = bpy.data.objects.new(name, mesh)
    obj.location = loc
    obj.rotation_euler = rot
    if mat:
        obj.data.materials.append(mat)
    (col or bpy.context.scene.collection).objects.link(obj)
    return obj

def g2b(gx, gy, gz):
    return (gx, -gz, gy)

def g2b_size(sx, sy, sz):
    return (sx, sz, sy)

def build_architecture(mats):
    col = get_or_create_collection("Architecture")
    add_box("FloorBase", g2b_size(7.0, 0.06, 7.4), g2b(0.0, -0.03, 1.0), mats["floor_seam"], col=col)
    tile_pitch = 0.60
    tile_w = 0.596
    x_start, x_end = -3.3, 3.3
    z_start, z_end = -2.4, 4.4
    nx = int(round((x_end - x_start) / tile_pitch))
    nz = int(round((z_end - z_start) / tile_pitch))
    for ix in range(nx):
        for iz in range(nz):
            tx = x_start + (ix + 0.5) * tile_pitch
            tz = z_start + (iz + 0.5) * tile_pitch
            is_perf = (-1.5 <= tx <= 0.3) and (-1.1 <= tz <= -0.1)
            tmat = mats["floor_perf"] if is_perf else mats["floor_tile"]
            add_box(f"FloorTile_{ix}_{iz}", g2b_size(tile_w, 0.028, tile_w), g2b(tx, 0.0, tz), tmat, col=col)

    add_box("WallNorth", g2b_size(7.0, 3.2, 0.14), g2b(0.0, 1.6, -2.55), mats["wall_drywall"], col=col)
    add_box("WallSouth", g2b_size(7.0, 3.2, 0.14), g2b(0.0, 1.6, 4.55), mats["wall_drywall"], col=col)
    add_box("WallWest", g2b_size(0.14, 3.2, 7.2), g2b(-3.45, 1.6, 1.0), mats["wall_drywall"], col=col)
    add_box("WallEast", g2b_size(0.14, 3.2, 7.2), g2b(3.45, 1.6, 1.0), mats["wall_drywall"], col=col)

    for wname, sz, pos in [
        ("BaseNorth", (6.8, 0.11, 0.025), (0.0, 0.055, -2.47)),
        ("BaseWest", (0.025, 0.11, 7.0), (-3.37, 0.055, 1.0)),
        ("BaseEast", (0.025, 0.11, 7.0), (3.37, 0.055, 1.0)),
        ("DadoNorth", (6.8, 0.09, 0.04), (0.0, 0.92, -2.46)),
        ("DadoEast", (0.04, 0.09, 7.0), (3.36, 0.92, 1.0)),
        ("DadoWest", (0.04, 0.09, 7.0), (-3.36, 0.92, 1.0)),
    ]:
        add_box(wname, g2b_size(*sz), g2b(*pos), mats["brushed_alu"], col=col)

    for idx, px in enumerate([-2.4, -1.3, 0.8, 1.8, 2.75]):
        add_box(f"AcousticNorth_{idx}", g2b_size(0.82, 1.35, 0.045), g2b(px, 1.95, -2.46), mats["acoustic"], bevel=0.006, col=col)
    for idx, pz in enumerate([-0.2, 0.9, 2.0]):
        add_box(f"AcousticEast_{idx}", g2b_size(0.045, 1.35, 0.88), g2b(3.36, 1.95, pz), mats["acoustic"], bevel=0.006, col=col)

    add_box("CeilingSlab", g2b_size(7.0, 0.08, 7.2), g2b(0.0, 3.16, 1.0), mats["ceiling_tile"], col=col)
    for tx in [-1.2, 1.2]:
        for tz in [-0.6, 1.6]:
            add_box(f"TrofferFrame_{tx}_{tz}", g2b_size(0.62, 0.05, 1.22), g2b(tx, 3.10, tz), mats["brushed_alu"], col=col)
            add_box(f"TrofferLens_{tx}_{tz}", g2b_size(0.54, 0.02, 1.14), g2b(tx, 3.08, tz), mats["led_troffer"], col=col)

    add_box("CableTraySpine", g2b_size(0.32, 0.04, 3.8), g2b(-0.55, 2.52, -0.35), mats["galv_steel"], col=col)
    add_box("CableTrayCross", g2b_size(3.2, 0.04, 0.28), g2b(0.85, 2.52, -1.65), mats["galv_steel"], col=col)
    add_box("BundleCat6", g2b_size(0.07, 0.035, 3.7), g2b(-0.62, 2.55, -0.35), mats["cat6_blue"], col=col)
    add_box("BundleFiber", g2b_size(0.04, 0.025, 3.7), g2b(-0.48, 2.55, -0.35), mats["fiber_yellow"], col=col)
    add_box("BundleCrossCat6", g2b_size(3.1, 0.03, 0.06), g2b(0.85, 2.55, -1.65), mats["cat6_blue"], col=col)

def build_server_racks(mats):
    col = get_or_create_collection("ServerRacks")
    rack_positions = [
        ("Rack_Substrate_01", -0.85, -1.75, True),
        ("Rack_Storage_02",   -0.22, -1.75, False),
    ]
    for rname, rx, rz, is_hero in rack_positions:
        rw, rh, rd = 0.600, 1.991, 1.070
        add_box(f"{rname}_Bottom", g2b_size(rw, 0.06, rd), g2b(rx, 0.03, rz), mats["rack_black"], bevel=0.004, col=col)
        add_box(f"{rname}_Top", g2b_size(rw, 0.07, rd), g2b(rx, rh - 0.035, rz), mats["rack_black"], bevel=0.004, col=col)
        add_box(f"{rname}_SideL", g2b_size(0.03, rh - 0.1, rd - 0.04), g2b(rx - rw/2 + 0.015, rh/2, rz), mats["rack_black"], col=col)
        add_box(f"{rname}_SideR", g2b_size(0.03, rh - 0.1, rd - 0.04), g2b(rx + rw/2 - 0.015, rh/2, rz), mats["rack_black"], col=col)
        add_box(f"{rname}_Back", g2b_size(rw - 0.06, rh - 0.1, 0.03), g2b(rx, rh/2, rz - rd/2 + 0.015), mats["rack_black"], col=col)
        add_box(f"{rname}_RailL", g2b_size(0.035, rh - 0.16, 0.03), g2b(rx - 0.24, rh/2, rz + rd/2 - 0.08), mats["galv_steel"], col=col)
        add_box(f"{rname}_RailR", g2b_size(0.035, rh - 0.16, 0.03), g2b(rx + 0.24, rh/2, rz + rd/2 - 0.08), mats["galv_steel"], col=col)
        add_box(f"{rname}_DoorStileL", g2b_size(0.045, rh - 0.1, 0.025), g2b(rx - rw/2 + 0.025, rh/2, rz + rd/2 - 0.015), mats["rack_door_trim"], col=col)
        add_box(f"{rname}_DoorStileR", g2b_size(0.045, rh - 0.1, 0.025), g2b(rx + rw/2 - 0.025, rh/2, rz + rd/2 - 0.015), mats["rack_door_trim"], col=col)

        add_box(f"{rname}_UPS_2U", g2b_size(0.482, 0.088, 0.68), g2b(rx, 0.16, rz + 0.12), mats["chassis_dark"], bevel=0.002, col=col)
        add_box(f"{rname}_UPS_LCD", g2b_size(0.08, 0.035, 0.01), g2b(rx - 0.12, 0.16, rz + 0.465), mats["led_cyan"], col=col)

        u_heights = [0.34, 0.46, 0.58, 0.74, 0.94, 1.14, 1.34, 1.52, 1.66]
        for idx, uy in enumerate(u_heights):
            is_gpu_4u = is_hero and idx in (3, 4)
            sh = 0.174 if is_gpu_4u else 0.0868
            add_box(f"{rname}_Srv_{idx}", g2b_size(0.482, sh, 0.758), g2b(rx, uy, rz + 0.08), mats["chassis_dark"], bevel=0.002, col=col)
            add_box(f"{rname}_SrvFace_{idx}", g2b_size(0.46, sh - 0.006, 0.012), g2b(rx, uy, rz + 0.465), mats["server_2u"], col=col)

        add_box(f"{rname}_ToR_Switch", g2b_size(0.482, 0.044, 0.45), g2b(rx, 1.80, rz + 0.22), mats["chassis_dark"], col=col)
        for p in range(6):
            px = rx - 0.18 + p * 0.065
            pmat = mats["cat6_blue"] if p < 4 else mats["fiber_yellow"]
            add_box(f"{rname}_Patch_{p}", g2b_size(0.012, 0.012, 0.04), g2b(px, 1.80, rz + 0.455), pmat, col=col)
        add_cyl(f"{rname}_Duct", 0.09, 0.55, g2b(rx, rh + 0.27, rz + 0.1), mats["galv_steel"], col=col)

        if is_hero:
            add_box("Postit_Rack", g2b_size(0.095, 0.095, 0.002), g2b(rx + 0.23, 1.56, rz + rd/2 + 0.002), mats["postit_rack"], rot=(0, 0, math.radians(-4)), col=col)

def build_workstation(mats):
    col = get_or_create_collection("Workstation")
    dx, dz = 2.1, -1.65

    add_box("DeskTop", g2b_size(1.60, 0.032, 0.80), g2b(dx, 0.724, dz), mats["desk_walnut"], bevel=0.004, col=col)
    for lx in [dx - 0.72, dx + 0.72]:
        add_box(f"DeskLegVert_{lx}", g2b_size(0.055, 0.70, 0.06), g2b(lx, 0.355, dz - 0.10), mats["chassis_dark"], col=col)
        add_box(f"DeskFoot_{lx}", g2b_size(0.06, 0.03, 0.68), g2b(lx, 0.015, dz), mats["chassis_dark"], col=col)
    add_box("DeskModestyTray", g2b_size(1.38, 0.08, 0.04), g2b(dx, 0.62, dz - 0.25), mats["chassis_dark"], col=col)

    mx, my, mz = dx, 1.03, dz - 0.12
    add_box("U2723QE_Base", g2b_size(0.24, 0.014, 0.185), g2b(mx, 0.747, mz + 0.04), mats["chassis_alu"], bevel=0.003, col=col)
    add_box("U2723QE_StandArm", g2b_size(0.058, 0.32, 0.042), g2b(mx, 0.90, mz - 0.04), mats["chassis_alu"], col=col)
    add_box("U2723QE_Chassis", g2b_size(0.6114, 0.353, 0.042), g2b(mx, my, mz), mats["chassis_dark"], bevel=0.003, col=col)
    add_box("U2723QE_Screen", g2b_size(0.596, 0.335, 0.006), g2b(mx, my, mz + 0.022), mats["terminal_screen"], col=col)

    lx, lz = dx + 0.48, dz + 0.02
    add_box("Laptop_Base", g2b_size(0.35, 0.018, 0.24), g2b(lx, 0.749, lz), mats["chassis_dark"], rot=(0, 0, math.radians(-22)), bevel=0.002, col=col)
    add_box("Laptop_Lid", g2b_size(0.35, 0.22, 0.012), g2b(lx + 0.04, 0.85, lz - 0.10), mats["chassis_dark"], rot=(math.radians(-16), 0, math.radians(-22)), bevel=0.002, col=col)
    add_box("Laptop_Screen", g2b_size(0.33, 0.195, 0.004), g2b(lx + 0.036, 0.85, lz - 0.092), mats["terminal_screen"], rot=(math.radians(-16), 0, math.radians(-22)), col=col)
    add_box("Laptop_WebcamLED", g2b_size(0.014, 0.008, 0.006), g2b(lx + 0.04, 0.952, lz - 0.12), mats["led_emerald"], rot=(math.radians(-16), 0, math.radians(-22)), col=col)

    add_box("Postit_Desk", g2b_size(0.095, 0.002, 0.095), g2b(dx + 0.26, 0.743, dz + 0.06), mats["postit_desk"], rot=(0, 0, math.radians(11)), col=col)

    add_box("DeskPad", g2b_size(0.75, 0.004, 0.34), g2b(dx - 0.02, 0.742, dz + 0.16), mats["acoustic"], col=col)
    add_box("Keyboard", g2b_size(0.36, 0.022, 0.13), g2b(dx - 0.06, 0.754, dz + 0.16), mats["chassis_dark"], bevel=0.002, col=col)
    add_box("Mouse", g2b_size(0.064, 0.036, 0.115), g2b(dx + 0.20, 0.758, dz + 0.19), mats["chassis_dark"], bevel=0.006, col=col)

    add_box("ThinkStation_Tower", g2b_size(0.17, 0.376, 0.315), g2b(dx - 0.56, 0.188, dz - 0.05), mats["chassis_dark"], bevel=0.004, col=col)
    add_box("ThinkStation_LED", g2b_size(0.012, 0.04, 0.008), g2b(dx - 0.56, 0.32, dz + 0.11), mats["led_cyan"], col=col)

    cx, cz = dx, dz + 0.54
    add_cyl("Chair_BaseHub", 0.04, 0.08, g2b(cx, 0.06, cz), mats["chassis_alu"], col=col)
    for spoke in range(5):
        ang = spoke * (2.0 * math.pi / 5.0)
        sx = cx + math.sin(ang) * 0.16
        sz = cz + math.cos(ang) * 0.16
        add_box(f"Chair_Spoke_{spoke}", g2b_size(0.035, 0.025, 0.32), g2b(sx, 0.045, sz), mats["chassis_alu"], rot=(0, 0, -ang), col=col)
    add_cyl("Chair_Cylinder", 0.026, 0.36, g2b(cx, 0.26, cz), mats["chassis_dark"], col=col)
    add_box("Chair_Seat", g2b_size(0.48, 0.065, 0.46), g2b(cx, 0.47, cz), mats["chair_mesh"], bevel=0.012, col=col)
    add_box("Chair_Back", g2b_size(0.44, 0.54, 0.045), g2b(cx, 0.79, cz + 0.22), mats["chair_mesh"], rot=(math.radians(8), 0, 0), bevel=0.01, col=col)
    add_box("Chair_ArmL", g2b_size(0.06, 0.028, 0.24), g2b(cx - 0.26, 0.64, cz + 0.02), mats["chassis_dark"], col=col)
    add_box("Chair_ArmR", g2b_size(0.06, 0.028, 0.24), g2b(cx + 0.26, 0.64, cz + 0.02), mats["chassis_dark"], col=col)

    add_cyl("DeskLamp_Base", 0.08, 0.018, g2b(dx - 0.55, 0.749, dz - 0.15), mats["chassis_dark"], col=col)
    add_box("DeskLamp_Arm", g2b_size(0.022, 0.42, 0.022), g2b(dx - 0.55, 0.96, dz - 0.18), mats["chassis_alu"], rot=(math.radians(15), 0, 0), col=col)
    add_box("DeskLamp_Head", g2b_size(0.24, 0.018, 0.055), g2b(dx - 0.46, 1.15, dz - 0.10), mats["chassis_alu"], col=col)
    add_box("DeskLamp_Diffuser", g2b_size(0.22, 0.008, 0.04), g2b(dx - 0.46, 1.14, dz - 0.10), mats["led_warm"], col=col)
    add_cyl("CoffeeMug", 0.04, 0.095, g2b(dx + 0.38, 0.788, dz + 0.24), mats["ceramic_white"], col=col)

def build_printer_station(mats):
    col = get_or_create_collection("PrinterStation")
    px, pz = -2.1, 1.0
    add_box("FabBench_Top", g2b_size(1.20, 0.038, 0.76), g2b(px, 0.76, pz), mats["bench_top"], bevel=0.004, col=col)
    add_box("FabBench_Shelf", g2b_size(1.12, 0.025, 0.68), g2b(px, 0.22, pz), mats["chassis_dark"], col=col)
    for lx in [px - 0.55, px + 0.55]:
        for lz in [pz - 0.33, pz + 0.33]:
            add_box(f"FabBench_Leg_{lx}_{lz}", g2b_size(0.045, 0.74, 0.045), g2b(lx, 0.37, lz), mats["chassis_dark"], col=col)

    by = 0.78
    pw, ph, pd = 0.389, 0.457, 0.389
    add_box("X1E_Base", g2b_size(pw, 0.05, pd), g2b(px, by + 0.025, pz), mats["chassis_dark"], col=col)
    add_box("X1E_TopFrame", g2b_size(pw, 0.035, pd), g2b(px, by + ph - 0.017, pz), mats["chassis_alu"], col=col)
    add_box("X1E_SideL", g2b_size(0.022, ph, pd), g2b(px - pw/2 + 0.011, by + ph/2, pz), mats["chassis_alu"], col=col)
    add_box("X1E_SideR", g2b_size(0.022, ph, pd), g2b(px + pw/2 - 0.011, by + ph/2, pz), mats["chassis_alu"], col=col)
    add_box("X1E_Back", g2b_size(pw, ph, 0.025), g2b(px, by + ph/2, pz - pd/2 + 0.012), mats["chassis_dark"], col=col)
    add_box("X1E_BuildPlate", g2b_size(0.256, 0.012, 0.256), g2b(px, by + 0.14, pz), mats["pei_gold"], col=col)
    add_box("X1E_GantryRail", g2b_size(0.32, 0.018, 0.018), g2b(px, by + 0.34, pz), mats["galv_steel"], col=col)
    add_box("X1E_Toolhead", g2b_size(0.068, 0.085, 0.068), g2b(px + 0.03, by + 0.31, pz + 0.01), mats["chassis_dark"], col=col)
    add_box("X1E_ChamberLED", g2b_size(0.28, 0.012, 0.014), g2b(px, by + ph - 0.04, pz + 0.08), mats["led_troffer"], col=col)
    add_box("X1E_GlassDoor", g2b_size(pw - 0.05, ph - 0.08, 0.008), g2b(px, by + ph/2, pz + pd/2 - 0.01), mats["smoked_glass"], col=col)

    add_box("Postit_Fab", g2b_size(0.095, 0.002, 0.095), g2b(px + 0.34, 0.781, pz + 0.18), mats["postit_fab"], rot=(0, 0, math.radians(-14)), col=col)

    for idx, (fx, fmat) in enumerate([(px - 0.32, mats["cat6_blue"]), (px - 0.14, mats["led_warm"]), (px + 0.04, mats["fiber_yellow"])]):
        add_cyl(f"FilamentSpool_{idx}", 0.10, 0.065, g2b(fx, 0.34, pz), fmat, rot=(math.radians(90), 0, 0), col=col)

def build_corridor_kiosk(mats):
    col = get_or_create_collection("CorridorKiosk")
    add_box("DoorFrameL", g2b_size(0.09, 2.35, 0.12), g2b(-0.65, 1.175, 2.2), mats["chassis_alu"], col=col)
    add_box("DoorFrameR", g2b_size(0.09, 2.35, 0.12), g2b(0.65, 1.175, 2.2), mats["chassis_alu"], col=col)
    add_box("DoorFrameTop", g2b_size(1.39, 0.10, 0.12), g2b(0.0, 2.35, 2.2), mats["chassis_alu"], col=col)
    add_box("GlassDoorLeaf", g2b_size(1.18, 2.25, 0.02), g2b(0.0, 1.14, 2.2), mats["smoked_glass"], col=col)
    add_box("DoorPushBar", g2b_size(0.95, 0.04, 0.06), g2b(0.0, 1.02, 2.24), mats["brushed_alu"], col=col)

    add_box("KioskPedestal", g2b_size(0.24, 1.38, 0.18), g2b(0.88, 0.69, 2.25), mats["chassis_dark"], bevel=0.005, col=col)
    add_box("HID_BadgeReader", g2b_size(0.085, 0.125, 0.028), g2b(0.88, 1.15, 2.35), mats["rack_black"], col=col)
    add_box("HID_ReaderLED", g2b_size(0.06, 0.012, 0.008), g2b(0.88, 1.20, 2.365), mats["led_cyan"], col=col)
    add_box("Postit_Kiosk", g2b_size(0.095, 0.095, 0.002), g2b(0.88, 0.98, 2.345), mats["postit_kiosk"], rot=(0, 0, math.radians(6)), col=col)
    add_box("ExitSign", g2b_size(0.32, 0.11, 0.04), g2b(0.0, 2.50, 2.2), mats["led_red"], col=col)

def build_camera_fixtures(mats):
    col = get_or_create_collection("CameraFixtures")
    cx, cy, cz = -0.85, 2.75, 1.1
    add_cyl("AxisQ6075_PendantRod", 0.022, 0.35, g2b(cx, cy + 0.22, cz), mats["camera_white"], col=col)
    add_cyl("AxisQ6075_Shroud", 0.115, 0.12, g2b(cx, cy, cz), mats["camera_white"], col=col)
    add_sphere("AxisQ6075_Dome", 0.105, g2b(cx, cy - 0.05, cz), mats["smoked_glass"], half=True, col=col)
    add_cyl("AxisQ6075_LensBarrel", 0.032, 0.06, g2b(cx, cy - 0.07, cz - 0.02), mats["rack_black"], rot=(math.radians(65), 0, 0), col=col)

    fx, fy, fz = 0.0, 2.95, 4.3
    add_cyl("AxisM3065_Base", 0.055, 0.032, g2b(fx, fy + 0.02, fz), mats["camera_white"], col=col)
    add_sphere("AxisM3065_Dome", 0.048, g2b(fx, fy, fz), mats["smoked_glass"], half=True, col=col)

def build_researcher_glb():
    reset_scene()
    coat = make_tex_mat("LabCoat", base_color=(0.86, 0.88, 0.90), roughness=0.72)
    pants = make_tex_mat("SlacksCharcoal", base_color=(0.12, 0.13, 0.16), roughness=0.80)
    skin = make_tex_mat("SkinTone", base_color=(0.76, 0.58, 0.48), roughness=0.58)
    hair = make_tex_mat("HairDark", base_color=(0.10, 0.08, 0.07), roughness=0.65)
    glasses = make_tex_mat("GlassesFrame", base_color=(0.05, 0.06, 0.08), metallic=0.4, roughness=0.3)

    add_sphere("Pelvis", 0.14, g2b(0, 0.88, 0), pants, scale=(1.15, 0.85, 0.85))
    add_cyl("ThighL", 0.072, 0.40, g2b(-0.10, 0.66, 0), pants)
    add_cyl("ThighR", 0.072, 0.40, g2b(0.10, 0.66, 0), pants)
    add_cyl("ShinL", 0.056, 0.40, g2b(-0.10, 0.26, 0), pants)
    add_cyl("ShinR", 0.056, 0.40, g2b(0.10, 0.26, 0), pants)
    add_box("ShoeL", g2b_size(0.10, 0.07, 0.22), g2b(-0.10, 0.035, -0.04), glasses, bevel=0.015)
    add_box("ShoeR", g2b_size(0.10, 0.07, 0.22), g2b(0.10, 0.035, -0.04), glasses, bevel=0.015)

    add_cyl("TorsoCoat", 0.165, 0.46, g2b(0, 1.18, 0), coat)
    add_sphere("Shoulders", 0.175, g2b(0, 1.38, 0), coat, scale=(1.25, 0.55, 0.72))
    add_cyl("Neck", 0.052, 0.10, g2b(0, 1.48, 0), skin)

    head_parent = bpy.data.objects.new("HeadGroup", None)
    head_parent.location = g2b(0, 1.60, 0)
    bpy.context.scene.collection.objects.link(head_parent)
    h = add_sphere("Head", 0.105, (0, 0, 0), skin, scale=(0.88, 0.96, 1.08))
    h.parent = head_parent
    hr = add_sphere("HairCap", 0.109, g2b(0, 0.03, 0.015), hair, scale=(0.90, 0.96, 0.95))
    hr.parent = head_parent
    gl = add_box("Glasses", g2b_size(0.14, 0.028, 0.04), g2b(0, 0.01, -0.095), glasses, bevel=0.004)
    gl.parent = head_parent

    for side, sx in [("LeftArm", -0.21), ("RightArm", 0.21)]:
        arm_root = bpy.data.objects.new(side, None)
        arm_root.location = g2b(sx, 1.38, 0)
        bpy.context.scene.collection.objects.link(arm_root)
        ua = add_cyl(f"{side}_Upper", 0.048, 0.26, g2b(0, -0.12, -0.05), coat, rot=(math.radians(-28), 0, 0))
        ua.parent = arm_root
        fa = add_cyl(f"{side}_Forearm", 0.040, 0.25, g2b(0, -0.22, -0.19), coat, rot=(math.radians(-78), 0, 0))
        fa.parent = arm_root
        hd = add_sphere(f"{side}_Hand", 0.038, g2b(0, -0.24, -0.32), skin, scale=(0.85, 1.15, 0.55))
        hd.parent = arm_root

    bpy.ops.export_scene.gltf(filepath=NPC_OUT_PATH, export_format='GLB', export_materials='EXPORT', export_yup=True)
    print(f"Exported researcher model to {NPC_OUT_PATH}")

def main():
    reset_scene()
    mats = {
        "floor_tile":     make_tex_mat("FloorTileHPL", albedo_file="floor_hpl_albedo.png", roughness_file="floor_hpl_roughness.png", metallic=0.08),
        "floor_perf":     make_tex_mat("FloorTilePerf", albedo_file="floor_hpl_albedo.png", roughness_file="floor_hpl_roughness.png", base_color=(0.14,0.16,0.19), metallic=0.35),
        "floor_seam":     make_tex_mat("FloorSeam", base_color=(0.05, 0.06, 0.07), metallic=0.40, roughness=0.60),
        "wall_drywall":   make_tex_mat("WallDrywall", albedo_file="wall_plaster_albedo.png", metallic=0.0, roughness=0.84),
        "brushed_alu":    make_tex_mat("BrushedAlu", base_color=(0.62, 0.65, 0.68), metallic=0.85, roughness=0.32),
        "galv_steel":     make_tex_mat("GalvSteel", base_color=(0.45, 0.48, 0.52), metallic=0.88, roughness=0.36),
        "acoustic":       make_tex_mat("AcousticPanel", base_color=(0.16, 0.19, 0.23), metallic=0.0, roughness=0.90),
        "ceiling_tile":   make_tex_mat("CeilingTile", base_color=(0.76, 0.78, 0.80), metallic=0.0, roughness=0.85),
        "led_troffer":    make_tex_mat("LedTroffer4000K", base_color=(0.95, 0.98, 1.0), emission=(0.95, 0.98, 1.0), emission_strength=3.2),
        "rack_black":     make_tex_mat("RackSteelBlack", base_color=(0.05, 0.055, 0.065), metallic=0.65, roughness=0.45),
        "rack_door_trim": make_tex_mat("RackDoorTrim", base_color=(0.08, 0.09, 0.11), metallic=0.72, roughness=0.38),
        "server_2u":      make_tex_mat("ServerFront2U", albedo_file="server_front_2u_albedo.png", emissive_file="server_front_2u_emissive.png", metallic=0.55, roughness=0.38, emission_strength=2.2),
        "chassis_dark":   make_tex_mat("ChassisDark", base_color=(0.10, 0.11, 0.13), metallic=0.62, roughness=0.40),
        "chassis_alu":    make_tex_mat("ChassisAlu", base_color=(0.50, 0.53, 0.57), metallic=0.82, roughness=0.34),
        "desk_walnut":    make_tex_mat("DeskWalnut", albedo_file="walnut_desk_albedo.png", roughness_file="walnut_desk_roughness.png", metallic=0.0),
        "bench_top":      make_tex_mat("BenchTopMaple", base_color=(0.42, 0.33, 0.22), metallic=0.0, roughness=0.55),
        "chair_mesh":     make_tex_mat("ChairMesh", base_color=(0.08, 0.09, 0.11), metallic=0.0, roughness=0.85),
        "terminal_screen":make_tex_mat("MonitorScreen", albedo_file="terminal_screen_albedo.png", emissive_file="terminal_screen_albedo.png", roughness=0.14, emission_strength=1.15),
        "postit_desk":    make_tex_mat("PostitDesk", albedo_file="postit_desk_albedo.png", roughness=0.82),
        "postit_rack":    make_tex_mat("PostitRack", albedo_file="postit_rack_albedo.png", roughness=0.82),
        "postit_fab":     make_tex_mat("PostitFab", albedo_file="postit_fab_albedo.png", roughness=0.82),
        "postit_kiosk":   make_tex_mat("PostitKiosk", albedo_file="postit_kiosk_albedo.png", roughness=0.82),
        "pei_gold":       make_tex_mat("PeiGoldPlate", base_color=(0.65, 0.45, 0.12), metallic=0.70, roughness=0.38),
        "smoked_glass":   make_tex_mat("SmokedGlass", base_color=(0.08, 0.11, 0.14), metallic=0.05, roughness=0.08, alpha=0.32),
        "ceramic_white":  make_tex_mat("CeramicWhite", base_color=(0.86, 0.88, 0.90), metallic=0.0, roughness=0.22),
        "camera_white":   make_tex_mat("CameraWhite", base_color=(0.88, 0.89, 0.91), metallic=0.15, roughness=0.28),
        "cat6_blue":      make_tex_mat("Cat6Blue", base_color=(0.10, 0.38, 0.82), metallic=0.0, roughness=0.42),
        "fiber_yellow":   make_tex_mat("FiberYellow", base_color=(0.92, 0.76, 0.10), metallic=0.0, roughness=0.38),
        "led_cyan":       make_tex_mat("LedCyan", base_color=(0.15, 0.90, 0.95), emission=(0.15, 0.90, 0.95), emission_strength=2.6),
        "led_emerald":    make_tex_mat("LedEmerald", base_color=(0.15, 0.95, 0.58), emission=(0.15, 0.95, 0.58), emission_strength=2.6),
        "led_warm":       make_tex_mat("LedWarm", base_color=(1.0, 0.78, 0.42), emission=(1.0, 0.78, 0.42), emission_strength=2.8),
        "led_red":        make_tex_mat("LedRed", base_color=(0.95, 0.18, 0.15), emission=(0.95, 0.18, 0.15), emission_strength=2.4),
    }
    build_architecture(mats)
    build_server_racks(mats)
    build_workstation(mats)
    build_printer_station(mats)
    build_corridor_kiosk(mats)
    build_camera_fixtures(mats)

    os.makedirs(os.path.dirname(OUT_PATH), exist_ok=True)
    bpy.ops.export_scene.gltf(filepath=OUT_PATH, export_format='GLB', export_materials='EXPORT', export_yup=True)
    print(f"Exported textured 3D lab room to {OUT_PATH}")

    build_researcher_glb()

if __name__ == "__main__":
    main()
