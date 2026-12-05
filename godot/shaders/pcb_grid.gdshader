shader_type spatial;
render_mode blend_mix, unshaded;

uniform vec3 base_color : source_color = vec3(0.010, 0.016, 0.022);
uniform vec3 grid_color : source_color = vec3(0.06, 0.72, 0.44);
uniform vec3 subgrid_color : source_color = vec3(0.04, 0.42, 0.30);
uniform vec3 accent_color : source_color = vec3(0.18, 1.0, 0.78);
uniform vec3 horizon_color : source_color = vec3(0.10, 0.88, 0.95);
uniform float plane_size = 70.0;
uniform float fade_radius = 32.0;
uniform float pulse_speed = 0.75;

float grid_line(vec2 coord, float spacing, float width) {
	vec2 scaled = coord / spacing;
	vec2 grid = abs(fract(scaled - 0.5) - 0.5) / max(fwidth(scaled), vec2(0.0001));
	float line = min(grid.x, grid.y);
	return 1.0 - smoothstep(0.0, width, line);
}

void fragment() {
	vec2 world_xz = (UV - 0.5) * plane_size;
	float dist = length(world_xz);

	// Distance fade from enclave origin
	float dist_fade = 1.0 - smoothstep(fade_radius * 0.35, fade_radius, dist);

	// Dual-scale PCB grid: major 1m bus traces + fine 0.25m sub-traces
	float major_grid = grid_line(world_xz, 1.0, 1.45);
	float minor_grid = grid_line(world_xz, 0.25, 1.0);

	// Glowing solder-pad intersections on 1m bus junctions
	vec2 major_cell = fract(world_xz + 0.5) - 0.5;
	float pad_dist = length(major_cell);
	float solder_pad = 1.0 - smoothstep(0.042, 0.092, pad_dist);
	float solder_core = 1.0 - smoothstep(0.014, 0.038, pad_dist);

	// Smooth sweeping cyber-horizon pulse + radial enclave wave
	float horizon_coord = world_xz.y * 0.85 + world_xz.x * 0.25;
	float sweep_phase = fract(TIME * 0.11 - horizon_coord * 0.025);
	float horizon_sweep = exp(-pow((sweep_phase - 0.5) * 7.0, 2.0));

	float radial_wave = 0.5 + 0.5 * sin(dist * 0.65 - TIME * pulse_speed * 2.2);
	float pulse_ring = pow(radial_wave, 5.0);
	float combined_pulse = max(horizon_sweep, pulse_ring * 0.85);

	vec3 col = base_color;
	col += subgrid_color * minor_grid * (0.14 + 0.18 * horizon_sweep) * dist_fade;
	col += grid_color * major_grid * (0.36 + 0.52 * combined_pulse) * dist_fade;
	col += accent_color * (solder_pad * 0.48 + solder_core * 1.15) * (0.65 + 0.90 * combined_pulse) * dist_fade;
	col += horizon_color * horizon_sweep * (0.045 + major_grid * 0.42 + minor_grid * 0.10) * dist_fade;

	ALBEDO = col;
	ALPHA = 1.0;
}
