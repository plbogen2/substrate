extends GutTest

const FourXMapScript = preload("res://scripts/fourx_map.gd")

func test_world_geo_loads_countries_and_admin1() -> void:
	var map := FourXMapScript.new()
	add_child_autofree(map)
	map.size = Vector2(960, 640)
	map._ensure_geo_loaded()

	assert_eq(map._geo_countries.size(), 177, "Expected 177 Natural Earth countries")
	assert_gt(map._geo_admin1.size(), 4400, "Expected 4400+ Admin-1 subnational regions")
	assert_true(map._admin1_coords.has("REG_US_CA"), "Should include California")
	assert_true(map._admin1_coords.has("REG_US_NY"), "Should include New York")
	assert_true(map._admin1_coords.has("REG_GBR_LND"), "Should include merged Greater London")

func test_zoom_limits_and_reset() -> void:
	var map := FourXMapScript.new()
	add_child_autofree(map)
	map.size = Vector2(960, 640)
	map._globe_zoom = 3.5
	map._globe_lon = 15.0
	assert_true(map._is_globe_panned_or_zoomed(), "Should detect panned/zoomed state")
	map.reset_globe_view()
	assert_almost_eq(map._globe_zoom, 1.0, 0.01, "Reset should restore default zoom 1.0")
	assert_false(map._is_globe_panned_or_zoomed(), "Reset should clear panned/zoomed flag")

func test_hit_test_ignores_unpopulated_admin1() -> void:
	var map := FourXMapScript.new()
	add_child_autofree(map)
	map.size = Vector2(960, 640)
	map.update_regions([
		{"id": "REG_USA", "name": "US Federal", "controlled": true, "explored": true},
	], Callable(), [], [])
	map._recompute_positions()
	assert_true(map._region_by_id.has("REG_USA"), "REG_USA should be in _region_by_id")
	assert_false(map._region_by_id.has("REG_ARG_E"), "Unpopulated admin1 should not be in _region_by_id")
