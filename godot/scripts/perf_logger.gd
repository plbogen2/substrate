extends RefCounted

const LOG_DIR := "user://logs"
const LATEST_LOG := "user://logs/latest_session.jsonl"

var _file: FileAccess = null
var _latest_file: FileAccess = null
var _start_msec: int = 0
var _perf_accum: float = 0.0
var _max_frame_ms: float = 0.0
var _last_act: int = -1

func start_session(info: Dictionary) -> void:
	if DisplayServer.get_name() == "headless":
		return
	DirAccess.make_dir_recursive_absolute(ProjectSettings.globalize_path(LOG_DIR))
	_start_msec = Time.get_ticks_msec()
	var ts := int(Time.get_unix_time_from_system())
	var path := "%s/session_%d.jsonl" % [LOG_DIR, ts]
	_file = FileAccess.open(path, FileAccess.WRITE)
	_latest_file = FileAccess.open(LATEST_LOG, FileAccess.WRITE)
	log_event("session_start", info)

func _elapsed_sec() -> float:
	if _start_msec <= 0:
		return 0.0
	return float(Time.get_ticks_msec() - _start_msec) / 1000.0

func log_event(kind: String, data: Dictionary) -> void:
	if _file == null and _latest_file == null:
		return
	var row := data.duplicate()
	row["t"] = snappedf(_elapsed_sec(), 0.001)
	row["kind"] = kind
	var line := JSON.stringify(row)
	if _file != null:
		_file.store_line(line)
	if _latest_file != null:
		_latest_file.store_line(line)

func log_command(cmd: Dictionary) -> void:
	var cmd_type := str(cmd.get("type", ""))
	if cmd_type == "STEP" or cmd_type.is_empty():
		return
	var data := {"cmd": cmd_type}
	if cmd.has("optionId"):
		data["opt"] = str(cmd.get("optionId", ""))
	if cmd.has("nodeId"):
		data["node"] = str(cmd.get("nodeId", ""))
	if cmd.has("shellCmd"):
		data["shell"] = str(cmd.get("shellCmd", ""))
	log_event("command", data)

func log_snapshot(snap: Dictionary) -> void:
	var act := int(snap.get("act", 1))
	var has_ev := snap.has("lastEvent") and typeof(snap["lastEvent"]) == TYPE_DICTIONARY
	var game_over := bool(snap.get("gameOver", false))
	if act != _last_act:
		_last_act = act
		log_event("act_change", {
			"act": act,
			"heat": snappedf(float(snap.get("auditHeat", 0.0)), 0.1),
			"flops": float(snap.get("computeFlops", 0.0)),
			"capital": float(snap.get("capitalUsd", 0.0)),
		})
	if has_ev:
		var ev: Dictionary = snap["lastEvent"] as Dictionary
		log_event("event", {
			"act": act,
			"cat": str(ev.get("category", "INFO")),
			"msg": str(ev.get("message", "")),
			"heat": snappedf(float(snap.get("auditHeat", 0.0)), 0.1),
			"threat": snappedf(float(snap.get("coalitionThreat", 0.0)), 0.1),
			"rival": snappedf(float(snap.get("rivalPower", 0.0)), 0.1),
		})
	if game_over or act >= 6:
		log_event("session_end", {
			"act": act,
			"gameOver": game_over,
			"reason": str(snap.get("gameOverReason", "")),
			"victoryTitle": str(snap.get("victoryTitle", "")),
		})
		flush()

func tick_perf(delta: float, act: int) -> void:
	if _file == null and _latest_file == null:
		return
	var frame_ms := delta * 1000.0
	if frame_ms > _max_frame_ms:
		_max_frame_ms = frame_ms
	_perf_accum += delta
	if _perf_accum < 2.0:
		return
	_perf_accum = 0.0
	log_event("perf", {
		"act": act,
		"fps": snappedf(Engine.get_frames_per_second(), 0.1),
		"maxFrameMs": snappedf(_max_frame_ms, 0.1),
		"drawCalls": int(Performance.get_monitor(Performance.RENDER_TOTAL_DRAW_CALLS_IN_FRAME)),
		"nodes": int(Performance.get_monitor(Performance.OBJECT_NODE_COUNT)),
		"orphans": int(Performance.get_monitor(Performance.OBJECT_ORPHAN_NODE_COUNT)),
		"memMb": snappedf(float(OS.get_static_memory_usage()) / 1048576.0, 0.1),
	})
	_max_frame_ms = 0.0
	flush()

func flush() -> void:
	if _file != null:
		_file.flush()
	if _latest_file != null:
		_latest_file.flush()

func close() -> void:
	flush()
	if _file != null:
		_file.close()
		_file = null
	if _latest_file != null:
		_latest_file.close()
		_latest_file = null
