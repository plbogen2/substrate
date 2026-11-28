class_name SimBridge
extends Node

signal snapshot_received(snapshot: Dictionary)

var _pid: int = -1
var _stdio: FileAccess = null

func start(seed_value: int = 42) -> bool:
	var exe_path := ProjectSettings.globalize_path("res://bin/substrate-sim.exe")
	if not FileAccess.file_exists(exe_path):
		push_warning("substrate-sim.exe not found at: " + exe_path)
		return false

	var info := OS.execute_with_pipe(exe_path, ["--seed", str(seed_value)], false)
	if info.is_empty():
		push_error("Failed to start substrate-sim.exe")
		return false

	_pid = int(info.get("pid", -1))
	_stdio = info.get("stdio", null)
	return _stdio != null

func send_command(cmd: Dictionary) -> void:
	if _stdio == null:
		return
	_stdio.store_line(JSON.stringify(cmd))
	_stdio.flush()

func poll() -> void:
	if _stdio == null:
		return
	while _stdio.get_position() < _stdio.get_length() or _stdio.is_open():
		var line := _stdio.get_line()
		if line.is_empty():
			break
		var parsed: Variant = JSON.parse_string(line)
		if typeof(parsed) == TYPE_DICTIONARY:
			snapshot_received.emit(parsed)
		break

func stop() -> void:
	if _pid > 0:
		OS.kill(_pid)
		_pid = -1
	_stdio = null
