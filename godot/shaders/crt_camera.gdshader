shader_type canvas_item;

uniform float noise_amount : hint_range(0.0, 1.0) = 0.25;
uniform float encrypted : hint_range(0.0, 1.0) = 1.0;

float hash12(vec2 p) {
	vec3 p3 = fract(vec3(p.xyx) * 0.1031);
	p3 += dot(p3, p3.yzx + 33.33);
	return fract((p3.x + p3.y) * p3.z);
}

void fragment() {
	vec4 tex = texture(TEXTURE, UV);
	float static_noise = hash12(UV * 360.0 + vec2(TIME * 31.0, TIME * 17.0));
	vec3 col = tex.rgb;
	col = mix(col, vec3(0.08, 0.32, 0.22) * static_noise, noise_amount * (0.2 + 0.8 * encrypted));
	vec2 d = UV - 0.5;
	col *= 1.0 - dot(d, d) * 0.35;
	COLOR = vec4(col, 1.0);
}
