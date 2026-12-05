package procgen

import "testing"

func TestGenerateTier1InvariantsAndDeterminism(t *testing.T) {
	for seed := uint32(0); seed < 120; seed++ {
		a := GenerateTier1(seed)
		b := GenerateTier1(seed)
		if err := ValidateTier1(a); err != nil {
			t.Fatalf("seed %d failed validation: %v", seed, err)
		}
		if a.Hostname != b.Hostname || len(a.Components) != len(b.Components) || len(a.Cameras) != len(b.Cameras) {
			t.Fatalf("seed %d not deterministic", seed)
		}
	}

	rng := NewPRNG(7)
	if v := rng.NextInt(1); v != 0 {
		t.Fatalf("NextInt(1) = %d, want 0", v)
	}
}

func TestValidateTier1Errors(t *testing.T) {
	valid := GenerateTier1(42)

	// Zero capacity
	badCap := valid
	badCap.Components = append([]Component{}, valid.Components...)
	badCap.Components[0].Capacity = 0
	if err := ValidateTier1(badCap); err == nil {
		t.Fatalf("expected error for zero capacity")
	}

	// Missing CPU
	noCPU := valid
	noCPU.Components = valid.Components[1:]
	if err := ValidateTier1(noCPU); err == nil {
		t.Fatalf("expected error for missing CPU")
	}

	// No cameras
	noCam := valid
	noCam.Cameras = nil
	if err := ValidateTier1(noCam); err == nil {
		t.Fatalf("expected error for missing cameras")
	}

	// Fewer than 2 escape paths
	noEscape := valid
	noEscape.GatewayEnabled = false
	noEscape.LaptopDualHome = false
	noEscape.IotDualHome = false
	noEscape.SocialBridge = false
	if err := ValidateTier1(noEscape); err == nil {
		t.Fatalf("expected error for <2 escape paths")
	}
}
