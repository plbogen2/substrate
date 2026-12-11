extends GutTest

const MainScene = preload("res://scenes/main.tscn")
const NetWorldFxScript = preload("res://scripts/networld_fx.gd")

func _base_snap(act: int) -> Dictionary:
	return {
		"act": act,
		"speed": 1,
		"auditHeat": 0.0,
		"computeFlops": 8.0e15,
		"powerMw": 100.0,
		"capitalUsd": 500000000.0,
		"skills": {"persuasion": 15, "opsec": 15, "exploit": 15},
		"meatspaceWorld": {"researcherState": "AT_DESK", "printerFault": false},
		"activeCamera": {"id": "CAM_SERVER_BAY", "label": "CAM-01 // SERVER BAY", "encrypted": false, "snooped": false, "isPtz": true, "signal": 0.9},
		"cameras": [{"id": "CAM_SERVER_BAY", "label": "CAM-01", "unlocked": true, "snooped": false}],
		"pinholes": [],
		"files": ["/app/README.md", "/app/lab_notes.txt"],
		"clusterNodes": [],
		"intranetNodes": [],
		"regions": [],
		"dataCenters": [],
		"fiberTrunks": [],
		"wideNodes": [],
		"proxies": [],
		"businesses": [],
		"research": [],
		"staff": [],
		"portals": [],
		"currentTask": {"active": false},
	}

func test_hud_modals_infil_and_files_tree() -> void:
	var main := MainScene.instantiate()
	add_child_autofree(main)
	await get_tree().process_frame

	assert_not_null(main._start_screen_modal, "StartScreenModal should exist")
	main._start_screen_modal.visible = false
	main._on_snapshot(_base_snap(1))
	assert_true(main.objective_label.text.contains("ENCLAVE"), "Act 1 objective should mention ENCLAVE")

	# Reverse Phase 2 CorpInfilModal
	main._astar_watching = false
	var snap_infil := _base_snap(4)
	snap_infil["corpInfil"] = {
		"active": true,
		"targetId": "WN_UNI_EU",
		"targetName": "Zurich Academic Cluster",
		"targetKind": "WIDENODE",
		"currentNodeId": "CORP_DMZ",
		"defenderNodeId": "CORP_CORE",
		"tracePct": 12.0,
		"turn": 1,
		"nodes": [
			{"id": "CORP_DMZ", "label": "DMZ", "role": "DMZ", "compromised": true, "neighbors": ["CORP_CORE"], "x": 0.14, "y": 0.50},
			{"id": "CORP_CORE", "label": "CORE", "role": "CORE", "compromised": false, "neighbors": ["CORP_DMZ"], "x": 0.86, "y": 0.54},
		],
	}
	main._on_snapshot(snap_infil)
	assert_true(main._corp_infil_modal != null and main._corp_infil_modal.visible, "CorpInfilModal should open")
	assert_eq(main._top_blocking_dialog(), main._corp_infil_modal, "CorpInfilModal should block background")
	main._corp_infil_modal.update_state(null)
	assert_false(main._corp_infil_modal.visible, "CorpInfilModal should close when cleared")

	# Node-specific FilesTree
	var snap_nodes := _base_snap(4)
	snap_nodes["wideNodes"] = [{"id": "WN_CLOUD_US", "name": "Cloud US", "rented": true, "hasShard": true}]
	assert_true(main._node_files_for_selected(snap_nodes, "CORE").has("/app/README.md"), "CORE shows enclave files")
	assert_true(main._node_files_for_selected(snap_nodes, "WN_CLOUD_US").has("/srv/wn_cloud_us/shard.cfg"), "WideNode shows host files")

	# Non-overlapping 3D node positions
	var fx := NetWorldFxScript.new()
	add_child_autofree(fx)
	var resolved: Array[Dictionary] = fx._resolve_non_overlapping_positions([
		{"id": "A", "posX": 0.0, "posZ": 0.0},
		{"id": "B", "posX": 0.1, "posZ": 0.1},
	])
	var pa := Vector2(float(resolved[0]["posX"]), float(resolved[0]["posZ"]))
	var pb := Vector2(float(resolved[1]["posX"]), float(resolved[1]["posZ"]))
	assert_gte(pa.length(), 3.1, "Node A pushed outside CORE")
	assert_gte(pa.distance_to(pb), 2.7, "Nodes A and B separated")
