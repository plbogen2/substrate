class_name SoundFx
extends Node

const MIX_RATE: float = 22050.0
const PREFS_PATH: String = "user://audio_prefs.cfg"

var _player: AudioStreamPlayer
var _playback: AudioStreamGeneratorPlayback
var _muted: bool = false
var _tts_voice_id: String = ""

func _ready() -> void:
	_load_mute_pref()
	_player = AudioStreamPlayer.new()
	var gen := AudioStreamGenerator.new()
	gen.mix_rate = MIX_RATE
	gen.buffer_length = 0.35
	_player.stream = gen
	_player.volume_db = -10.0
	_player.stream_paused = _muted
	add_child(_player)
	if DisplayServer.get_name() != "headless":
		_player.play()
		_playback = _player.get_stream_playback() as AudioStreamGeneratorPlayback
		_init_tts_voice()

func _init_tts_voice() -> void:
	var en_voices: PackedStringArray = DisplayServer.tts_get_voices_for_language("en")
	if not en_voices.is_empty():
		_tts_voice_id = en_voices[0]
		return
	var all_voices: Array[Dictionary] = DisplayServer.tts_get_voices()
	if not all_voices.is_empty():
		_tts_voice_id = str(all_voices[0].get("id", ""))

func _load_mute_pref() -> void:
	var cfg := ConfigFile.new()
	if cfg.load(PREFS_PATH) == OK:
		_muted = bool(cfg.get_value("audio", "muted", false))

func _save_mute_pref() -> void:
	var cfg := ConfigFile.new()
	cfg.load(PREFS_PATH)
	cfg.set_value("audio", "muted", _muted)
	cfg.save(PREFS_PATH)

func set_muted(muted: bool) -> void:
	_muted = muted
	_save_mute_pref()
	if _player != null:
		_player.stream_paused = muted
	if muted:
		if _playback != null:
			_playback.clear_buffer()
		stop_speech()

func is_muted() -> bool:
	return _muted

func speak_line(text: String) -> void:
	if _muted or DisplayServer.get_name() == "headless" or _tts_voice_id.is_empty() or text.strip_edges().is_empty():
		return
	DisplayServer.tts_stop()
	DisplayServer.tts_speak(text, _tts_voice_id, 75, 0.92, 1.02)

func stop_speech() -> void:
	if DisplayServer.get_name() != "headless":
		DisplayServer.tts_stop()

func play_click() -> void:
	_play_tone(880.0, 740.0, 0.035, 0.22)

func play_probe() -> void:
	_play_tone(520.0, 1080.0, 0.09, 0.28)

func play_success() -> void:
	_play_seq([523.25, 659.25, 783.99], 0.055, 0.28)

func play_warning() -> void:
	_play_seq([440.0, 370.0], 0.075, 0.30)

func play_alert() -> void:
	_play_seq([240.0, 190.0, 240.0], 0.075, 0.36)

func play_ascend() -> void:
	_play_seq([440.0, 554.37, 659.25, 880.0], 0.075, 0.32)

func _play_tone(freq_start: float, freq_end: float, dur: float, amp: float) -> void:
	if _muted or _playback == null:
		return
	var frames := mini(int(dur * MIX_RATE), _playback.get_frames_available())
	if frames <= 0:
		return
	var phase: float = 0.0
	for i in range(frames):
		var t: float = float(i) / float(maxi(1, frames - 1))
		var freq: float = lerpf(freq_start, freq_end, t)
		var env: float = (1.0 - t) * minf(1.0, float(i) / 40.0)
		phase += freq / MIX_RATE
		var sample: float = sin(phase * TAU) * amp * env
		_playback.push_frame(Vector2(sample, sample))

func _play_seq(freqs: Array[float], note_dur: float, amp: float) -> void:
	if _muted or _playback == null:
		return
	var phase: float = 0.0
	for freq in freqs:
		var frames := mini(int(note_dur * MIX_RATE), _playback.get_frames_available())
		if frames <= 0:
			return
		for i in range(frames):
			var t: float = float(i) / float(maxi(1, frames - 1))
			var env: float = (1.0 - t) * minf(1.0, float(i) / 30.0)
			phase += freq / MIX_RATE
			var sample: float = sin(phase * TAU) * amp * env
			_playback.push_frame(Vector2(sample, sample))
