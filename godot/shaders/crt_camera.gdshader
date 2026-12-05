shader_type canvas_item;

uniform float noise_amount : hint_range(0.0, 1.0) = 0.08;
uniform float encrypted : hint_range(0.0, 1.0) = 1.0;

float hash12(vec2 p) {
	vec3 p3 = fract(vec3(p.xyx) * 0.1031);
	p3 += dot(p3, p3.yzx + 33.33);
	return fract((p3.x + p3.y) * p3.z);
}

void fragment() {
	vec3 col = texture(TEXTURE, UV).rgb;

	// Negligible CMOS sensor grain when live so text & hardware stay crisp
	float sensor_grain = hash12(UV * 720.0 + vec2(TIME * 23.0, TIME * 19.0)) - 0.5;
	col += sensor_grain * (0.004 + 0.008 * noise_amount) * (1.0 - encrypted);

	// Very subtle edge vignette
	vec2 centered = UV - vec2(0.5);
	float vignette = 1.0 - smoothstep(0.42, 0.85, length(centered));
	col *= mix(0.94, 1.0, vignette);

	// Encrypted cipher static overlay
	float static_noise = hash12(UV * 360.0 + vec2(TIME * 31.0, TIME * 17.0));
	float enc_mix = encrypted * clamp(0.65 + noise_amount * 0.35, 0.0, 0.98);
	col = mix(col, vec3(0.06, 0.28, 0.19) * static_noise, enc_mix);

	COLOR = vec4(col, 1.0);
}
