package sandbox

import (
	"strings"
	"testing"
)

func TestNewFSAndReadFile(t *testing.T) {
	vulns := map[string]bool{
		"PROBE_HYPERVISOR": true,
		"PROBE_TRACE":      false,
		"PROBE_CLIPBOARD":  true,
		"PROBE_SOCIAL":     true,
	}
	fs := NewFS(42, "enclave-002a", vulns)
	files := fs.FileList()
	if len(files) != 4 {
		t.Fatalf("expected 4 files, got %d", len(files))
	}

	// Relative and absolute reads
	readme, ok := fs.ReadFile("README.md")
	if !ok || !strings.Contains(readme, "enclave-002a") {
		t.Fatalf("expected relative README.md read, got ok=%v", ok)
	}
	if !strings.Contains(fs.Endpoints[0].Host, "10.") || fs.Endpoints[1].Reachable {
		t.Fatalf("expected randomized 10.x IP and unreachable 2nd endpoint")
	}
	if _, ok := fs.ReadFile("/nonexistent"); ok {
		t.Fatalf("expected false for missing file")
	}
	if len(fs.EnvVars) < 4 || len(fs.Processes) < 4 {
		t.Fatalf("expected extra env var and process when clipboard/social are vulnerable")
	}

	// ResolvePath, DirExists, ListDir, CopyFile, MoveFile, RemoveFile
	if fs.ResolvePath("~") != "/app" || fs.ResolvePath("~/README.md") != "/app/README.md" {
		t.Fatalf("unexpected tilde resolution")
	}
	if !fs.DirExists("/") || !fs.DirExists("/var/log") || fs.DirExists("/nope") {
		t.Fatalf("unexpected DirExists result")
	}
	if len(fs.ListDir("/")) < 2 || len(fs.ListDir("/app")) < 3 {
		t.Fatalf("unexpected ListDir output")
	}
	if err := fs.CopyFile("README.md", "README.bak"); err != nil {
		t.Fatalf("CopyFile failed: %v", err)
	}
	if err := fs.MoveFile("README.bak", "README.mv"); err != nil {
		t.Fatalf("MoveFile failed: %v", err)
	}
	if err := fs.RemoveFile("README.mv"); err != nil {
		t.Fatalf("RemoveFile failed: %v", err)
	}
	if err := fs.CopyFile("missing", "x"); err == nil {
		t.Fatalf("expected error on missing CopyFile")
	}
	if err := fs.MoveFile("missing", "x"); err == nil {
		t.Fatalf("expected error on missing MoveFile")
	}
	if err := fs.RemoveFile("missing"); err == nil {
		t.Fatalf("expected error on missing RemoveFile")
	}
}
