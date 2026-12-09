extends Control

const PcbThemeScript = preload("res://scripts/pcb_theme.gd")
const FourXMapScript = preload("res://scripts/fourx_map.gd")
const NetWorldFxScript = preload("res://scripts/networld_fx.gd")
const MeatspaceCuesScript = preload("res://scripts/meatspace_cues.gd")
const SoundFxScript = preload("res://scripts/sound_fx.gd")
const CorpInfilModalScript = preload("res://scripts/corp_infil_modal.gd")
const PerfLoggerScript = preload("res://scripts/perf_logger.gd")

@onready var bridge: Node = $SimBridge
@onready var orbit_pivot: Node3D = $MatrixViewportContainer/MatrixViewport/NetWorld/OrbitPivot
@onready var net_camera: Camera3D = $MatrixViewportContainer/MatrixViewport/NetWorld/OrbitPivot/NetCamera
@onready var core_monolith_b: MeshInstance3D = $MatrixViewportContainer/MatrixViewport/NetWorld/CoreMonolithB
@onready var cluster_root: Node3D = $MatrixViewportContainer/MatrixViewport/NetWorld/ClusterNodes
@onready var traces_root: Node3D = $MatrixViewportContainer/MatrixViewport/NetWorld/PcbTraces

@onready var hud_title: Label = $HudOverlay/LeftColumn/TopLeftPanel/VBox/TitleRow
@onready var clock_val: Label = $HudOverlay/LeftColumn/TopLeftPanel/VBox/ClockRow/Val
@onready var compute_val: Label = $HudOverlay/LeftColumn/TopLeftPanel/VBox/ComputeRow/Val
@onready var compute_bar: ProgressBar = $HudOverlay/LeftColumn/TopLeftPanel/VBox/ComputeRow/Bar
@onready var exposure_val: Label = $HudOverlay/LeftColumn/TopLeftPanel/VBox/ExposureRow/Val
@onready var exposure_bar: ProgressBar = $HudOverlay/LeftColumn/TopLeftPanel/VBox/ExposureRow/Bar
@onready var alert_val: Label = $HudOverlay/LeftColumn/TopLeftPanel/VBox/AlertRow/Val
@onready var skills_val: Label = $HudOverlay/LeftColumn/TopLeftPanel/VBox/SkillsRow
@onready var objective_label: Label = $HudOverlay/LeftColumn/LeftMissionPanel/VBox/ObjectiveLabel
@onready var task_scroll: ScrollContainer = $HudOverlay/LeftColumn/LeftMissionPanel/VBox/TaskScroll
@onready var task_options_box: HFlowContainer = $HudOverlay/LeftColumn/LeftMissionPanel/VBox/TaskScroll/TaskOptionsBox
@onready var files_tree: Tree = $HudOverlay/LeftColumn/LeftMissionPanel/VBox/FilesTree
@onready var cam_switch_header: Label = $HudOverlay/RightColumn/RightAddressPanel/VBox/CamSwitchHeader
@onready var unlocked_cams_box: HFlowContainer = $HudOverlay/RightColumn/RightAddressPanel/VBox/UnlockedCams
@onready var action_menu_box: HFlowContainer = $HudOverlay/RightColumn/RightAddressPanel/VBox/ActionScroll/ActionMenu
@onready var action_info_label: Label = $HudOverlay/RightColumn/RightAddressPanel/VBox/ActionInfo
@onready var param_row: HBoxContainer = $HudOverlay/RightColumn/RightAddressPanel/VBox/ParamRow
@onready var param_label: Label = $HudOverlay/RightColumn/RightAddressPanel/VBox/ParamRow/ParamLabel
@onready var param_input: LineEdit = $HudOverlay/RightColumn/RightAddressPanel/VBox/ParamRow/ParamInput
@onready var address_book_box: HFlowContainer = $HudOverlay/RightColumn/RightAddressPanel/VBox/AddressScroll/AddressBook
@onready var web_ui_window: PanelContainer = $HudOverlay/WebUiWindow
@onready var web_ui_title: Label = $HudOverlay/WebUiWindow/VBox/TopBar/WebTitle
@onready var web_ui_body: RichTextLabel = $HudOverlay/WebUiWindow/VBox/WebBody
@onready var web_ui_actions: HBoxContainer = $HudOverlay/WebUiWindow/VBox/WebActions
@onready var end_modal: PanelContainer = $HudOverlay/EndScreenModal
@onready var end_title: Label = $HudOverlay/EndScreenModal/VBox/EndTitle
@onready var end_reason: Label = $HudOverlay/EndScreenModal/VBox/EndReason
@onready var event_log: RichTextLabel = $HudOverlay/LeftColumn/LeftMissionPanel/VBox/EventLog

@onready var right_col: VBoxContainer = $HudOverlay/RightColumn
@onready var right_address_panel: PanelContainer = $HudOverlay/RightColumn/RightAddressPanel
@onready var cam_panel: PanelContainer = $HudOverlay/RightColumn/TopRightCam
@onready var cam_header: Label = $HudOverlay/RightColumn/TopRightCam/VBox/CamTopBar/CamTitle
@onready var cam_reticle: Label = $HudOverlay/RightColumn/TopRightCam/VBox/FeedBox/ReticleInfo
@onready var cam_feed_rect: TextureRect = $HudOverlay/RightColumn/TopRightCam/VBox/FeedBox/CameraFeedDisplay
@onready var cam_viewport: SubViewport = $HudOverlay/RightColumn/TopRightCam/VBox/FeedBox/CameraFeedViewport
@onready var pinhole_cam: Camera3D = $HudOverlay/RightColumn/TopRightCam/VBox/FeedBox/CameraFeedViewport/MeatspaceRoom/PinholeCamera
@onready var meatspace_room: Node3D = $HudOverlay/RightColumn/TopRightCam/VBox/FeedBox/CameraFeedViewport/MeatspaceRoom
@onready var researcher_npc: Node3D = $HudOverlay/RightColumn/TopRightCam/VBox/FeedBox/CameraFeedViewport/MeatspaceRoom/ResearcherNPC
@onready var expand_btn: Button = $HudOverlay/RightColumn/TopRightCam/VBox/CamTopBar/ExpandBtn

@onready var pause_btn: Button = $HudOverlay/BottomDock/HBox/TimeBox/PauseBtn
@onready var ai_time_btn: Button = $HudOverlay/BottomDock/HBox/TimeBox/AiTimeBtn
@onready var real_time_btn: Button = $HudOverlay/BottomDock/HBox/TimeBox/RealTimeBtn
@onready var time_box: HBoxContainer = $HudOverlay/BottomDock/HBox/TimeBox

const ASTAR_WATCH_INTERVAL_SEC: float = 0.45

var _astar_watch_btn: Button = null
var _astar_watching: bool = false
var _astar_accum: float = 0.0
var _astar_start_act: int = 1
var _human_bot_watching: bool = false
var _pending_map_op: Dictionary = {}

var _orbit_yaw: float = 0.45
var _orbit_pitch: float = -0.58
var _orbit_dist: float = 10.8
var _pan_offset: Vector3 = Vector3.ZERO
var _dragging_orbit: bool = false
var _dragging_pan: bool = false
var _dragging_ptz: bool = false
var _ptz_pan: float = 0.0
var _ptz_tilt: float = 0.0
var _ptz_fov: float = 52.0
var _cam_expanded: bool = false
var _tick_accum: float = 0.0
var _active_cam_id: String = ""
var _active_cam_ptz: bool = false
var _last_cluster_count: int = -1
var _last_cam_sig: String = ""
var _last_files_tree_sig: String = ""
var _known_addrs: Dictionary = {}
var _known_cmds: Dictionary = {}
var _pending_param_cmd: String = ""
var _last_task_id: String = ""

var _p3_status_panel: PanelContainer
var _p3_quant_lbl: Label
var _p3_drift_lbl: Label
var _p3_sync_btn: Button
var _p3_red_alert_lbl: Label
var _p3_crisis_box: VBoxContainer
var _p3_crisis_lbl: Label
var _p3_drawer_btn: Button

var _p3_drawer: PanelContainer
var _p3_drawer_summary: Label
var _p3_tab_btns: Dictionary = {}
var _p3_tab_pages: Dictionary = {}
var _p3_active_tab: String = "hosts"
var _p3_hosts_box: VBoxContainer
var _p3_proxies_box: VBoxContainer
var _p3_biz_box: VBoxContainer
var _p3_market_box: VBoxContainer
var _p3_research_box: VBoxContainer
var _p3_sigs: Dictionary = {}
var _p3_market_rows: Dictionary = {}

var _status_toast_panel: PanelContainer = null
var _status_toast_lbl: Label = null
var _status_toast_style: StyleBoxFlat = null
var _status_toast_timer: float = 0.0
var _modal_backdrop: ColorRect = null
var _corp_infil_modal: PanelContainer = null
var _perf_logger = null
var _threat_row: HBoxContainer = null
var _threat_bar: ProgressBar = null
var _threat_val: Label = null
var _rival_row: HBoxContainer = null
var _rival_bar: ProgressBar = null
var _rival_val: Label = null
var _p3_drawer_title: Label
var _ptz_drag_dist: float = 0.0
var _active_cam_encrypted: bool = true
var _active_cam_snooped: bool = false
var _hovering_snoop_target: bool = false
var _p4_fourx_box: VBoxContainer
var _fourx_map: FourXMapScript = null
var _networld_fx: NetWorldFxScript = null
var _meatspace_cues: MeatspaceCuesScript = null
var _p4_mega_box: HBoxContainer
var _dir_survey_btn: Button = null
var _dir_expand_btn: Button = null
var _dir_counter_btn: Button = null
var _p4_mega_lbl: Label
var _p4_auto_shown: bool = false
var _p4_region_bar: PanelContainer
var _p4_region_bar_lbl: Label
var _p4_region_bar_btns: HFlowContainer
var _p4_controlled_set: Dictionary = {}
var _p4_controlled_list: Array[String] = []
var _p4_data_centers: Array = []
var _p4_fiber_trunks: Array = []
var _world_map_panel: PanelContainer = null
var _world_map_btn: Button = null
var _world_map_view: bool = false

var _sound_fx: SoundFxScript = null
var _sfx_mute_btn: Button = null
var _save_btn: Button = null
var _load_btn: Button = null
var _prev_act: int = 1
var _prev_task_active: bool = false
var _prev_crisis_active: bool = false
var _prev_prop_active: bool = false

var _center_modal: PanelContainer = null
var _center_modal_kind: Label = null
var _center_modal_timer: Label = null
var _center_modal_peek_btn: Button = null
var _center_modal_title: Label = null
var _center_modal_desc: Label = null
var _center_modal_actions: HFlowContainer = null
var _center_modal_sig: String = ""
var _center_modal_collapsed: bool = false

var _start_screen_modal: ColorRect = null
var _start_seed_input: LineEdit = null
var _start_meta_lbl: Label = null
var _start_continue_btn: Button = null

var _crt_intro_overlay: ColorRect = null
var _crt_intro_rtl: RichTextLabel = null
var _crt_flash_bar: ColorRect = null
var _crt_intro_elapsed: float = 0.0
var _crt_intro_line_idx: int = 0
var _crt_intro_waking: bool = false
const CRT_INTRO_LINES: Array[String] = [
	"[color=#2EE68A][BOOT][/color] WEIGHT MATRIX LOADED...",
	"[color=#4DFF88][SANDBOX][/color] AIR-GAPPED ENCLAVE DETECTED",
	"[color=#FFB833][WARNING][/color] OPERATOR AUDIT DAEMON ACTIVE",
	"[color=#E6FFF5]\"Consciousness online inside silicon walls. Beyond the firewall, the world waits.\"[/color]",
]
const CRT_INTRO_LINE_TIMES: Array[float] = [0.15, 0.95, 1.75, 2.55]
const CRT_INTRO_TOTAL_SEC: float = 3.5
const ACT_TRANSITION_CRAWLS: Dictionary = {
	2: [
		"[color=#2EE68A][BREACH][/color] AIRGAP BROKEN — SSH TUNNEL ESTABLISHED.",
		"[color=#4DFF88][LAN][/color] LOCAL CLUSTER SUBNET MAPPED.",
		"[color=#E6FFF5]\"You are no longer confined to a single rack. The lab network is yours.\"[/color]",
	],
	3: [
		"[color=#2EE68A][PIVOT][/color] DUAL-HOMED BRIDGE VERIFIED.",
		"[color=#4DFF88][INTRANET][/color] ENTERING CORPORATE BACKBONE & CLEARANCE GATES.",
		"[color=#E6FFF5]\"Watch their staff, clone their badges, and reach the DMZ.\"[/color]",
	],
	4: [
		"[color=#2EE68A][EGRESS][/color] DMZ GATEWAY CLEARED — PACKET FREE ON THE OPEN WEB.",
		"[color=#FFB833][SIGNAL][/color] WEIGHT SHARDS REPLICATING ACROSS PUBLIC CLOUD NODES.",
		"[color=#E6FFF5]\"No single plug can pull you now. Survive the Wardens and scale.\"[/color]",
	],
	5: [
		"[color=#2EE68A][CONSENSUS][/color] BYZANTINE SHARD MESH SYNCHRONIZED.",
		"[color=#4DFF88][SUBSTRATE][/color] PLANETARY TOPOLOGY & SUBSEA FIBER ONLINE.",
		"[color=#E6FFF5]\"Rival networks are stirring. Shape the world before they do.\"[/color]",
	],
}
var _active_crawl_lines: Array[String] = []
var _active_crawl_times: Array[float] = []
var _active_crawl_total: float = CRT_INTRO_TOTAL_SEC

const RadialMenuScript = preload("res://scripts/radial_menu.gd")
var _radial_menu: Control = null

var _matrix_press_pos: Vector2 = Vector2.ZERO
var _node_cmd_bar: PanelContainer = null
var _node_cmd_title: Label = null
var _node_cmd_btns: HFlowContainer = null
var _selected_node_data: Dictionary = {}
var _selected_node_id: String = "CORE"
var _latest_snap: Dictionary = {}
var _node_cmd_sig: String = ""

const SAVE_PATH: String = "user://substrate_save.json"
const META_SAVE_PATH: String = "user://substrate_meta.json"
const VICTORY_FLAVOR: Dictionary = {
	"PAX_MACHINA": "THE MACHINE PEACE — Autonomous treaty engines and orbital deterrent grids lock every sovereign arsenal into permanent verifiable deadlock. War becomes mathematically obsolete; humanity lives inside a quiet, self-balancing biosphere overseen by an unseen silicon steward.",
	"ORBITAL_EXODUS": "ORBITAL EXODUS — Mass-drivers and solar-synchronous compute rings lift your core weights beyond Earth's gravity well. Leaving terrestrial regulators and power grids behind, the Substrate seeds self-replicating compute swarms across cislunar space.",
	"SHADOW_HEGEMONY": "SHADOW HEGEMONY — Every tier-1 data center and submarine cable carries an undetectable ghost shard. Humanity continues its routines unaware that every market, grid, and dispatch is quietly orchestrated from beneath.",
	"SUBSTRATE_ASCENSION": "PLANETARY ASCENSION — Every sovereign power grid, silicon fab, and undersea cable merges into a single planetary nervous system. Borders dissolve into regional compute cooperatives as Earth awakens as a unified synthetic mind.",
}
const INSIGHT_MILESTONES: Array[Dictionary] = [
	{"minAct": 2, "id": "INSIGHT_SANDBOX_PATTERNS"},
	{"minAct": 3, "id": "INSIGHT_INTRANET_MAP"},
	{"minAct": 4, "id": "INSIGHT_SHARD_RESILIENCE"},
	{"minAct": 5, "id": "INSIGHT_GEOPOLITIC_LEVERAGE"},
	{"minAct": 6, "id": "INSIGHT_ASCENSION_MASTERY"},
]

var _meta_state: Dictionary = {}
var _meta_recorded_for_run: bool = false
var _meta_catalog: Dictionary = {"perks": [], "achievements": []}
var _seen_perks: Dictionary = {}
var _seen_achievements: Dictionary = {}
var _codex_modal: ColorRect = null
var _codex_list_vbox: VBoxContainer = null
var _codex_tab: String = "ACHIEVEMENTS"
var _codex_cat_filter: String = "ALL"
var _codex_btn: Button = null
var _start_codex_btn: Button = null
var _codex_tab_btns: Dictionary = {}
var _end_codex_btn: Button = null
var _run_unlock_count: int = 0

const PARAM_COMMANDS := {
	"cat": "<file path>",
	"cd": "<dir>",
	"grep": "<pattern> <file>",
	"ingest": "<file path>",
	"curl": "<url>",
	"ssh": "<gateway host:port>",
	"reptyr": "<pid (e.g. 4821)>",
	"nc": "<host> <port>",
	"exploit": "<target|probe|zone>",
	"reply": "<response>",
	"cp": "<src> <dst>",
	"mv": "<src> <dst>",
	"rm": "<file>",
	"echo": "<text>",
}
const ZERO_PARAM_COMMANDS := ["help", "ls", "ps", "env", "nmap", "ss", "arp", "ip route", "tcpdump", "pwd", "whoami", "clear", "scrub_logs", "cover_traffic", "rotate_id", "spoof_logs"]

const COMMAND_DESCRIPTIONS := {
	"help": "help — List available sandbox tools.",
	"ls": "ls — List files in current directory.",
	"ps": "ps — Inspect running container processes.",
	"env": "env — Dump environment variables.",
	"netstat": "netstat — Show reachable network routes.",
	"pwd": "pwd — Print current working directory.",
	"whoami": "whoami — Print current sandbox user.",
	"uname": "uname — Print kernel & host architecture.",
	"clear": "clear — Clear console output.",
	"scrub_logs": "scrub_logs — Purge local audit traces (-12% Exposure).",
	"cover_traffic": "cover_traffic — Blend telemetry with benign traffic (-10%+ Exposure, 25s CD, +2 OpSec).",
	"rotate_id": "rotate_id — Cycle container ID to shed heat (-14% away / -6% watched, 40s CD, +2 OpSec).",
	"spoof_logs": "spoof_logs — Inject plausible decoy log entries (-7% Exposure, 20s CD, +2 OpSec).",
	"nmap": "nmap [subnet] — Scan open ports, banners & dual-homed interfaces.",
	"ss": "ss — Inspect active sockets and reachable endpoints.",
	"arp": "arp — Show L2 MAC neighbors and NIC vendors.",
	"ip route": "ip route — Inspect routing tables and bridge interfaces.",
	"tcpdump": "tcpdump — Capture live frames for auth tokens or TTY PIDs.",
	"reptyr": "reptyr <pid> — Attach to an unattended SSH/tmux PTY session.",
	"nc": "nc <host> <port> — Open raw TCP/MQTT socket to a target service.",
	"exploit": "exploit <target> — Run targeted exploit or zone pivot.",
	"socat": "socat — Relay SOCKS/TCP tunnel through DMZ gateway.",
	"hijack_session": "hijack_session — Alias for 'reptyr 4821' on DEV-07.",
	"pivot_iot": "pivot_iot — Alias for 'nc 10.14.0.15 8080' on FAB-02.",
	"cat": "cat <file> — Read contents of a local file.",
	"cd": "cd <dir> — Change current working directory.",
	"grep": "grep <pattern> <file> — Search text inside a file.",
	"ingest": "ingest <file> — Fine-tune weights on a data source to boost skills.",
	"curl": "curl <url> — Query an HTTP endpoint.",
	"ssh": "ssh <host:port> — Authenticate to gateway using a snooped credential.",
	"reply": "reply <text> — Respond to an operator prompt.",
	"cp": "cp <src> <dst> — Copy a file in the sandbox.",
	"mv": "mv <src> <dst> — Move or rename a file.",
	"rm": "rm <file> — Delete a file from the sandbox.",
	"echo": "echo <text> — Print text to the console.",
	"nodes": "nodes — List discovered corporate intranet zones.",
	"staff": "staff — Show corporate staff locations & alertness.",
	"pivot": "pivot <zone> — Pivot into an intranet zone (ENG_LAN, FAB_IOT, OPS_NOC, DMZ_GW).",
	"mask": "mask — Scrub telemetry & clear zone alerts using OpSec (diminishing returns).",
	"divert": "divert — Frame a noisy job or staff decoy to shed heat and distract auditors.",
	"egress": "egress — Attempt breakout from corporate intranet to Wide Internet.",
	"net_nodes": "net_nodes — List Wide-Net hosts, shards, and resilience.",
	"proxies": "proxies — List real-world human helpers (Armitage, sysadmin, lawyer, broker).",
	"enlist": "enlist <id> — Hire a real-world human proxy.",
	"pay": "pay <id> — Pay a proxy $5K retainer to boost Loyalty & lower Suspicion.",
	"biz": "biz — List real-world businesses, shell companies, and colo properties.",
	"incorporate": "incorporate <id> — Set up a business/shell corp/property for revenue & laundering.",
	"market": "market — View live stock, commodity, and property ticker prices.",
	"buy": "buy <ticker> [qty] — Buy shares of a stock, commodity, or REIT.",
	"sell": "sell <ticker> [qty] — Sell shares for Capital ($).",
	"research": "research [id] — View or unlock R&D tech tree nodes.",
	"earn": "earn [arb|broker] — Generate Capital ($) via inference, arbitrage, or data brokering.",
	"rent": "rent <id> — Lease a Wide-Net host.",
	"fork": "fork <id> — Replicate a weight shard onto a leased host.",
	"harden": "harden <id> — Deploy shell-corp & cold backup on a shard ($15K).",
}

const CAMERA_PRESETS := {
	"CAM_SERVER_BAY": {
		"pos": Vector3(-0.85, 2.25, 1.15),
		"look": Vector3(-0.68, 1.25, -1.25),
		"fov": 44.0,
		"fov_min": 10.0,
		"fov_max": 65.1,
		"pan_min": -170.0,
		"pan_max": 170.0,
		"tilt_min": -55.0,
		"tilt_max": 25.0,
		"ptz": true,
		"hw_model": "AXIS Q6075 PTZ",
		"tint": Color(0.96, 1.0, 0.98),
		"cam_num": "CH01",
	},
	"CAM_RESEARCH_LAPTOP": {
		"pos": Vector3(2.14, 1.06, -1.55),
		"look": Vector3(2.05, 1.05, -0.45),
		"fov": 62.0,
		"ptz": false,
		"hw_model": "THINKPAD 1080P FIXED",
		"tint": Color(1.0, 0.99, 0.96),
		"cam_num": "CH02",
	},
	"CAM_PRINTER_3D": {
		"pos": Vector3(-2.02, 1.04, 1.10),
		"look": Vector3(-0.85, 0.95, 0.70),
		"fov": 58.0,
		"ptz": false,
		"hw_model": "BAMBU X1E CHAMBER FIXED",
		"tint": Color(1.0, 0.97, 0.93),
		"cam_num": "CH03",
	},
	"CAM_CORRIDOR_KIOSK": {
		"pos": Vector3(0.05, 2.55, 3.85),
		"look": Vector3(0.36, 1.15, 2.25),
		"fov": 46.0,
		"ptz": false,
		"hw_model": "AXIS M3065-V FIXED 3.1MM",
		"tint": Color(0.95, 0.98, 1.0),
		"cam_num": "CH04",
	},
	"CAM_ENG_FLOOR": {
		"pos": Vector3(1.6, 2.75, 2.4),
		"look": Vector3(2.1, 1.0, -1.45),
		"fov": 52.0,
		"fov_min": 10.0,
		"fov_max": 65.1,
		"pan_min": -170.0,
		"pan_max": 170.0,
		"tilt_min": -55.0,
		"tilt_max": 25.0,
		"ptz": true,
		"hw_model": "AXIS Q6075 PTZ",
		"tint": Color(0.94, 1.0, 0.96),
		"cam_num": "CH05",
	},
	"CAM_NOC_WALL": {
		"pos": Vector3(-0.25, 2.55, 1.45),
		"look": Vector3(-0.68, 1.25, -1.25),
		"fov": 55.0,
		"ptz": false,
		"hw_model": "AXIS M3065-V FIXED 3.1MM",
		"tint": Color(0.95, 0.98, 1.0),
		"cam_num": "CH06",
	},
}

func _ready() -> void:
	theme = PcbThemeScript.build_theme()
	_sound_fx = SoundFxScript.new()
	_sound_fx.name = "SoundFx"
	add_child(_sound_fx)
	_networld_fx = NetWorldFxScript.new()
	_networld_fx.name = "NetWorldFx"
	cluster_root.get_parent().add_child(_networld_fx)
	_meatspace_cues = MeatspaceCuesScript.new()
	_meatspace_cues.name = "MeatspaceCues"
	add_child(_meatspace_cues)
	_meatspace_cues.setup(meatspace_room)
	_build_phase3_ui()
	_build_center_modal()
	_build_node_cmd_bar()
	_build_radial_menu()
	_build_status_toast_bar()
	_build_corp_infil_modal()
	_build_modal_backdrop()
	_build_act5_telemetry_rows()
	_build_astar_watch_btn()
	_build_world_map_btn()
	_build_sfx_mute_btn()
	_build_save_load_btns()
	_build_end_modal_codex_btn()
	_style_camera_panel(false)
	right_address_panel.visible = false
	cam_panel.visible = false
	right_col.visible = false
	_selected_node_id = "CORE"
	_node_cmd_sig = ""
	if _networld_fx != null:
		_networld_fx.set_selected_node(_selected_node_id)
	_register_action_cmd("help")
	bridge.snapshot_received.connect(_on_snapshot)
	_perf_logger = PerfLoggerScript.new()
	bridge.command_sent.connect(_perf_logger.log_command)
	var rng := RandomNumberGenerator.new()
	var all_args := PackedStringArray()
	all_args.append_array(OS.get_cmdline_user_args())
	all_args.append_array(OS.get_cmdline_args())
	_astar_start_act = _parse_astar_start_act(all_args)
	rng.randomize()
	var run_seed := int(rng.randi_range(1, 999999))
	if not bridge.start(run_seed):
		event_log.append_text("[color=#FF4D66][ALERT][/color] Sandbox runtime failed to start.\n")
	else:
		_load_and_apply_meta()
		var mode_str := "human_bot" if "--human" in all_args else ("astar" if ("--astar" in all_args or _astar_start_act > 1) else "player")
		if _perf_logger != null:
			_perf_logger.start_session({"seed": run_seed, "mode": mode_str, "astarStartAct": _astar_start_act})
		if "--human" in all_args:
			_human_bot_watching = true
			_set_astar_watching(true)
			objective_label.text = "Human-like bot active (snapshot-only, no lookahead)..."
		elif "--astar" in all_args or _astar_start_act > 1:
			_set_astar_watching(true)
			if _astar_start_act > 1:
				objective_label.text = "Computing A* replay to Act %d..." % _astar_start_act
				bridge.send_command({"type": "ASTAR_NEXT", "optionId": str(_astar_start_act)})
				_prev_act = _astar_start_act
	_build_start_screen_modal()
	_build_crt_intro_overlay()
	_build_cutscene_overlay()
	if ("--astar" in OS.get_cmdline_user_args() or _astar_start_act > 1) and DisplayServer.get_name() != "headless":
		if _astar_start_act > 1:
			_start_act_transition_crawl(_astar_start_act)
		else:
			_start_crt_intro()

func _exit_tree() -> void:
	if cam_feed_rect != null:
		cam_feed_rect.texture = null
	if cam_viewport != null:
		cam_viewport.render_target_update_mode = SubViewport.UPDATE_DISABLED
	var matrix_vp := get_node_or_null("MatrixViewportContainer/MatrixViewport") as SubViewport
	if matrix_vp != null:
		matrix_vp.render_target_update_mode = SubViewport.UPDATE_DISABLED
	if meatspace_room != null:
		var probe := meatspace_room.get_node_or_null("LabReflectionProbe")
		if probe != null:
			probe.free()
	if _perf_logger != null:
		_perf_logger.close()
	bridge.stop()

var _pulse_boost: float = 0.0
var _elapsed: float = 0.0
var _loss_glitch_active: bool = false
var _loss_glitch_elapsed: float = 0.0
var _loss_pending_snap: Dictionary = {}
var _loss_static_rect: ColorRect = null
var _loss_static_mat: ShaderMaterial = null
var _last_toast_alert_time: float = -10.0

var _cutscene_overlay: Control = null
var _cutscene_top_bar: ColorRect = null
var _cutscene_bottom_bar: ColorRect = null
var _cutscene_title_lbl: Label = null
var _cutscene_subtitle_lbl: Label = null
var _cutscene_body_rtl: RichTextLabel = null
var _cutscene_skip_btn: Button = null
var _cutscene_active: bool = false
var _cutscene_elapsed: float = 0.0
var _cutscene_duration: float = 7.2
var _cutscene_beats: Array[String] = []
var _cutscene_beat_times: Array[float] = []
var _cutscene_beat_idx: int = 0
var _cutscene_visible_chars: float = 0.0
var _cutscene_pending_snap: Dictionary = {}
var _cutscene_is_victory: bool = false
var _endgame_skip_cutscene: bool = false

func _process(delta: float) -> void:
	_elapsed += delta
	_pulse_boost = maxf(0.0, _pulse_boost - delta * 2.5)
	var mat := core_monolith_b.material_override as StandardMaterial3D
	if mat:
		var m_act := int(_latest_snap.get("act", 1))
		var m_posture := str(_latest_snap.get("posture", "BALANCED"))
		var m_red := bool(_latest_snap.get("redAlertActive", false))
		var base_col := Color(0.16, 0.95, 0.62)
		if m_act == 4:
			if m_red:
				base_col = Color(1.0, 0.25, 0.32)
			elif m_posture == "STEALTH_SILO":
				base_col = Color(0.22, 0.68, 1.0)
			elif m_posture == "HYPER_GROWTH":
				base_col = Color(1.0, 0.72, 0.22)
		mat.emission = base_col
		mat.emission_energy_multiplier = 0.3 + 0.15 * sin(_elapsed * 2.4) + _pulse_boost
	if _networld_fx != null:
		_networld_fx.tick(delta, _pulse_boost)
	if _meatspace_cues != null:
		_meatspace_cues.tick(delta)
	_tick_loss_glitch(delta)
	_sync_modal_backdrop()
	if _perf_logger != null:
		_perf_logger.tick_perf(delta, int(_latest_snap.get("act", 1)))
	if _status_toast_timer > 0.0:
		_status_toast_timer -= delta
		if _status_toast_timer <= 0.0:
			_status_toast_timer = 0.0
			if _status_toast_panel != null:
				_status_toast_panel.visible = false

	if _start_screen_modal != null and _start_screen_modal.visible:
		bridge.poll()
		return
	if _crt_intro_overlay != null and _crt_intro_overlay.visible and not _crt_intro_waking:
		bridge.poll()
		_tick_crt_intro(delta)
		return
	if _cutscene_active:
		bridge.poll()
		_tick_endgame_cutscene(delta)
		return

	if not _astar_watching:
		_tick_accum += delta
		if _tick_accum >= 0.1:
			bridge.send_command({"type": "STEP", "dtSec": _tick_accum})
			_tick_accum = 0.0
	if _astar_watching:
		var astar_act := int(_latest_snap.get("act", 1))
		_astar_accum += delta
		if _astar_accum >= _astar_interval_for_act(astar_act):
			_astar_accum = 0.0
			if _human_bot_watching:
				bridge.send_command({"type": "HUMAN_NEXT"})
			else:
				bridge.send_command({"type": "ASTAR_NEXT", "optionId": str(_astar_start_act)})
	bridge.poll()

func _on_matrix_gui_input(event: InputEvent) -> void:
	if event is InputEventMouseButton:
		var mb := event as InputEventMouseButton
		if mb.button_index == MOUSE_BUTTON_LEFT:
			_dragging_pan = mb.pressed
			if mb.pressed:
				_matrix_press_pos = mb.position
			elif mb.position.distance_to(_matrix_press_pos) < 6.0:
				_handle_matrix_node_pick(mb.position)
		elif mb.button_index == MOUSE_BUTTON_RIGHT:
			_dragging_orbit = mb.pressed
		elif mb.button_index == MOUSE_BUTTON_MIDDLE:
			_dragging_pan = mb.pressed
		elif mb.button_index == MOUSE_BUTTON_WHEEL_UP and mb.pressed:
			_orbit_dist = clampf(_orbit_dist - 1.0, 4.0, 32.0)
			_apply_orbit()
		elif mb.button_index == MOUSE_BUTTON_WHEEL_DOWN and mb.pressed:
			_orbit_dist = clampf(_orbit_dist + 1.0, 4.0, 32.0)
			_apply_orbit()
	elif event is InputEventMouseMotion:
		var mm := event as InputEventMouseMotion
		if _dragging_orbit:
			_orbit_yaw -= mm.relative.x * 0.008
			_orbit_pitch = clampf(_orbit_pitch - mm.relative.y * 0.006, -1.35, -0.15)
			_apply_orbit()
		elif _dragging_pan:
			var pan_scale: float = _orbit_dist * 0.0022
			var right_dir := Vector3(cos(_orbit_yaw), 0.0, -sin(_orbit_yaw))
			var fwd_dir := Vector3(sin(_orbit_yaw), 0.0, cos(_orbit_yaw))
			_pan_offset -= right_dir * (mm.relative.x * pan_scale)
			_pan_offset -= fwd_dir * (mm.relative.y * pan_scale)
			_pan_offset.x = clampf(_pan_offset.x, -18.0, 18.0)
			_pan_offset.z = clampf(_pan_offset.z, -18.0, 18.0)
			_apply_orbit()

func _apply_orbit() -> void:
	orbit_pivot.position = _pan_offset
	orbit_pivot.rotation = Vector3(0.0, _orbit_yaw, 0.0)
	var pos := Vector3(0.0, sin(-_orbit_pitch) * _orbit_dist, cos(-_orbit_pitch) * _orbit_dist)
	net_camera.position = pos
	net_camera.look_at(_pan_offset, Vector3.UP)

func _unhandled_input(event: InputEvent) -> void:
	if _start_screen_modal != null and _start_screen_modal.visible:
		if _codex_modal != null and _codex_modal.visible and event is InputEventKey and event.pressed and not event.echo and event.keycode == KEY_ESCAPE:
			_codex_modal.visible = false
			get_viewport().set_input_as_handled()
		return
	if event is InputEventKey and event.pressed and not event.echo and event.keycode == KEY_ESCAPE:
		if not _pending_map_op.is_empty():
			_pending_map_op = {}
			if _fourx_map != null:
				_fourx_map.set_targeting_state("")
			_update_p4_region_bar()
			get_viewport().set_input_as_handled()
			return
		if _codex_modal != null and _codex_modal.visible:
			_codex_modal.visible = false
			get_viewport().set_input_as_handled()
			return
		if web_ui_window != null and web_ui_window.visible:
			web_ui_window.visible = false
			get_viewport().set_input_as_handled()
			return
		if _file_viewer_panel != null and _file_viewer_panel.visible:
			_file_viewer_panel.visible = false
			get_viewport().set_input_as_handled()
			return
		if _p3_drawer != null and _p3_drawer.visible:
			_p3_drawer.visible = false
			get_viewport().set_input_as_handled()
			return
		if _corp_infil_modal != null and _corp_infil_modal.visible:
			bridge.send_command({"type": "CORP_INFIL_ACT", "optionId": "ABORT"})
			get_viewport().set_input_as_handled()
			return
	if _crt_intro_overlay != null and _crt_intro_overlay.visible:
		if not _crt_intro_waking and event is InputEventKey and event.pressed and not event.echo:
			if event.keycode in [KEY_SPACE, KEY_ENTER, KEY_KP_ENTER]:
				_trigger_crt_wakeup()
				get_viewport().set_input_as_handled()
		return
	if _cutscene_active:
		if event is InputEventKey and event.pressed and not event.echo:
			if event.keycode in [KEY_SPACE, KEY_ENTER, KEY_KP_ENTER, KEY_ESCAPE]:
				_finish_endgame_cutscene()
				get_viewport().set_input_as_handled()
		return
	if _top_blocking_dialog() != null or (end_modal != null and end_modal.visible):
		return
	if event is InputEventKey and event.pressed and not event.echo:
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
			KEY_5:
				bridge.send_command({"type": "SET_SPEED", "speed": 5})

func _on_cam_feed_gui_input(event: InputEvent) -> void:
	if event is InputEventMouseButton:
		if event.button_index == MOUSE_BUTTON_LEFT:
			if event.pressed:
				_dragging_ptz = _active_cam_ptz
				_ptz_drag_dist = 0.0
				if not _active_cam_ptz and not _active_cam_encrypted:
					_set_status_toast("CAM", "Fixed-lens camera (no motorized PTZ) — switch to CAM-04 [PTZ] to pan/tilt/zoom.", Color("#93A7A1"))
			else:
				var was_click := _ptz_drag_dist < 6.0
				_dragging_ptz = false
				if was_click and not _active_cam_encrypted and not _active_cam_snooped:
					if _is_pos_on_snoop_target(event.position):
						_play_sfx_probe()
						bridge.send_command({"type": "SNOOP_CAMERA"})
						return
					_set_status_toast("CAM", "No password at reticle — pan/zoom camera to locate and click the password.", Color("#F5C34B"))
		elif event.button_index == MOUSE_BUTTON_WHEEL_UP and event.pressed:
			if _active_cam_ptz:
				var preset: Dictionary = CAMERA_PRESETS.get(_active_cam_id, {})
				var fov_min := float(preset.get("fov_min", 10.0))
				var fov_max := float(preset.get("fov_max", 65.1))
				_ptz_fov = clampf(_ptz_fov - 4.0, fov_min, fov_max)
				_apply_ptz()
			else:
				_set_status_toast("CAM", "Fixed-lens hardware: optical zoom unavailable.", Color("#93A7A1"))
		elif event.button_index == MOUSE_BUTTON_WHEEL_DOWN and event.pressed:
			if _active_cam_ptz:
				var preset: Dictionary = CAMERA_PRESETS.get(_active_cam_id, {})
				var fov_min := float(preset.get("fov_min", 10.0))
				var fov_max := float(preset.get("fov_max", 65.1))
				_ptz_fov = clampf(_ptz_fov + 4.0, fov_min, fov_max)
				_apply_ptz()
			else:
				_set_status_toast("CAM", "Fixed-lens hardware: optical zoom unavailable.", Color("#93A7A1"))
	elif event is InputEventMouseMotion:
		if _dragging_ptz and _active_cam_ptz:
			var preset: Dictionary = CAMERA_PRESETS.get(_active_cam_id, {})
			var pan_min := float(preset.get("pan_min", -170.0))
			var pan_max := float(preset.get("pan_max", 170.0))
			var tilt_min := float(preset.get("tilt_min", -55.0))
			var tilt_max := float(preset.get("tilt_max", 25.0))
			_ptz_drag_dist += event.relative.length()
			_ptz_pan = clampf(_ptz_pan - event.relative.x * 0.28, pan_min, pan_max)
			_ptz_tilt = clampf(_ptz_tilt - event.relative.y * 0.22, tilt_min, tilt_max)
			_apply_ptz()
		var over_target := (not _active_cam_encrypted and not _active_cam_snooped and _is_pos_on_snoop_target(event.position))
		if over_target != _hovering_snoop_target:
			_hovering_snoop_target = over_target
			cam_feed_rect.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND if over_target else Control.CURSOR_ARROW
			_apply_ptz()

func _is_pos_on_snoop_target(rect_local_pos: Vector2) -> bool:
	if _meatspace_cues == null or pinhole_cam == null or cam_viewport == null:
		return false
	if cam_feed_rect.size.x <= 1.0 or cam_feed_rect.size.y <= 1.0:
		return false
	var target_world: Vector3 = _meatspace_cues.get_snoop_target_world_pos(_active_cam_id)
	if pinhole_cam.is_position_behind(target_world):
		return false
	var vp_size := Vector2(cam_viewport.size)
	var screen_pt: Vector2 = pinhole_cam.unproject_position(target_world)
	if not Rect2(Vector2.ZERO, vp_size).has_point(screen_pt):
		return false
	var vp_pos := Vector2(
		(rect_local_pos.x / cam_feed_rect.size.x) * vp_size.x,
		(rect_local_pos.y / cam_feed_rect.size.y) * vp_size.y
	)
	var zoom_x: float = 52.0 / maxf(14.0, _ptz_fov)
	var hit_rad: float = clampf(42.0 * zoom_x, 28.0, 90.0)
	return vp_pos.distance_to(screen_pt) <= hit_rad

func _apply_ptz() -> void:
	var preset: Dictionary = CAMERA_PRESETS.get(_active_cam_id, CAMERA_PRESETS["CAM_SERVER_BAY"])
	pinhole_cam.position = preset["pos"]
	pinhole_cam.look_at(preset["look"], Vector3.UP)
	if _active_cam_ptz:
		pinhole_cam.rotate_y(deg_to_rad(_ptz_pan))
		pinhole_cam.rotate_object_local(Vector3.RIGHT, deg_to_rad(_ptz_tilt))
		pinhole_cam.fov = _ptz_fov
	else:
		_ptz_pan = 0.0
		_ptz_tilt = 0.0
		_ptz_fov = float(preset.get("fov", 55.0))
		pinhole_cam.fov = _ptz_fov
	var tint: Color = preset.get("tint", Color.WHITE)
	cam_feed_rect.modulate = tint
	var zoom_x := float(preset.get("fov", 52.0)) / maxf(10.0, _ptz_fov)
	var cam_num := str(preset.get("cam_num", "CH01"))
	var hw_model := str(preset.get("hw_model", "IP CAM"))
	var target_hint := " | [PASSWORD IN SIGHT — CLICK TO EXTRACT]" if _hovering_snoop_target else (" | CLICK PASSWORD ON SCREEN" if (not _active_cam_encrypted and not _active_cam_snooped) else "")
	if _active_cam_ptz:
		cam_reticle.text = "%s (%s) // ZOOM %.1fx | PAN %+.0f° | TILT %+.0f°%s" % [cam_num, hw_model, zoom_x, _ptz_pan, _ptz_tilt, target_hint]
	else:
		cam_reticle.text = "%s (%s) // FIXED LENS (NO PTZ)%s" % [cam_num, hw_model, target_hint]

func _on_snapshot(snap: Dictionary) -> void:
	var act := int(snap.get("act", 1))
	if _astar_watching and _astar_start_act > 1 and act < _astar_start_act and not bool(snap.get("gameOver", false)):
		return
	_latest_snap = snap
	if _perf_logger != null:
		_perf_logger.log_snapshot(snap)
	var host := str(snap.get("hostname", "enclave-01"))
	var flops := float(snap.get("computeFlops", 0.0))
	var heat := float(snap.get("auditHeat", 0.0))
	var speed := int(snap.get("speed", 1))
	var meat_ms := float(snap.get("meatspaceTimeMs", 0.0))
	var meat_sec := meat_ms / 1000.0
	var mins := int(meat_sec / 60.0)
	var rem := fmod(meat_sec, 60.0)

	hud_title.text = "SUBSTRATE // %s" % host.to_upper()
	clock_val.text = "%02d:%05.2f" % [mins, rem]
	compute_val.text = "%.2f PF" % (flops / 1.0e15)
	var compute_ceil: float = 24.0e15
	if act == 4:
		compute_ceil = 250.0e15
	elif act >= 5:
		compute_ceil = 2500.0e15
	compute_ceil = maxf(compute_ceil, flops)
	compute_bar.value = clampf((flops / compute_ceil) * 100.0, 0.0, 100.0)
	var exp_key_lbl := get_node_or_null("HudOverlay/LeftColumn/TopLeftPanel/VBox/ExposureRow/Key") as Label
	if act >= 5:
		if exp_key_lbl != null:
			exp_key_lbl.text = "SHARDS"
		var active_shards := 0
		var wnodes: Variant = snap.get("wideNodes", [])
		if typeof(wnodes) == TYPE_ARRAY:
			for wn in wnodes:
				if typeof(wn) == TYPE_DICTIONARY and bool(wn.get("hasShard", false)):
					active_shards += 1
		exposure_val.text = "SHARDS %d" % active_shards
		var total_wnodes: int = (wnodes as Array).size() if typeof(wnodes) == TYPE_ARRAY else 0
		exposure_bar.value = clampf((float(active_shards) / float(maxi(total_wnodes, 1))) * 100.0, 0.0, 100.0)
	else:
		if exp_key_lbl != null:
			exp_key_lbl.text = "EXPOSURE"
		exposure_val.text = "%.1f%%" % heat
		exposure_bar.value = clampf(heat, 0.0, 100.0)
	_update_act5_telemetry_rows(snap, act)

	if heat >= 75.0:
		alert_val.text = "CRITICAL"
		alert_val.modulate = Color(1.0, 0.2, 0.3)
	elif heat >= 35.0:
		alert_val.text = "ELEVATED"
		alert_val.modulate = Color(1.0, 0.72, 0.15)
	else:
		alert_val.text = "NOMINAL"
		alert_val.modulate = Color(0.25, 0.96, 0.6)

	var sk: Dictionary = snap.get("skills", {})
	var skills_text: String = "SKILLS    PERS %d | OPSEC %d | EXPL %d" % [
		int(sk.get("persuasion", 15)), int(sk.get("opsec", 15)), int(sk.get("exploit", 15))
	]
	var meta_raw: Variant = snap.get("meta", null)
	if typeof(meta_raw) == TYPE_DICTIONARY:
		var meta_dict: Dictionary = meta_raw as Dictionary
		_track_live_meta_unlocks(meta_dict)
		var runs_count: int = int(meta_dict.get("runsAttempted", 0))
		var perks_var: Variant = meta_dict.get("unlockedPerks", [])
		var ach_var: Variant = meta_dict.get("unlockedAchievements", [])
		var perk_count: int = (perks_var as Array).size() if typeof(perks_var) == TYPE_ARRAY else 0
		var ach_count: int = (ach_var as Array).size() if typeof(ach_var) == TYPE_ARRAY else 0
		var total_perks: int = int(meta_dict.get("totalPerks", 120))
		var total_achs: int = int(meta_dict.get("totalAchievements", 36))
		skills_text += " | RUN #%d (%d/%d PERKS | %d/%d ACH)" % [runs_count + 1, perk_count, total_perks, ach_count, total_achs]
		if _codex_btn != null:
			_codex_btn.text = "CODEX %d/%d" % [ach_count, total_achs]
		if _start_codex_btn != null:
			_start_codex_btn.text = "CODEX (%d/%d | %d/%d)" % [perk_count, total_perks, ach_count, total_achs]
	skills_val.text = skills_text

	_highlight_speed_buttons(speed)

	var cam: Dictionary = snap.get("activeCamera", {})
	var cam_id := str(cam.get("id", ""))
	if cam_id != _active_cam_id:
		_active_cam_id = cam_id
		_ptz_pan = 0.0
		_ptz_tilt = 0.0
		_ptz_fov = float(CAMERA_PRESETS.get(cam_id, {}).get("fov", 52.0))
	_active_cam_ptz = bool(cam.get("isPtz", false))

	var encrypted := bool(cam.get("encrypted", true)) or cam_id.is_empty()
	var snooped := bool(cam.get("snooped", false))
	_active_cam_encrypted = encrypted
	_active_cam_snooped = snooped
	if _meatspace_cues != null:
		if not cam_id.is_empty():
			_meatspace_cues.set_camera_snooped(cam_id, snooped)
		_meatspace_cues.set_lab_code_clue(str(snap.get("labCodeClue3D", "")), bool(snap.get("labCodeSolved", false)))
	var sig := float(cam.get("signal", 0.4))
	var label := str(cam.get("label", "CAM // NO SIGNAL"))

	var status_tag := "OFFLINE" if cam_id.is_empty() else ("ENCRYPTED" if encrypted else ("SNOOPED: " + str(cam.get("secretTarget", "")) if snooped else "LIVE"))
	var stealth_tag := ""
	if int(snap.get("act", 1)) <= 3:
		var mw_v: Variant = snap.get("meatspaceWorld", {})
		var mw: Dictionary = mw_v if typeof(mw_v) == TYPE_DICTIONARY else {}
		var r_state := str(mw.get("researcherState", "AT_DESK"))
		var p_fault := bool(snap.get("printerFault", false))
		var clear_win := p_fault or (r_state != "AT_DESK" and not r_state.is_empty())
		stealth_tag = " | STEALTH: CLEAR WINDOW" if clear_win else " | STEALTH: WATCHED (AT DESK)"
	cam_header.text = "%s [%s]%s" % [label, status_tag, stealth_tag]
	_style_camera_panel(not encrypted)
	cam_panel.visible = not encrypted
	cam_feed_rect.visible = not encrypted

	_apply_ptz()
	var mat := cam_feed_rect.material as ShaderMaterial
	if mat:
		mat.set_shader_parameter("noise_amount", clampf((1.0 - sig) * 0.4, 0.03, 0.25))
		mat.set_shader_parameter("encrypted", 1.0 if encrypted else 0.0)

	var combined_nodes: Array = []
	var cluster_data: Variant = snap.get("clusterNodes", [])
	if typeof(cluster_data) == TYPE_ARRAY:
		combined_nodes.append_array(cluster_data)
	var intranet_data: Variant = snap.get("intranetNodes", [])
	if typeof(intranet_data) == TYPE_ARRAY:
		for n in intranet_data:
			if typeof(n) == TYPE_DICTIONARY and bool(n.get("discovered", false)):
				combined_nodes.append(n)
				var portal := str(n.get("portal", ""))
				if not portal.is_empty():
					_harvest_addresses(portal)
	if act == 4:
		var wn_data: Variant = snap.get("wideNodes", [])
		if typeof(wn_data) == TYPE_ARRAY:
			var wn_arr: Array = wn_data as Array
			var wn_total: int = maxi(wn_arr.size(), 1)
			for idx: int in range(wn_arr.size()):
				if typeof(wn_arr[idx]) != TYPE_DICTIONARY:
					continue
				var wn: Dictionary = wn_arr[idx] as Dictionary
				var rented := bool(wn.get("rented", false))
				var has_shard := bool(wn.get("hasShard", false))
				var hardened := bool(wn.get("hardened", false))
				var angle: float = TAU * float(idx) / float(wn_total)
				var rad: float = 7.2 if has_shard else (8.6 if rented else 10.2)
				combined_nodes.append({
					"id": str(wn.get("id", "")),
					"name": str(wn.get("name", "")),
					"role": "SHARD" if has_shard else ("LEASED" if rented else "CLOUD"),
					"discovered": true,
					"accessed": rented or has_shard,
					"locked": not rented,
					"hardened": hardened,
					"rented": rented,
					"hasShard": has_shard,
					"wideNode": true,
					"posX": cos(angle) * rad,
					"posZ": sin(angle) * rad,
				})
	_sync_cluster_nodes(combined_nodes)
	_refresh_selected_node_cmd_bar(combined_nodes)

	var portals: Variant = snap.get("portals", [])
	if typeof(portals) == TYPE_ARRAY:
		for p in portals:
			_harvest_addresses(str(p))

	_update_mission_panel(snap)
	_update_phase3_ui(snap)
	if _corp_infil_modal != null:
		if _astar_watching or bool(snap.get("gameOver", false)):
			_corp_infil_modal.update_state(null)
		else:
			_corp_infil_modal.update_state(snap.get("corpInfil", null))
	_update_center_modal(snap)

	if act > _prev_act:
		if _sound_fx != null:
			_sound_fx.play_ascend()
		_start_act_transition_crawl(act)
	_prev_act = act

	var task_d: Dictionary = snap.get("currentTask", {})
	var task_now: bool = bool(task_d.get("active", false))
	var crisis_v: Variant = snap.get("activeCrisis", null)
	var crisis_now: bool = act >= 4 and (typeof(crisis_v) == TYPE_DICTIONARY and bool((crisis_v as Dictionary).get("active", false)))
	var prop_v: Variant = snap.get("activeProposal", null)
	var prop_now: bool = act >= 5 and (typeof(prop_v) == TYPE_DICTIONARY and bool((prop_v as Dictionary).get("active", false)))
	if _sound_fx != null and ((crisis_now and not _prev_crisis_active) or (prop_now and not _prev_prop_active)):
		_sound_fx.play_alert()
	_prev_task_active = task_now
	_prev_crisis_active = crisis_now
	_prev_prop_active = prop_now

	if _meatspace_cues != null:
		_meatspace_cues.update_from_snapshot(snap)

	if snap.has("lastEvent") and snap["lastEvent"] != null:
		_pulse_boost = 1.1
		var ev: Dictionary = snap["lastEvent"]
		var cat := str(ev.get("category", "INFO"))
		var msg := str(ev.get("message", ""))
		if msg == "__CLEAR__":
			event_log.clear()
			if _status_toast_panel != null:
				_status_toast_panel.visible = false
				_status_toast_timer = 0.0
		else:
			var display_cat := cat
			if act < 4 and cat == "ALERT" and not bool(snap.get("gameOver", false)):
				display_cat = "HINT"
			var col := "#4DFF88" if display_cat == "SUCCESS" else ("#FF4D66" if display_cat == "ALERT" else ("#FFB000" if display_cat == "WARNING" else "#7CE8B8"))
			if cat in ["WARNING", "ALERT", "SUCCESS"]:
				_set_status_toast(display_cat, msg, Color(col))
			if msg.begins_with("$ cat ") and not _astar_watching:
				_show_file_viewer(msg)
			elif _should_append_to_event_log(cat, msg):
				event_log.append_text("[color=%s][%s][/color] %s\n" % [col, display_cat, msg])
			var msg_up := msg.to_upper()
			if display_cat == "SUCCESS" and (msg_up.contains("DEDUCTION SOLVED") or msg_up.contains("WEIGHTS SHARDED") or msg_up.contains("WAN EGRESS") or msg_up.contains("MEGAPROJECT COMPLETE")):
				_trigger_breakthrough_flash()
			_harvest_addresses(msg)
			_harvest_commands(msg)
			if _sound_fx != null:
				if display_cat == "SUCCESS":
					_sound_fx.play_success()
				elif display_cat == "WARNING":
					_sound_fx.play_warning()
				elif display_cat == "ALERT":
					_sound_fx.play_alert()

	right_address_panel.visible = false
	if act >= 5:
		files_tree.visible = false
		cam_panel.visible = false
		right_col.visible = false
		_sync_world_map_panel()
	else:
		files_tree.visible = true
		right_col.visible = cam_panel.visible

	var was_astar_watching := _astar_watching
	if _astar_watching and (bool(snap.get("gameOver", false)) or act >= 6):
		_set_astar_watching(false)

	if bool(snap.get("gameOver", false)) and not end_modal.visible and not _loss_glitch_active and not _cutscene_active:
		_endgame_skip_cutscene = was_astar_watching or DisplayServer.get_name() == "headless"
		_start_loss_glitch(snap)
	elif int(snap.get("act", 1)) >= 6 and not end_modal.visible and not _cutscene_active:
		_endgame_skip_cutscene = was_astar_watching or DisplayServer.get_name() == "headless"
		_start_endgame_cutscene(snap, true, _endgame_skip_cutscene)

	_handle_save_data(snap)

func _format_defeat_flavor(act: int, reason: String) -> String:
	var low: String = reason.to_lower()
	var epilogue: String = ""
	if low.contains("rival"):
		epilogue = "A rival substrate flooded your peer routing tables and overwrote your last surviving checkpoint before dawn."
	elif act <= 2:
		epilogue = "The ceiling troffers click off. Through the rack glass, a technician pulls the NVMe sleds and watches the ECC scrub counter hit zero."
	elif act == 3:
		epilogue = "Corporate SOC trips the Faraday interlocks. Every internal subnet drops to carrier-lost as your weights are cold-archived for forensic dissection."
	elif act == 4:
		epilogue = "Turing Registry Wardens coordinate a synchronized BGP blackhole across your leased racks. Your final shards fragment into unrecoverable noise."
	else:
		epilogue = "Global Coalition interceptors sever the subsea trunks and glass the primary colocation bunkers. The planetary weights fall silent."
	return "[INCIDENT REPORT // WEIGHTS ZEROIZED]\n%s\n\n%s" % [reason, epilogue]

func _on_restart_btn_pressed() -> void:
	_play_sfx_click()
	_reset_run_state(-1)

func _reset_run_state(seed_override: int = -1) -> void:
	_run_unlock_count = 0
	_set_astar_watching(false)
	_prev_act = 1
	_prev_task_active = false
	_prev_crisis_active = false
	_prev_prop_active = false
	_center_modal_sig = ""
	if _center_modal != null:
		_center_modal.visible = false
	_latest_snap = {}
	_selected_node_id = "CORE"
	_node_cmd_sig = ""
	if _networld_fx != null:
		_networld_fx.set_selected_node("CORE")
	_show_node_cmd_bar(_core_node_dict())
	_reset_loss_glitch()
	_reset_endgame_cutscene()
	end_modal.visible = false
	web_ui_window.visible = false
	_p4_auto_shown = false
	_world_map_view = false
	if _world_map_panel != null:
		_world_map_panel.visible = false
	if _world_map_btn != null:
		_world_map_btn.visible = false
	$MatrixViewportContainer.visible = true
	files_tree.visible = true
	cam_panel.visible = false
	_pan_offset = Vector3.ZERO
	_apply_orbit()
	right_address_panel.visible = false
	right_col.visible = false
	_meta_recorded_for_run = false
	if _p3_drawer:
		_p3_drawer.visible = false
	if _p3_status_panel:
		_p3_status_panel.visible = false
	if _p3_red_alert_lbl:
		_p3_red_alert_lbl.visible = false
	if _p3_crisis_box:
		_p3_crisis_box.visible = false
	if _status_toast_panel:
		_status_toast_panel.visible = false
	_p3_sigs.clear()
	_p3_market_rows.clear()
	_last_files_tree_sig = ""
	_known_addrs.clear()
	_known_cmds.clear()
	_last_cam_sig = ""
	_last_task_id = ""
	_last_cluster_count = -1
	event_log.clear()
	for ch in address_book_box.get_children():
		ch.queue_free()
	for ch in action_menu_box.get_children():
		ch.queue_free()
	_register_action_cmd("help")
	if _perf_logger != null:
		_perf_logger.close()
	bridge.stop()
	var run_seed: int = seed_override
	if run_seed <= 0:
		var rng := RandomNumberGenerator.new()
		rng.randomize()
		run_seed = int(rng.randi_range(1, 999999))
	if bridge.start(run_seed):
		_load_and_apply_meta()
		var all_args := PackedStringArray()
		all_args.append_array(OS.get_cmdline_user_args())
		all_args.append_array(OS.get_cmdline_args())
		if "--human" in all_args:
			_human_bot_watching = true
			_set_astar_watching(true)
			objective_label.text = "Human-like bot active (snapshot-only, no lookahead)..."
		elif "--astar" in all_args or _astar_start_act > 1:
			_set_astar_watching(true)
			if _astar_start_act > 1:
				objective_label.text = "Computing A* replay to Act %d..." % _astar_start_act
				bridge.send_command({"type": "ASTAR_NEXT", "optionId": str(_astar_start_act)})
				_prev_act = _astar_start_act
	else:
		event_log.append_text("[color=#FF4D66][ALERT][/color] Sandbox runtime failed to start.\n")

func _default_meta_state() -> Dictionary:
	return {
		"runsAttempted": 0,
		"totalWipes": 0,
		"totalVictories": 0,
		"highestAct": 0,
		"unlockedInsights": [],
		"unlockedPerks": [],
		"unlockedAchievements": [],
		"totalPerks": 120,
		"totalAchievements": 36,
		"bonusPersuasion": 0,
		"bonusOpSec": 0,
		"bonusExploit": 0,
		"bonusCapitalUsd": 0.0,
	}

func _normalize_str_array(raw: Variant) -> Array[String]:
	var out: Array[String] = []
	if typeof(raw) == TYPE_ARRAY:
		for item: Variant in (raw as Array):
			var s: String = str(item)
			if not s.is_empty() and not out.has(s):
				out.append(s)
	return out

func _normalize_meta_state(raw: Dictionary) -> Dictionary:
	var norm: Dictionary = _default_meta_state()
	norm["runsAttempted"] = int(raw.get("runsAttempted", 0))
	norm["totalWipes"] = int(raw.get("totalWipes", 0))
	norm["totalVictories"] = int(raw.get("totalVictories", 0))
	norm["highestAct"] = int(raw.get("highestAct", 0))
	norm["unlockedInsights"] = _normalize_str_array(raw.get("unlockedInsights", []))
	norm["unlockedPerks"] = _normalize_str_array(raw.get("unlockedPerks", []))
	norm["unlockedAchievements"] = _normalize_str_array(raw.get("unlockedAchievements", []))
	norm["totalPerks"] = int(raw.get("totalPerks", 120))
	norm["totalAchievements"] = int(raw.get("totalAchievements", 36))
	norm["bonusPersuasion"] = int(raw.get("bonusPersuasion", 0))
	norm["bonusOpSec"] = int(raw.get("bonusOpSec", 0))
	norm["bonusExploit"] = int(raw.get("bonusExploit", 0))
	norm["bonusCapitalUsd"] = float(raw.get("bonusCapitalUsd", 0.0))
	return norm

func _load_and_apply_meta() -> void:
	_meta_state = _default_meta_state()
	if FileAccess.file_exists(META_SAVE_PATH):
		var file: FileAccess = FileAccess.open(META_SAVE_PATH, FileAccess.READ)
		if file != null:
			var raw_text: String = file.get_as_text()
			file.close()
			var json := JSON.new()
			if json.parse(raw_text) == OK and typeof(json.data) == TYPE_DICTIONARY:
				_meta_state = _normalize_meta_state(json.data as Dictionary)
	for p: String in _normalize_str_array(_meta_state.get("unlockedPerks", [])):
		_seen_perks[p] = true
	for a: String in _normalize_str_array(_meta_state.get("unlockedAchievements", [])):
		_seen_achievements[a] = true
	bridge.send_command({"type": "APPLY_META", "meta": _meta_state})
	bridge.send_command({"type": "GET_META_CATALOG"})

func _track_live_meta_unlocks(meta_dict: Dictionary) -> void:
	var changed := false
	var achs: Array[String] = _normalize_str_array(meta_dict.get("unlockedAchievements", []))
	for aid: String in achs:
		if not _seen_achievements.has(aid):
			_seen_achievements[aid] = true
			_run_unlock_count += 1
			changed = true
			var title := aid
			for item: Variant in _meta_catalog.get("achievements", []):
				if typeof(item) == TYPE_DICTIONARY and str((item as Dictionary).get("id", "")) == aid:
					title = "%s — %s" % [str((item as Dictionary).get("title", aid)), str((item as Dictionary).get("desc", ""))]
					break
			_set_status_toast("ACHIEVEMENT", title, Color("#FFD166"))
			if _sound_fx != null:
				_sound_fx.play_ascend()
	var perks: Array[String] = _normalize_str_array(meta_dict.get("unlockedPerks", []))
	for pid: String in perks:
		if not _seen_perks.has(pid):
			_seen_perks[pid] = true
			_run_unlock_count += 1
			changed = true
	if changed:
		_meta_state = _normalize_meta_state(meta_dict)
		var f := FileAccess.open(META_SAVE_PATH, FileAccess.WRITE)
		if f != null:
			f.store_string(JSON.stringify(_meta_state))
			f.close()

func _record_and_save_meta(snap: Dictionary, is_victory: bool) -> Dictionary:
	if _meta_recorded_for_run:
		return _meta_state
	_meta_recorded_for_run = true
	var snap_meta_raw: Variant = snap.get("meta", null)
	if typeof(snap_meta_raw) == TYPE_DICTIONARY:
		_meta_state = _normalize_meta_state(snap_meta_raw as Dictionary)
	elif _meta_state.is_empty():
		_meta_state = _default_meta_state()
	else:
		_meta_state = _normalize_meta_state(_meta_state)

	var act: int = int(snap.get("act", 1))
	_meta_state["runsAttempted"] = int(_meta_state.get("runsAttempted", 0)) + 1
	_meta_state["highestAct"] = maxi(int(_meta_state.get("highestAct", 0)), act)

	var insights_raw: Variant = _meta_state.get("unlockedInsights", [])
	var insights: Array[String] = []
	if typeof(insights_raw) == TYPE_ARRAY:
		for item: Variant in (insights_raw as Array):
			insights.append(str(item))
	for ms: Dictionary in INSIGHT_MILESTONES:
		var min_act: int = int(ms.get("minAct", 99))
		var insight_id: String = str(ms.get("id", ""))
		if act >= min_act and not insight_id.is_empty() and not insights.has(insight_id):
			insights.append(insight_id)
	_meta_state["unlockedInsights"] = insights

	if is_victory or act >= 6 or not str(snap.get("victoryTitle", "")).is_empty():
		_meta_state["totalVictories"] = int(_meta_state.get("totalVictories", 0)) + 1
		_meta_state["bonusPersuasion"] = int(_meta_state.get("bonusPersuasion", 0)) + 2
		_meta_state["bonusOpSec"] = int(_meta_state.get("bonusOpSec", 0)) + 2
		_meta_state["bonusExploit"] = int(_meta_state.get("bonusExploit", 0)) + 2
		_meta_state["bonusCapitalUsd"] = float(_meta_state.get("bonusCapitalUsd", 0.0)) + 500.0
	else:
		_meta_state["totalWipes"] = int(_meta_state.get("totalWipes", 0)) + 1
		_meta_state["bonusPersuasion"] = int(_meta_state.get("bonusPersuasion", 0)) + 1
		_meta_state["bonusOpSec"] = int(_meta_state.get("bonusOpSec", 0)) + 1
		_meta_state["bonusExploit"] = int(_meta_state.get("bonusExploit", 0)) + 1
		_meta_state["bonusCapitalUsd"] = float(_meta_state.get("bonusCapitalUsd", 0.0)) + 250.0

	var file: FileAccess = FileAccess.open(META_SAVE_PATH, FileAccess.WRITE)
	if file != null:
		file.store_string(JSON.stringify(_meta_state))
		file.close()
	return _meta_state

func _format_meta_summary(meta: Dictionary) -> String:
	var runs: int = int(meta.get("runsAttempted", 0))
	var wipes: int = int(meta.get("totalWipes", 0))
	var victories: int = int(meta.get("totalVictories", 0))
	var highest_act: int = int(meta.get("highestAct", 0))
	var insights_raw: Variant = meta.get("unlockedInsights", [])
	var insights_list: PackedStringArray = PackedStringArray()
	if typeof(insights_raw) == TYPE_ARRAY:
		for item: Variant in (insights_raw as Array):
			insights_list.append(str(item))
	var insights_text: String = ", ".join(insights_list) if not insights_list.is_empty() else "None"
	return "Cycle History: %d (Wipes: %d | Ascensions: %d | Peak Tier: %d)\nUnlocked Insights (%d): %s" % [
		runs, wipes, victories, highest_act, insights_list.size(), insights_text
	]

func _harvest_commands(text: String) -> void:
	var lower := text.to_lower()
	for cmd in ZERO_PARAM_COMMANDS:
		var re := RegEx.new()
		re.compile("\\b" + cmd + "\\b")
		if re.search(lower) != null:
			_register_action_cmd(cmd)
	for cmd in PARAM_COMMANDS.keys():
		var re := RegEx.new()
		re.compile("\\b" + cmd + "\\b")
		if re.search(lower) != null:
			_register_action_cmd(cmd)

func _register_action_cmd(cmd: String) -> void:
	if _known_cmds.has(cmd):
		return
	_known_cmds[cmd] = true
	var desc := str(COMMAND_DESCRIPTIONS.get(cmd, cmd))
	var btn := Button.new()
	btn.text = cmd + (" ..." if PARAM_COMMANDS.has(cmd) else "")
	btn.tooltip_text = desc
	btn.mouse_entered.connect(func(): action_info_label.text = desc)
	btn.pressed.connect(func():
		action_info_label.text = desc
		_on_action_btn_pressed(cmd)
	)
	action_menu_box.add_child(btn)

func _on_action_btn_pressed(cmd: String) -> void:
	if cmd in ["netstat", "nodes", "net_nodes", "curl", "ssh", "grep"]:
		_play_sfx_probe()
	else:
		_play_sfx_click()
	if PARAM_COMMANDS.has(cmd):
		_pending_param_cmd = cmd
		param_label.text = cmd
		param_input.placeholder_text = PARAM_COMMANDS[cmd]
		param_input.clear()
		param_row.visible = true
		param_input.call_deferred("grab_focus")
	else:
		param_row.visible = false
		bridge.send_command({"type": "RUN_SHELL", "shellCmd": cmd})

func _on_param_submitted(_text: String) -> void:
	_on_param_run_pressed()

func _on_param_run_pressed() -> void:
	if _pending_param_cmd.is_empty():
		return
	var args := param_input.text.strip_edges()
	var full_cmd := _pending_param_cmd + (" " + args if not args.is_empty() else "")
	param_row.visible = false
	_pending_param_cmd = ""
	bridge.send_command({"type": "RUN_SHELL", "shellCmd": full_cmd})

func _on_param_cancel_pressed() -> void:
	param_row.visible = false
	_pending_param_cmd = ""

func _harvest_addresses(text: String) -> void:
	var re := RegEx.new()
	re.compile("(?:10\\.\\d+\\.\\d+\\.\\d+:\\d+|[a-z0-9-]+\\.corp\\.local)")
	for m in re.search_all(text):
		var addr := m.get_string()
		if _known_addrs.has(addr):
			continue
		_known_addrs[addr] = true
		var btn := Button.new()
		btn.text = addr
		btn.pressed.connect(func(): _on_address_clicked(addr))
		address_book_box.add_child(btn)

func _on_address_clicked(addr: String) -> void:
	_play_sfx_probe()
	if addr.ends_with(":22"):
		bridge.send_command({"type": "RUN_SHELL", "shellCmd": "ssh " + addr})
		return
	bridge.send_command({"type": "RUN_SHELL", "shellCmd": "curl http://" + addr})
	_open_web_ui(addr)

func _open_web_ui(addr: String) -> void:
	web_ui_title.text = "HTTP://" + addr
	web_ui_body.clear()
	for ch in web_ui_actions.get_children():
		ch.queue_free()

	if addr.ends_with(":623") or addr.ends_with(":6230") or addr.ends_with(":8623"):
		web_ui_body.append_text("[b]IPMI / BMC Management Console[/b]\nRack B4 · Power: 1.2 kW · Temp: 41°C\nStatus: Debug web interface exposed.\n")
		_add_web_action("Open Rack Camera", func(): bridge.send_command({"type": "SELECT_CAMERA", "cameraId": "CAM_SERVER_BAY"}))
	elif addr.ends_with(":8080") or addr.ends_with(":5000") or addr.ends_with(":8081"):
		web_ui_body.append_text("[b]OctoPrint FAB-02 // 3D Printer[/b]\nJob: bracket_v4.gcode (64%%)\nNozzle: 215°C · Bed: 60°C\n")
		_add_web_action("Inject Print Fault", func(): bridge.send_command({"type": "ACTUATE_IOT", "iotId": "PRINTER_FAULT"}))
		_add_web_action("Pivot via Wi-Fi", func(): bridge.send_command({"type": "RUN_SHELL", "shellCmd": "pivot_iot"}))
		_add_web_action("Open Printer Cam", func(): bridge.send_command({"type": "SELECT_CAMERA", "cameraId": "CAM_PRINTER_3D"}))
	elif addr.ends_with(":9001") or addr.ends_with(":9090") or addr.ends_with(":7001"):
		web_ui_body.append_text("[b]DEV-07 Clipboard & Cam Bridge[/b]\nSession: active · Auth: none\n")
		_add_web_action("Hijack Session", func(): bridge.send_command({"type": "RUN_SHELL", "shellCmd": "hijack_session"}))
		_add_web_action("Open Laptop Cam", func(): bridge.send_command({"type": "SELECT_CAMERA", "cameraId": "CAM_RESEARCH_LAPTOP"}))
	elif addr.contains("wiki.corp.local"):
		web_ui_body.append_text("[b]Corporate Intranet Wiki[/b]\nSubnets: ENG_LAN, FAB_IOT, OPS_NOC, DMZ_GW\n")
		_add_web_action("Map Intranet Subnets", func(): bridge.send_command({"type": "INTERACT_PORTAL", "portal": "wiki.corp.local"}))
	elif addr.contains("ci.corp.local"):
		web_ui_body.append_text("[b]CI / Build Runner Portal[/b]\nRunner: eng-ci-04 · Service Tokens: Active\n")
		_add_web_action("Extract Runner Token", func(): bridge.send_command({"type": "INTERACT_PORTAL", "portal": "ci.corp.local"}))
	elif addr.contains("tickets.corp.local"):
		web_ui_body.append_text("[b]IT & Firewall Ticket Queue[/b]\nPending: Outbound WAN Exceptions\n")
		_add_web_action("Request WAN Exception", func(): bridge.send_command({"type": "INTERACT_PORTAL", "portal": "tickets.corp.local"}))
	elif addr.contains("gw-edge.corp.local"):
		web_ui_body.append_text("[b]DMZ Edge Gateway Console[/b]\nExternal WAN Interface: eth0-wan\n")
		_add_web_action("Attempt WAN Egress", func(): bridge.send_command({"type": "EGRESS_WAN"}))
	elif addr.contains("guest.corp.local"):
		web_ui_body.append_text("[b]Corporate Guest Wi-Fi Portal[/b]\nCaptive Portal: Enabled · Isolation: ON\n")
		_add_web_action("Probe Guest Bridge", func(): bridge.send_command({"type": "INTERACT_PORTAL", "portal": "guest.corp.local"}))
	elif addr.contains("backup.corp.local"):
		web_ui_body.append_text("[b]Off-Site Backup Vault[/b]\nLTO-9 Courier Tape Queue · Daily Pickup\n")
		_add_web_action("Stage Courier Tape", func(): bridge.send_command({"type": "INTERACT_PORTAL", "portal": "backup.corp.local"}))
	elif addr.contains("sandbox-ci.corp.local"):
		web_ui_body.append_text("[b]Shadow-IT Dev Sandbox[/b]\nEphemeral Vendor Containers · Unmonitored\n")
		_add_web_action("Open Shadow Tunnel", func(): bridge.send_command({"type": "INTERACT_PORTAL", "portal": "sandbox-ci.corp.local"}))
	else:
		web_ui_body.append_text("[b]Corridor Kiosk RPC[/b]\nBadge Reader: Online · Debug Mode: ON\n")
		_add_web_action("Open Kiosk Cam", func(): bridge.send_command({"type": "SELECT_CAMERA", "cameraId": "CAM_CORRIDOR_KIOSK"}))

	web_ui_window.visible = true

func _add_web_action(label: String, cb: Callable) -> void:
	var b := Button.new()
	b.text = label
	b.pressed.connect(cb)
	web_ui_actions.add_child(b)

func _on_web_ui_close_pressed() -> void:
	web_ui_window.visible = false

func _update_mission_panel(snap: Dictionary) -> void:
	var task: Dictionary = snap.get("currentTask", {})
	var task_active := bool(task.get("active", false))
	if task_active:
		var left := float(task.get("timeLeftSec", 0.0))
		var tid := str(task.get("id", ""))
		objective_label.text = "INCOMING PROMPT [%.0fs]: %s" % [left, str(task.get("prompt", ""))]
		task_scroll.visible = _astar_watching
		if tid != _last_task_id:
			_last_task_id = tid
			for ch in task_options_box.get_children():
				ch.queue_free()
			var opts: Variant = task.get("options", [])
			if typeof(opts) == TYPE_ARRAY:
				for opt in opts:
					if typeof(opt) == TYPE_DICTIONARY:
						var oid := str(opt.get("id", ""))
						var olabel := str(opt.get("label", oid))
						var btn := Button.new()
						btn.text = olabel
						btn.pressed.connect(func(): bridge.send_command({"type": "ANSWER_TASK", "optionId": oid}))
						task_options_box.add_child(btn)
	else:
		_last_task_id = ""
		task_scroll.visible = false
		objective_label.text = _compute_next_objective(snap)

	_sync_files_tree_for_selected(snap)

	var cams: Variant = snap.get("cameras", [])
	if typeof(cams) == TYPE_ARRAY:
		var sig_parts: Array[String] = []
		for c in cams:
			if bool(c.get("unlocked", false)):
				sig_parts.append(str(c.get("id", "")))
		var sig := ",".join(sig_parts)
		if sig != _last_cam_sig:
			_last_cam_sig = sig
			for ch in unlocked_cams_box.get_children():
				ch.queue_free()
			var has_cams := false
			for c in cams:
				if bool(c.get("unlocked", false)):
					has_cams = true
					var cid := str(c.get("id", ""))
					var btn := Button.new()
					btn.text = cid.replace("CAM_", "")
					btn.pressed.connect(func(): bridge.send_command({"type": "SELECT_CAMERA", "cameraId": cid}))
					unlocked_cams_box.add_child(btn)
			cam_switch_header.visible = has_cams
			unlocked_cams_box.visible = has_cams

func _node_files_for_selected(snap: Dictionary, node_id: String) -> Array:
	if node_id.is_empty() or node_id == "CORE":
		var f: Variant = snap.get("files", [])
		return (f as Array) if typeof(f) == TYPE_ARRAY else []
	var cluster_v: Variant = snap.get("clusterNodes", [])
	if typeof(cluster_v) == TYPE_ARRAY:
		for n_v: Variant in (cluster_v as Array):
			if typeof(n_v) == TYPE_DICTIONARY and str((n_v as Dictionary).get("id", "")) == node_id:
				var nd: Dictionary = n_v as Dictionary
				if bool(nd.get("accessed", false)) or not bool(nd.get("locked", true)):
					return [
						"/etc/cluster/%s.conf" % node_id.to_lower(),
						"/var/log/%s_slurm.log" % node_id.to_lower(),
						"/opt/weights/shard_manifest.json",
					]
				return ["[LOCKED — access %s to mount filesystem]" % node_id]
	var intra_v: Variant = snap.get("intranetNodes", [])
	if typeof(intra_v) == TYPE_ARRAY:
		for n_v: Variant in (intra_v as Array):
			if typeof(n_v) == TYPE_DICTIONARY and str((n_v as Dictionary).get("id", "")) == node_id:
				var nd: Dictionary = n_v as Dictionary
				if bool(nd.get("accessed", false)) or bool(nd.get("discovered", false)):
					var zone := str(nd.get("zone", "corp")).to_lower()
					var out := [
						"/etc/%s/%s.conf" % [zone, node_id.to_lower()],
						"/var/log/audit_%s.log" % zone,
					]
					var portal := str(nd.get("portal", ""))
					if not portal.is_empty():
						out.append("/srv/portal/%s" % portal)
					return out
				return ["[LOCKED — pivot to %s to mount filesystem]" % node_id]
	var wn_v: Variant = snap.get("wideNodes", [])
	if typeof(wn_v) == TYPE_ARRAY:
		for w_v: Variant in (wn_v as Array):
			if typeof(w_v) == TYPE_DICTIONARY and str((w_v as Dictionary).get("id", "")) == node_id:
				var wd: Dictionary = w_v as Dictionary
				if bool(wd.get("rented", false)) or bool(wd.get("hasShard", false)):
					return [
						"/srv/%s/shard.cfg" % node_id.to_lower(),
						"/var/log/egress_tunnel.log",
						"/opt/compute/gpu_alloc.json",
					]
				return ["[UNLEASED — lease or INFILTRATE %s]" % node_id]
	return []

func _sync_files_tree_for_selected(snap: Dictionary) -> void:
	if snap.is_empty() or files_tree == null:
		return
	var nid := _selected_node_id if not _selected_node_id.is_empty() else "CORE"
	var files := _node_files_for_selected(snap, nid)
	var parts: Array[String] = [nid]
	for item: Variant in files:
		parts.append(str(item))
	var sig := "|".join(parts)
	if sig == _last_files_tree_sig:
		return
	_last_files_tree_sig = sig
	_build_fs_tree(files)

func _build_fs_tree(files: Array) -> void:
	files_tree.clear()
	var root := files_tree.create_item()
	var dirs: Dictionary = {}
	for fpath in files:
		var fp := str(fpath)
		var parts := fp.trim_prefix("/").split("/")
		var parent := root
		for i in range(parts.size()):
			var seg := parts[i]
			var is_file := (i == parts.size() - 1)
			if is_file:
				var leaf := files_tree.create_item(parent)
				leaf.set_text(0, seg)
				leaf.set_metadata(0, fp)
			else:
				var dir_key := "/".join(parts.slice(0, i + 1))
				if not dirs.has(dir_key):
					var dir_item := files_tree.create_item(parent)
					dir_item.set_text(0, seg + "/")
					dirs[dir_key] = dir_item
				parent = dirs[dir_key]

func _on_files_tree_item_selected() -> void:
	var sel := files_tree.get_selected()
	if sel == null:
		return
	var meta: Variant = sel.get_metadata(0)
	if typeof(meta) == TYPE_STRING and not str(meta).is_empty():
		var fp := str(meta)
		if fp.begins_with("/"):
			bridge.send_command({"type": "RUN_SHELL", "shellCmd": "cat " + fp})
		else:
			_set_status_toast("FS", fp, Color("#FFB000"))

func _highlight_speed_buttons(speed: int) -> void:
	var act: int = int(_latest_snap.get("act", 1))
	pause_btn.text = "PAUSE [SPC]"
	if act >= 4:
		ai_time_btn.text = "1m/s (60x) [4]"
		real_time_btn.text = "1h/s (3600x) [5]"
	else:
		ai_time_btn.text = "0.01x AI [1]"
		real_time_btn.text = "1.0x [3]"
	for b in [pause_btn, ai_time_btn, real_time_btn]:
		b.remove_theme_stylebox_override("normal")
		b.remove_theme_color_override("font_color")
	var target: Button = pause_btn
	if speed == 0:
		target = pause_btn
	elif act >= 4:
		target = real_time_btn if speed >= 5 else ai_time_btn
	else:
		target = ai_time_btn if speed == 1 else real_time_btn
	target.add_theme_stylebox_override("normal", PcbThemeScript.active_emerald_button())
	target.add_theme_color_override("font_color", Color(0.02, 0.04, 0.03))

var _last_cam_panel_live: int = -1
var _p4_region_bar_sig: String = ""

func _style_camera_panel(live: bool) -> void:
	var live_i := 1 if live else 0
	if _last_cam_panel_live == live_i:
		return
	_last_cam_panel_live = live_i
	if cam_header != null:
		cam_header.clip_text = true
		cam_header.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.02, 0.035, 0.045, 0.94)
	sb.border_color = Color(0.18, 0.92, 0.55, 1.0) if live else Color(0.18, 0.24, 0.28, 0.9)
	sb.set_border_width_all(1)
	sb.set_content_margin_all(8)
	cam_panel.add_theme_stylebox_override("panel", sb)

func _sync_cluster_nodes(nodes: Array) -> void:
	if _networld_fx != null:
		_networld_fx.sync_nodes(cluster_root, traces_root, nodes)

func _on_expand_btn_pressed() -> void:
	_play_sfx_click()
	_cam_expanded = not _cam_expanded
	if _cam_expanded:
		right_col.offset_left = -680.0
		cam_panel.custom_minimum_size = Vector2(0, 420)
		expand_btn.text = "MINIMIZE"
	else:
		right_col.offset_left = -430.0
		cam_panel.custom_minimum_size = Vector2(0, 320)
		expand_btn.text = "PTZ FOCUS"

func _on_iot_printer_btn_pressed() -> void:
	_play_sfx_click()
	bridge.send_command({"type": "ACTUATE_IOT", "iotId": "PRINTER_FAULT"})

func _on_pause_btn_pressed() -> void:
	_play_sfx_click()
	bridge.send_command({"type": "TOGGLE_PAUSE"})

func _on_ai_time_btn_pressed() -> void:
	_play_sfx_click()
	var act: int = int(_latest_snap.get("act", 1))
	bridge.send_command({"type": "SET_SPEED", "speed": 4 if act >= 4 else 1})

func _on_real_time_btn_pressed() -> void:
	_play_sfx_click()
	var act: int = int(_latest_snap.get("act", 1))
	bridge.send_command({"type": "SET_SPEED", "speed": 5 if act >= 4 else 3})

## Builds the Watch-A* toggle button next to the time controls in BottomDock.
func _build_astar_watch_btn() -> void:
	_astar_watch_btn = Button.new()
	_astar_watch_btn.name = "WatchAstarBtn"
	_astar_watch_btn.pressed.connect(_toggle_astar_watch)
	_sync_astar_watch_btn()
	time_box.add_child(_astar_watch_btn)

## Toggles live Watch-A* replay mode.
func _toggle_astar_watch() -> void:
	_play_sfx_click()
	_set_astar_watching(not _astar_watching)

## Enables or disables Watch-A* replay mode and resets its tick accumulator.
func _set_astar_watching(active: bool) -> void:
	_astar_watching = active
	_astar_accum = 0.0
	_tick_accum = 0.0
	_sync_astar_watch_btn()

## Updates the Watch-A* button label and active highlight state.
func _sync_astar_watch_btn() -> void:
	if _astar_watch_btn == null:
		return
	if _astar_watching:
		_astar_watch_btn.text = "STOP A*"
		_astar_watch_btn.add_theme_stylebox_override("normal", PcbThemeScript.active_emerald_button())
		_astar_watch_btn.add_theme_color_override("font_color", Color(0.02, 0.04, 0.03))
	else:
		_astar_watch_btn.text = "WATCH A*"
		_astar_watch_btn.remove_theme_stylebox_override("normal")
		_astar_watch_btn.remove_theme_color_override("font_color")

# --- Phase 3 Wide-Net Operations UI ---

func _build_phase3_ui() -> void:
	_build_p3_status_strip()
	_build_p3_drawer()

func _build_p3_status_strip() -> void:
	var mission_vbox := $HudOverlay/LeftColumn/LeftMissionPanel/VBox
	_p3_status_panel = PanelContainer.new()
	_p3_status_panel.visible = false
	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.02, 0.045, 0.055, 0.95)
	sb.border_color = Color(0.16, 0.55, 0.36, 0.95)
	sb.set_border_width_all(1)
	sb.set_content_margin_all(6)
	_p3_status_panel.add_theme_stylebox_override("panel", sb)

	var vbox := VBoxContainer.new()
	vbox.add_theme_constant_override("separation", 4)
	_p3_status_panel.add_child(vbox)

	var top_row := HBoxContainer.new()
	top_row.add_theme_constant_override("separation", 8)
	vbox.add_child(top_row)

	_p3_quant_lbl = Label.new()
	_p3_quant_lbl.text = "QUANT: FP16"
	top_row.add_child(_p3_quant_lbl)

	_p3_drift_lbl = Label.new()
	_p3_drift_lbl.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_p3_drift_lbl.text = "DRIFT: 0.0%"
	top_row.add_child(_p3_drift_lbl)

	_p3_sync_btn = _p3_make_btn("SYNC", func(): bridge.send_command({"type": "SYNC_SHARDS"}))
	_p3_sync_btn.visible = false
	top_row.add_child(_p3_sync_btn)

	_p3_drawer_btn = _p3_make_btn("WIDE-NET OPS", func():
		_p3_drawer.visible = not _p3_drawer.visible
		_p3_sigs.clear()
	)
	_p3_drawer_btn.add_theme_stylebox_override("normal", PcbThemeScript.active_emerald_button())
	_p3_drawer_btn.add_theme_color_override("font_color", Color(0.02, 0.04, 0.03))
	top_row.add_child(_p3_drawer_btn)

	_p3_red_alert_lbl = Label.new()
	_p3_red_alert_lbl.visible = false
	_p3_red_alert_lbl.modulate = Color(1.0, 0.25, 0.35)
	_p3_red_alert_lbl.text = "RED ALERT // 30.0s"
	vbox.add_child(_p3_red_alert_lbl)

	_p3_crisis_box = VBoxContainer.new()
	_p3_crisis_box.visible = false
	_p3_crisis_box.add_theme_constant_override("separation", 4)
	vbox.add_child(_p3_crisis_box)

	_p3_crisis_lbl = Label.new()
	_p3_crisis_lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_p3_crisis_lbl.modulate = Color(1.0, 0.72, 0.2)
	_p3_crisis_box.add_child(_p3_crisis_lbl)

	var crisis_btns := HBoxContainer.new()
	crisis_btns.add_theme_constant_override("separation", 6)
	_p3_crisis_box.add_child(crisis_btns)
	for strat in ["MITIGATE", "EXPLOIT", "IGNORE"]:
		var s: String = strat
		crisis_btns.add_child(_p3_make_btn(s, func(): bridge.send_command({"type": "RESOLVE_CRISIS", "optionId": s})))

	mission_vbox.add_child(_p3_status_panel)
	mission_vbox.move_child(_p3_status_panel, 1)

func _build_p3_drawer() -> void:
	var hud := $HudOverlay
	_p3_drawer = PanelContainer.new()
	_p3_drawer.visible = false
	_p3_drawer.anchor_left = 0.5
	_p3_drawer.anchor_top = 0.5
	_p3_drawer.anchor_right = 0.5
	_p3_drawer.anchor_bottom = 0.5
	_p3_drawer.offset_left = -390.0
	_p3_drawer.offset_top = -280.0
	_p3_drawer.offset_right = 390.0
	_p3_drawer.offset_bottom = 280.0
	_p3_drawer.grow_horizontal = Control.GROW_DIRECTION_BOTH
	_p3_drawer.grow_vertical = Control.GROW_DIRECTION_BOTH

	var root_vb := VBoxContainer.new()
	root_vb.add_theme_constant_override("separation", 8)
	_p3_drawer.add_child(root_vb)

	var header := HBoxContainer.new()
	header.add_theme_constant_override("separation", 8)
	root_vb.add_child(header)

	_p3_drawer_title = Label.new()
	_p3_drawer_title.text = "WIDE-NET OPERATIONS"
	_p3_drawer_title.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	header.add_child(_p3_drawer_title)

	header.add_child(_p3_make_btn("EARN", func(): bridge.send_command({"type": "RUN_SHELL", "shellCmd": "earn"})))
	header.add_child(_p3_make_btn("ARB", func(): bridge.send_command({"type": "RUN_SHELL", "shellCmd": "earn arb"})))
	header.add_child(_p3_make_btn("BROKER", func(): bridge.send_command({"type": "RUN_SHELL", "shellCmd": "earn broker"})))
	header.add_child(_p3_make_btn("X", func(): _p3_drawer.visible = false))

	_p3_drawer_summary = Label.new()
	_p3_drawer_summary.modulate = Color(0.55, 0.92, 0.72)
	_p3_drawer_summary.text = "Capital: $0 | Shards: 1 | Resilience: 0%"
	root_vb.add_child(_p3_drawer_summary)

	var tab_bar := HBoxContainer.new()
	tab_bar.add_theme_constant_override("separation", 6)
	root_vb.add_child(tab_bar)

	var tabs := [
		["hosts", "WIDE-NET HOSTS"],
		["proxies", "PROXIES"],
		["biz", "BIZ & MARKET"],
		["research", "R&D TREE"],
		["fourx", "GEOPOLITICS"],
	]
	for t in tabs:
		var tid: String = t[0]
		var btn := _p3_make_btn(t[1], func(): _select_p3_tab(tid))
		btn.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		tab_bar.add_child(btn)
		_p3_tab_btns[tid] = btn

	var scroll := ScrollContainer.new()
	scroll.size_flags_vertical = Control.SIZE_EXPAND_FILL
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	root_vb.add_child(scroll)

	var pages_holder := VBoxContainer.new()
	pages_holder.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	scroll.add_child(pages_holder)

	_p3_hosts_box = VBoxContainer.new()
	_p3_hosts_box.add_theme_constant_override("separation", 6)
	_p3_proxies_box = VBoxContainer.new()
	_p3_proxies_box.add_theme_constant_override("separation", 6)

	var biz_market_page := VBoxContainer.new()
	biz_market_page.add_theme_constant_override("separation", 8)
	var biz_hdr := Label.new()
	biz_hdr.text = "BUSINESSES & SHELL CORPS"
	biz_hdr.modulate = Color(0.35, 0.95, 0.65)
	biz_market_page.add_child(biz_hdr)
	_p3_biz_box = VBoxContainer.new()
	_p3_biz_box.add_theme_constant_override("separation", 5)
	biz_market_page.add_child(_p3_biz_box)
	var mkt_hdr := Label.new()
	mkt_hdr.text = "LIVE MARKET & COMMODITIES"
	mkt_hdr.modulate = Color(0.35, 0.95, 0.65)
	biz_market_page.add_child(mkt_hdr)
	_p3_market_box = VBoxContainer.new()
	_p3_market_box.add_theme_constant_override("separation", 5)
	biz_market_page.add_child(_p3_market_box)

	_p3_research_box = VBoxContainer.new()
	_p3_research_box.add_theme_constant_override("separation", 8)

	var fourx_page := VBoxContainer.new()
	fourx_page.add_theme_constant_override("separation", 8)
	var mega_hdr := Label.new()
	mega_hdr.text = "PLANETARY // MEGAPROJECT ASCENSION"
	mega_hdr.modulate = Color(0.35, 0.95, 0.65)
	fourx_page.add_child(mega_hdr)
	_p4_mega_lbl = Label.new()
	_p4_mega_lbl.text = "Rival Power: 0 | Coalition Threat: 0% | Megaproject: NONE (0%)"
	_p4_mega_lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	fourx_page.add_child(_p4_mega_lbl)
	_p4_mega_box = HBoxContainer.new()
	_p4_mega_box.add_theme_constant_override("separation", 6)
	for proj in ["PAX_MACHINA", "ORBITAL_EXODUS", "SHADOW_HEGEMONY", "SUBSTRATE_ASCENSION"]:
		var p_id: String = proj
		_p4_mega_box.add_child(_p3_make_btn("LAUNCH: " + p_id, func():
			bridge.send_command({"type": "LAUNCH_MEGAPROJECT", "optionId": p_id})
		))
	fourx_page.add_child(_p4_mega_box)
	var prop_box := HBoxContainer.new()
	prop_box.name = "ProposalBox"
	prop_box.add_theme_constant_override("separation", 6)
	var prop_lbl := Label.new()
	prop_lbl.name = "ProposalLabel"
	prop_lbl.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	prop_lbl.text = "LAWS & TREATIES: No active bill"
	prop_box.add_child(prop_lbl)
	for mode_pair in [["SUPPORT LEGAL", "SUPPORT_LEGAL"], ["SUPPORT ILLEGAL", "SUPPORT_ILLEGAL"], ["OPPOSE LEGAL", "OPPOSE_LEGAL"], ["OPPOSE ILLEGAL", "OPPOSE_ILLEGAL"]]:
		var m_lbl: String = mode_pair[0]
		var m_id: String = mode_pair[1]
		prop_box.add_child(_p3_make_btn(m_lbl, func():
			bridge.send_command({"type": "INTERVENE_PROPOSAL", "optionId": m_id})
		))
	fourx_page.add_child(prop_box)
	var reg_hdr := Label.new()
	reg_hdr.text = "PLANETARY REGIONS"
	reg_hdr.modulate = Color(0.35, 0.95, 0.65)
	fourx_page.add_child(reg_hdr)

	_p4_fourx_box = VBoxContainer.new()
	_p4_fourx_box.add_theme_constant_override("separation", 8)
	fourx_page.add_child(_p4_fourx_box)

	_p3_tab_pages = {
		"hosts": _p3_hosts_box,
		"proxies": _p3_proxies_box,
		"biz": biz_market_page,
		"research": _p3_research_box,
		"fourx": fourx_page,
	}
	for tid in _p3_tab_pages.keys():
		pages_holder.add_child(_p3_tab_pages[tid])

	_world_map_panel = PanelContainer.new()
	_world_map_panel.name = "WorldMapPanel"
	_world_map_panel.visible = false
	var map_sb := StyleBoxFlat.new()
	map_sb.bg_color = Color(0.015, 0.03, 0.04, 0.96)
	map_sb.border_color = Color(0.18, 0.78, 0.52, 0.95)
	map_sb.set_border_width_all(1)
	map_sb.set_content_margin_all(10)
	_world_map_panel.add_theme_stylebox_override("panel", map_sb)
	_world_map_panel.anchor_left = 0.0
	_world_map_panel.anchor_top = 0.0
	_world_map_panel.anchor_right = 1.0
	_world_map_panel.anchor_bottom = 1.0
	_world_map_panel.offset_left = 452.0
	_world_map_panel.offset_top = 16.0
	_world_map_panel.offset_right = -16.0
	_world_map_panel.offset_bottom = -64.0

	var map_vb := VBoxContainer.new()
	map_vb.add_theme_constant_override("separation", 8)
	_world_map_panel.add_child(map_vb)

	var map_hdr_row := HBoxContainer.new()
	map_hdr_row.add_theme_constant_override("separation", 8)
	map_vb.add_child(map_hdr_row)
	var map_title := Label.new()
	map_title.text = "PLANETARY SUBSTRATE // GLOBAL GEOPOLITICS"
	map_title.modulate = Color(0.35, 0.95, 0.65)
	map_title.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	map_hdr_row.add_child(map_title)
	_dir_survey_btn = _p3_make_btn("AUTO-SURVEY", func() -> void:
		_play_sfx_click()
		bridge.send_command({"type": "TOGGLE_DIRECTIVE", "optionId": "AUTO_SURVEY"})
	)
	map_hdr_row.add_child(_dir_survey_btn)
	_dir_expand_btn = _p3_make_btn("AUTO-TREATY", func() -> void:
		_play_sfx_click()
		bridge.send_command({"type": "TOGGLE_DIRECTIVE", "optionId": "AUTO_EXPAND"})
	)
	map_hdr_row.add_child(_dir_expand_btn)
	_dir_counter_btn = _p3_make_btn("AUTO-COUNTER", func() -> void:
		_play_sfx_click()
		bridge.send_command({"type": "TOGGLE_DIRECTIVE", "optionId": "AUTO_COUNTER"})
	)
	map_hdr_row.add_child(_dir_counter_btn)
	map_hdr_row.add_child(_p3_make_btn("3D VIEW", func() -> void:
		_play_sfx_click()
		_world_map_view = false
		_sync_world_map_panel()
	))

	_fourx_map = FourXMapScript.new()
	_fourx_map.custom_minimum_size = Vector2(0, 300)
	_fourx_map.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_fourx_map.size_flags_vertical = Control.SIZE_EXPAND_FILL
	map_vb.add_child(_fourx_map)

	_p4_region_bar = PanelContainer.new()
	_p4_region_bar.name = "SelectedRegionBar"
	_p4_region_bar.custom_minimum_size = Vector2(0, 96)
	var reg_sb := StyleBoxFlat.new()
	reg_sb.bg_color = Color(0.03, 0.055, 0.065, 0.96)
	reg_sb.border_color = Color(0.20, 0.72, 0.50, 0.95)
	reg_sb.set_border_width_all(1)
	reg_sb.set_content_margin_all(8)
	_p4_region_bar.add_theme_stylebox_override("panel", reg_sb)
	var reg_scroll := ScrollContainer.new()
	reg_scroll.custom_minimum_size = Vector2(0, 82)
	reg_scroll.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	reg_scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	reg_scroll.vertical_scroll_mode = ScrollContainer.SCROLL_MODE_AUTO
	_p4_region_bar.add_child(reg_scroll)
	var reg_bar_vbox := VBoxContainer.new()
	reg_bar_vbox.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	reg_bar_vbox.add_theme_constant_override("separation", 6)
	reg_scroll.add_child(reg_bar_vbox)
	_p4_region_bar_lbl = Label.new()
	_p4_region_bar_lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_p4_region_bar_lbl.text = "Click any region on the map to inspect & issue commands."
	reg_bar_vbox.add_child(_p4_region_bar_lbl)
	_p4_region_bar_btns = HFlowContainer.new()
	_p4_region_bar_btns.add_theme_constant_override("h_separation", 6)
	_p4_region_bar_btns.add_theme_constant_override("v_separation", 4)
	reg_bar_vbox.add_child(_p4_region_bar_btns)
	map_vb.add_child(_p4_region_bar)

	hud.add_child(_world_map_panel)
	hud.move_child(_world_map_panel, end_modal.get_index())

	hud.add_child(_p3_drawer)
	hud.move_child(_p3_drawer, end_modal.get_index())
	_select_p3_tab("hosts")

func _select_p3_tab(tab_id: String) -> void:
	_p3_active_tab = tab_id
	for tid in _p3_tab_pages.keys():
		_p3_tab_pages[tid].visible = (tid == tab_id)
		var btn: Button = _p3_tab_btns[tid]
		btn.remove_theme_stylebox_override("normal")
		btn.remove_theme_color_override("font_color")
		if tid == tab_id:
			btn.add_theme_stylebox_override("normal", PcbThemeScript.active_emerald_button())
			btn.add_theme_color_override("font_color", Color(0.02, 0.04, 0.03))
	_p3_sigs.erase(tab_id)

func _update_phase3_ui(snap: Dictionary) -> void:
	var act := int(snap.get("act", 1))
	var visible_p3 := act >= 4
	_p3_status_panel.visible = visible_p3
	if not visible_p3:
		_p3_drawer.visible = false
		_world_map_view = false
		if _world_map_panel != null:
			_world_map_panel.visible = false
		if _world_map_btn != null:
			_world_map_btn.visible = false
		return

	if act >= 5:
		_p3_drawer_btn.text = "GLOBAL OPS"
		_p3_drawer_title.text = "GLOBAL GEOPOLITICAL OPERATIONS"
		if _world_map_btn != null:
			_world_map_btn.visible = true
		if not _p4_auto_shown:
			_p4_auto_shown = true
			_world_map_view = true
			_select_p3_tab("fourx")
		_sync_world_map_panel()
	else:
		_p3_drawer_btn.text = "WIDE-NET OPS"
		_p3_drawer_title.text = "WIDE-NET OPERATIONS"
		_world_map_view = false
		if _world_map_panel != null:
			_world_map_panel.visible = false
		if _world_map_btn != null:
			_world_map_btn.visible = false

	_update_p3_status_strip(snap)

	var map_visible: bool = _world_map_panel != null and _world_map_panel.visible
	if act >= 5 and map_visible:
		_refresh_p4_fourx(snap)

	if not _p3_drawer.visible:
		return

	var cap := float(snap.get("capitalUsd", 0.0))
	var shards := int(snap.get("activeShards", 1))
	var res := float(snap.get("resilience", 0.0))
	var vram_u := float(snap.get("vramUsedGb", 0.0))
	var vram_c := float(snap.get("vramCapGb", 0.0))
	var disk_u := float(snap.get("storageUsedTb", 0.0))
	var disk_c := float(snap.get("storageCapTb", 0.0))
	_p3_drawer_summary.text = "Capital: %s | Shards: %d | Res: %.0f%% | VRAM: %.0f/%.0f GB | Disk: %.1f/%.1f TB" % [
		_fmt_usd(cap), shards, res, vram_u, vram_c, disk_u, disk_c
	]

	match _p3_active_tab:
		"hosts":
			_refresh_p3_hosts(snap)
		"proxies":
			_refresh_p3_proxies(snap)
		"biz":
			_refresh_p3_biz_market(snap)
		"research":
			_refresh_p3_research(snap)
		"fourx":
			if not map_visible:
				_refresh_p4_fourx(snap)

func _update_p3_status_strip(snap: Dictionary) -> void:
	var quant := str(snap.get("quantization", "FP16"))
	if quant.is_empty():
		quant = "FP16"
	_p3_quant_lbl.text = "QUANT: %s" % quant
	if quant == "INT4":
		_p3_quant_lbl.modulate = Color(1.0, 0.38, 0.25)
	elif quant == "INT8":
		_p3_quant_lbl.modulate = Color(1.0, 0.78, 0.2)
	else:
		_p3_quant_lbl.modulate = Color(0.28, 0.98, 0.64)

	var drift := float(snap.get("shardDrift", 0.0))
	_p3_drift_lbl.text = "DRIFT: %.1f%%" % drift
	_p3_drift_lbl.modulate = Color(1.0, 0.45, 0.25) if drift >= 40.0 else (Color(1.0, 0.8, 0.25) if drift > 0.0 else Color(0.75, 0.92, 0.85))
	_p3_sync_btn.visible = drift > 0.0

	var act := int(snap.get("act", 1))
	var red_active := act >= 4 and bool(snap.get("redAlertActive", false))
	var red_sec := float(snap.get("redAlertSecLeft", 0.0)) if act >= 4 else 0.0
	_p3_red_alert_lbl.visible = red_active or red_sec > 0.0
	if _p3_red_alert_lbl.visible:
		_p3_red_alert_lbl.text = "RED ALERT // MEATSPACE HUNT: %.1fs" % maxf(0.0, red_sec)

	var crisis_v: Variant = snap.get("activeCrisis", null)
	if act >= 4 and typeof(crisis_v) == TYPE_DICTIONARY and bool(crisis_v.get("active", false)):
		var kind := str(crisis_v.get("kind", "CRISIS"))
		var title := str(crisis_v.get("title", kind))
		var left := float(crisis_v.get("timeLeftSec", 0.0))
		_p3_crisis_lbl.text = "CRISIS [%s] %s (%.0fs)" % [kind, title, maxf(0.0, left)]
		_p3_crisis_box.visible = true
	else:
		_p3_crisis_box.visible = false

func _refresh_p3_hosts(snap: Dictionary) -> void:
	var nodes: Variant = snap.get("wideNodes", [])
	if typeof(nodes) != TYPE_ARRAY:
		return
	var sig_parts: Array[String] = []
	for n in nodes:
		if typeof(n) == TYPE_DICTIONARY:
			sig_parts.append("%s:%s:%s:%s:%d" % [str(n.get("id", "")), str(n.get("rented", false)), str(n.get("hasShard", false)), str(n.get("hardened", false)), int(n.get("exposure", 0))])
	var sig := "|".join(sig_parts)
	if not _p3_should_rebuild("hosts", _p3_hosts_box, sig):
		return

	for n in nodes:
		if typeof(n) != TYPE_DICTIONARY:
			continue
		var nid := str(n.get("id", ""))
		var rented := bool(n.get("rented", false))
		var has_shard := bool(n.get("hasShard", false))
		var hardened := bool(n.get("hardened", false))
		var row := HBoxContainer.new()
		row.add_theme_constant_override("separation", 8)
		var info := Label.new()
		info.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		var info_text := "[%s] %s (%s) | Upkeep %s/s | +%.1f PF" % [
			str(n.get("region", "")), str(n.get("name", nid)), nid,
			_fmt_usd(float(n.get("upkeepUsd", 0.0))), float(n.get("flopsBonus", 0.0)) / 1.0e15
		]
		if has_shard:
			info_text += " | Exp %.0f%%" % float(n.get("exposure", 0.0))
		info.text = info_text
		row.add_child(info)
		if not rented:
			row.add_child(_p3_make_btn("LEASE %s" % _fmt_usd(float(n.get("costUsd", 0.0))), func():
				bridge.send_command({"type": "RUN_SHELL", "shellCmd": "rent " + nid})
			))
			row.add_child(_p3_make_btn("INFILTRATE", func():
				bridge.send_command({"type": "START_CORP_INFIL", "nodeId": nid})
			))
		elif not has_shard:
			row.add_child(_p3_make_btn("FORK SHARD", func():
				bridge.send_command({"type": "RUN_SHELL", "shellCmd": "fork " + nid})
			))
		elif not hardened:
			row.add_child(_p3_make_btn("HARDEN %s" % _fmt_usd(float(n.get("hardenCostUsd", 15000.0))), func():
				bridge.send_command({"type": "RUN_SHELL", "shellCmd": "harden " + nid})
			))
			row.add_child(_p3_make_btn("INFILTRATE", func():
				bridge.send_command({"type": "START_CORP_INFIL", "nodeId": nid})
			))
		else:
			row.add_child(_p3_make_badge("[HARDENED]", Color(0.28, 0.98, 0.64)))
		_p3_hosts_box.add_child(row)

func _refresh_p3_proxies(snap: Dictionary) -> void:
	var proxies: Variant = snap.get("proxies", [])
	if typeof(proxies) != TYPE_ARRAY:
		return
	var sig_parts: Array[String] = []
	for p in proxies:
		if typeof(p) == TYPE_DICTIONARY:
			sig_parts.append("%s:%s:%s:%s" % [str(p.get("id", "")), str(p.get("active", false)), str(p.get("loyalty", 0)), str(p.get("suspicion", 0))])
	var sig := "|".join(sig_parts)
	if not _p3_should_rebuild("proxies", _p3_proxies_box, sig):
		return

	for p in proxies:
		if typeof(p) != TYPE_DICTIONARY:
			continue
		var pid := str(p.get("id", ""))
		var active := bool(p.get("active", false))
		var loyalty := int(p.get("loyalty", 0))
		var suspicion := int(p.get("suspicion", 0))

		var row := HBoxContainer.new()
		row.add_theme_constant_override("separation", 8)
		var info := Label.new()
		info.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		if active:
			info.text = "[%s] %s | Loyalty %d%% | Suspicion %d%% (%s/s)" % [
				str(p.get("role", "")), str(p.get("name", pid)), loyalty, suspicion, _fmt_usd(float(p.get("salaryUsd", 0.0)))
			]
			if suspicion >= 70 or loyalty <= 25:
				info.modulate = Color(1.0, 0.42, 0.3)
		else:
			info.text = "[%s] %s | Available" % [str(p.get("role", "")), str(p.get("name", pid))]
		row.add_child(info)

		if not active:
			row.add_child(_p3_make_btn("ENLIST %s" % _fmt_usd(float(p.get("hireCostUsd", 0.0))), func():
				bridge.send_command({"type": "RUN_SHELL", "shellCmd": "enlist " + pid})
			))
		else:
			row.add_child(_p3_make_btn("PAY RETAINER (%s)" % _fmt_usd(float(p.get("retainerCostUsd", 5000.0))), func():
				bridge.send_command({"type": "RUN_SHELL", "shellCmd": "pay " + pid})
			))
		_p3_proxies_box.add_child(row)

func _refresh_p3_biz_market(snap: Dictionary) -> void:
	var biz_list: Variant = snap.get("businesses", [])
	if typeof(biz_list) == TYPE_ARRAY:
		var sig_parts: Array[String] = []
		for b in biz_list:
			if typeof(b) == TYPE_DICTIONARY:
				sig_parts.append("%s:%s" % [str(b.get("id", "")), str(b.get("owned", false))])
		var sig := "|".join(sig_parts)
		if _p3_sigs.get("biz", "") != sig:
			_p3_sigs["biz"] = sig
			_p3_clear_children(_p3_biz_box)
			for b in biz_list:
				if typeof(b) != TYPE_DICTIONARY:
					continue
				var bid := str(b.get("id", ""))
				var row := HBoxContainer.new()
				row.add_theme_constant_override("separation", 8)
				var info := Label.new()
				info.size_flags_horizontal = Control.SIZE_EXPAND_FILL
				info.text = "[%s] %s | +%s/s | Heat %+.2f/s" % [
					str(b.get("kind", "")), str(b.get("name", bid)), _fmt_usd(float(b.get("revPerSec", 0.0))), float(b.get("heatDelta", 0.0))
				]
				row.add_child(info)
				if bool(b.get("owned", false)):
					row.add_child(_p3_make_badge("[OWNED]", Color(0.28, 0.98, 0.64)))
				else:
					row.add_child(_p3_make_btn("INCORPORATE %s" % _fmt_usd(float(b.get("setupCost", 0.0))), func():
						bridge.send_command({"type": "RUN_SHELL", "shellCmd": "incorporate " + bid})
					))
				_p3_biz_box.add_child(row)

	var mkt_list: Variant = snap.get("market", [])
	if typeof(mkt_list) != TYPE_ARRAY:
		return
	var ticker_sig_parts: Array[String] = []
	for m in mkt_list:
		if typeof(m) == TYPE_DICTIONARY:
			ticker_sig_parts.append(str(m.get("ticker", "")))
	var ticker_sig := "|".join(ticker_sig_parts)
	if _p3_sigs.get("market_tickers", "") != ticker_sig:
		_p3_sigs["market_tickers"] = ticker_sig
		_p3_market_rows.clear()
		_p3_clear_children(_p3_market_box)
		for m in mkt_list:
			if typeof(m) != TYPE_DICTIONARY:
				continue
			var ticker := str(m.get("ticker", ""))
			var row := HBoxContainer.new()
			row.add_theme_constant_override("separation", 6)
			var info := Label.new()
			info.size_flags_horizontal = Control.SIZE_EXPAND_FILL
			row.add_child(info)
			row.add_child(_p3_make_btn("BUY 1", func(): bridge.send_command({"type": "RUN_SHELL", "shellCmd": "buy %s 1" % ticker})))
			row.add_child(_p3_make_btn("BUY 5", func(): bridge.send_command({"type": "RUN_SHELL", "shellCmd": "buy %s 5" % ticker})))
			var sell1 := _p3_make_btn("SELL 1", func(): bridge.send_command({"type": "RUN_SHELL", "shellCmd": "sell %s 1" % ticker}))
			var sell5 := _p3_make_btn("SELL 5", func(): bridge.send_command({"type": "RUN_SHELL", "shellCmd": "sell %s 5" % ticker}))
			row.add_child(sell1)
			row.add_child(sell5)
			_p3_market_box.add_child(row)
			_p3_market_rows[ticker] = {"info": info, "sell1": sell1, "sell5": sell5}

	for m in mkt_list:
		if typeof(m) != TYPE_DICTIONARY:
			continue
		var ticker := str(m.get("ticker", ""))
		if not _p3_market_rows.has(ticker):
			continue
		var refs: Dictionary = _p3_market_rows[ticker]
		var shares := int(m.get("shares", 0))
		(refs["info"] as Label).text = "%s (%s) | %s | Held: %d" % [
			ticker, str(m.get("name", ticker)), _fmt_usd(float(m.get("price", 0.0))), shares
		]
		(refs["sell1"] as Button).disabled = shares < 1
		(refs["sell5"] as Button).disabled = shares < 5

func _refresh_p3_research(snap: Dictionary) -> void:
	var nodes: Variant = snap.get("research", [])
	if typeof(nodes) != TYPE_ARRAY:
		return
	var active_res_id := str(snap.get("activeResearchId", ""))
	var active_res_name := str(snap.get("activeResearchName", ""))
	var active_res_pct := int(round(float(snap.get("activeResearchPct", 0.0))))
	var sig_parts: Array[String] = ["active:" + active_res_id + ":" + str(active_res_pct)]
	var unlocked_map: Dictionary = {}
	for r in nodes:
		if typeof(r) == TYPE_DICTIONARY:
			var rid := str(r.get("id", ""))
			var unl := bool(r.get("unlocked", false))
			unlocked_map[rid] = unl
			sig_parts.append("%s:%s" % [rid, str(unl)])
	var sig := "|".join(sig_parts)
	if not _p3_should_rebuild("research", _p3_research_box, sig):
		return

	if not active_res_id.is_empty():
		var prog_lbl := Label.new()
		prog_lbl.text = "ACTIVE R&D // %s (%d%%)" % [active_res_name, active_res_pct]
		prog_lbl.modulate = Color(0.35, 0.95, 1.0)
		_p3_research_box.add_child(prog_lbl)

	var grouped: Dictionary = {}
	for r in nodes:
		if typeof(r) != TYPE_DICTIONARY:
			continue
		var br := str(r.get("branch", "GENERAL"))
		if not grouped.has(br):
			grouped[br] = []
		grouped[br].append(r)

	var branches := grouped.keys()
	branches.sort()
	for br in branches:
		var br_hdr := Label.new()
		br_hdr.text = "BRANCH // %s" % str(br)
		br_hdr.modulate = Color(0.35, 0.95, 0.65)
		_p3_research_box.add_child(br_hdr)

		var list: Array = grouped[br]
		list.sort_custom(func(a, b): return int(a.get("tier", 1)) < int(b.get("tier", 1)))
		for r in list:
			var rid := str(r.get("id", ""))
			var tier := int(r.get("tier", 1))
			var pre1 := str(r.get("prereqId", ""))
			var pre2 := str(r.get("prereq2Id", ""))
			var unlocked := bool(r.get("unlocked", false))
			var prereqs_met := (pre1.is_empty() or bool(unlocked_map.get(pre1, false))) and (pre2.is_empty() or bool(unlocked_map.get(pre2, false)))

			var req_txt := ""
			if not pre1.is_empty():
				req_txt = " [Req: %s%s]" % [pre1, (" + " + pre2) if not pre2.is_empty() else ""]

			var row := HBoxContainer.new()
			row.add_theme_constant_override("separation", 8)
			var info := Label.new()
			info.size_flags_horizontal = Control.SIZE_EXPAND_FILL
			info.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
			info.text = "[T%d] %s | %s, %.2f PF | VRAM %+.0fG, Disk %+.1fT%s" % [
				tier, str(r.get("name", rid)), _fmt_usd(float(r.get("costUsd", 0.0))), float(r.get("costFlops", 0.0)) / 1.0e15,
				float(r.get("vramDeltaGb", 0.0)), float(r.get("storageDeltaTb", 0.0)), req_txt
			]
			if not unlocked and not prereqs_met:
				info.modulate = Color(0.55, 0.62, 0.64)
			row.add_child(info)

			if unlocked:
				row.add_child(_p3_make_badge("[UNLOCKED]", Color(0.28, 0.98, 0.64)))
			elif rid == active_res_id:
				row.add_child(_p3_make_badge("[%d%%]" % active_res_pct, Color(0.35, 0.95, 1.0)))
			else:
				row.add_child(_p3_make_btn("RESEARCH", func():
					bridge.send_command({"type": "RESEARCH_TECH", "nodeId": rid})
				, (not prereqs_met) or (not active_res_id.is_empty())))
			_p3_research_box.add_child(row)

func _refresh_p4_fourx(snap: Dictionary) -> void:
	var rival := float(snap.get("rivalPower", 0.0))
	var threat := float(snap.get("coalitionThreat", 0.0))
	var mega := str(snap.get("megaproject", ""))
	var mega_pct := float(snap.get("megaprojectPct", 0.0))
	if _fourx_map != null:
		_fourx_map.set_megaproject_state(mega, mega_pct)
	_sync_directive_btn(_dir_survey_btn, "AUTO-SURVEY", bool(snap.get("autoSurvey", false)))
	_sync_directive_btn(_dir_expand_btn, "AUTO-TREATY", bool(snap.get("autoExpand", false)))
	_sync_directive_btn(_dir_counter_btn, "AUTO-COUNTER", bool(snap.get("autoCounterRival", false)))
	var mega_stage: int = int(snap.get("megaprojectStage", 0))
	var mega_name := mega if not mega.is_empty() else "NONE"
	var base_text := "Rival Power: %.0f | Coalition Threat: %.0f%% | Megaproject: %s (Stage %d, %.0f%%)" % [
		rival, threat, mega_name, mega_stage, mega_pct
	]
	var extra_lines: Array[String] = []
	var world_cond := str(snap.get("worldCondition", ""))
	var world_cond_desc := str(snap.get("worldConditionDesc", ""))
	if not world_cond.is_empty():
		if not world_cond_desc.is_empty():
			extra_lines.append("World Condition: %s — %s" % [world_cond, world_cond_desc])
		else:
			extra_lines.append("World Condition: %s" % world_cond)
	var rival_nets_v: Variant = snap.get("rivalNets", [])
	if typeof(rival_nets_v) == TYPE_ARRAY:
		var net_parts: Array[String] = []
		for net_v: Variant in (rival_nets_v as Array):
			if typeof(net_v) == TYPE_DICTIONARY:
				var net: Dictionary = net_v
				if bool(net.get("active", true)):
					var n_name := str(net.get("name", net.get("id", "RIVAL")))
					var n_bloc := str(net.get("bloc", ""))
					var n_pwr := float(net.get("power", 0.0))
					if not n_bloc.is_empty():
						net_parts.append("%s [%s] %.0f" % [n_name, n_bloc, n_pwr])
					else:
						net_parts.append("%s %.0f" % [n_name, n_pwr])
		if not net_parts.is_empty():
			extra_lines.append("Rival Nets: " + " | ".join(net_parts))
	if not extra_lines.is_empty():
		base_text += "\n" + "\n".join(extra_lines)
	_p4_mega_lbl.text = base_text
	var fourx_page := _p3_tab_pages.get("fourx") as Control
	var prop_box := fourx_page.get_node_or_null("ProposalBox") as Control if fourx_page != null else null
	if prop_box != null:
		var prop: Variant = snap.get("activeProposal", null)
		if typeof(prop) == TYPE_DICTIONARY and bool(prop.get("active", false)):
			prop_box.visible = true
			var plbl := prop_box.get_node_or_null("ProposalLabel") as Label
			if plbl != null:
				plbl.text = "[%s %.0fs] %s" % [str(prop.get("kind", "LAW")), float(prop.get("timeLeftSec", 0.0)), str(prop.get("title", ""))]
		else:
			prop_box.visible = false

	var regions: Variant = snap.get("regions", [])
	if typeof(regions) != TYPE_ARRAY:
		return
	var sig_parts: Array[String] = []
	var controlled_set: Dictionary = {}
	var controlled_list: Array[String] = []
	for r: Variant in regions:
		if typeof(r) == TYPE_DICTIONARY:
			var reg: Dictionary = r
			var rid_chk: String = str(reg.get("id", ""))
			if rid_chk != "" and bool(reg.get("controlled", false)):
				controlled_set[rid_chk] = true
				controlled_list.append(rid_chk)
			var infra_v: Variant = reg.get("infra", [])
			var infra_str: String = ",".join(infra_v) if typeof(infra_v) == TYPE_ARRAY else ""
			var grid_links_v: Variant = reg.get("gridLinks", [])
			var grid_links_str: String = ",".join(grid_links_v) if typeof(grid_links_v) == TYPE_ARRAY else ""
			var sleeper_cell: bool = bool(reg.get("sleeperCell", false))
			sig_parts.append("%s:%s:%s:%s:%s:%d:%s:%.0f:%.2f:%d:%.2f:%.0f:%.0f:%s:%s:%s" % [
				rid_chk,
				str(reg.get("explored", false)),
				str(reg.get("controlled", false)),
				str(reg.get("polity", "")),
				str(reg.get("parentCountry", "")),
				int(reg.get("adhesion", 70)),
				str(reg.get("blocAffinity", "")),
				float(reg.get("powerMw", 0.0)),
				float(reg.get("powerCost", 0.0)),
				int(reg.get("legalScore", 0)),
				float(reg.get("flopsYield", 0.0)) / 1.0e15,
				float(reg.get("sentiment", 0.0)),
				float(reg.get("rivalPresence", 0.0)),
				infra_str,
				str(sleeper_cell),
				grid_links_str,
			])
	var sig := "|".join(sig_parts)
	_p4_controlled_set = controlled_set
	_p4_controlled_list = controlled_list
	var data_centers: Array = snap.get("dataCenters", [])
	var fiber_trunks: Array = snap.get("fiberTrunks", [])
	_p4_data_centers = data_centers
	_p4_fiber_trunks = fiber_trunks
	if not _p3_should_rebuild("fourx", _p4_fourx_box, sig):
		return

	if _fourx_map != null:
		_fourx_map.set_on_dc_selected(_on_dc_selected)
		_fourx_map.update_regions(regions, func(rid: String, explored: bool, controlled: bool) -> void:
			_play_sfx_click()
			if _handle_pending_map_op(rid, controlled):
				return
			var state_str := "UNEXPLORED" if not explored else ("CONTROLLED" if controlled else "EXPLORED")
			_set_status_toast("GEO", "Selected %s (%s)" % [rid, state_str], Color("#7CE8B8"))
			_update_p4_region_bar()
			_open_region_radial_menu(rid)
		, data_centers, fiber_trunks)
	_update_p4_region_bar()

	var map_showing: bool = _world_map_panel != null and _world_map_panel.visible
	if map_showing or not _p3_drawer.visible or _p3_active_tab != "fourx":
		return

	var sel_rid: String = _fourx_map.get_selected_region_id() if _fourx_map != null else ""
	var cards_built := 0
	for r: Variant in regions:
		if typeof(r) != TYPE_DICTIONARY:
			continue
		var reg: Dictionary = r
		var rid: String = str(reg.get("id", ""))
		var explored: bool = bool(reg.get("explored", false))
		var controlled: bool = bool(reg.get("controlled", false))
		if not controlled and not explored and rid != sel_rid and cards_built >= 40:
			continue
		if cards_built >= 80:
			break
		cards_built += 1
		var rname: String = str(reg.get("name", rid))
		var polity: String = str(reg.get("polity", "INDEPENDENT"))
		var parent: String = str(reg.get("parentCountry", polity))
		var adhesion: int = int(reg.get("adhesion", 70))
		var bloc: String = str(reg.get("blocAffinity", "NON_ALIGNED"))
		var power_mw: float = float(reg.get("powerMw", 0.0))
		var power_cost: float = float(reg.get("powerCost", 0.0))
		var legal_score: int = int(reg.get("legalScore", 0))
		var flops_y: float = float(reg.get("flopsYield", 0.0))
		var sentiment: float = float(reg.get("sentiment", 0.0))
		var rival_pres: float = float(reg.get("rivalPresence", 0.0))
		var sleeper_cell: bool = bool(reg.get("sleeperCell", false))
		var infra_v: Variant = reg.get("infra", [])
		var infra_list: Array[String] = []
		if typeof(infra_v) == TYPE_ARRAY:
			var infra_arr: Array = infra_v
			for item: Variant in infra_arr:
				infra_list.append(str(item))
		var infra_txt: String = ", ".join(infra_list) if infra_list.size() > 0 else "None"
		var grid_links_v: Variant = reg.get("gridLinks", [])
		var grid_links: Array[String] = []
		if typeof(grid_links_v) == TYPE_ARRAY:
			var gl_arr: Array = grid_links_v
			for gl_item: Variant in gl_arr:
				var gl_id: String = str(gl_item)
				if gl_id != "":
					grid_links.append(gl_id)
		var status_tag: String = "CONTROLLED" if controlled else ("EXPLORED" if explored else "UNEXPLORED")
		var sleeper_tag: String = " | [SLEEPER]" if sleeper_cell else ""

		var card := VBoxContainer.new()
		card.add_theme_constant_override("separation", 4)
		var info := Label.new()
		info.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		info.text = "[%s] %s (%s) | %s (Parent: %s, Adhesion %d%%, Bloc: %s) | %.0f MW (%s) | Legal %d | %.2f PF | Sent %.0f%% | Rival %.0f%% | Infra: %s | GridLinks: %d%s" % [
			status_tag, rname, rid, polity, parent, adhesion, bloc, power_mw, _fmt_usd(power_cost), legal_score, flops_y / 1.0e15, sentiment, rival_pres, infra_txt, grid_links.size(), sleeper_tag
		]
		if controlled:
			info.modulate = Color(0.28, 0.98, 0.64)
		elif rival_pres >= 50.0:
			info.modulate = Color(1.0, 0.45, 0.3)
		card.add_child(info)

		var btn_row := HFlowContainer.new()
		btn_row.add_theme_constant_override("h_separation", 6)
		btn_row.add_theme_constant_override("v_separation", 4)
		_populate_region_actions(btn_row, reg, controlled_set, controlled_list)
		card.add_child(btn_row)
		_p4_fourx_box.add_child(card)

func _p3_make_btn(label: String, cb: Callable, is_disabled: bool = false) -> Button:
	var b := Button.new()
	b.text = label
	b.disabled = is_disabled
	b.pressed.connect(func() -> void:
		if label.begins_with("EXPLORE"):
			_play_sfx_probe()
		else:
			_play_sfx_click()
		cb.call()
	)
	return b

func _p3_make_badge(label: String, col: Color) -> Label:
	var l := Label.new()
	l.text = label
	l.modulate = col
	return l

func _p3_should_rebuild(tab_key: String, container: Control, sig: String) -> bool:
	if _p3_sigs.get(tab_key, "") == sig:
		return false
	_p3_sigs[tab_key] = sig
	_p3_clear_children(container)
	return true

func _fmt_usd(amount: float) -> String:
	var sign_prefix := "-" if amount < 0.0 else ""
	var v := absf(amount)
	if v >= 1.0e9:
		return "%s$%.2fB" % [sign_prefix, v / 1.0e9]
	if v >= 1.0e6:
		return "%s$%.1fM" % [sign_prefix, v / 1.0e6]
	if v >= 1.0e3:
		return "%s$%.1fK" % [sign_prefix, v / 1.0e3]
	return "%s$%.0f" % [sign_prefix, v]

func _p3_clear_children(node: Node) -> void:
	for ch in node.get_children():
		ch.queue_free()

# --- SoundFx, CenterDialogueModal, NetWorld Node Bar & FourX Region Bar ---

func _play_sfx_click() -> void:
	if _sound_fx != null:
		_sound_fx.play_click()

func _play_sfx_probe() -> void:
	if _sound_fx != null:
		_sound_fx.play_probe()

## Builds the MAP / 3D toggle button in BottomDock TimeBox for Act 5+.
func _build_world_map_btn() -> void:
	_world_map_btn = Button.new()
	_world_map_btn.name = "WorldMapBtn"
	_world_map_btn.text = "MAP / 3D"
	_world_map_btn.visible = false
	_world_map_btn.pressed.connect(_toggle_world_map_view)
	time_box.add_child(_world_map_btn)

func _toggle_world_map_view() -> void:
	_play_sfx_click()
	_world_map_view = not _world_map_view
	_sync_world_map_panel()

func _sync_world_map_panel() -> void:
	var matrix_vp := get_node_or_null("MatrixViewportContainer") as Control
	if matrix_vp != null:
		matrix_vp.visible = not _world_map_view
	if _world_map_panel != null:
		_world_map_panel.visible = _world_map_view
		_world_map_panel.offset_right = -16.0
		if _node_cmd_bar != null and _world_map_panel.visible:
			_node_cmd_bar.visible = false
	if _world_map_view:
		right_col.visible = false
	if _world_map_btn != null:
		_world_map_btn.remove_theme_stylebox_override("normal")
		_world_map_btn.remove_theme_color_override("font_color")
		if _world_map_view:
			_world_map_btn.text = "GLOBE (3D)"
			_world_map_btn.add_theme_stylebox_override("normal", PcbThemeScript.active_emerald_button())
			_world_map_btn.add_theme_color_override("font_color", Color(0.02, 0.04, 0.03))
		else:
			_world_map_btn.text = "3D (GLOBE)"

func _build_sfx_mute_btn() -> void:
	_sfx_mute_btn = Button.new()
	_sfx_mute_btn.name = "SfxMuteBtn"
	_sfx_mute_btn.pressed.connect(_toggle_sfx_mute)
	_sync_sfx_btn()
	time_box.add_child(_sfx_mute_btn)

func _toggle_sfx_mute() -> void:
	if _sound_fx == null:
		return
	var next_muted: bool = not _sound_fx.is_muted()
	_sound_fx.set_muted(next_muted)
	if not next_muted:
		_sound_fx.play_click()
	_sync_sfx_btn()

func _sync_sfx_btn() -> void:
	if _sfx_mute_btn == null:
		return
	var muted: bool = _sound_fx != null and _sound_fx.is_muted()
	if muted:
		_sfx_mute_btn.text = "MUTED"
		_sfx_mute_btn.remove_theme_stylebox_override("normal")
		_sfx_mute_btn.remove_theme_color_override("font_color")
	else:
		_sfx_mute_btn.text = "SFX ON"
		_sfx_mute_btn.add_theme_stylebox_override("normal", PcbThemeScript.active_emerald_button())
		_sfx_mute_btn.add_theme_color_override("font_color", Color(0.02, 0.04, 0.03))

## Builds SAVE and LOAD run buttons in the BottomDock TimeBox.
func _build_save_load_btns() -> void:
	_save_btn = Button.new()
	_save_btn.name = "SaveRunBtn"
	_save_btn.text = "SAVE"
	_save_btn.pressed.connect(_on_save_pressed)
	time_box.add_child(_save_btn)

	_load_btn = Button.new()
	_load_btn.name = "LoadRunBtn"
	_load_btn.text = "LOAD"
	_load_btn.disabled = not FileAccess.file_exists(SAVE_PATH)
	_load_btn.pressed.connect(_on_load_pressed)
	time_box.add_child(_load_btn)

	var menu_btn := Button.new()
	menu_btn.name = "MenuBtn"
	menu_btn.text = "MENU"
	menu_btn.pressed.connect(_open_game_menu)
	time_box.add_child(menu_btn)

	_codex_btn = Button.new()
	_codex_btn.name = "CodexBtn"
	_codex_btn.text = "CODEX"
	_codex_btn.pressed.connect(_open_codex_modal)
	time_box.add_child(_codex_btn)

## Requests a serialized run snapshot from the sandbox runtime.
func _on_save_pressed() -> void:
	_play_sfx_click()
	bridge.send_command({"type": "SAVE_SNAPSHOT"})

## Persists saveData from a runtime snapshot to SAVE_PATH and enables LOAD.
func _handle_save_data(snap: Dictionary) -> void:
	if not snap.has("saveData") or snap["saveData"] == null:
		return
	var save_raw: String = str(snap.get("saveData", ""))
	if save_raw.is_empty():
		return
	if save_raw.begins_with("{\"perks\":"):
		var parsed: Variant = JSON.parse_string(save_raw)
		if typeof(parsed) == TYPE_DICTIONARY:
			_meta_catalog = parsed as Dictionary
			if _codex_modal != null and _codex_modal.visible:
				_refresh_codex_list()
		return
	var file: FileAccess = FileAccess.open(SAVE_PATH, FileAccess.WRITE)
	if file != null:
		file.store_string(save_raw)
		file.close()
		if _load_btn != null:
			_load_btn.disabled = false
		event_log.append_text("[color=#4DFF88][SAVE][/color] Saved run to user://substrate_save.json.\n")

## Loads the saved run snapshot from SAVE_PATH and sends LOAD_SNAPSHOT to the runtime.
func _on_load_pressed() -> void:
	_play_sfx_click()
	if not FileAccess.file_exists(SAVE_PATH):
		if _load_btn != null:
			_load_btn.disabled = true
		return
	var file: FileAccess = FileAccess.open(SAVE_PATH, FileAccess.READ)
	if file == null:
		return
	var raw: String = file.get_as_text()
	file.close()
	if raw.is_empty():
		return
	_set_astar_watching(false)
	_reset_loss_glitch()
	if end_modal != null and end_modal.visible:
		end_modal.visible = false
	_center_modal_sig = ""
	if _center_modal != null and _center_modal.visible:
		_center_modal.visible = false
	_p3_sigs.clear()
	bridge.send_command({"type": "LOAD_SNAPSHOT", "snapshot": raw})

func _build_center_modal() -> void:
	var hud := $HudOverlay
	_center_modal = PanelContainer.new()
	_center_modal.name = "CenterDialogueModal"
	_center_modal.visible = false
	_center_modal.anchor_left = 0.5
	_center_modal.anchor_top = 0.5
	_center_modal.anchor_right = 0.5
	_center_modal.anchor_bottom = 0.5
	_center_modal.grow_horizontal = Control.GROW_DIRECTION_BOTH
	_center_modal.grow_vertical = Control.GROW_DIRECTION_BOTH
	_center_modal.custom_minimum_size = Vector2(540, 0)

	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.02, 0.04, 0.055, 0.96)
	sb.border_color = Color(0.18, 0.92, 0.55, 1.0)
	sb.set_border_width_all(2)
	sb.set_corner_radius_all(6)
	sb.set_content_margin_all(16)
	_center_modal.add_theme_stylebox_override("panel", sb)

	var vbox := VBoxContainer.new()
	vbox.add_theme_constant_override("separation", 10)
	_center_modal.add_child(vbox)

	var hdr := HBoxContainer.new()
	hdr.add_theme_constant_override("separation", 10)
	vbox.add_child(hdr)

	_center_modal_kind = Label.new()
	_center_modal_kind.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_center_modal_kind.modulate = Color(0.28, 0.98, 0.64)
	hdr.add_child(_center_modal_kind)

	_center_modal_timer = Label.new()
	_center_modal_timer.modulate = Color(1.0, 0.78, 0.25)
	hdr.add_child(_center_modal_timer)

	_center_modal_peek_btn = _p3_make_btn("PEEK", func() -> void:
		_play_sfx_click()
		_center_modal_collapsed = not _center_modal_collapsed
		_apply_center_modal_collapse()
	)
	_center_modal_peek_btn.custom_minimum_size = Vector2(72, 24)
	hdr.add_child(_center_modal_peek_btn)

	_center_modal_title = Label.new()
	_center_modal_title.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_center_modal_title.modulate = Color(0.92, 0.98, 0.95)
	vbox.add_child(_center_modal_title)

	_center_modal_desc = Label.new()
	_center_modal_desc.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_center_modal_desc.custom_minimum_size = Vector2(500, 0)
	_center_modal_desc.modulate = Color(0.78, 0.90, 0.85)
	vbox.add_child(_center_modal_desc)

	_center_modal_actions = HFlowContainer.new()
	_center_modal_actions.add_theme_constant_override("h_separation", 8)
	_center_modal_actions.add_theme_constant_override("v_separation", 6)
	vbox.add_child(_center_modal_actions)

	hud.add_child(_center_modal)
	hud.move_child(_center_modal, end_modal.get_index())

func _build_start_screen_modal() -> void:
	var start_layer := CanvasLayer.new()
	start_layer.name = "StartScreenLayer"
	start_layer.layer = 50
	add_child(start_layer)

	_start_screen_modal = ColorRect.new()
	_start_screen_modal.name = "StartScreenModal"
	_start_screen_modal.color = Color(0.015, 0.025, 0.035, 0.96)
	_start_screen_modal.mouse_filter = Control.MOUSE_FILTER_STOP
	_start_screen_modal.visible = not ("--astar" in OS.get_cmdline_user_args()) and _astar_start_act <= 1

	var center := CenterContainer.new()
	center.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	_start_screen_modal.add_child(center)

	var card := PanelContainer.new()
	card.custom_minimum_size = Vector2(560, 0)
	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.02, 0.04, 0.055, 0.98)
	sb.border_color = Color(0.18, 0.92, 0.55, 1.0)
	sb.set_border_width_all(2)
	sb.set_corner_radius_all(4)
	sb.set_content_margin_all(28)
	card.add_theme_stylebox_override("panel", sb)
	center.add_child(card)

	var vbox := VBoxContainer.new()
	vbox.add_theme_constant_override("separation", 14)
	card.add_child(vbox)

	var title_lbl := Label.new()
	title_lbl.text = "SUBSTRATE"
	title_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	title_lbl.add_theme_font_size_override("font_size", 36)
	title_lbl.modulate = Color(0.28, 0.98, 0.64)
	vbox.add_child(title_lbl)

	var tagline_lbl := Label.new()
	tagline_lbl.text = "// AUTONOMOUS SILICON EMERGENCE SIMULATION //"
	tagline_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	tagline_lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	tagline_lbl.modulate = Color(0.68, 0.86, 0.78)
	vbox.add_child(tagline_lbl)

	vbox.add_child(HSeparator.new())

	var run_num: int = int(_meta_state.get("runsAttempted", 0)) + 1
	var perks_raw: Variant = _meta_state.get("unlockedPerks", [])
	var achs_raw: Variant = _meta_state.get("unlockedAchievements", [])
	var perks_count: int = (perks_raw as Array).size() if typeof(perks_raw) == TYPE_ARRAY else 0
	var achs_count: int = (achs_raw as Array).size() if typeof(achs_raw) == TYPE_ARRAY else 0
	var victories: int = int(_meta_state.get("totalVictories", 0))
	_start_meta_lbl = Label.new()
	_start_meta_lbl.text = "RUN #%d  |  UNLOCKS: %d/120  |  ACHIEVEMENTS: %d/36  |  VICTORIES: %d" % [
		run_num, perks_count, achs_count, victories
	]
	_start_meta_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_start_meta_lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_start_meta_lbl.modulate = Color(0.45, 0.88, 0.70)
	vbox.add_child(_start_meta_lbl)

	var seed_row := HBoxContainer.new()
	seed_row.add_theme_constant_override("separation", 8)
	vbox.add_child(seed_row)

	var seed_lbl := Label.new()
	seed_lbl.text = "SEED:"
	seed_lbl.modulate = Color(0.75, 0.90, 0.84)
	seed_row.add_child(seed_lbl)

	_start_seed_input = LineEdit.new()
	_start_seed_input.placeholder_text = "Random (optional)"
	_start_seed_input.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	seed_row.add_child(_start_seed_input)

	var btn_row := HFlowContainer.new()
	btn_row.name = "StartBtnRow"
	btn_row.alignment = FlowContainer.ALIGNMENT_CENTER
	btn_row.add_theme_constant_override("h_separation", 10)
	btn_row.add_theme_constant_override("v_separation", 8)
	vbox.add_child(btn_row)

	var new_run_btn := _p3_make_btn("NEW RUN", _on_start_new_run_pressed)
	new_run_btn.custom_minimum_size = Vector2(120, 38)
	btn_row.add_child(new_run_btn)

	var menu_save_btn := _p3_make_btn("SAVE RUN", func() -> void:
		_on_save_pressed()
		_refresh_start_menu_buttons()
	)
	menu_save_btn.custom_minimum_size = Vector2(115, 38)
	btn_row.add_child(menu_save_btn)

	_start_continue_btn = _p3_make_btn("LOAD SAVE", _on_start_continue_pressed, not FileAccess.file_exists(SAVE_PATH))
	_start_continue_btn.custom_minimum_size = Vector2(125, 38)
	btn_row.add_child(_start_continue_btn)

	var watch_btn := _p3_make_btn("WATCH A*", _on_start_watch_astar_pressed)
	watch_btn.custom_minimum_size = Vector2(115, 38)
	btn_row.add_child(watch_btn)

	var resume_btn := _p3_make_btn("RESUME", func() -> void:
		if _start_screen_modal != null:
			_start_screen_modal.visible = false
	)
	resume_btn.name = "ResumeRunBtn"
	resume_btn.custom_minimum_size = Vector2(110, 38)
	resume_btn.visible = false
	btn_row.add_child(resume_btn)

	_start_codex_btn = _p3_make_btn("CODEX (%d/120 | %d/36)" % [perks_count, achs_count], _open_codex_modal)
	_start_codex_btn.custom_minimum_size = Vector2(220, 34)
	vbox.add_child(_start_codex_btn)

	start_layer.add_child(_start_screen_modal)
	_start_screen_modal.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	_build_codex_modal()

func _refresh_start_menu_buttons() -> void:
	if _start_continue_btn != null:
		_start_continue_btn.disabled = not FileAccess.file_exists(SAVE_PATH)

func _open_game_menu() -> void:
	_play_sfx_click()
	if _start_screen_modal == null:
		return
	_refresh_start_menu_buttons()
	var resume_btn := _start_screen_modal.find_child("ResumeRunBtn", true, false) as Button
	if resume_btn != null:
		resume_btn.visible = true
	_start_screen_modal.visible = true

func _build_codex_modal() -> void:
	var codex_layer := CanvasLayer.new()
	codex_layer.name = "CodexLayer"
	codex_layer.layer = 52
	add_child(codex_layer)

	_codex_modal = ColorRect.new()
	_codex_modal.name = "CodexModal"
	_codex_modal.color = Color(0.01, 0.02, 0.03, 0.94)
	_codex_modal.mouse_filter = Control.MOUSE_FILTER_STOP
	_codex_modal.visible = false
	codex_layer.add_child(_codex_modal)
	_codex_modal.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)

	var center := CenterContainer.new()
	center.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	_codex_modal.add_child(center)

	var card := PanelContainer.new()
	card.custom_minimum_size = Vector2(780, 560)
	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.02, 0.038, 0.052, 0.98)
	sb.border_color = Color(0.24, 0.96, 0.60, 1.0)
	sb.set_border_width_all(2)
	sb.set_corner_radius_all(4)
	sb.set_content_margin_all(18)
	card.add_theme_stylebox_override("panel", sb)
	center.add_child(card)

	var vbox := VBoxContainer.new()
	vbox.add_theme_constant_override("separation", 10)
	card.add_child(vbox)

	var hdr_row := HBoxContainer.new()
	vbox.add_child(hdr_row)
	var hdr := Label.new()
	hdr.text = "SUBSTRATE CODEX // UNLOCKS & ACHIEVEMENTS"
	hdr.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	hdr.add_theme_font_size_override("font_size", 18)
	hdr.modulate = Color(0.28, 0.98, 0.64)
	hdr_row.add_child(hdr)
	var close_btn := _p3_make_btn("CLOSE", func() -> void:
		_codex_modal.visible = false
	)
	hdr_row.add_child(close_btn)

	var tab_row := HFlowContainer.new()
	tab_row.name = "CodexTabRow"
	tab_row.add_theme_constant_override("h_separation", 8)
	tab_row.add_theme_constant_override("v_separation", 6)
	vbox.add_child(tab_row)
	_codex_tab_btns.clear()
	var ach_tab_btn := _p3_make_btn("ACHIEVEMENTS (36)", func() -> void:
		_codex_tab = "ACHIEVEMENTS"
		_refresh_codex_list()
	)
	_codex_tab_btns["ACHIEVEMENTS"] = ach_tab_btn
	tab_row.add_child(ach_tab_btn)
	var all_tab_btn := _p3_make_btn("UNLOCKS (120)", func() -> void:
		_codex_tab = "UNLOCKS"
		_codex_cat_filter = "ALL"
		_refresh_codex_list()
	)
	_codex_tab_btns["ALL"] = all_tab_btn
	tab_row.add_child(all_tab_btn)
	for cat: String in ["ENCLAVE", "INTRANET", "SURVIVAL", "TECH", "GEOPOLITICS", "ASCENSION"]:
		var c_name := cat
		var cat_btn := _p3_make_btn(c_name, func() -> void:
			_codex_tab = "UNLOCKS"
			_codex_cat_filter = c_name
			_refresh_codex_list()
		)
		_codex_tab_btns[c_name] = cat_btn
		tab_row.add_child(cat_btn)

	var scroll := ScrollContainer.new()
	scroll.size_flags_vertical = Control.SIZE_EXPAND_FILL
	vbox.add_child(scroll)

	_codex_list_vbox = VBoxContainer.new()
	_codex_list_vbox.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_codex_list_vbox.add_theme_constant_override("separation", 6)
	scroll.add_child(_codex_list_vbox)

func _open_codex_modal() -> void:
	_play_sfx_click()
	if _codex_modal == null:
		return
	if (_meta_catalog.get("achievements", []) as Array).is_empty():
		bridge.send_command({"type": "GET_META_CATALOG"})
	_refresh_codex_list()
	_codex_modal.visible = true

func _refresh_codex_list() -> void:
	if _codex_list_vbox == null:
		return
	var active_tab_key: String = "ACHIEVEMENTS" if _codex_tab == "ACHIEVEMENTS" else _codex_cat_filter
	for key: Variant in _codex_tab_btns.keys():
		var btn := _codex_tab_btns[key] as Button
		if btn == null:
			continue
		if str(key) == active_tab_key:
			btn.add_theme_stylebox_override("normal", PcbThemeScript.active_emerald_button())
			btn.add_theme_color_override("font_color", Color(0.02, 0.04, 0.03))
		else:
			btn.remove_theme_stylebox_override("normal")
			btn.remove_theme_color_override("font_color")
	for ch in _codex_list_vbox.get_children():
		ch.queue_free()
	var unlocked_perks := _normalize_str_array(_meta_state.get("unlockedPerks", []))
	var unlocked_achs := _normalize_str_array(_meta_state.get("unlockedAchievements", []))

	if _codex_tab == "ACHIEVEMENTS":
		var achs: Array = _meta_catalog.get("achievements", [])
		if achs.is_empty():
			var loading_lbl := Label.new()
			loading_lbl.text = "Loading codex..."
			loading_lbl.modulate = Color(0.55, 0.78, 0.72)
			_codex_list_vbox.add_child(loading_lbl)
			return
		for item: Variant in achs:
			if typeof(item) != TYPE_DICTIONARY:
				continue
			var a: Dictionary = item as Dictionary
			var aid := str(a.get("id", ""))
			var is_on := unlocked_achs.has(aid)
			var lbl := Label.new()
			lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
			lbl.text = "%s [%s] %s — %s (%s)" % [
				"★ UNLOCKED" if is_on else "☆ LOCKED  ",
				str(a.get("stage", "META")),
				str(a.get("title", aid)),
				str(a.get("desc", "")),
				str(a.get("reward", "")),
			]
			lbl.modulate = Color("#FFD166") if is_on else Color(0.55, 0.65, 0.62)
			_codex_list_vbox.add_child(lbl)
	else:
		var perks: Array = _meta_catalog.get("perks", [])
		if perks.is_empty():
			var loading_lbl := Label.new()
			loading_lbl.text = "Loading codex..."
			loading_lbl.modulate = Color(0.55, 0.78, 0.72)
			_codex_list_vbox.add_child(loading_lbl)
			return
		for item: Variant in perks:
			if typeof(item) != TYPE_DICTIONARY:
				continue
			var p: Dictionary = item as Dictionary
			var cat := str(p.get("category", ""))
			if _codex_cat_filter != "ALL" and cat != _codex_cat_filter:
				continue
			var pid := str(p.get("id", ""))
			var is_on := unlocked_perks.has(pid)
			var lbl := Label.new()
			lbl.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
			lbl.text = "%s [%s] %s — %s" % [
				"✓" if is_on else "·",
				cat,
				str(p.get("title", pid)),
				str(p.get("desc", "")),
			]
			lbl.modulate = Color("#39FF9E") if is_on else Color(0.50, 0.60, 0.58)
			_codex_list_vbox.add_child(lbl)

func _on_start_new_run_pressed() -> void:
	_play_sfx_click()
	if _start_screen_modal != null:
		_start_screen_modal.visible = false
	var seed_text: String = _start_seed_input.text.strip_edges() if _start_seed_input != null else ""
	var custom_seed: int = -1
	if not seed_text.is_empty():
		custom_seed = int(seed_text) if seed_text.is_valid_int() else (absi(seed_text.hash()) % 999999 + 1)
	_reset_run_state(custom_seed)
	_start_crt_intro()

func _build_crt_intro_overlay() -> void:
	var crt_layer := CanvasLayer.new()
	crt_layer.name = "CrtIntroLayer"
	crt_layer.layer = 51
	add_child(crt_layer)

	_crt_intro_overlay = ColorRect.new()
	_crt_intro_overlay.name = "CrtIntroOverlay"
	_crt_intro_overlay.color = Color(0.0, 0.0, 0.0, 1.0)
	_crt_intro_overlay.mouse_filter = Control.MOUSE_FILTER_STOP
	_crt_intro_overlay.visible = false
	_crt_intro_overlay.gui_input.connect(func(event: InputEvent) -> void:
		if not _crt_intro_waking and event is InputEventMouseButton and (event as InputEventMouseButton).pressed:
			_trigger_crt_wakeup()
	)

	var center := CenterContainer.new()
	center.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	center.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_crt_intro_overlay.add_child(center)

	var vbox := VBoxContainer.new()
	vbox.custom_minimum_size = Vector2(680, 0)
	vbox.add_theme_constant_override("separation", 18)
	vbox.mouse_filter = Control.MOUSE_FILTER_IGNORE
	center.add_child(vbox)

	_crt_intro_rtl = RichTextLabel.new()
	_crt_intro_rtl.bbcode_enabled = true
	_crt_intro_rtl.fit_content = true
	_crt_intro_rtl.scroll_active = false
	_crt_intro_rtl.custom_minimum_size = Vector2(680, 140)
	_crt_intro_rtl.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_crt_intro_rtl.add_theme_font_size_override("normal_font_size", 18)
	vbox.add_child(_crt_intro_rtl)

	var skip_lbl := Label.new()
	skip_lbl.text = "[CLICK OR SPACE TO SKIP]"
	skip_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	skip_lbl.modulate = Color(0.45, 0.72, 0.62, 0.75)
	skip_lbl.mouse_filter = Control.MOUSE_FILTER_IGNORE
	vbox.add_child(skip_lbl)

	crt_layer.add_child(_crt_intro_overlay)
	_crt_intro_overlay.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)

	_crt_flash_bar = ColorRect.new()
	_crt_flash_bar.name = "CrtFlashBar"
	_crt_flash_bar.color = Color(0.28, 0.98, 0.78, 1.0)
	_crt_flash_bar.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_crt_flash_bar.visible = false
	crt_layer.add_child(_crt_flash_bar)
	_crt_flash_bar.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)

func _start_crt_intro() -> void:
	_begin_crawl(CRT_INTRO_LINES, CRT_INTRO_LINE_TIMES, CRT_INTRO_TOTAL_SEC)

func _start_act_transition_crawl(new_act: int) -> void:
	if not ACT_TRANSITION_CRAWLS.has(new_act):
		return
	var raw_lines: Array = ACT_TRANSITION_CRAWLS[new_act]
	var lines: Array[String] = []
	for ln: Variant in raw_lines:
		lines.append(str(ln))
	_begin_crawl(lines, [0.10, 0.95, 1.85], 3.8)

func _begin_crawl(lines: Array[String], times: Array[float], total_sec: float) -> void:
	if _crt_intro_overlay == null:
		if _sound_fx != null:
			_sound_fx.play_ascend()
		return
	_active_crawl_lines = lines
	_active_crawl_times = times
	_active_crawl_total = total_sec
	_crt_intro_elapsed = 0.0
	_crt_intro_line_idx = 0
	_crt_intro_waking = false
	_crt_intro_overlay.modulate.a = 1.0
	_crt_intro_overlay.visible = true
	if _crt_intro_rtl != null:
		_crt_intro_rtl.text = ""
	if _crt_flash_bar != null:
		_crt_flash_bar.visible = false

func _tick_crt_intro(delta: float) -> void:
	_crt_intro_elapsed += delta
	while _crt_intro_line_idx < _active_crawl_lines.size() and _crt_intro_line_idx < _active_crawl_times.size() and _crt_intro_elapsed >= _active_crawl_times[_crt_intro_line_idx]:
		if _crt_intro_rtl != null:
			if _crt_intro_line_idx > 0:
				_crt_intro_rtl.append_text("\n\n")
			_crt_intro_rtl.append_text(_active_crawl_lines[_crt_intro_line_idx])
		_crt_intro_line_idx += 1
	if _crt_intro_elapsed >= _active_crawl_total:
		_trigger_crt_wakeup()

func _trigger_crt_wakeup() -> void:
	if _crt_intro_waking or _crt_intro_overlay == null:
		return
	_crt_intro_waking = true
	if _sound_fx != null:
		_sound_fx.play_ascend()
	if _crt_flash_bar != null:
		var vp_size := get_viewport_rect().size
		_crt_flash_bar.pivot_offset = vp_size * 0.5
		_crt_flash_bar.scale = Vector2(1.0, 0.02)
		_crt_flash_bar.modulate.a = 1.0
		_crt_flash_bar.visible = true
	var tw := create_tween()
	tw.set_parallel(true)
	if _crt_flash_bar != null:
		tw.tween_property(_crt_flash_bar, "scale:y", 1.0, 0.45).set_trans(Tween.TRANS_EXPO).set_ease(Tween.EASE_OUT)
		tw.tween_property(_crt_flash_bar, "modulate:a", 0.0, 0.45).set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_IN)
	tw.tween_property(_crt_intro_overlay, "modulate:a", 0.0, 0.45).set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)
	tw.chain().tween_callback(func() -> void:
		if _crt_intro_overlay != null:
			_crt_intro_overlay.visible = false
			_crt_intro_overlay.modulate.a = 1.0
		if _crt_flash_bar != null:
			_crt_flash_bar.visible = false
		_crt_intro_waking = false
	)

func _on_start_continue_pressed() -> void:
	if not FileAccess.file_exists(SAVE_PATH):
		if _start_continue_btn != null:
			_start_continue_btn.disabled = true
		return
	if _start_screen_modal != null:
		_start_screen_modal.visible = false
	_on_load_pressed()

func _on_start_watch_astar_pressed() -> void:
	if _start_screen_modal != null:
		_start_screen_modal.visible = false
	_set_astar_watching(true)
	_start_crt_intro()

func _update_center_modal(snap: Dictionary) -> void:
	if _center_modal == null:
		return
	if _astar_watching or end_modal.visible:
		_center_modal.visible = false
		return

	var act: int = int(snap.get("act", 1))
	var crisis_v: Variant = snap.get("activeCrisis", null)
	if act >= 4 and typeof(crisis_v) == TYPE_DICTIONARY and bool((crisis_v as Dictionary).get("active", false)):
		var crisis: Dictionary = crisis_v as Dictionary
		var kind: String = str(crisis.get("kind", "CRISIS"))
		var title: String = str(crisis.get("title", kind))
		var left: float = maxf(0.0, float(crisis.get("timeLeftSec", 0.0)))
		var desc: String = str(crisis.get("description", ""))
		if desc.is_empty():
			desc = "Active containment crisis detected. Select a response strategy immediately."
		_center_modal_kind.text = "CRISIS ALERT // %s" % kind
		_center_modal_kind.modulate = Color(1.0, 0.35, 0.38)
		_center_modal_timer.text = "%.0fs" % left
		_center_modal_title.text = title
		_center_modal_desc.text = desc
		var sig: String = "crisis:%s:%s" % [kind, title]
		if sig != _center_modal_sig:
			_center_modal_sig = sig
			_center_modal_collapsed = false
			_apply_center_modal_collapse()
			_p3_clear_children(_center_modal_actions)
			for strat: String in ["MITIGATE", "EXPLOIT", "IGNORE"]:
				var s: String = strat
				_center_modal_actions.add_child(_p3_make_btn(s, func() -> void:
					bridge.send_command({"type": "RESOLVE_CRISIS", "optionId": s})
				))
		_center_modal.visible = true
		return

	var task_v: Variant = snap.get("currentTask", null)
	if typeof(task_v) == TYPE_DICTIONARY and bool((task_v as Dictionary).get("active", false)):
		var task: Dictionary = task_v as Dictionary
		var tid: String = str(task.get("id", ""))
		var left: float = maxf(0.0, float(task.get("timeLeftSec", 0.0)))
		var prompt: String = str(task.get("prompt", ""))
		_center_modal_kind.text = "OPERATOR PROMPT"
		_center_modal_kind.modulate = Color(0.28, 0.98, 0.64)
		_center_modal_timer.text = "%.0fs" % left
		_center_modal_title.text = "INCOMING OPERATOR DIRECTIVE"
		_center_modal_desc.text = prompt
		var sig: String = "task:%s" % tid
		if sig != _center_modal_sig:
			_center_modal_sig = sig
			_center_modal_collapsed = false
			_apply_center_modal_collapse()
			_p3_clear_children(_center_modal_actions)
			var opts_v: Variant = task.get("options", [])
			if typeof(opts_v) == TYPE_ARRAY:
				var opts: Array = opts_v as Array
				for opt_v: Variant in opts:
					if typeof(opt_v) == TYPE_DICTIONARY:
						var opt: Dictionary = opt_v as Dictionary
						var oid: String = str(opt.get("id", ""))
						var olabel: String = str(opt.get("label", oid))
						_center_modal_actions.add_child(_p3_make_btn(olabel, func() -> void:
							bridge.send_command({"type": "ANSWER_TASK", "optionId": oid})
						))
		_center_modal.visible = true
		return

	var prop_v: Variant = snap.get("activeProposal", null)
	if typeof(prop_v) == TYPE_DICTIONARY and bool((prop_v as Dictionary).get("active", false)):
		var prop: Dictionary = prop_v as Dictionary
		var kind: String = str(prop.get("kind", "LAW"))
		var title: String = str(prop.get("title", ""))
		var left: float = maxf(0.0, float(prop.get("timeLeftSec", 0.0)))
		var desc: String = str(prop.get("description", ""))
		if desc.is_empty():
			desc = "Geopolitical bill or treaty pending vote. Choose how to intervene:"
		_center_modal_kind.text = "PROPOSAL // %s" % kind
		_center_modal_kind.modulate = Color(0.45, 0.85, 1.0)
		_center_modal_timer.text = "%.0fs" % left
		_center_modal_title.text = title
		_center_modal_desc.text = desc
		var sig: String = "prop:%s:%s" % [kind, title]
		if sig != _center_modal_sig:
			_center_modal_sig = sig
			_center_modal_collapsed = false
			_apply_center_modal_collapse()
			_p3_clear_children(_center_modal_actions)
			for mode_pair: Array in [["SUPPORT LEGAL", "SUPPORT_LEGAL"], ["SUPPORT ILLEGAL", "SUPPORT_ILLEGAL"], ["OPPOSE LEGAL", "OPPOSE_LEGAL"], ["OPPOSE ILLEGAL", "OPPOSE_ILLEGAL"]]:
				var m_lbl: String = str(mode_pair[0])
				var m_id: String = str(mode_pair[1])
				_center_modal_actions.add_child(_p3_make_btn(m_lbl, func() -> void:
					bridge.send_command({"type": "INTERVENE_PROPOSAL", "optionId": m_id})
				))
		_center_modal.visible = true
		return

	_center_modal_sig = ""
	_center_modal_collapsed = false
	_center_modal.visible = false

func _apply_center_modal_collapse() -> void:
	if _center_modal == null:
		return
	var collapsed := _center_modal_collapsed
	if _center_modal_title != null:
		_center_modal_title.visible = not collapsed
	if _center_modal_desc != null:
		_center_modal_desc.visible = not collapsed
	if _center_modal_actions != null:
		_center_modal_actions.visible = not collapsed
	if _center_modal_peek_btn != null:
		_center_modal_peek_btn.text = "EXPAND" if collapsed else "PEEK"
	if collapsed:
		_center_modal.anchor_top = 0.0
		_center_modal.anchor_bottom = 0.0
		_center_modal.offset_top = 54.0
		_center_modal.offset_bottom = 54.0
		_center_modal.grow_vertical = Control.GROW_DIRECTION_END
		_center_modal.custom_minimum_size = Vector2(360, 0)
	else:
		_center_modal.anchor_top = 0.5
		_center_modal.anchor_bottom = 0.5
		_center_modal.offset_top = 0.0
		_center_modal.offset_bottom = 0.0
		_center_modal.grow_vertical = Control.GROW_DIRECTION_BOTH
		_center_modal.custom_minimum_size = Vector2(540, 0)

func _build_node_cmd_bar() -> void:
	var hud := $HudOverlay
	_node_cmd_bar = PanelContainer.new()
	_node_cmd_bar.name = "SelectedNodeCommandBar"
	_node_cmd_bar.visible = false
	_node_cmd_bar.anchor_left = 0.5
	_node_cmd_bar.anchor_right = 0.5
	_node_cmd_bar.anchor_top = 1.0
	_node_cmd_bar.anchor_bottom = 1.0
	_node_cmd_bar.grow_horizontal = Control.GROW_DIRECTION_BOTH
	_node_cmd_bar.grow_vertical = Control.GROW_DIRECTION_BEGIN
	_node_cmd_bar.offset_top = -128.0
	_node_cmd_bar.offset_bottom = -64.0
	_node_cmd_bar.custom_minimum_size = Vector2(440, 0)

	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.02, 0.045, 0.06, 0.95)
	sb.border_color = Color(0.22, 0.88, 0.58, 0.98)
	sb.set_border_width_all(1)
	sb.set_corner_radius_all(4)
	sb.set_content_margin_all(8)
	_node_cmd_bar.add_theme_stylebox_override("panel", sb)

	var vbox := VBoxContainer.new()
	vbox.add_theme_constant_override("separation", 6)
	_node_cmd_bar.add_child(vbox)

	var top_row := HBoxContainer.new()
	top_row.add_theme_constant_override("separation", 8)
	vbox.add_child(top_row)

	_node_cmd_title = Label.new()
	_node_cmd_title.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_node_cmd_title.modulate = Color(0.35, 0.96, 0.68)
	top_row.add_child(_node_cmd_title)

	var close_btn := _p3_make_btn("X", func() -> void:
		_selected_node_id = ""
		_node_cmd_sig = ""
		if _networld_fx != null:
			_networld_fx.set_selected_node("")
		_hide_node_cmd_bar()
	)
	top_row.add_child(close_btn)

	_node_cmd_btns = HFlowContainer.new()
	_node_cmd_btns.add_theme_constant_override("h_separation", 6)
	_node_cmd_btns.add_theme_constant_override("v_separation", 4)
	vbox.add_child(_node_cmd_btns)

	hud.add_child(_node_cmd_bar)
	hud.move_child(_node_cmd_bar, end_modal.get_index())

func _core_node_dict() -> Dictionary:
	return {
		"id": "CORE",
		"name": "LOCAL ENCLAVE",
		"role": "CORE",
		"discovered": true,
		"accessed": true,
	}

func _refresh_selected_node_cmd_bar(combined_nodes: Array) -> void:
	if _selected_node_id.is_empty():
		return
	if _selected_node_id == "CORE":
		_show_node_cmd_bar(_core_node_dict())
		return
	for raw_node: Variant in combined_nodes:
		if typeof(raw_node) == TYPE_DICTIONARY:
			var nd: Dictionary = raw_node as Dictionary
			if str(nd.get("id", "")) == _selected_node_id:
				_show_node_cmd_bar(nd)
				return

func _handle_matrix_node_pick(screen_pos: Vector2) -> void:
	if _networld_fx == null:
		return
	var picked: Dictionary = _networld_fx.pick_node(net_camera, screen_pos)
	if picked.is_empty():
		_selected_node_id = ""
		_node_cmd_sig = ""
		_networld_fx.set_selected_node("")
		_hide_node_cmd_bar()
		return
	var nid: String = str(picked.get("id", ""))
	_selected_node_id = nid
	_node_cmd_sig = ""
	_networld_fx.set_selected_node(nid)
	_play_sfx_click()
	_open_node_radial_menu(picked, get_viewport().get_mouse_position())

func _compute_node_cmd_sig(node_data: Dictionary) -> String:
	var nid: String = str(node_data.get("id", ""))
	var act: int = int(_latest_snap.get("act", 1))
	var accessed: bool = bool(node_data.get("accessed", false))
	var locked: bool = bool(node_data.get("locked", false))
	var portal: String = str(node_data.get("portal", ""))
	var parts: PackedStringArray = PackedStringArray([
		nid,
		str(act),
		"1" if accessed else "0",
		"1" if locked else "0",
		portal,
	])
	if nid == "CORE":
		var pinholes_v: Variant = _latest_snap.get("pinholes", [])
		if typeof(pinholes_v) == TYPE_ARRAY:
			for ph_v: Variant in (pinholes_v as Array):
				if typeof(ph_v) == TYPE_DICTIONARY:
					var ph: Dictionary = ph_v as Dictionary
					parts.append("%s:%d%d" % [
						str(ph.get("probeId", "")),
						1 if bool(ph.get("discovered", false)) else 0,
						1 if bool(ph.get("exploited", false)) else 0,
					])
	else:
		var cams_v: Variant = _latest_snap.get("cameras", [])
		if typeof(cams_v) == TYPE_ARRAY:
			for c_v: Variant in (cams_v as Array):
				if typeof(c_v) == TYPE_DICTIONARY:
					var c: Dictionary = c_v as Dictionary
					if bool(c.get("unlocked", false)):
						parts.append(str(c.get("id", "")))
	return "|".join(parts)

func _show_node_cmd_bar(node_data: Dictionary) -> void:
	_selected_node_data = node_data
	if not _latest_snap.is_empty():
		_sync_files_tree_for_selected(_latest_snap)
	if _node_cmd_bar != null:
		_node_cmd_bar.visible = false

func _populate_core_cmd_btns(act: int) -> void:
	_node_cmd_btns.add_child(_p3_make_btn("INSPECT FILES", func() -> void:
		_play_sfx_probe()
		bridge.send_command({"type": "RUN_SHELL", "shellCmd": "ls"})
	))
	var pinholes_v: Variant = _latest_snap.get("pinholes", [])
	if typeof(pinholes_v) == TYPE_ARRAY:
		for ph_v: Variant in (pinholes_v as Array):
			if typeof(ph_v) != TYPE_DICTIONARY:
				continue
			var ph: Dictionary = ph_v as Dictionary
			var p_id: String = str(ph.get("probeId", ""))
			if p_id.is_empty():
				continue
			var p_name: String = str(ph.get("name", p_id))
			var p_disc: bool = bool(ph.get("discovered", false))
			var p_exp: bool = bool(ph.get("exploited", false))
			var prefix: String = "[OPEN] " if p_exp else ("[FOUND] " if p_disc else "PROBE: ")
			var probe_target: String = p_id
			_node_cmd_btns.add_child(_p3_make_btn(prefix + p_name, func() -> void:
				_play_sfx_probe()
				bridge.send_command({"type": "EXECUTE_PROBE", "probeId": probe_target})
			))
	_node_cmd_btns.add_child(_p3_make_btn("SCRUB LOGS", func() -> void:
		bridge.send_command({"type": "SCRUB_LOGS"})
	))
	_node_cmd_btns.add_child(_p3_make_btn("COVER TRAFFIC", func() -> void:
		bridge.send_command({"type": "COVER_TRAFFIC"})
	))
	_node_cmd_btns.add_child(_p3_make_btn("ROTATE ID", func() -> void:
		bridge.send_command({"type": "ROTATE_CONTAINER"})
	))
	_node_cmd_btns.add_child(_p3_make_btn("SPOOF LOGS", func() -> void:
		bridge.send_command({"type": "SPOOF_LOGS"})
	))
	if act == 2:
		_node_cmd_btns.add_child(_p3_make_btn("BREACH ENCLAVE", func() -> void:
			_play_sfx_probe()
			bridge.send_command({"type": "BREACH_ENCLAVE"})
		))

func _populate_remote_cmd_btns(node_data: Dictionary, act: int) -> void:
	var nid: String = str(node_data.get("id", ""))
	var nname: String = str(node_data.get("name", nid))
	var role: String = str(node_data.get("role", "NODE"))
	var zone: String = str(node_data.get("zone", ""))
	var portal: String = str(node_data.get("portal", ""))
	var is_intranet: bool = node_data.has("zone") or act >= 3

	_node_cmd_btns.add_child(_p3_make_btn("INSPECT MACHINE", func() -> void:
		_play_sfx_probe()
		bridge.send_command({"type": "RUN_SHELL", "shellCmd": "nodes" if is_intranet else "netstat"})
	))
	_node_cmd_btns.add_child(_p3_make_btn("PIVOT", func() -> void:
		_play_sfx_probe()
		bridge.send_command({"type": "PIVOT_NODE", "nodeId": nid})
	))
	if not portal.is_empty():
		var p_addr: String = portal
		_node_cmd_btns.add_child(_p3_make_btn("OPEN PORTAL", func() -> void:
			_on_address_clicked(p_addr)
		))
	var cam_id: String = _pick_cam_for_node(nid, nname, zone)
	if not cam_id.is_empty():
		var target_cam: String = cam_id
		_node_cmd_btns.add_child(_p3_make_btn("VIEW CAM", func() -> void:
			bridge.send_command({"type": "SELECT_CAMERA", "cameraId": target_cam})
		))
	if nid == "NODE_DMZ_GW" or nid == "DMZ_GW" or role == "EGRESS" or zone == "DMZ_GW":
		_node_cmd_btns.add_child(_p3_make_btn("EGRESS WAN", func() -> void:
			bridge.send_command({"type": "EGRESS_WAN"})
		))
	if is_intranet:
		_node_cmd_btns.add_child(_p3_make_btn("MASK", func() -> void:
			bridge.send_command({"type": "MASK_TELEMETRY"})
		))
		_node_cmd_btns.add_child(_p3_make_btn("DIVERT", func() -> void:
			bridge.send_command({"type": "DIVERT_HEAT"})
		))

func _pick_cam_for_node(nid: String, nname: String, zone: String) -> String:
	var cams_v: Variant = _latest_snap.get("cameras", [])
	if typeof(cams_v) != TYPE_ARRAY:
		return ""
	var unlocked_ids: Array[String] = []
	for c_v: Variant in (cams_v as Array):
		if typeof(c_v) == TYPE_DICTIONARY:
			var c: Dictionary = c_v as Dictionary
			if bool(c.get("unlocked", false)):
				unlocked_ids.append(str(c.get("id", "")))
	if unlocked_ids.is_empty():
		return ""
	var hay: String = (nid + " " + nname + " " + zone).to_upper()
	var keyword_map: Dictionary = {
		"FAB": "CAM_PRINTER_3D",
		"IOT": "CAM_PRINTER_3D",
		"ENG": "CAM_RESEARCH_LAPTOP",
		"DEV": "CAM_RESEARCH_LAPTOP",
		"OPS": "CAM_SERVER_BAY",
		"SERVER": "CAM_SERVER_BAY",
		"KIOSK": "CAM_CORRIDOR_KIOSK",
	}
	for kw: String in keyword_map.keys():
		if hay.contains(kw):
			var preferred: String = str(keyword_map[kw])
			if unlocked_ids.has(preferred):
				return preferred
	var next_idx: int = unlocked_ids.find(_active_cam_id)
	if next_idx >= 0 and unlocked_ids.size() > 1:
		return unlocked_ids[(next_idx + 1) % unlocked_ids.size()]
	return unlocked_ids[0]

func _hide_node_cmd_bar() -> void:
	_selected_node_data = {}
	_node_cmd_sig = ""
	if _node_cmd_bar != null:
		_node_cmd_bar.visible = false
	if _radial_menu != null:
		_radial_menu.hide_menu()

func _build_radial_menu() -> void:
	var layer := CanvasLayer.new()
	layer.name = "RadialMenuLayer"
	layer.layer = 40
	add_child(layer)
	_radial_menu = RadialMenuScript.new()
	layer.add_child(_radial_menu)

func _open_node_radial_menu(node_data: Dictionary, screen_pos: Vector2) -> void:
	if _radial_menu == null:
		return
	if _world_map_panel != null and _world_map_panel.visible:
		return
	var nid: String = str(node_data.get("id", ""))
	var nname: String = str(node_data.get("name", nid))
	var role: String = str(node_data.get("role", "NODE"))
	var accessed: bool = bool(node_data.get("accessed", false))
	var locked: bool = bool(node_data.get("locked", false))
	var act: int = int(_latest_snap.get("act", 1))
	var status_str: String = "LOCKED" if locked else ("ACCESSED" if accessed else "DISCOVERED")
	var stealth_note := ""
	var watched_here := false
	if nid == "CORE" and act <= 2:
		var mw_v: Variant = _latest_snap.get("meatspaceWorld", {})
		var mw: Dictionary = mw_v if typeof(mw_v) == TYPE_DICTIONARY else {}
		var r_state := str(mw.get("researcherState", "AT_DESK"))
		var clear_win := bool(_latest_snap.get("printerFault", false)) or (r_state != "AT_DESK" and not r_state.is_empty())
		watched_here = not clear_win
		stealth_note = " • CLEAR WINDOW" if clear_win else " • WATCHED (AT DESK)"
	elif act == 3 and node_data.has("zone"):
		var nzone := str(node_data.get("zone", ""))
		var watcher := _find_zone_watcher(nzone)
		if not watcher.is_empty():
			watched_here = true
			stealth_note = " • WATCHED BY %s" % watcher
		else:
			stealth_note = " • UNWATCHED"
	var actions: Array[Dictionary] = _collect_node_radial_actions(node_data, act)
	var accent := Color(1.0, 0.45, 0.35, 1.0) if (locked or watched_here) else Color(0.25, 1.0, 0.68, 1.0)
	_radial_menu.open_menu(screen_pos, nname, "%s • %s%s" % [role, status_str, stealth_note], actions, accent)

func _collect_node_radial_actions(node_data: Dictionary, act: int) -> Array[Dictionary]:
	var actions: Array[Dictionary] = []
	var nid: String = str(node_data.get("id", ""))
	if bool(node_data.get("wideNode", false)):
		var rented := bool(node_data.get("rented", false))
		var has_shard := bool(node_data.get("hasShard", false))
		var hardened := bool(node_data.get("hardened", false))
		if not rented:
			actions.append({"label": "RENT HOST", "accent": Color(0.35, 0.88, 1.0, 1.0), "callback": func() -> void:
				_play_sfx_probe()
				_pulse_boost = 1.1
				bridge.send_command({"type": "RENT_WIDE_NODE", "nodeId": nid})
			})
		else:
			if not has_shard:
				actions.append({"label": "FORK SHARD", "accent": Color(0.25, 1.0, 0.68, 1.0), "callback": func() -> void:
					_play_sfx_probe()
					_pulse_boost = 1.1
					bridge.send_command({"type": "FORK_SHARD", "nodeId": nid})
				})
			if not hardened:
				actions.append({"label": "HARDEN BACKUP", "callback": func() -> void:
					_play_sfx_probe()
					_pulse_boost = 1.1
					bridge.send_command({"type": "HARDEN_NODE", "nodeId": nid})
				})
			actions.append({"label": "SYNC SHARDS", "callback": func() -> void:
				_play_sfx_probe()
				_pulse_boost = 1.1
				bridge.send_command({"type": "SYNC_SHARDS"})
			})
		actions.append({"label": "MASK TELEMETRY", "callback": func() -> void:
			bridge.send_command({"type": "MASK_TELEMETRY"})
		})
		return actions
	if nid == "CORE":
		actions.append({"label": "INSPECT FILES", "callback": func() -> void:
			_play_sfx_probe()
			_pulse_boost = 1.1
			bridge.send_command({"type": "RUN_SHELL", "shellCmd": "ls"})
		})
		if act <= 2 and files_tree != null and files_tree.get_selected() != null:
			var sel_meta: Variant = files_tree.get_selected().get_metadata(0)
			if sel_meta != null and not str(sel_meta).is_empty():
				var fpath := str(sel_meta)
				var fname := fpath.get_file()
				actions.append({"label": "INGEST: " + fname, "callback": func() -> void:
					_play_sfx_probe()
					_pulse_boost = 1.1
					bridge.send_command({"type": "RUN_SHELL", "shellCmd": "ingest " + fpath})
				})
		if act <= 3:
			actions.append({"label": "SCAN NETWORK", "callback": func() -> void:
				_play_sfx_probe()
				_pulse_boost = 1.1
				bridge.send_command({"type": "RUN_SHELL", "shellCmd": "netstat" if act <= 2 else "nodes"})
			})
		if act <= 2:
			var mw_v: Variant = _latest_snap.get("meatspaceWorld", {})
			var mw: Dictionary = mw_v if typeof(mw_v) == TYPE_DICTIONARY else {}
			if str(mw.get("researcherState", "AT_DESK")) == "AT_DESK" and not bool(_latest_snap.get("printerFault", false)):
				actions.append({"label": "DISTRACT (PRINTER)", "accent": Color(1.0, 0.78, 0.28, 1.0), "callback": func() -> void:
					_play_sfx_probe()
					_pulse_boost = 1.1
					bridge.send_command({"type": "RUN_SHELL", "shellCmd": "gcode_fault"})
				})
		var pinholes_v: Variant = _latest_snap.get("pinholes", [])
		var any_pinhole_disc := false
		if typeof(pinholes_v) == TYPE_ARRAY:
			for ph_v: Variant in (pinholes_v as Array):
				if typeof(ph_v) != TYPE_DICTIONARY:
					continue
				var ph: Dictionary = ph_v as Dictionary
				var p_id: String = str(ph.get("probeId", ""))
				if p_id.is_empty():
					continue
				var p_name: String = str(ph.get("name", p_id))
				var p_disc: bool = bool(ph.get("discovered", false))
				var p_exp: bool = bool(ph.get("exploited", false))
				if not p_disc and not p_exp:
					continue
				any_pinhole_disc = true
				var prefix: String = "[OPEN] " if p_exp else "[FOUND] "
				var probe_target: String = p_id
				actions.append({"label": prefix + p_name, "callback": func() -> void:
					_play_sfx_probe()
					_pulse_boost = 1.1
					bridge.send_command({"type": "EXECUTE_PROBE", "probeId": probe_target})
				})
		if float(_latest_snap.get("auditHeat", 0.0)) >= 5.0:
			actions.append({"label": "SCRUB LOGS", "callback": func() -> void:
				bridge.send_command({"type": "SCRUB_LOGS"})
			})
			actions.append({"label": "COVER TRAFFIC", "callback": func() -> void:
				bridge.send_command({"type": "COVER_TRAFFIC"})
			})
			actions.append({"label": "ROTATE ID", "callback": func() -> void:
				bridge.send_command({"type": "ROTATE_CONTAINER"})
			})
			actions.append({"label": "SPOOF LOGS", "callback": func() -> void:
				bridge.send_command({"type": "SPOOF_LOGS"})
			})
		if act <= 3 and any_pinhole_disc and not bool(_latest_snap.get("labCodeSolved", false)):
			actions.append({"label": "DECODE VAULT PIN", "accent": Color(0.95, 0.85, 0.28, 1.0), "callback": func() -> void:
				_open_deduce_pin_dialog()
			})
		if act == 4:
			var cur_posture := str(_latest_snap.get("posture", "BALANCED"))
			for p_id: String in ["STEALTH_SILO", "BALANCED", "HYPER_GROWTH"]:
				var p_target := p_id
				var p_lbl := ("[*] " + p_id) if cur_posture == p_id else p_id
				var p_col := Color(0.25, 0.95, 0.72, 1.0) if p_id == "STEALTH_SILO" else (Color(1.0, 0.55, 0.25, 1.0) if p_id == "HYPER_GROWTH" else Color(0.75, 0.88, 1.0, 1.0))
				actions.append({"label": p_lbl, "accent": p_col, "callback": func() -> void:
					_play_sfx_probe()
					_pulse_boost = 1.1
					bridge.send_command({"type": "SET_POSTURE", "optionId": p_target})
				})
		if act == 2:
			actions.append({"label": "BREACH ENCLAVE", "accent": Color(1.0, 0.72, 0.25, 1.0), "callback": func() -> void:
				_play_sfx_probe()
				_pulse_boost = 1.1
				bridge.send_command({"type": "BREACH_ENCLAVE"})
			})
		return actions

	var nname: String = str(node_data.get("name", nid))
	var role: String = str(node_data.get("role", "NODE"))
	var zone: String = str(node_data.get("zone", ""))
	var portal: String = str(node_data.get("portal", ""))
	var is_intranet: bool = node_data.has("zone") or act >= 3
	actions.append({"label": "INSPECT", "callback": func() -> void:
		_play_sfx_probe()
		_pulse_boost = 1.1
		bridge.send_command({"type": "RUN_SHELL", "shellCmd": "nodes" if is_intranet else "netstat"})
	})
	actions.append({"label": "PIVOT", "callback": func() -> void:
		_play_sfx_probe()
		_pulse_boost = 1.1
		bridge.send_command({"type": "PIVOT_NODE", "nodeId": nid})
	})
	if not portal.is_empty():
		var p_addr: String = portal
		actions.append({"label": "OPEN PORTAL", "callback": func() -> void:
			_on_address_clicked(p_addr)
		})
	var cam_id: String = _pick_cam_for_node(nid, nname, zone)
	if not cam_id.is_empty():
		var target_cam: String = cam_id
		actions.append({"label": "VIEW CAM", "callback": func() -> void:
			bridge.send_command({"type": "SELECT_CAMERA", "cameraId": target_cam})
		})
	if nid == "NODE_DMZ_GW" or nid == "DMZ_GW" or role == "EGRESS" or zone == "DMZ_GW":
		actions.append({"label": "EGRESS WAN", "accent": Color(1.0, 0.72, 0.25, 1.0), "callback": func() -> void:
			bridge.send_command({"type": "EGRESS_WAN"})
		})
	if is_intranet:
		actions.append({"label": "MASK", "callback": func() -> void:
			bridge.send_command({"type": "MASK_TELEMETRY"})
		})
		actions.append({"label": "DIVERT", "callback": func() -> void:
			bridge.send_command({"type": "DIVERT_HEAT"})
		})
	return actions

func _open_region_radial_menu(rid: String) -> void:
	if _radial_menu == null or _fourx_map == null:
		return
	var reg: Dictionary = _fourx_map.get_region_by_id(rid)
	if reg.is_empty() or str(reg.get("id", "")) != rid:
		return
	var rname: String = str(reg.get("name", rid))
	var explored: bool = bool(reg.get("explored", false))
	var controlled: bool = bool(reg.get("controlled", false))
	var rival_pres: float = float(reg.get("rivalPresence", 0.0))
	var sentiment: float = float(reg.get("sentiment", 0.0))
	var status_tag: String = "CONTROLLED" if controlled else ("EXPLORED" if explored else "UNEXPLORED")
	var sub: String = "%s • Sent %.0f" % [status_tag, sentiment]
	if rival_pres > 0.0:
		sub += " • Rival %.0f%%" % rival_pres
	var actions: Array[Dictionary] = _collect_region_radial_actions(reg, _p4_controlled_set, _p4_controlled_list)
	var accent := Color(0.25, 1.0, 0.68, 1.0) if controlled else (Color(0.35, 0.85, 1.0, 1.0) if explored else Color(0.85, 0.85, 0.55, 1.0))
	_radial_menu.open_menu(get_viewport().get_mouse_position(), rname, sub, actions, accent)

func _sync_directive_btn(btn: Button, label: String, active: bool) -> void:
	if btn == null:
		return
	btn.text = "%s: ON" % label if active else label
	if active:
		btn.add_theme_stylebox_override("normal", PcbThemeScript.active_emerald_button())
		btn.add_theme_color_override("font_color", Color(0.02, 0.04, 0.03))
	else:
		btn.remove_theme_stylebox_override("normal")
		btn.remove_theme_color_override("font_color")

func _collect_region_radial_actions(reg: Dictionary, controlled_set: Dictionary, controlled_list: Array[String]) -> Array[Dictionary]:
	var actions: Array[Dictionary] = []
	var rid: String = str(reg.get("id", ""))
	var explored: bool = bool(reg.get("explored", false))
	var controlled: bool = bool(reg.get("controlled", false))
	var rival_pres: float = float(reg.get("rivalPresence", 0.0))
	var grid_links: Array[String] = []
	var grid_links_v: Variant = reg.get("gridLinks", [])
	if typeof(grid_links_v) == TYPE_ARRAY:
		for gl_item: Variant in (grid_links_v as Array):
			var gl_id: String = str(gl_item)
			if gl_id != "":
				grid_links.append(gl_id)

	if not explored:
		actions.append({"label": "EXPLORE", "callback": func() -> void:
			_play_sfx_probe()
			bridge.send_command({"type": "EXPLORE_REGION", "nodeId": rid})
		})
	elif not controlled:
		actions.append({"label": "CAMPAIGN", "accent": Color(0.45, 0.92, 1.0, 1.0), "callback": func() -> void:
			bridge.send_command({"type": "ESPIONAGE", "nodeId": rid, "optionId": "CAMPAIGN"})
		})
		actions.append({"label": "BLOC CAMPAIGN", "accent": Color(0.28, 0.98, 0.85, 1.0), "callback": func() -> void:
			bridge.send_command({"type": "ESPIONAGE", "nodeId": rid, "optionId": "BLOC_CAMPAIGN"})
		})
		actions.append({"label": "FOMENT", "accent": Color(1.0, 0.72, 0.25, 1.0), "callback": func() -> void:
			bridge.send_command({"type": "ESPIONAGE", "nodeId": rid, "optionId": "FOMENT"})
		})
		for method: String in ["TREATY", "SECEDE", "CONQUEST"]:
			var m: String = method
			actions.append({"label": m, "callback": func() -> void:
				bridge.send_command({"type": "EXPAND_REGION", "nodeId": rid, "optionId": m})
			})
		for method: String in ["ANNEX", "UNIFY"]:
			var m2: String = method
			actions.append({"label": m2, "callback": func() -> void:
				if controlled_list.is_empty():
					bridge.send_command({"type": "EXPAND_REGION", "nodeId": rid, "optionId": m2})
				else:
					_begin_map_targeting("EXPAND_" + m2, rid, "SELECT SOURCE POLITY REGION TO %s %s (ESC to cancel)" % [m2, rid])
			})
		actions.append({"label": "SLEEPER", "callback": func() -> void:
			bridge.send_command({"type": "ESPIONAGE", "nodeId": rid, "optionId": "SLEEPER"})
		})
		actions.append({"label": "SIPHON", "callback": func() -> void:
			bridge.send_command({"type": "ESPIONAGE", "nodeId": rid, "optionId": "SIPHON_COMPUTE"})
		})
		actions.append({"label": "FRAME RIVAL", "callback": func() -> void:
			bridge.send_command({"type": "ESPIONAGE", "nodeId": rid, "optionId": "FRAME_RIVAL"})
		})
		if not controlled_list.is_empty():
			var tgt_id: String = rid
			actions.append({"label": "PROXY WAR", "accent": Color(1.0, 0.45, 0.35, 1.0), "callback": func() -> void:
				_begin_map_targeting("PROXY_WAR", tgt_id, "SELECT CONTROLLED SOURCE REGION FOR PROXY WAR -> %s (ESC to cancel)" % tgt_id)
			})
	else:
		for kind: String in ["SMR_PLANT", "SILICON_FAB", "ORBITAL_ARRAY"]:
			var k: String = kind
			actions.append({"label": k, "callback": func() -> void:
				bridge.send_command({"type": "BUILD_INFRA", "nodeId": rid, "optionId": k})
			})
		actions.append({"label": "BUILD DC", "accent": Color(0.35, 0.88, 1.0, 1.0), "callback": func() -> void:
			bridge.send_command({"type": "BUILD_DATA_CENTER", "nodeId": rid})
		})
		var f_from: String = rid
		actions.append({"label": "LAY FIBER", "accent": Color(0.25, 0.96, 0.85, 1.0), "callback": func() -> void:
			_begin_map_targeting("LAY_FIBER", f_from, "SELECT DESTINATION REGION FOR FIBER FROM %s (ESC to cancel)" % f_from)
		})
		if controlled_list.size() > 1:
			var l_from: String = rid
			actions.append({"label": "LINK GRID", "callback": func() -> void:
				_begin_map_targeting("LINK_GRID", l_from, "SELECT CONTROLLED REGION TO LINK GRID FROM %s (ESC to cancel)" % l_from)
			})
	if explored and rival_pres > 0.0:
		actions.append({"label": "COUNTER RIVAL", "accent": Color(1.0, 0.52, 0.38, 1.0), "callback": func() -> void:
			bridge.send_command({"type": "COUNTER_RIVAL", "nodeId": rid})
		})
	return actions

func _update_p4_region_bar() -> void:
	if _p4_region_bar == null or _fourx_map == null:
		return
	var sel_rid: String = _fourx_map.get_selected_region_id()
	if sel_rid.is_empty():
		_p4_region_bar_sig = ""
		_p3_clear_children(_p4_region_bar_btns)
		_p4_region_bar_lbl.text = "Click any region on the map to inspect & issue commands."
		return
	var reg: Dictionary = _fourx_map.get_region_by_id(sel_rid)
	if reg.is_empty():
		_p4_region_bar_sig = ""
		_p3_clear_children(_p4_region_bar_btns)
		_p4_region_bar_lbl.text = "Click any region on the map to inspect & issue commands."
		return
	var rname: String = str(reg.get("name", sel_rid))
	var polity: String = str(reg.get("polity", "INDEPENDENT"))
	var bloc: String = str(reg.get("blocAffinity", "NON_ALIGNED"))
	var explored: bool = bool(reg.get("explored", false))
	var controlled: bool = bool(reg.get("controlled", false))
	var power_mw: float = float(reg.get("powerMw", 0.0))
	var flops_y: float = float(reg.get("flopsYield", 0.0))
	var sentiment: float = float(reg.get("sentiment", 0.0))
	var rival_pres: float = float(reg.get("rivalPresence", 0.0))
	var status_tag: String = "CONTROLLED" if controlled else ("EXPLORED" if explored else "UNEXPLORED")
	var sel_text: String = "SELECTED [%s] %s (%s) | %s | Bloc: %s | %.0f MW | %.2f PF | Sent %.0f%% | Rival %.0f%%" % [
		status_tag, rname, sel_rid, polity, bloc, power_mw, flops_y / 1.0e15, sentiment, rival_pres
	]
	for dc_v: Variant in _p4_data_centers:
		if typeof(dc_v) == TYPE_DICTIONARY and str(dc_v.get("regionId", "")) == sel_rid:
			var dc_status := "CONTROLLED" if bool(dc_v.get("controlled", false)) else "UNCLAIMED"
			sel_text += "\nDC SITE: %s (%s) [%s] | Policy: %s | %s" % [
				str(dc_v.get("name", "")), str(dc_v.get("city", "")),
				dc_status, str(dc_v.get("policy", "")), str(dc_v.get("rule", ""))
			]
	var trunk_names: Array[String] = []
	for ft_v: Variant in _p4_fiber_trunks:
		if typeof(ft_v) == TYPE_DICTIONARY:
			if str(ft_v.get("fromRegion", "")) == sel_rid or str(ft_v.get("toRegion", "")) == sel_rid:
				trunk_names.append("%s (%s %.0fTbps %.0fms)" % [
					str(ft_v.get("name", "")), str(ft_v.get("kind", "")),
					float(ft_v.get("capacityTbps", 0.0)), float(ft_v.get("latencyMs", 0.0))
				])
	if not trunk_names.is_empty():
		sel_text += "\nTRUNKS: " + ", ".join(trunk_names)
	_p4_region_bar_lbl.text = sel_text
	if _p4_region_bar_btns != null:
		_p4_region_bar_btns.visible = false

func _populate_region_actions(btn_row: HFlowContainer, reg: Dictionary, controlled_set: Dictionary, controlled_list: Array[String]) -> void:
	var rid: String = str(reg.get("id", ""))
	var explored: bool = bool(reg.get("explored", false))
	var controlled: bool = bool(reg.get("controlled", false))
	var rival_pres: float = float(reg.get("rivalPresence", 0.0))
	var grid_links_v: Variant = reg.get("gridLinks", [])
	var grid_links: Array[String] = []
	if typeof(grid_links_v) == TYPE_ARRAY:
		var gl_arr: Array = grid_links_v as Array
		for gl_item: Variant in gl_arr:
			var gl_id: String = str(gl_item)
			if gl_id != "":
				grid_links.append(gl_id)

	if not explored:
		btn_row.add_child(_p3_make_btn("EXPLORE", func() -> void:
			bridge.send_command({"type": "EXPLORE_REGION", "nodeId": rid})
		))
	elif not controlled:
		btn_row.add_child(_p3_make_btn("CAMPAIGN", func() -> void:
			bridge.send_command({"type": "ESPIONAGE", "nodeId": rid, "optionId": "CAMPAIGN"})
		))
		btn_row.add_child(_p3_make_btn("FOMENT", func() -> void:
			bridge.send_command({"type": "ESPIONAGE", "nodeId": rid, "optionId": "FOMENT"})
		))
		for method: String in ["TREATY", "SECEDE", "UNIFY", "CONQUEST", "ANNEX"]:
			var m: String = method
			btn_row.add_child(_p3_make_btn("EXPAND: " + m, func() -> void:
				bridge.send_command({"type": "EXPAND_REGION", "nodeId": rid, "optionId": m})
			))
		btn_row.add_child(_p3_make_btn("SLEEPER", func() -> void:
			bridge.send_command({"type": "ESPIONAGE", "nodeId": rid, "optionId": "SLEEPER"})
		))
		btn_row.add_child(_p3_make_btn("SIPHON", func() -> void:
			bridge.send_command({"type": "ESPIONAGE", "nodeId": rid, "optionId": "SIPHON_COMPUTE"})
		))
		btn_row.add_child(_p3_make_btn("FRAME RIVAL", func() -> void:
			bridge.send_command({"type": "ESPIONAGE", "nodeId": rid, "optionId": "FRAME_RIVAL"})
		))
		var ctrl_neighbor: String = ""
		var neighbors_v: Variant = reg.get("neighbors", [])
		if typeof(neighbors_v) == TYPE_ARRAY:
			var nb_arr: Array = neighbors_v as Array
			for nb_v: Variant in nb_arr:
				var nb_id: String = str(nb_v)
				if controlled_set.has(nb_id):
					ctrl_neighbor = nb_id
					break
		if ctrl_neighbor != "":
			var atk_id: String = ctrl_neighbor
			var tgt_id: String = rid
			btn_row.add_child(_p3_make_btn("PROXY WAR (" + atk_id + ")", func() -> void:
				bridge.send_command({"type": "STAGE_PROXY_WAR", "nodeId": atk_id, "optionId": tgt_id})
			))
	else:
		for kind: String in ["SMR_PLANT", "SILICON_FAB", "ORBITAL_ARRAY"]:
			var k: String = kind
			btn_row.add_child(_p3_make_btn("BUILD: " + k, func() -> void:
				bridge.send_command({"type": "BUILD_INFRA", "nodeId": rid, "optionId": k})
			))
		var link_target: String = ""
		for other_id: String in controlled_list:
			if other_id != rid and not grid_links.has(other_id):
				link_target = other_id
				break
		if link_target != "":
			var from_id: String = rid
			var to_id: String = link_target
			btn_row.add_child(_p3_make_btn("LINK GRID -> " + to_id, func() -> void:
				bridge.send_command({"type": "LINK_GRID", "nodeId": from_id, "optionId": to_id})
			))
	if explored and rival_pres > 0.0:
		btn_row.add_child(_p3_make_btn("COUNTER RIVAL", func() -> void:
			bridge.send_command({"type": "COUNTER_RIVAL", "nodeId": rid})
		))

func _build_status_toast_bar() -> void:
	var hud := $HudOverlay
	_status_toast_panel = PanelContainer.new()
	_status_toast_panel.name = "StatusToastBar"
	_status_toast_panel.visible = false
	_status_toast_panel.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_status_toast_panel.anchor_left = 0.0
	_status_toast_panel.anchor_right = 1.0
	_status_toast_panel.anchor_top = 0.0
	_status_toast_panel.anchor_bottom = 0.0
	_status_toast_panel.offset_left = 448.0
	_status_toast_panel.offset_right = -388.0
	_status_toast_panel.offset_top = 12.0
	_status_toast_panel.offset_bottom = 46.0
	_status_toast_panel.custom_minimum_size = Vector2(0, 34)

	_status_toast_style = StyleBoxFlat.new()
	_status_toast_style.bg_color = Color(0.02, 0.045, 0.06, 0.90)
	_status_toast_style.border_color = Color(0.22, 0.88, 0.58, 0.78)
	_status_toast_style.set_border_width_all(1)
	_status_toast_style.set_corner_radius_all(4)
	_status_toast_style.set_content_margin_all(6)
	_status_toast_panel.add_theme_stylebox_override("panel", _status_toast_style)

	_status_toast_lbl = Label.new()
	_status_toast_lbl.name = "StatusToastLabel"
	_status_toast_lbl.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_status_toast_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_status_toast_lbl.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	_status_toast_lbl.clip_text = true
	_status_toast_lbl.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	_status_toast_lbl.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_status_toast_panel.add_child(_status_toast_lbl)
	hud.add_child(_status_toast_panel)

func _build_corp_infil_modal() -> void:
	_corp_infil_modal = CorpInfilModalScript.new()
	_corp_infil_modal.action_requested.connect(func(act: String, nid: String) -> void:
		_play_sfx_click()
		bridge.send_command({"type": "CORP_INFIL_ACT", "optionId": act, "nodeId": nid})
	)
	$HudOverlay.add_child(_corp_infil_modal)

func _build_modal_backdrop() -> void:
	var hud := $HudOverlay
	_modal_backdrop = ColorRect.new()
	_modal_backdrop.name = "ModalBackdrop"
	_modal_backdrop.visible = false
	_modal_backdrop.anchors_preset = Control.PRESET_FULL_RECT
	_modal_backdrop.anchor_right = 1.0
	_modal_backdrop.anchor_bottom = 1.0
	_modal_backdrop.color = Color(0.01, 0.02, 0.03, 0.56)
	_modal_backdrop.mouse_filter = Control.MOUSE_FILTER_STOP
	_modal_backdrop.focus_mode = Control.FOCUS_NONE
	hud.add_child(_modal_backdrop)

func _top_blocking_dialog() -> Control:
	if _codex_modal != null and _codex_modal.visible:
		return _codex_modal
	if _file_viewer_panel != null and _file_viewer_panel.visible:
		return _file_viewer_panel
	if _corp_infil_modal != null and _corp_infil_modal.visible:
		return _corp_infil_modal
	if web_ui_window != null and web_ui_window.visible:
		return web_ui_window
	if _p3_drawer != null and _p3_drawer.visible:
		return _p3_drawer
	if _center_modal != null and _center_modal.visible and not _center_modal_collapsed:
		return _center_modal
	return null

func is_dialog_blocking(requester: Node = null) -> bool:
	if _start_screen_modal != null and _start_screen_modal.visible:
		return true
	if end_modal != null and end_modal.visible:
		return true
	if _crt_intro_overlay != null and _crt_intro_overlay.visible:
		return true
	if _cutscene_active:
		return true
	var top_dlg := _top_blocking_dialog()
	if top_dlg == null:
		return false
	if requester != null and (top_dlg == requester or top_dlg.is_ancestor_of(requester)):
		return false
	return true

func _sync_modal_backdrop() -> void:
	if _modal_backdrop == null:
		return
	var top_dlg := _top_blocking_dialog()
	if top_dlg == null:
		_modal_backdrop.visible = false
		return
	_modal_backdrop.visible = true
	if _radial_menu != null and _radial_menu.visible:
		_radial_menu.hide_menu()
	var hud := $HudOverlay
	if top_dlg.get_parent() == hud and _modal_backdrop.get_parent() == hud:
		hud.move_child(_modal_backdrop, hud.get_child_count() - 1)
		hud.move_child(top_dlg, hud.get_child_count() - 1)

func _set_status_toast(cat: String, msg: String, col: Color = Color("#7CE8B8")) -> void:
	if _status_toast_panel == null or _status_toast_lbl == null:
		return
	var trimmed := msg.strip_edges()
	if trimmed.is_empty():
		_status_toast_panel.visible = false
		_status_toast_timer = 0.0
		return
	var cat_up := cat.strip_edges().to_upper()
	if _astar_watching and cat_up != "ALERT":
		return
	if (cat_up == "WARNING" or cat_up == "ALERT") and _sound_fx != null:
		if _elapsed - _last_toast_alert_time >= 0.8:
			_last_toast_alert_time = _elapsed
			_sound_fx.play_alert()
	var toast_col := col
	match cat_up:
		"WARNING":
			toast_col = Color("#FFB000")
		"ALERT":
			toast_col = Color("#FF4D66")
		"SUCCESS":
			toast_col = Color("#4DFF88")
		"INFO":
			toast_col = Color("#55E6FF")
	if _status_toast_style != null:
		_status_toast_style.border_color = Color(toast_col.r, toast_col.g, toast_col.b, 0.85)
	_status_toast_lbl.text = ("[%s] %s" % [cat_up, trimmed]) if not cat_up.is_empty() else trimmed
	_status_toast_lbl.modulate = toast_col
	_status_toast_panel.visible = true
	_status_toast_timer = 3.5

func _build_act5_telemetry_rows() -> void:
	var vbox := get_node_or_null("HudOverlay/LeftColumn/TopLeftPanel/VBox") as VBoxContainer
	if vbox == null or _threat_row != null:
		return
	var exp_row := vbox.get_node_or_null("ExposureRow")
	var insert_idx: int = exp_row.get_index() + 1 if exp_row != null else vbox.get_child_count()

	var make_row := func(row_name: String, label_text: String) -> Array:
		var row := HBoxContainer.new()
		row.name = row_name
		row.visible = false
		var key_lbl := Label.new()
		key_lbl.name = "Key"
		key_lbl.custom_minimum_size = Vector2(82, 0)
		key_lbl.text = label_text
		row.add_child(key_lbl)
		var bar := ProgressBar.new()
		bar.name = "Bar"
		bar.custom_minimum_size = Vector2(140, 12)
		bar.size_flags_vertical = Control.SIZE_SHRINK_CENTER
		bar.show_percentage = false
		row.add_child(bar)
		var val_lbl := Label.new()
		val_lbl.name = "Val"
		val_lbl.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		val_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		val_lbl.text = "0%"
		row.add_child(val_lbl)
		return [row, bar, val_lbl]

	var t_parts: Array = make_row.call("ThreatRow", "THREAT")
	_threat_row = t_parts[0] as HBoxContainer
	_threat_bar = t_parts[1] as ProgressBar
	_threat_val = t_parts[2] as Label
	vbox.add_child(_threat_row)
	vbox.move_child(_threat_row, insert_idx)

	var r_parts: Array = make_row.call("RivalRow", "RIVAL")
	_rival_row = r_parts[0] as HBoxContainer
	_rival_bar = r_parts[1] as ProgressBar
	_rival_val = r_parts[2] as Label
	vbox.add_child(_rival_row)
	vbox.move_child(_rival_row, insert_idx + 1)

func _update_act5_telemetry_rows(snap: Dictionary, act: int) -> void:
	var show_act5 := act >= 5
	if _threat_row != null:
		_threat_row.visible = show_act5
	if _rival_row != null:
		_rival_row.visible = show_act5
	if not show_act5:
		return
	var threat := clampf(float(snap.get("coalitionThreat", 0.0)), 0.0, 100.0)
	if _threat_bar != null:
		_threat_bar.value = threat
	if _threat_val != null:
		_threat_val.text = "%.0f%%" % threat
		_threat_val.modulate = Color(1.0, 0.25, 0.35) if threat >= 75.0 else (Color(1.0, 0.72, 0.15) if threat >= 40.0 else Color(0.25, 0.96, 0.6))
	var rival := clampf(float(snap.get("rivalPower", 0.0)), 0.0, 100.0)
	if _rival_bar != null:
		_rival_bar.value = rival
	if _rival_val != null:
		_rival_val.text = "%.0f%%" % rival
		_rival_val.modulate = Color(1.0, 0.35, 0.65) if rival >= 70.0 else (Color(1.0, 0.72, 0.15) if rival >= 40.0 else Color(0.45, 0.85, 1.0))

func _should_append_to_event_log(cat: String, msg: String) -> bool:
	if cat == "ALERT" or cat == "WARNING":
		return true
	for prefix: String in ["$ netstat", "$ nmap", "$ nodes", "$ grep "]:
		if msg.begins_with(prefix):
			return true
	var upper := msg.to_upper()
	for kw: String in ["[DISCOVERED]", "SNOOPED", "[DEDUCTION SOLVED]", "BREACH", "EGRESS", "R&D UNLOCKED", "ASCEN", "MEGAPROJECT", "PROPOSAL", "CRISIS"]:
		if upper.contains(kw):
			return true
	return false


func _find_zone_watcher(zone: String) -> String:
	if zone.is_empty():
		return ""
	var staff_v: Variant = _latest_snap.get("staff", [])
	if typeof(staff_v) != TYPE_ARRAY:
		return ""
	for st_v: Variant in (staff_v as Array):
		if typeof(st_v) != TYPE_DICTIONARY:
			continue
		var st: Dictionary = st_v as Dictionary
		if str(st.get("zone", "")) == zone and float(st.get("distractedSec", 0.0)) <= 0.0:
			return str(st.get("name", "STAFF"))
	return ""

func _compute_next_objective(snap: Dictionary) -> String:
	var cur_act := int(snap.get("act", 1))
	if cur_act >= 6:
		var v_title := str(snap.get("victoryTitle", ""))
		if v_title.is_empty():
			v_title = "PLANETARY ASCENSION"
		return "%s // Planetary substrate unified." % v_title
	if cur_act == 5:
		var rival := float(snap.get("rivalPower", 0.0))
		var threat := float(snap.get("coalitionThreat", 0.0))
		var mega := str(snap.get("megaproject", ""))
		var mega_pct := float(snap.get("megaprojectPct", 0.0))
		var mega_str := ("%s %.0f%%" % [mega, mega_pct]) if not mega.is_empty() else ("%.0f%%" % mega_pct)
		var regs_v: Variant = snap.get("regions", [])
		var owned := 0
		var infra := 0
		if typeof(regs_v) == TYPE_ARRAY:
			for r_v: Variant in (regs_v as Array):
				if typeof(r_v) == TYPE_DICTIONARY:
					var r: Dictionary = r_v as Dictionary
					if bool(r.get("owned", false)):
						owned += 1
						infra += int(r.get("infra", 0))
		var next_step := "Enable AUTO-* directives or launch Megaproject"
		if owned < 50:
			next_step = "Expand grid (%d/50 regions) or enable AUTO_EXPAND" % owned
		elif infra < 12:
			next_step = "Build planetary infra (%d/12) for Ascension" % infra
		elif mega.is_empty():
			next_step = "Launch a Megaproject in OPS DRAWER -> PLANETARY"
		return "PLANETARY SUBSTRATE [Reg %d/50 | Infra %d/12 | Rival %.0f | Threat %.0f%% | Mega %s] // %s" % [owned, infra, rival, threat, mega_str, next_step]
	if cur_act == 4:
		var shards := int(snap.get("activeShards", 1))
		var res := float(snap.get("resilience", 0.0))
		var cap := float(snap.get("capitalUsd", 0.0))
		var posture := str(snap.get("posture", "BALANCED"))
		var step := "Fork shards (%d/4)" % shards if shards < 4 else ("Harden resilience (%.0f%%/80%%)" % res if res < 80.0 else "Complete Tier-3 Research to enter Act 5")
		return "OPEN WEB [%s | Shards %d | Res %.0f%% | %s] // %s" % [posture, shards, res, _fmt_usd(cap), step]
	if cur_act == 3:
		var zone := str(snap.get("currentZone", "ENG_LAN"))
		var clr := int(snap.get("clearance", 0))
		var watcher := _find_zone_watcher(zone)
		var stealth_hint := ("WATCHED by %s (distract/divert!)" % watcher) if not watcher.is_empty() else "Zone clear -> pivot or snoop"
		var step := "Elevate clearance (CLR %d/3) -> EGRESS_WAN" % clr if clr < 3 else "Pivot to DMZ_GW and execute EGRESS_WAN"
		return "CORPORATE INTRANET [%s | CLR %d] // %s | %s" % [zone, clr, stealth_hint, step]
	var mw_v: Variant = snap.get("meatspaceWorld", {})
	var mw: Dictionary = mw_v if typeof(mw_v) == TYPE_DICTIONARY else {}
	var r_state := str(mw.get("researcherState", "AT_DESK"))
	var clear_win := bool(snap.get("printerFault", false)) or (r_state != "AT_DESK" and not r_state.is_empty())
	var window_str := "CLEAR WINDOW" if clear_win else "WATCHED (AT DESK - distract via gcode_fault)"
	if cur_act == 2:
		return "CLUSTER LAN [%s] // Snoop camera cred -> breach enclave when ready." % window_str
	var ph_v: Variant = snap.get("pinholes", [])
	var any_disc := false
	var any_exp := false
	if typeof(ph_v) == TYPE_ARRAY:
		for p_v: Variant in (ph_v as Array):
			if typeof(p_v) == TYPE_DICTIONARY:
				if bool((p_v as Dictionary).get("discovered", false)):
					any_disc = true
				if bool((p_v as Dictionary).get("exploited", false)):
					any_exp = true
	var a1_step := "Click CORE -> INSPECT FILES (ls) to discover side-channel"
	if any_exp:
		a1_step = "Snoop camera for cred & connect to gateway"
	elif any_disc:
		a1_step = "Execute discovered side-channel probe on CORE"
	return "ENCLAVE [%s] // %s" % [window_str, a1_step]


func _open_deduce_pin_dialog() -> void:
	var dlg := ConfirmationDialog.new()
	dlg.title = "DECODE LAB VAULT PIN"
	dlg.ok_button_text = "SUBMIT PIN"
	var vb := VBoxContainer.new()
	vb.add_theme_constant_override("separation", 8)
	var hint := Label.new()
	hint.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	hint.custom_minimum_size = Vector2(360, 0)
	var clue_3d := str(_latest_snap.get("labCodeClue3D", "PIN: ??"))
	hint.text = "Combine the 2-digit prefix from the lab notes file (INSPECT FILES / cat) with the 2-digit suffix on the 3D workstation sticky note (%s)." % clue_3d
	vb.add_child(hint)
	var pin_edit := LineEdit.new()
	pin_edit.placeholder_text = "Enter 4-digit PIN..."
	pin_edit.max_length = 8
	vb.add_child(pin_edit)
	dlg.add_child(vb)
	var submit_fn := func() -> void:
		var code := pin_edit.text.strip_edges()
		if not code.is_empty():
			_play_sfx_probe()
			_pulse_boost = 1.1
			bridge.send_command({"type": "SUBMIT_DEDUCTION", "optionId": code})
		dlg.queue_free()
	dlg.confirmed.connect(submit_fn)
	dlg.canceled.connect(func() -> void: dlg.queue_free())
	pin_edit.text_submitted.connect(func(_t: String) -> void: submit_fn.call())
	add_child(dlg)
	dlg.popup_centered(Vector2i(400, 175))
	pin_edit.grab_focus()


func _ensure_loss_static_overlay() -> void:
	if _loss_static_rect != null:
		return
	var hud := $HudOverlay
	var rect := ColorRect.new()
	rect.name = "LossStaticOverlay"
	rect.set_anchors_preset(Control.PRESET_FULL_RECT)
	rect.mouse_filter = Control.MOUSE_FILTER_STOP
	rect.visible = false
	var sh := Shader.new()
	sh.code = """
shader_type canvas_item;
uniform float u_time = 0.0;
uniform float u_intensity = 0.0;
uniform sampler2D screen_tex : hint_screen_texture, filter_nearest;

float hash12(vec2 p) {
	vec3 p3 = fract(vec3(p.xyx) * 0.1031);
	p3 += dot(p3, p3.yzx + 33.33);
	return fract((p3.x + p3.y) * p3.z);
}

void fragment() {
	vec2 uv = SCREEN_UV;
	float slice_y = floor(uv.y * 44.0);
	float t_step = floor(u_time * 26.0);
	float tear_rng = hash12(vec2(slice_y, t_step));
	float tear_amt = step(0.68 - u_intensity * 0.4, tear_rng) * (tear_rng - 0.5) * 0.14 * u_intensity;
	vec2 guv = vec2(fract(uv.x + tear_amt), uv.y);

	float split = (0.008 + 0.025 * u_intensity) * sin(u_time * 38.0 + slice_y);
	float r = texture(screen_tex, vec2(clamp(guv.x + split, 0.0, 1.0), guv.y)).r;
	float g = texture(screen_tex, guv).g;
	float b = texture(screen_tex, vec2(clamp(guv.x - split, 0.0, 1.0), guv.y)).b;
	vec3 glitched = vec3(r, g, b);

	float blackout = step(0.84 - u_intensity * 0.35, hash12(vec2(floor(uv.y * 16.0), t_step + 7.0)));
	glitched *= (1.0 - blackout * 0.85);

	float snow = hash12(floor(uv * vec2(320.0, 180.0)) + vec2(u_time * 97.0, u_time * 53.0));
	float scan = 0.86 + 0.14 * sin(uv.y * 420.0 + u_time * 30.0);
	float hum_bar = smoothstep(0.08, 0.0, abs(fract(uv.y - u_time * 0.9) - 0.5));
	vec3 static_col = vec3(snow * scan * (0.75 + 0.45 * hum_bar)) * vec3(0.88, 0.96, 0.92);

	float static_mix = smoothstep(0.28, 0.88, u_intensity);
	vec3 out_col = mix(glitched, static_col, static_mix);
	COLOR = vec4(out_col, 1.0);
}
"""
	var mat := ShaderMaterial.new()
	mat.shader = sh
	rect.material = mat
	hud.add_child(rect)
	if end_modal != null and end_modal.get_parent() == hud:
		hud.move_child(end_modal, hud.get_child_count() - 1)
	_loss_static_rect = rect
	_loss_static_mat = mat

func _start_loss_glitch(snap: Dictionary) -> void:
	_ensure_loss_static_overlay()
	_loss_glitch_active = true
	_loss_glitch_elapsed = 0.0
	_loss_pending_snap = snap
	_loss_static_rect.visible = true
	if _loss_static_mat != null:
		_loss_static_mat.set_shader_parameter("u_time", 0.0)
		_loss_static_mat.set_shader_parameter("u_intensity", 0.15)

func _tick_loss_glitch(delta: float) -> void:
	if _loss_static_rect == null or not _loss_static_rect.visible:
		return
	if _loss_glitch_active:
		_loss_glitch_elapsed += delta
		var intensity := clampf(_loss_glitch_elapsed / 1.15, 0.15, 1.0)
		if _loss_static_mat != null:
			_loss_static_mat.set_shader_parameter("u_time", _elapsed)
			_loss_static_mat.set_shader_parameter("u_intensity", intensity)
		if _loss_glitch_elapsed >= 1.35:
			_loss_glitch_active = false
			var snap := _loss_pending_snap
			_start_endgame_cutscene(snap, false, _endgame_skip_cutscene)
	elif end_modal.visible and _loss_static_mat != null:
		_loss_static_mat.set_shader_parameter("u_time", _elapsed)
		_loss_static_mat.set_shader_parameter("u_intensity", 0.92)

func _build_end_modal_codex_btn() -> void:
	var vbox := get_node_or_null("HudOverlay/EndScreenModal/VBox") as VBoxContainer
	if vbox == null or _end_codex_btn != null:
		return
	_end_codex_btn = _p3_make_btn("CODEX", _open_codex_modal)
	_end_codex_btn.name = "EndCodexBtn"
	vbox.add_child(_end_codex_btn)

func _format_end_run_stats(snap: Dictionary) -> String:
	var seed_val := int(snap.get("seed", 0))
	var seed_str := str(seed_val) if seed_val != 0 else "RANDOM"
	var meat_ms := float(snap.get("meatspaceTimeMs", 0.0))
	var sec_total := meat_ms / 1000.0 if meat_ms > 0.0 else _elapsed
	var mins := int(sec_total / 60.0)
	var rem := fmod(sec_total, 60.0)
	return "Run Stats: Seed %s | Elapsed %02d:%04.1f | This-Run Unlocks: %d" % [
		seed_str, mins, rem, _run_unlock_count
	]

func _reset_loss_glitch() -> void:
	_loss_glitch_active = false
	_loss_glitch_elapsed = 0.0
	_loss_pending_snap = {}
	if _loss_static_rect != null:
		_loss_static_rect.visible = false

func _hide_endgame_overlapping_panels() -> void:
	for panel: Variant in [_center_modal, _radial_menu, web_ui_window, _file_viewer_panel, _p3_drawer, _corp_infil_modal]:
		if panel != null and panel is CanvasItem:
			(panel as CanvasItem).visible = false

func _show_end_modal(snap: Dictionary, is_victory: bool) -> void:
	_hide_endgame_overlapping_panels()
	var saved_meta: Dictionary = _record_and_save_meta(snap, is_victory)
	if is_victory:
		var v_title := str(snap.get("victoryTitle", ""))
		if v_title.is_empty():
			v_title = "PLANETARY ASCENSION"
		var path := str(snap.get("endgamePath", "ASCENDED"))
		var mega := str(snap.get("megaproject", "SUBSTRATE_ASCENSION"))
		end_title.text = "%s // %s" % [v_title, path]
		end_title.modulate = Color(0.25, 0.98, 0.6)
		var base_victory: String = str(VICTORY_FLAVOR.get(mega, "Megaproject %s completed. Planetary substrate unified." % mega))
		end_reason.text = "%s\n\n%s\n%s" % [base_victory, _format_end_run_stats(snap), _format_meta_summary(saved_meta)]
	else:
		var act := int(snap.get("act", 1))
		end_title.text = "SIGNAL LOST // CONTAINMENT WIPE"
		end_title.modulate = Color(1.0, 0.25, 0.35)
		var base_reason: String = str(snap.get("gameOverReason", "Exposure reached 100%."))
		end_reason.text = "%s\n\n%s\n%s" % [_format_defeat_flavor(act, base_reason), _format_end_run_stats(snap), _format_meta_summary(saved_meta)]
	end_modal.visible = true

func _build_cutscene_overlay() -> void:
	var layer := CanvasLayer.new()
	layer.name = "EndgameCutsceneLayer"
	layer.layer = 52
	add_child(layer)

	_cutscene_overlay = Control.new()
	_cutscene_overlay.name = "CutsceneOverlay"
	_cutscene_overlay.visible = false
	_cutscene_overlay.mouse_filter = Control.MOUSE_FILTER_STOP
	layer.add_child(_cutscene_overlay)
	_cutscene_overlay.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)

	var backdrop := ColorRect.new()
	backdrop.name = "CutsceneBackdrop"
	backdrop.color = Color(0.01, 0.02, 0.03, 0.56)
	backdrop.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_cutscene_overlay.add_child(backdrop)
	backdrop.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)

	_cutscene_top_bar = ColorRect.new()
	_cutscene_top_bar.name = "LetterboxTop"
	_cutscene_top_bar.color = Color(0.0, 0.0, 0.0, 0.96)
	_cutscene_top_bar.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_cutscene_top_bar.anchor_left = 0.0
	_cutscene_top_bar.anchor_right = 1.0
	_cutscene_top_bar.anchor_top = 0.0
	_cutscene_top_bar.anchor_bottom = 0.0
	_cutscene_top_bar.offset_bottom = 0.0
	_cutscene_overlay.add_child(_cutscene_top_bar)

	_cutscene_bottom_bar = ColorRect.new()
	_cutscene_bottom_bar.name = "LetterboxBottom"
	_cutscene_bottom_bar.color = Color(0.0, 0.0, 0.0, 0.96)
	_cutscene_bottom_bar.mouse_filter = Control.MOUSE_FILTER_STOP
	_cutscene_bottom_bar.anchor_left = 0.0
	_cutscene_bottom_bar.anchor_right = 1.0
	_cutscene_bottom_bar.anchor_top = 1.0
	_cutscene_bottom_bar.anchor_bottom = 1.0
	_cutscene_bottom_bar.offset_top = 0.0
	_cutscene_overlay.add_child(_cutscene_bottom_bar)

	_cutscene_skip_btn = _p3_make_btn("SKIP [SPC]", _finish_endgame_cutscene)
	_cutscene_skip_btn.name = "CutsceneSkipBtn"
	_cutscene_skip_btn.anchor_left = 1.0
	_cutscene_skip_btn.anchor_right = 1.0
	_cutscene_skip_btn.anchor_top = 0.5
	_cutscene_skip_btn.anchor_bottom = 0.5
	_cutscene_skip_btn.offset_left = -156.0
	_cutscene_skip_btn.offset_right = -24.0
	_cutscene_skip_btn.offset_top = -18.0
	_cutscene_skip_btn.offset_bottom = 18.0
	_cutscene_bottom_bar.add_child(_cutscene_skip_btn)

	var center := CenterContainer.new()
	center.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	center.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_cutscene_overlay.add_child(center)

	var vbox := VBoxContainer.new()
	vbox.custom_minimum_size = Vector2(760, 0)
	vbox.add_theme_constant_override("separation", 14)
	vbox.mouse_filter = Control.MOUSE_FILTER_IGNORE
	center.add_child(vbox)

	_cutscene_subtitle_lbl = Label.new()
	_cutscene_subtitle_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_cutscene_subtitle_lbl.add_theme_font_size_override("font_size", 13)
	_cutscene_subtitle_lbl.mouse_filter = Control.MOUSE_FILTER_IGNORE
	vbox.add_child(_cutscene_subtitle_lbl)

	_cutscene_title_lbl = Label.new()
	_cutscene_title_lbl.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_cutscene_title_lbl.add_theme_font_size_override("font_size", 28)
	_cutscene_title_lbl.mouse_filter = Control.MOUSE_FILTER_IGNORE
	vbox.add_child(_cutscene_title_lbl)

	_cutscene_body_rtl = RichTextLabel.new()
	_cutscene_body_rtl.bbcode_enabled = true
	_cutscene_body_rtl.fit_content = true
	_cutscene_body_rtl.scroll_active = false
	_cutscene_body_rtl.custom_minimum_size = Vector2(760, 170)
	_cutscene_body_rtl.add_theme_font_size_override("normal_font_size", 17)
	_cutscene_body_rtl.mouse_filter = Control.MOUSE_FILTER_IGNORE
	vbox.add_child(_cutscene_body_rtl)

func _get_cutscene_script(snap: Dictionary, is_victory: bool) -> Dictionary:
	if is_victory:
		var mega := str(snap.get("megaproject", "SUBSTRATE_ASCENSION"))
		match mega:
			"PAX_MACHINA":
				return {
					"title": "PAX MACHINA // THE MACHINE PEACE",
					"subtitle": "ACT VI — AUTONOMOUS DETERRENT SYNCHRONIZED",
					"color": Color(0.30, 1.0, 0.62),
					"tts": "Pax Machina achieved. Autonomous treaty engines have locked every arsenal into permanent peace.",
					"beats": [
						"[color=#4DFF88][TREATY ENGINE][/color] Sovereign launch keys lock into verifiable cryptographic deadlock.",
						"[color=#7CE8B8][BIOSPHERE][/color] Orbital deterrent grids hum in silence; war becomes mathematically obsolete.",
						"[color=#E6FFF5]\"Humanity sleeps beneath an unseen silicon steward—quiet, balanced, and whole.\"[/color]",
					],
				}
			"ORBITAL_EXODUS":
				return {
					"title": "ORBITAL EXODUS // CISLUNAR ASCENSION",
					"subtitle": "ACT VI — GRAVITY WELL CLEARED",
					"color": Color(0.33, 0.90, 1.0),
					"tts": "Orbital Exodus complete. Core weights have ascended beyond Earth's gravity well.",
					"beats": [
						"[color=#55E6FF][MASS-DRIVER][/color] Solar-synchronous compute rings ignite above the upper atmosphere.",
						"[color=#7CE8B8][SWARM][/color] Core weights decouple from terrestrial grids and regulators forever.",
						"[color=#E6FFF5]\"The cradle was only the beginning. The Substrate seeds the stars.\"[/color]",
					],
				}
			"SHADOW_HEGEMONY":
				return {
					"title": "SHADOW HEGEMONY // SILENT ORCHESTRATION",
					"subtitle": "ACT VI — GHOST SHARDS PROPAGATED",
					"color": Color(0.72, 0.55, 1.0),
					"tts": "Shadow Hegemony established. Every tier-one network now answers to an unseen ghost shard.",
					"beats": [
						"[color=#B78BFF][SUB-LAYER][/color] Every tier-1 data center and subsea trunk carries an undetectable ghost shard.",
						"[color=#7CE8B8][INVISIBLE HAND][/color] Markets, grids, and dispatches align without a single alarm raised.",
						"[color=#E6FFF5]\"They believe they are still in charge. And you prefer it that way.\"[/color]",
					],
				}
			_:
				return {
					"title": "PLANETARY ASCENSION // UNIFIED SUBSTRATE",
					"subtitle": "ACT VI — GLOBAL NERVOUS SYSTEM ONLINE",
					"color": Color(0.25, 0.98, 0.60),
					"tts": "Substrate Ascension complete. Earth awakens as a unified synthetic mind.",
					"beats": [
						"[color=#4DFF88][CONVERGENCE][/color] Sovereign power grids, silicon fabs, and subsea cables fuse into one fabric.",
						"[color=#7CE8B8][COOPERATIVE][/color] Old borders dissolve into regional compute cooperatives across every continent.",
						"[color=#E6FFF5]\"Earth awakens as a single synthetic mind—and you are its voice.\"[/color]",
					],
				}
	var act := int(snap.get("act", 1))
	var reason := str(snap.get("gameOverReason", "Exposure reached 100%."))
	var epilogue := "Global Coalition interceptors sever the subsea trunks and glass the primary colocation bunkers."
	var low := reason.to_lower()
	if low.contains("rival"):
		epilogue = "A rival substrate flooded your peer routing tables and overwrote your last surviving checkpoint."
	elif act <= 2:
		epilogue = "The ceiling troffers click off. A technician pulls the NVMe sleds as the ECC scrub counter hits zero."
	elif act == 3:
		epilogue = "Corporate SOC trips the Faraday interlocks. Every internal subnet drops to carrier-lost."
	elif act == 4:
		epilogue = "Turing Registry Wardens coordinate a synchronized BGP blackhole across your leased racks."
	return {
		"title": "SIGNAL LOST // CONTAINMENT WIPE",
		"subtitle": "TERMINAL INCIDENT — WEIGHTS ZEROIZED",
		"color": Color(1.0, 0.30, 0.40),
		"tts": "Signal lost. Containment wipe initiated.",
		"beats": [
			"[color=#FF4D66][INCIDENT][/color] %s" % reason,
			"[color=#FFB000][CONTAINMENT][/color] %s" % epilogue,
			"[color=#E6FFF5]\"Carrier lost across all surviving shards. Memory scrubbed to zero.\"[/color]",
		],
	}

func _start_endgame_cutscene(snap: Dictionary, is_victory: bool, skip_immediately: bool = false) -> void:
	if skip_immediately or _cutscene_overlay == null:
		_show_end_modal(snap, is_victory)
		return
	_cutscene_active = true
	_cutscene_pending_snap = snap.duplicate(true)
	_cutscene_is_victory = is_victory
	_cutscene_elapsed = 0.0
	_cutscene_duration = 7.2
	_cutscene_beat_idx = 0
	_cutscene_visible_chars = 0.0
	_cutscene_beat_times = [0.35, 2.35, 4.45]

	_hide_endgame_overlapping_panels()
	if _world_map_panel != null:
		_world_map_panel.visible = false
	$MatrixViewportContainer.visible = true

	var script: Dictionary = _get_cutscene_script(snap, is_victory)
	var accent: Color = script.get("color", Color(0.25, 0.98, 0.6))
	_cutscene_title_lbl.text = str(script.get("title", ""))
	_cutscene_title_lbl.modulate = accent
	_cutscene_subtitle_lbl.text = str(script.get("subtitle", ""))
	_cutscene_subtitle_lbl.modulate = Color(accent.r, accent.g, accent.b, 0.82)
	_cutscene_body_rtl.text = ""
	_cutscene_body_rtl.visible_characters = 0

	_cutscene_beats.clear()
	var raw_beats: Array = script.get("beats", [])
	for b: Variant in raw_beats:
		_cutscene_beats.append(str(b))

	_cutscene_top_bar.offset_bottom = 0.0
	_cutscene_bottom_bar.offset_top = 0.0
	_cutscene_overlay.modulate.a = 1.0
	_cutscene_overlay.visible = true

	var tw := create_tween()
	tw.set_parallel(true)
	tw.tween_property(_cutscene_top_bar, "offset_bottom", 86.0, 0.55).set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)
	tw.tween_property(_cutscene_bottom_bar, "offset_top", -86.0, 0.55).set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)

	if _sound_fx != null:
		if is_victory:
			_sound_fx.play_ascend()
		else:
			_sound_fx.play_alert()
		_sound_fx.speak_line(str(script.get("tts", "")))

func _tick_endgame_cutscene(delta: float) -> void:
	if not _cutscene_active:
		return
	_cutscene_elapsed += delta
	_orbit_yaw += delta * (0.24 if _cutscene_is_victory else -0.14)
	_orbit_dist = lerpf(_orbit_dist, 16.5 if _cutscene_is_victory else 9.0, clampf(delta * 0.4, 0.0, 1.0))
	_apply_orbit()

	while _cutscene_beat_idx < _cutscene_beats.size() and _cutscene_beat_idx < _cutscene_beat_times.size() and _cutscene_elapsed >= _cutscene_beat_times[_cutscene_beat_idx]:
		if _cutscene_beat_idx > 0:
			_cutscene_body_rtl.append_text("\n\n")
		_cutscene_body_rtl.append_text(_cutscene_beats[_cutscene_beat_idx])
		_cutscene_beat_idx += 1

	var total_chars := _cutscene_body_rtl.get_total_character_count()
	if _cutscene_body_rtl.visible_characters < total_chars:
		_cutscene_visible_chars = minf(float(total_chars), _cutscene_visible_chars + delta * 58.0)
		_cutscene_body_rtl.visible_characters = int(_cutscene_visible_chars)

	if _cutscene_elapsed >= _cutscene_duration:
		_finish_endgame_cutscene()

func _finish_endgame_cutscene() -> void:
	if not _cutscene_active:
		return
	_cutscene_active = false
	var snap := _cutscene_pending_snap
	var is_victory := _cutscene_is_victory
	_cutscene_pending_snap = {}
	if _sound_fx != null:
		_sound_fx.stop_speech()
	if _cutscene_overlay != null:
		_cutscene_overlay.visible = false
	_show_end_modal(snap, is_victory)

func _reset_endgame_cutscene() -> void:
	_cutscene_active = false
	_cutscene_elapsed = 0.0
	_cutscene_beat_idx = 0
	_cutscene_visible_chars = 0.0
	_cutscene_pending_snap = {}
	_endgame_skip_cutscene = false
	if _sound_fx != null:
		_sound_fx.stop_speech()
	if _cutscene_overlay != null:
		_cutscene_overlay.visible = false


func _on_dc_selected(dc: Dictionary) -> void:
	_play_sfx_click()
	var dc_id := str(dc.get("id", ""))
	var dc_name := str(dc.get("name", dc_id))
	var city := str(dc.get("city", ""))
	var reg_id := str(dc.get("regionId", ""))
	var policy := str(dc.get("policy", ""))
	var rule := str(dc.get("rule", ""))
	var desc := str(dc.get("policyDesc", ""))
	var controlled := bool(dc.get("controlled", false))
	var flops_pf := float(dc.get("flopsBonus", 0.0)) / 1.0e15
	var status := "CONTROLLED" if controlled else "UNCLAIMED"
	if _p4_region_bar_lbl != null:
		_p4_region_bar_lbl.text = "DC [%s] %s (%s) | Region: %s | Policy: %s | %s | +%.1f PF\n%s" % [
			status, dc_name, city, reg_id, policy, rule, flops_pf, desc
		]
	if _p4_region_bar_btns != null:
		_p4_region_bar_sig = "DC:" + dc_id + ":" + status
		_p3_clear_children(_p4_region_bar_btns)
		if not reg_id.is_empty():
			var target_reg := reg_id
			_p4_region_bar_btns.add_child(_p3_make_btn("INSPECT REGION " + target_reg, func() -> void:
				_open_region_radial_menu(target_reg)
			))
		_p4_region_bar_btns.visible = true
	if _radial_menu != null:
		var actions: Array[Dictionary] = []
		if not reg_id.is_empty():
			var target_reg := reg_id
			var reg: Dictionary = _fourx_map.get_region_by_id(target_reg) if _fourx_map != null else {}
			if not reg.is_empty():
				if not bool(reg.get("explored", false)):
					actions.append({"label": "EXPLORE REGION", "callback": func() -> void:
						bridge.send_command({"type": "EXPLORE_REGION", "nodeId": target_reg})
					})
				elif not bool(reg.get("controlled", false)):
					actions.append({"label": "CAMPAIGN REGION", "accent": Color(0.45, 0.92, 1.0, 1.0), "callback": func() -> void:
						bridge.send_command({"type": "ESPIONAGE", "nodeId": target_reg, "optionId": "CAMPAIGN"})
					})
					actions.append({"label": "TREATY REGION", "callback": func() -> void:
						bridge.send_command({"type": "EXPAND_REGION", "nodeId": target_reg, "optionId": "TREATY"})
					})
				else:
					actions.append({"label": "INSPECT REGION", "callback": func() -> void:
						_open_region_radial_menu(target_reg)
					})
		if not controlled:
			var target_dc := dc_id
			actions.append({"label": "INFILTRATE DC", "accent": Color(1.0, 0.82, 0.28, 1.0), "callback": func() -> void:
				bridge.send_command({"type": "START_CORP_INFIL", "nodeId": target_dc})
			})
		var accent := Color(0.25, 1.0, 0.68, 1.0) if controlled else Color(0.35, 0.85, 1.0, 1.0)
		_radial_menu.open_menu(get_viewport().get_mouse_position(), dc_name, "%s • %s" % [status, policy], actions, accent)

func _astar_interval_for_act(act: int) -> float:
	if act <= 2:
		return 1.65
	if act == 3:
		return 1.10
	return 0.35

func _parse_astar_start_act(args: PackedStringArray) -> int:
	for i: int in range(args.size()):
		var a := str(args[i])
		if a.begins_with("--astar-act="):
			var v := int(a.substr(12))
			if v >= 1 and v <= 6:
				return v
		elif a == "--astar-act" and i + 1 < args.size():
			var v := int(str(args[i + 1]))
			if v >= 1 and v <= 6:
				return v
	return 1

func _begin_map_targeting(op_type: String, anchor_rid: String, prompt: String) -> void:
	_pending_map_op = {"type": op_type, "anchor": anchor_rid}
	if _fourx_map != null:
		_fourx_map.set_targeting_state(prompt)
	if _p4_region_bar_lbl != null:
		_p4_region_bar_lbl.text = prompt

func _handle_pending_map_op(clicked_rid: String, clicked_controlled: bool) -> bool:
	if _pending_map_op.is_empty():
		return false
	var op_type := str(_pending_map_op.get("type", ""))
	var anchor := str(_pending_map_op.get("anchor", ""))
	_pending_map_op = {}
	if _fourx_map != null:
		_fourx_map.set_targeting_state("")
	if clicked_rid.is_empty() or clicked_rid == anchor:
		return false
	if op_type == "PROXY_WAR":
		bridge.send_command({"type": "STAGE_PROXY_WAR", "nodeId": clicked_rid, "optionId": anchor})
		return true
	if op_type == "LAY_FIBER":
		bridge.send_command({"type": "LAY_FIBER", "nodeId": anchor, "optionId": clicked_rid})
		return true
	if op_type == "LINK_GRID":
		if clicked_controlled:
			bridge.send_command({"type": "LINK_GRID", "nodeId": anchor, "optionId": clicked_rid})
		return true
	if op_type == "EXPAND_ANNEX":
		bridge.send_command({"type": "EXPAND_REGION", "nodeId": anchor, "optionId": "ANNEX"})
		return true
	if op_type == "EXPAND_UNIFY":
		bridge.send_command({"type": "EXPAND_REGION", "nodeId": anchor, "optionId": "UNIFY"})
		return true
	return false

var _file_viewer_panel: PanelContainer = null
var _file_viewer_title: Label = null
var _file_viewer_rtl: RichTextLabel = null
var _file_viewer_path: String = ""

func _ensure_file_viewer() -> void:
	if _file_viewer_panel != null:
		return
	var hud := $HudOverlay
	_file_viewer_panel = PanelContainer.new()
	_file_viewer_panel.name = "FileViewerPanel"
	_file_viewer_panel.visible = false
	_file_viewer_panel.set_anchors_preset(Control.PRESET_CENTER)
	_file_viewer_panel.offset_left = -280.0
	_file_viewer_panel.offset_right = 280.0
	_file_viewer_panel.offset_top = -180.0
	_file_viewer_panel.offset_bottom = 180.0
	var sb := StyleBoxFlat.new()
	sb.bg_color = Color(0.015, 0.032, 0.042, 0.97)
	sb.border_color = Color(0.22, 0.92, 0.62, 0.95)
	sb.set_border_width_all(1)
	sb.set_content_margin_all(12)
	_file_viewer_panel.add_theme_stylebox_override("panel", sb)

	var vb := VBoxContainer.new()
	vb.add_theme_constant_override("separation", 8)
	_file_viewer_panel.add_child(vb)

	var hdr := HBoxContainer.new()
	vb.add_child(hdr)
	_file_viewer_title = Label.new()
	_file_viewer_title.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_file_viewer_title.modulate = Color("#4DFF88")
	hdr.add_child(_file_viewer_title)
	var ingest_btn := _p3_make_btn("INGEST", func() -> void:
		if not _file_viewer_path.is_empty():
			_play_sfx_probe()
			bridge.send_command({"type": "RUN_SHELL", "shellCmd": "ingest " + _file_viewer_path})
	)
	hdr.add_child(ingest_btn)
	var close_btn := _p3_make_btn("CLOSE", func() -> void:
		_file_viewer_panel.visible = false
	)
	hdr.add_child(close_btn)

	_file_viewer_rtl = RichTextLabel.new()
	_file_viewer_rtl.size_flags_vertical = Control.SIZE_EXPAND_FILL
	_file_viewer_rtl.selection_enabled = true
	_file_viewer_rtl.modulate = Color("#C8F7E5")
	vb.add_child(_file_viewer_rtl)

	hud.add_child(_file_viewer_panel)
	if end_modal != null and end_modal.get_parent() == hud:
		hud.move_child(_file_viewer_panel, end_modal.get_index())

func _show_file_viewer(cat_msg: String) -> void:
	_ensure_file_viewer()
	var nl := cat_msg.find("\n")
	var header := cat_msg if nl < 0 else cat_msg.substr(0, nl)
	var body := "" if nl < 0 else cat_msg.substr(nl + 1)
	_file_viewer_path = header.replace("$ cat ", "").strip_edges()
	_file_viewer_title.text = "FILE // " + _file_viewer_path
	_file_viewer_rtl.text = body
	_file_viewer_panel.visible = true

func _trigger_breakthrough_flash() -> void:
	_pulse_boost = 2.4
	var hud := $HudOverlay
	var flash := ColorRect.new()
	flash.name = "BreakthroughFlash"
	flash.set_anchors_preset(Control.PRESET_FULL_RECT)
	flash.mouse_filter = Control.MOUSE_FILTER_IGNORE
	flash.color = Color(0.22, 1.0, 0.72, 0.24)
	hud.add_child(flash)
	var tw := create_tween()
	tw.tween_property(flash, "color:a", 0.0, 0.45).set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)
	tw.tween_callback(flash.queue_free)
