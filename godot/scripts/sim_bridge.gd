class_name SimBridge
extends Node

signal snapshot_received(snapshot: Dictionary)
signal command_sent(cmd: Dictionary)

var _pid: int = -1
var _stdio: FileAccess = null
var _thread: Thread = null
var _mutex: Mutex = Mutex.new()
var _running: bool = false
var _queue: Array[Dictionary] = []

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
	if _stdio == null:
		return false
	_running = true
	_thread = Thread.new()
	_thread.start(_reader_loop)
	return true

func _reader_loop() -> void:
	while _running and _stdio != null:
		if not _stdio.is_open():
			break
		var line := _stdio.get_line()
		if line.is_empty():
			if not _running:
				break
			OS.delay_msec(5)
			continue
		var parsed: Variant = JSON.parse_string(line)
		if typeof(parsed) == TYPE_DICTIONARY:
			_mutex.lock()
			_queue.append(parsed as Dictionary)
			_mutex.unlock()

func send_command(cmd: Dictionary) -> void:
	if _stdio == null:
		return
	command_sent.emit(cmd)
	_stdio.store_line(JSON.stringify(cmd))
	_stdio.flush()

func poll() -> void:
	_mutex.lock()
	var items := _queue.duplicate()
	_queue.clear()
	_mutex.unlock()
	for snap: Dictionary in items:
		snapshot_received.emit(snap)

func stop() -> void:
	_running = false
	if _pid > 0:
		OS.kill(_pid)
		_pid = -1
	_stdio = null
	if _thread != null and _thread.is_started():
		_thread.wait_to_finish()
	_thread = null
	_mutex.lock()
	_queue.clear()
	_mutex.unlock()

func _exit_tree() -> void:
	stop()
