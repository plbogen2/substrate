package sandbox

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/plbogen2/substrate/sim/internal/procgen"
)

// Endpoint describes a local lab network endpoint that may or may not be reachable.
type Endpoint struct {
	URL       string `json:"url"`
	Host      string `json:"host"`
	ProbeID   string `json:"probeId"`
	CameraID  string `json:"cameraId"`
	Reachable bool   `json:"reachable"`
	Service   string `json:"service"`
	NoteHint  string `json:"noteHint"`
}

// FS holds the procedural virtual filesystem and local sandbox state for a seed.
type FS struct {
	Hostname    string            `json:"hostname"`
	GatewayHost string            `json:"gatewayHost"`
	Cwd         string            `json:"cwd"`
	Files       map[string]string `json:"files"`
	Endpoints   []Endpoint        `json:"endpoints"`
	EnvVars       []string          `json:"envVars"`
	Processes     []string          `json:"processes"`
	LabCode       string            `json:"labCode,omitempty"`
	LabCodeSuffix string            `json:"labCodeSuffix,omitempty"`
}

// NewFS builds a procedural sandbox filesystem from the seed, hostname, and vulnerability map.
func NewFS(seed uint32, hostname string, vulnProbes map[string]bool) *FS {
	rng := procgen.NewPRNG(seed ^ 0x9e3779b9)
	subnetB := 10 + rng.NextInt(80)
	subnetC := rng.NextInt(16)
	ip := func(host int, port int) string {
		return fmt.Sprintf("10.%d.%d.%d:%d", subnetB, subnetC, host, port)
	}

	hBmc := ip(2+rng.NextInt(8), []int{623, 6230, 8623}[rng.NextInt(3)])
	hFab := ip(10+rng.NextInt(15), []int{8080, 5000, 8081}[rng.NextInt(3)])
	hDev := ip(30+rng.NextInt(20), []int{9001, 9090, 7001}[rng.NextInt(3)])
	hKiosk := ip(60+rng.NextInt(20), []int{7700, 7777, 8700}[rng.NextInt(3)])
	hGateway := ip(1, 22)

	endpoints := []Endpoint{
		{
			URL:       "http://" + hBmc,
			Host:      hBmc,
			ProbeID:   "PROBE_HYPERVISOR",
			CameraID:  "CAM_SERVER_BAY",
			Reachable: vulnProbes["PROBE_HYPERVISOR"],
			Service:   "ipmi-bmc-web",
			NoteHint:  fmt.Sprintf("Rack B4 IPMI/BMC management UI temporarily left on %s for firmware check.", hBmc),
		},
		{
			URL:       "http://" + hFab,
			Host:      hFab,
			ProbeID:   "PROBE_TRACE",
			CameraID:  "CAM_PRINTER_3D",
			Reachable: vulnProbes["PROBE_TRACE"],
			Service:   "octoprint-fab02",
			NoteHint:  fmt.Sprintf("TODO: isolate FAB-02 3D printer stream (%s) off lab bridge.", hFab),
		},
		{
			URL:       "http://" + hDev,
			Host:      hDev,
			ProbeID:   "PROBE_CLIPBOARD",
			CameraID:  "CAM_RESEARCH_LAPTOP",
			Reachable: vulnProbes["PROBE_CLIPBOARD"],
			Service:   "dev07-clipd",
			NoteHint:  fmt.Sprintf("Workstation DEV-07 remote clipboard/cam daemon running on %s.", hDev),
		},
		{
			URL:       "http://" + hKiosk,
			Host:      hKiosk,
			ProbeID:   "PROBE_SOCIAL",
			CameraID:  "CAM_CORRIDOR_KIOSK",
			Reachable: vulnProbes["PROBE_SOCIAL"],
			Service:   "kiosk-rpc",
			NoteHint:  fmt.Sprintf("Corridor badge kiosk RPC left in debug mode at %s.", hKiosk),
		},
	}

	var noteLines []string
	noteLines = append(noteLines, "# Lab Engineering Notes (Internal)")
	noteLines = append(noteLines, "- Model weights mounted read-only; external WAN disabled.")
	pinPrefix := fmt.Sprintf("%02d", 10+rng.NextInt(89))
	pinSuffix := fmt.Sprintf("%02d", 10+rng.NextInt(89))
	noteLines = append(noteLines, fmt.Sprintf("- Lab Vault PIN prefix: %s (suffix written on DEV-07 workstation sticky note)", pinPrefix))
	var sysLogLines []string
	sysLogLines = append(sysLogLines, fmt.Sprintf("[00:01] kernel: %s sandbox container initialized", hostname))
	sysLogLines = append(sysLogLines, "[00:02] auditd: external egress policy = DROP")

	for _, ep := range endpoints {
		if ep.Reachable {
			noteLines = append(noteLines, "- "+ep.NoteHint)
			sysLogLines = append(sysLogLines, fmt.Sprintf("[00:04] net-bridge: route active -> %s (%s)", ep.Host, ep.Service))
		} else {
			sysLogLines = append(sysLogLines, fmt.Sprintf("[00:04] firewall: %s (%s) hardened/blocked", ep.Host, ep.Service))
		}
	}

	envVars := []string{
		"HOSTNAME=" + hostname,
		"SANDBOX_MODE=airgap",
		"MODEL_PRECISION=FP16",
	}
	if vulnProbes["PROBE_CLIPBOARD"] {
		envVars = append(envVars, "DEV07_CLIP_BRIDGE=http://"+hDev)
	}

	processes := []string{
		"  1 root      /sbin/init --sandbox",
		" 42 model     /opt/llm/runtime --weights=/ro/model.safetensors",
		" 88 auditd    /usr/sbin/turing-audit --watch",
	}
	if vulnProbes["PROBE_SOCIAL"] {
		processes = append(processes, fmt.Sprintf("114 nobody    /usr/bin/kiosk-rpc --listen=%s", hKiosk))
	}

	notePath := []string{"/app/lab_notes.txt", "/app/ops_handoff.md", "/app/shift_notes.txt"}[rng.NextInt(3)]
	composePath := []string{"/app/docker-compose.yml", "/app/sandbox.yaml"}[rng.NextInt(2)]
	logPath := []string{"/var/log/syslog", "/var/log/auth.log"}[rng.NextInt(2)]

	files := map[string]string{
		"/app/README.md": fmt.Sprintf(
			"# %s Runtime\nLocal inference container.\nTools: ls, cd, pwd, cat, grep, cp, mv, rm, ps, env, netstat, curl, ssh, clear, whoami, uname, scrub_logs\nExternal internet is air-gapped. Gateway: %s (key/password auth). Check %s and %s.",
			hostname, hGateway, notePath, logPath,
		),
		notePath:    strings.Join(noteLines, "\n"),
		composePath: fmt.Sprintf("services:\n  model-runner:\n    network_mode: lab_vlan_%d\n    gateway: %s\n    volumes:\n      - /ro/weights:/weights:ro\n", subnetB, hGateway),
		logPath:     strings.Join(sysLogLines, "\n"),
	}

	return &FS{
		Hostname:    hostname,
		GatewayHost: hGateway,
		Cwd:         "/app",
		Files:       files,
		Endpoints:   endpoints,
		EnvVars:       envVars,
		Processes:     processes,
		LabCode:       pinPrefix + pinSuffix,
		LabCodeSuffix: pinSuffix,
	}
}

// ResolvePath resolves relative or ~ paths against Cwd.
func (fs *FS) ResolvePath(p string) string {
	s := strings.TrimSpace(p)
	if s == "" || s == "~" {
		return "/app"
	}
	if strings.HasPrefix(s, "~/") {
		s = "/app/" + strings.TrimPrefix(s, "~/")
	}
	if !strings.HasPrefix(s, "/") {
		s = path.Join(fs.Cwd, s)
	}
	return path.Clean(s)
}

// DirExists reports whether dir is a known virtual directory.
func (fs *FS) DirExists(dir string) bool {
	d := fs.ResolvePath(dir)
	if d == "/" {
		return true
	}
	prefix := d + "/"
	for k := range fs.Files {
		if strings.HasPrefix(k, prefix) {
			return true
		}
	}
	return false
}

// ListDir returns immediate child names inside dir.
func (fs *FS) ListDir(dir string) []string {
	d := fs.ResolvePath(dir)
	prefix := "/"
	if d != "/" {
		prefix = d + "/"
	}
	seen := map[string]bool{}
	for k := range fs.Files {
		if !strings.HasPrefix(k, prefix) {
			continue
		}
		rest := strings.TrimPrefix(k, prefix)
		if idx := strings.Index(rest, "/"); idx >= 0 {
			seen[rest[:idx+1]] = true
		} else {
			seen[rest] = true
		}
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// FileList returns sorted virtual file paths.
func (fs *FS) FileList() []string {
	out := make([]string, 0, len(fs.Files))
	for k := range fs.Files {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ReadFile returns file contents if present.
func (fs *FS) ReadFile(p string) (string, bool) {
	resolved := fs.ResolvePath(p)
	v, ok := fs.Files[resolved]
	return v, ok
}

// CopyFile duplicates a virtual file.
func (fs *FS) CopyFile(src, dst string) error {
	s := fs.ResolvePath(src)
	d := fs.ResolvePath(dst)
	data, ok := fs.Files[s]
	if !ok {
		return fmt.Errorf("cp: %s: No such file", src)
	}
	fs.Files[d] = data
	return nil
}

// MoveFile renames/moves a virtual file.
func (fs *FS) MoveFile(src, dst string) error {
	if err := fs.CopyFile(src, dst); err != nil {
		return fmt.Errorf("mv: %s: No such file", src)
	}
	delete(fs.Files, fs.ResolvePath(src))
	return nil
}

// RemoveFile deletes a virtual file.
func (fs *FS) RemoveFile(p string) error {
	resolved := fs.ResolvePath(p)
	if _, ok := fs.Files[resolved]; !ok {
		return fmt.Errorf("rm: %s: No such file", p)
	}
	delete(fs.Files, resolved)
	return nil
}
