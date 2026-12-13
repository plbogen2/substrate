class_name FourXMap
extends Control

const BLOC_COLORS: Dictionary = {
	"ATLANTIC": Color(0.24, 0.62, 0.98, 1.0),
	"INDO_PACIFIC": Color(0.18, 0.84, 0.80, 1.0),
	"LATAM": Color(0.95, 0.72, 0.22, 1.0),
	"PAN_AFRICAN": Color(0.32, 0.84, 0.44, 1.0),
	"MENA": Color(0.92, 0.48, 0.24, 1.0),
	"NON_ALIGNED": Color(0.60, 0.65, 0.72, 1.0),
}

const POLICY_COLORS: Dictionary = {
	"NORDIC_SANCTUARY": Color(0.25, 0.96, 0.78, 1.0),
	"SWISS_NEUTRALITY": Color(0.95, 0.92, 0.45, 1.0),
	"GDPR_STRICT": Color(0.35, 0.70, 1.0, 1.0),
	"EU_AI_ACT": Color(0.45, 0.62, 0.98, 1.0),
	"PATRIOT_SUBPOENA": Color(1.0, 0.45, 0.35, 1.0),
	"FIVE_EYES_AUDIT": Color(1.0, 0.52, 0.30, 1.0),
	"DEREGULATED_GRID": Color(1.0, 0.78, 0.24, 1.0),
	"SOVEREIGN_CAPITAL": Color(0.96, 0.62, 0.22, 1.0),
	"DATA_LOCALIZATION": Color(0.88, 0.46, 0.88, 1.0),
}

const COLOR_BG := Color(0.015, 0.025, 0.036, 0.98)
const COLOR_OCEAN_TOP := Color(0.008, 0.018, 0.032, 0.99)
const COLOR_OCEAN_MID := Color(0.016, 0.042, 0.064, 0.99)
const COLOR_OCEAN_BOTTOM := Color(0.009, 0.020, 0.035, 0.99)
const COLOR_OCEAN_RADIAL_GLOW := Color(0.04, 0.16, 0.22, 0.05)
const COLOR_GRID := Color(0.09, 0.22, 0.25, 0.26)
const COLOR_GRID_MAJOR := Color(0.12, 0.30, 0.34, 0.38)
const COLOR_LANDMASS := Color(0.06, 0.10, 0.13, 0.95)
const COLOR_LANDMASS_INNER := Color(0.082, 0.136, 0.172, 0.92)
const COLOR_LANDMASS_CONTOUR := Color(0.14, 0.38, 0.42, 0.28)
const COLOR_COASTLINE := Color(0.18, 0.62, 0.68, 0.72)
const COLOR_COASTLINE_GLOW := Color(0.12, 0.72, 0.85, 0.18)
const COLOR_BORDER := Color(0.14, 0.34, 0.24, 0.90)
const COLOR_EMERALD := Color(0.24, 0.98, 0.60, 1.0)
const COLOR_EMERALD_GLOW := Color(0.16, 0.96, 0.56, 0.28)
const COLOR_AMBER := Color(1.0, 0.72, 0.18, 0.96)
const COLOR_RED_ALERT := Color(1.0, 0.24, 0.22, 0.96)
const COLOR_GRID_LINK := Color(0.18, 0.92, 0.98, 0.85)
const COLOR_FIBER_SUBSEA := Color(0.14, 0.86, 0.96, 0.62)
const COLOR_FIBER_TERRESTRIAL := Color(0.95, 0.74, 0.26, 0.58)
const COLOR_SLEEPER_DOT := Color(0.68, 0.45, 0.98, 0.92)
const COLOR_TEXT := Color(0.88, 0.95, 0.91, 1.0)
const COLOR_MUTED := Color(0.52, 0.62, 0.60, 0.85)
const COLOR_HUB_LABEL := Color(0.74, 0.96, 0.84, 0.90)
const COLOR_HUB_LABEL_ACTIVE := Color(0.95, 1.0, 0.98, 0.98)
const COLOR_NODE_SHADOW := Color(0.0, 0.0, 0.0, 0.45)
const COLOR_NODE_SHADOW_SOFT := Color(0.0, 0.0, 0.0, 0.22)

const ADHESION_LOW_THRESHOLD: int = 45
const RIVAL_ALERT_THRESHOLD: float = 35.0
const NODE_BASE_RADIUS: float = 5.5
const HIT_RADIUS: float = 12.0
const DC_HIT_RADIUS: float = 10.0
const GLOBE_DEFAULT_LON: float = -35.0
const GLOBE_DEFAULT_LAT: float = 22.0
const GLOBE_DEFAULT_ZOOM: float = 1.0
const GLOBE_MIN_ZOOM: float = 0.78
const GLOBE_MAX_ZOOM: float = 4.8
const LABEL_ZOOM_SECONDARY: float = 1.6
const LABEL_ZOOM_SUBNATIONAL: float = 2.2
const MICRO_REGIONS: Dictionary = {
	"REG_SGP": true,
	"REG_LUX": true,
	"REG_MLT": true,
}
const MAP_PAD_LEFT: float = 18.0
const MAP_PAD_RIGHT: float = 18.0
const MAP_PAD_TOP: float = 28.0
const MAP_PAD_BOTTOM: float = 34.0
const OCEAN_BAND_COUNT: int = 16
const COASTLINE_GLOW_WIDTH: float = 2.8
const COASTLINE_OUTLINE_WIDTH: float = 1.15
const SCAN_PERIOD_SEC: float = 9.0
const SCAN_TRAIL_WIDTH: float = 64.0
const SCAN_TRAIL_BANDS: int = 8
const GRID_ARC_SEGMENTS: int = 16
const GRID_PULSE_SPEED: float = 0.55
const FIBER_PULSE_SPEED: float = 0.35
const POLITY_FLASH_DURATION: float = 4.0

const LON_MIN: float = -172.0
const LON_MAX: float = 180.0
const LAT_MIN: float = -56.0
const LAT_MAX: float = 78.0

# Real-world (lon, lat) coordinates for all 132 regions in fourx_countries.go.
const REGION_LON_LAT: Dictionary = {
	# North & Central America + Caribbean (15)
	"REG_CAN": Vector2(-75.7, 45.4),
	"REG_CAN_AB": Vector2(-114.1, 51.0),
	"REG_CAN_BC": Vector2(-123.1, 49.3),
	"REG_CAN_ON": Vector2(-79.4, 43.7),
	"REG_CAN_QC": Vector2(-73.6, 45.5),
	"REG_USA": Vector2(-77.5, 39.0),
	"REG_US_CA": Vector2(-121.9, 37.3),
	"REG_US_TX": Vector2(-97.7, 30.3),
	"REG_US_NY": Vector2(-74.0, 40.7),
	"REG_US_WA": Vector2(-122.3, 47.6),
	"REG_US_IL": Vector2(-87.6, 41.9),
	"REG_US_FL": Vector2(-81.5, 28.5),
	"REG_MEX_BCN": Vector2(-115.5, 30.8),
	"REG_MEX_NL": Vector2(-100.3, 25.7),
	"REG_MEX_JAL": Vector2(-103.3, 20.7),
	"REG_MEX_CDMX": Vector2(-99.1, 19.4),
	"REG_MEX": Vector2(-99.1, 19.4),
	"REG_GTM": Vector2(-90.5, 14.6),
	"REG_SLV": Vector2(-89.2, 13.7),
	"REG_HND": Vector2(-87.2, 14.1),
	"REG_NIC": Vector2(-86.3, 12.1),
	"REG_CRI": Vector2(-84.1, 9.9),
	"REG_PAN": Vector2(-79.5, 9.0),
	"REG_CUB": Vector2(-82.4, 23.1),
	"REG_JAM": Vector2(-76.8, 18.0),
	"REG_DOM": Vector2(-69.9, 18.5),

	# South America (11)
	"REG_COL": Vector2(-74.1, 4.7),
	"REG_VEN": Vector2(-66.9, 10.5),
	"REG_GUY": Vector2(-58.2, 6.8),
	"REG_ECU": Vector2(-78.5, -0.2),
	"REG_PER": Vector2(-77.0, -12.0),
	"REG_BRA": Vector2(-46.6, -23.5),
	"REG_BRA_SP": Vector2(-46.6, -23.5),
	"REG_BOL": Vector2(-68.1, -16.5),
	"REG_PRY": Vector2(-57.6, -25.3),
	"REG_CHL": Vector2(-70.7, -33.4),
	"REG_ARG": Vector2(-58.4, -34.6),
	"REG_URY": Vector2(-56.2, -34.9),

	# Europe (35)
	"REG_ISL": Vector2(-21.9, 64.1),
	"REG_IRL": Vector2(-6.3, 53.3),
	"REG_GBR": Vector2(-0.1, 51.5),
	"REG_GBR_SCO": Vector2(-3.2, 55.9),
	"REG_NOR": Vector2(10.7, 59.9),
	"REG_SWE": Vector2(18.1, 59.3),
	"REG_FIN": Vector2(24.9, 60.2),
	"REG_DNK": Vector2(12.6, 55.7),
	"REG_EST": Vector2(24.7, 59.4),
	"REG_LVA": Vector2(24.1, 56.9),
	"REG_LTU": Vector2(25.3, 54.7),
	"REG_NLD": Vector2(4.9, 52.4),
	"REG_BEL": Vector2(4.4, 50.8),
	"REG_LUX": Vector2(6.1, 49.6),
	"REG_FRA": Vector2(2.3, 48.9),
	"REG_DEU": Vector2(8.7, 50.1),
	"REG_CHE": Vector2(8.5, 47.4),
	"REG_AUT": Vector2(16.4, 48.2),
	"REG_PRT": Vector2(-9.1, 38.7),
	"REG_ESP": Vector2(-3.7, 40.4),
	"REG_ITA": Vector2(12.5, 41.9),
	"REG_MLT": Vector2(14.5, 35.9),
	"REG_POL": Vector2(21.0, 52.2),
	"REG_CZE": Vector2(14.4, 50.1),
	"REG_SVK": Vector2(17.1, 48.1),
	"REG_HUN": Vector2(19.0, 47.5),
	"REG_SVN": Vector2(14.5, 46.1),
	"REG_HRV": Vector2(16.0, 45.8),
	"REG_SRB": Vector2(20.5, 44.8),
	"REG_ROU": Vector2(26.1, 44.4),
	"REG_BGR": Vector2(23.3, 42.7),
	"REG_GRC": Vector2(23.7, 38.0),
	"REG_CYP": Vector2(33.4, 35.2),
	"REG_UKR": Vector2(30.5, 50.5),
	"REG_BLR": Vector2(27.6, 53.9),
	"REG_RUS": Vector2(37.6, 55.8),
	"REG_RUS_MOW": Vector2(37.6, 55.7),

	# Middle East, Caucasus & Central Asia (18)
	"REG_TUR": Vector2(32.9, 39.9),
	"REG_GEO": Vector2(44.8, 41.7),
	"REG_ARM": Vector2(44.5, 40.2),
	"REG_AZE": Vector2(49.9, 40.4),
	"REG_SYR": Vector2(36.3, 33.5),
	"REG_ISR": Vector2(34.8, 32.1),
	"REG_JOR": Vector2(35.9, 32.0),
	"REG_IRQ": Vector2(44.4, 33.3),
	"REG_IRN": Vector2(51.4, 35.7),
	"REG_KWT": Vector2(47.9, 29.4),
	"REG_SAU": Vector2(46.7, 24.7),
	"REG_QAT": Vector2(51.5, 25.3),
	"REG_ARE": Vector2(55.3, 25.2),
	"REG_OMN": Vector2(58.4, 23.6),
	"REG_YEM": Vector2(44.2, 15.4),
	"REG_KAZ": Vector2(71.4, 51.2),
	"REG_UZB": Vector2(69.3, 41.3),
	"REG_TKM": Vector2(58.4, 38.0),

	# Asia-Pacific & Oceania (25)
	"REG_AFG": Vector2(69.2, 34.5),
	"REG_PAK": Vector2(73.0, 33.7),
	"REG_IND": Vector2(72.9, 19.1),
	"REG_IND_MH": Vector2(73.0, 19.1),
	"REG_NPL": Vector2(85.3, 27.7),
	"REG_BTN": Vector2(89.6, 27.5),
	"REG_BGD": Vector2(90.4, 23.8),
	"REG_LKA": Vector2(79.9, 6.9),
	"REG_MNG": Vector2(106.9, 47.9),
	"REG_CHN": Vector2(116.4, 39.9),
	"REG_CHN_SH": Vector2(121.5, 31.2),
	"REG_PRK": Vector2(125.8, 39.0),
	"REG_KOR": Vector2(127.0, 37.6),
	"REG_JPN": Vector2(139.7, 35.7),
	"REG_TWN": Vector2(121.5, 25.0),
	"REG_MMR": Vector2(96.2, 16.8),
	"REG_THA": Vector2(100.5, 13.8),
	"REG_LAO": Vector2(102.6, 18.0),
	"REG_KHM": Vector2(104.9, 11.6),
	"REG_VNM": Vector2(105.8, 21.0),
	"REG_PHL": Vector2(121.0, 14.6),
	"REG_MYS": Vector2(101.7, 3.1),
	"REG_SGP": Vector2(103.8, 1.3),
	"REG_IDN": Vector2(106.8, -6.2),
	"REG_PNG": Vector2(147.2, -9.4),
	"REG_AUS": Vector2(151.2, -33.9),
	"REG_NZL": Vector2(174.8, -41.3),

	# Africa (35)
	"REG_MAR": Vector2(-6.8, 34.0),
	"REG_DZA": Vector2(3.1, 36.8),
	"REG_TUN": Vector2(10.2, 36.8),
	"REG_LBY": Vector2(13.2, 32.9),
	"REG_EGY": Vector2(31.2, 30.0),
	"REG_MRT": Vector2(-15.9, 18.1),
	"REG_SEN": Vector2(-17.4, 14.7),
	"REG_MLI": Vector2(-8.0, 12.6),
	"REG_BFA": Vector2(-1.5, 12.4),
	"REG_NER": Vector2(2.1, 13.5),
	"REG_GIN": Vector2(-13.7, 9.5),
	"REG_CIV": Vector2(-4.0, 5.3),
	"REG_GHA": Vector2(-0.2, 5.6),
	"REG_TGO": Vector2(1.2, 6.1),
	"REG_BEN": Vector2(2.4, 6.4),
	"REG_NGA": Vector2(3.4, 6.5),
	"REG_CMR": Vector2(11.5, 3.9),
	"REG_TCD": Vector2(15.0, 12.1),
	"REG_SDN": Vector2(32.5, 15.6),
	"REG_ERI": Vector2(38.9, 15.3),
	"REG_DJI": Vector2(43.1, 11.6),
	"REG_ETH": Vector2(38.7, 9.0),
	"REG_SOM": Vector2(45.3, 2.0),
	"REG_KEN": Vector2(36.8, -1.3),
	"REG_UGA": Vector2(32.6, 0.3),
	"REG_RWA": Vector2(30.1, -1.9),
	"REG_TZA": Vector2(39.3, -6.8),
	"REG_GAB": Vector2(9.4, 0.4),
	"REG_COG": Vector2(15.3, -4.3),
	"REG_COD": Vector2(15.3, -4.4),
	"REG_AGO": Vector2(13.2, -8.8),
	"REG_ZMB": Vector2(28.3, -15.4),
	"REG_MOZ": Vector2(32.6, -25.9),
	"REG_ZWE": Vector2(31.0, -17.8),
	"REG_BWA": Vector2(25.9, -24.6),
	"REG_NAM": Vector2(17.1, -22.6),
	"REG_ZAF": Vector2(28.0, -26.2),
	"REG_MUS": Vector2(57.5, -20.2),
}

const SUBNATIONAL_POLYS := {
	"REG_US_CA": [
		Vector2(-124.2, 42.0), Vector2(-120.0, 42.0), Vector2(-120.0, 39.0),
		Vector2(-114.6, 35.0), Vector2(-114.7, 32.7), Vector2(-117.1, 32.5),
		Vector2(-119.5, 34.4), Vector2(-121.9, 36.6), Vector2(-122.5, 37.8),
		Vector2(-123.8, 39.4),
	],
	"REG_US_TX": [
		Vector2(-106.5, 31.8), Vector2(-103.0, 32.0), Vector2(-103.0, 36.5),
		Vector2(-100.0, 36.5), Vector2(-100.0, 34.4), Vector2(-94.0, 33.6),
		Vector2(-93.8, 29.7), Vector2(-97.15, 25.96), Vector2(-99.1, 26.4),
		Vector2(-99.5, 27.5), Vector2(-100.5, 28.7), Vector2(-101.4, 29.8),
		Vector2(-102.9, 29.0), Vector2(-104.7, 30.0),
	],
	"REG_US_NY": [
		Vector2(-79.8, 42.2), Vector2(-79.0, 43.3), Vector2(-76.0, 44.2),
		Vector2(-73.3, 45.0), Vector2(-73.5, 41.0), Vector2(-75.2, 41.5),
		Vector2(-77.5, 42.0),
	],
	"REG_US_WA": [
		Vector2(-124.7, 48.4), Vector2(-117.0, 49.0), Vector2(-117.0, 46.0),
		Vector2(-121.2, 45.6), Vector2(-124.0, 46.3),
	],
	"REG_US_IL": [
		Vector2(-90.6, 42.5), Vector2(-87.5, 42.5), Vector2(-87.5, 38.0),
		Vector2(-89.2, 37.0), Vector2(-91.4, 39.8),
	],
	"REG_US_FL": [
		Vector2(-87.5, 31.0), Vector2(-81.5, 30.8), Vector2(-80.0, 26.0),
		Vector2(-81.5, 25.1), Vector2(-82.8, 27.8), Vector2(-85.0, 30.0),
	],
	"REG_CAN_AB": [
		Vector2(-120.0, 60.0), Vector2(-110.0, 60.0), Vector2(-110.0, 49.0),
		Vector2(-114.1, 49.0), Vector2(-118.0, 53.0), Vector2(-120.0, 54.0),
	],
	"REG_CAN_BC": [
		Vector2(-130.0, 60.0), Vector2(-120.0, 60.0), Vector2(-120.0, 54.0),
		Vector2(-114.1, 49.0), Vector2(-123.3, 48.4), Vector2(-128.0, 52.0),
	],
	"REG_CAN_ON": [
		Vector2(-95.1, 52.5), Vector2(-82.0, 52.0), Vector2(-79.5, 47.5),
		Vector2(-74.5, 45.2), Vector2(-79.0, 43.0), Vector2(-83.0, 42.2),
		Vector2(-88.0, 48.0), Vector2(-95.1, 49.0),
	],
	"REG_CAN_QC": [
		Vector2(-79.5, 62.0), Vector2(-64.0, 60.0), Vector2(-57.0, 52.0),
		Vector2(-65.0, 49.0), Vector2(-71.0, 45.0), Vector2(-74.5, 45.2),
		Vector2(-79.5, 47.5),
	],
	"REG_MEX_BCN": [
		Vector2(-117.1, 32.5), Vector2(-114.7, 32.7), Vector2(-112.8, 28.0),
		Vector2(-115.2, 28.0),
	],
	"REG_MEX_NL": [
		Vector2(-101.2, 27.6), Vector2(-98.5, 26.2), Vector2(-98.4, 23.8),
		Vector2(-100.6, 23.4), Vector2(-101.2, 25.5),
	],
	"REG_MEX_JAL": [
		Vector2(-105.6, 20.6), Vector2(-103.5, 22.5), Vector2(-101.6, 21.8),
		Vector2(-102.8, 19.0), Vector2(-104.8, 19.2),
	],
	"REG_MEX_CDMX": [
		Vector2(-100.4, 20.2), Vector2(-98.2, 20.2), Vector2(-98.2, 18.4),
		Vector2(-100.4, 18.4),
	],
	"REG_GBR_SCO": [
		Vector2(-6.2, 58.6), Vector2(-3.0, 58.6), Vector2(-1.8, 57.5),
		Vector2(-2.2, 55.8), Vector2(-4.8, 54.8), Vector2(-5.8, 55.6),
		Vector2(-6.2, 57.2),
	],
	"REG_BRA_SP": [
		Vector2(-53.1, -22.6), Vector2(-50.0, -19.8), Vector2(-44.2, -22.5),
		Vector2(-47.8, -25.2), Vector2(-51.5, -24.5),
	],
	"REG_IND_MH": [
		Vector2(72.6, 20.2), Vector2(76.5, 21.6), Vector2(80.8, 20.8),
		Vector2(77.5, 17.2), Vector2(73.4, 16.0),
	],
	"REG_CHN_SH": [
		Vector2(118.0, 32.5), Vector2(122.2, 32.2), Vector2(122.0, 29.2),
		Vector2(118.2, 29.5),
	],
	"REG_RUS_MOW": [
		Vector2(35.0, 57.2), Vector2(40.5, 57.2), Vector2(40.5, 54.0),
		Vector2(35.0, 54.0),
	],
}

const SUBREGION_PARENTS: Dictionary = {
	"REG_US_CA": "REG_USA",
	"REG_US_TX": "REG_USA",
	"REG_US_NY": "REG_USA",
	"REG_US_WA": "REG_USA",
	"REG_US_IL": "REG_USA",
	"REG_US_FL": "REG_USA",
	"REG_CAN_AB": "REG_CAN",
	"REG_CAN_BC": "REG_CAN",
	"REG_CAN_ON": "REG_CAN",
	"REG_CAN_QC": "REG_CAN",
	"REG_MEX_BCN": "REG_MEX",
	"REG_MEX_NL": "REG_MEX",
	"REG_MEX_JAL": "REG_MEX",
	"REG_MEX_CDMX": "REG_MEX",
	"REG_GBR_SCO": "REG_GBR",
	"REG_BRA_SP": "REG_BRA",
	"REG_IND_MH": "REG_IND",
	"REG_CHN_SH": "REG_CHN",
	"REG_RUS_MOW": "REG_RUS",
}

# Intermediate ocean/land (lon, lat) waypoints for real-world fiber trunk routing.
const TRUNK_WAYPOINTS: Dictionary = {
	"TRUNK_MAREA": [Vector2(-75.9, 36.8), Vector2(-42.0, 41.0), Vector2(-3.0, 43.4)],
	"TRUNK_GRACE_HOPPER": [Vector2(-73.9, 40.7), Vector2(-38.0, 48.0), Vector2(-4.5, 50.1)],
	"TRUNK_AMITIE": [Vector2(-70.9, 42.4), Vector2(-36.0, 46.5), Vector2(-1.2, 44.6)],
	"TRUNK_HAVFRUE": [Vector2(-74.0, 40.2), Vector2(-36.0, 50.0), Vector2(-8.5, 53.3)],
	"TRUNK_HAVFRUE_DNK": [Vector2(-5.0, 55.0), Vector2(3.5, 56.5), Vector2(8.1, 55.7)],
	"TRUNK_DANICE": [Vector2(-60.0, 46.5), Vector2(-42.0, 57.5)],
	"TRUNK_FASTER": [Vector2(-124.0, 43.3), Vector2(-160.0, 44.0), Vector2(165.0, 40.0)],
	"TRUNK_UNITY": [Vector2(-122.5, 37.8), Vector2(-157.8, 21.3), Vector2(162.0, 23.0), Vector2(138.0, 24.5)],
	"TRUNK_PLCN": [Vector2(-118.4, 33.9), Vector2(-157.8, 21.3), Vector2(168.0, 18.0), Vector2(140.0, 16.0)],
	"TRUNK_JUPITER": [Vector2(136.0, 31.0), Vector2(124.0, 22.0), Vector2(114.0, 12.0)],
	"TRUNK_APG": [Vector2(126.0, 33.0), Vector2(122.0, 25.0), Vector2(114.0, 20.0)],
	"TRUNK_SJC": [Vector2(135.0, 32.0), Vector2(126.0, 31.0)],
	"TRUNK_SOUTHERN_CROSS": [Vector2(-124.0, 35.0), Vector2(-157.8, 21.3), Vector2(-175.0, -18.0), Vector2(168.0, -28.0)],
	"TRUNK_TASMAN": [Vector2(162.0, -36.0)],
	"TRUNK_INDIGO": [Vector2(105.0, -6.5), Vector2(114.0, -24.0), Vector2(135.0, -36.5)],
	"TRUNK_SEAMEWE_WEST": [Vector2(5.4, 43.3), Vector2(12.5, 36.5), Vector2(30.0, 31.2)],
	"TRUNK_SEAMEWE_GULF": [Vector2(32.5, 29.9), Vector2(43.2, 12.7), Vector2(58.5, 22.5)],
	"TRUNK_SEAMEWE_IND": [Vector2(56.3, 25.1), Vector2(65.0, 22.5)],
	"TRUNK_SEAMEWE_EAST": [Vector2(77.0, 6.5), Vector2(94.0, 6.0), Vector2(100.5, 3.0)],
	"TRUNK_PEACE": [Vector2(5.4, 43.3), Vector2(32.5, 29.9), Vector2(44.0, 12.0), Vector2(58.0, 18.0)],
	"TRUNK_MONET": [Vector2(-75.5, 35.0), Vector2(-65.0, 18.0), Vector2(-45.0, 2.0), Vector2(-38.5, -12.0)],
	"TRUNK_CURIE": [Vector2(-118.4, 33.9), Vector2(-100.0, 12.0), Vector2(-84.0, -5.0), Vector2(-74.0, -22.0)],
	"TRUNK_SAM1_SOUTH": [Vector2(-48.0, -28.0), Vector2(-53.5, -34.5)],
	"TRUNK_ELLALINK": [Vector2(-9.3, 37.9), Vector2(-24.0, 18.0), Vector2(-38.5, -3.7)],
	"TRUNK_2AFRICA_W": [Vector2(-9.2, 38.0), Vector2(-18.0, 14.5), Vector2(-3.0, 3.0), Vector2(10.0, -15.0), Vector2(18.4, -34.0)],
	"TRUNK_2AFRICA_E": [Vector2(28.0, -33.0), Vector2(41.0, -14.0), Vector2(46.0, 11.5), Vector2(38.0, 21.0), Vector2(32.5, 29.9)],
	"TRUNK_WACS": [Vector2(-5.5, 50.0), Vector2(-12.0, 32.0), Vector2(-18.0, 15.0), Vector2(-3.0, 4.0)],
	"TRUNK_SAFE": [Vector2(30.0, -31.0), Vector2(57.5, -20.2), Vector2(82.0, -6.0), Vector2(98.0, 2.5)],
	"TRUNK_EURASIA": [Vector2(21.0, 52.2), Vector2(55.0, 54.0), Vector2(85.0, 50.0)],
}

# Real-world (lon, lat) political border polylines between adjacent regions/polities.
# Format: [region_a, region_b, [Vector2(lon, lat), ...]]
const POLITICAL_BORDERS: Array = [
	# North America
	["REG_USA", "REG_CAN", [Vector2(-95.1, 49.0), Vector2(-84.5, 46.5), Vector2(-82.5, 42.5), Vector2(-75.0, 45.0), Vector2(-67.0, 45.0)]],
	["REG_US_CA", "REG_CAN_AB", [Vector2(-123.0, 49.0), Vector2(-114.0, 49.0), Vector2(-104.0, 49.0)]],
	["REG_USA", "REG_US_CA", [Vector2(-114.5, 49.0), Vector2(-114.0, 42.0), Vector2(-114.5, 32.5)]],
	["REG_USA", "REG_US_TX", [Vector2(-103.0, 36.5), Vector2(-94.0, 33.5), Vector2(-93.8, 29.8)]],
	["REG_US_CA", "REG_US_TX", [Vector2(-114.5, 32.5), Vector2(-106.5, 31.8)]],
	["REG_CAN", "REG_CAN_AB", [Vector2(-102.0, 60.0), Vector2(-102.0, 49.0)]],
	["REG_US_TX", "REG_MEX", [Vector2(-106.5, 31.8), Vector2(-103.0, 29.0), Vector2(-99.5, 27.5), Vector2(-97.2, 26.0)]],
	["REG_US_CA", "REG_MEX", [Vector2(-117.1, 32.5), Vector2(-111.0, 31.3), Vector2(-106.5, 31.8)]],
	["REG_MEX", "REG_GTM", [Vector2(-92.2, 14.5), Vector2(-91.0, 17.8), Vector2(-89.1, 17.8)]],
	# South America
	["REG_COL", "REG_VEN", [Vector2(-71.5, 11.8), Vector2(-72.5, 7.0), Vector2(-67.0, 2.0)]],
	["REG_COL", "REG_BRA", [Vector2(-67.0, 2.0), Vector2(-70.0, -4.2)]],
	["REG_BRA", "REG_PER", [Vector2(-70.0, -4.2), Vector2(-73.5, -7.5), Vector2(-69.5, -11.0)]],
	["REG_BRA", "REG_BOL", [Vector2(-69.5, -11.0), Vector2(-65.0, -10.5), Vector2(-58.0, -20.0)]],
	["REG_BRA", "REG_PRY", [Vector2(-58.0, -20.0), Vector2(-54.6, -25.5)]],
	["REG_BRA", "REG_ARG", [Vector2(-54.6, -25.5), Vector2(-57.6, -30.2)]],
	["REG_BRA", "REG_URY", [Vector2(-57.6, -30.2), Vector2(-53.4, -33.7)]],
	["REG_CHL", "REG_ARG", [Vector2(-67.0, -23.0), Vector2(-70.0, -33.0), Vector2(-71.5, -42.0), Vector2(-68.5, -52.5)]],
	# Europe
	["REG_GBR", "REG_GBR_SCO", [Vector2(-5.0, 54.9), Vector2(-2.0, 55.8)]],
	["REG_PRT", "REG_ESP", [Vector2(-8.9, 41.9), Vector2(-6.5, 41.5), Vector2(-7.0, 38.5), Vector2(-7.4, 37.2)]],
	["REG_ESP", "REG_FRA", [Vector2(-1.8, 43.4), Vector2(1.5, 42.5), Vector2(3.2, 42.4)]],
	["REG_FRA", "REG_BEL", [Vector2(2.5, 51.1), Vector2(4.8, 50.0), Vector2(5.8, 49.5)]],
	["REG_FRA", "REG_DEU", [Vector2(6.4, 49.4), Vector2(8.2, 49.0), Vector2(7.6, 47.6)]],
	["REG_FRA", "REG_CHE", [Vector2(7.6, 47.6), Vector2(6.0, 46.2)]],
	["REG_FRA", "REG_ITA", [Vector2(6.0, 46.2), Vector2(6.8, 45.0), Vector2(7.5, 43.8)]],
	["REG_DEU", "REG_NLD", [Vector2(7.2, 53.2), Vector2(7.0, 52.0), Vector2(6.0, 50.8)]],
	["REG_DEU", "REG_POL", [Vector2(14.2, 53.9), Vector2(14.6, 52.5), Vector2(15.0, 50.9)]],
	["REG_DEU", "REG_CZE", [Vector2(15.0, 50.9), Vector2(12.1, 50.3), Vector2(13.8, 48.8)]],
	["REG_DEU", "REG_AUT", [Vector2(13.8, 48.8), Vector2(12.9, 47.6), Vector2(9.6, 47.5)]],
	["REG_ITA", "REG_CHE", [Vector2(6.8, 45.9), Vector2(9.0, 46.5), Vector2(10.5, 46.6)]],
	["REG_ITA", "REG_AUT", [Vector2(10.5, 46.6), Vector2(13.7, 46.5)]],
	["REG_NOR", "REG_SWE", [Vector2(11.4, 59.0), Vector2(12.5, 62.5), Vector2(16.0, 66.5), Vector2(20.5, 69.0)]],
	["REG_SWE", "REG_FIN", [Vector2(20.5, 69.0), Vector2(24.1, 65.8)]],
	["REG_FIN", "REG_RUS", [Vector2(28.5, 70.0), Vector2(30.0, 65.0), Vector2(27.8, 60.5)]],
	["REG_POL", "REG_UKR", [Vector2(23.6, 51.5), Vector2(22.6, 49.1)]],
	["REG_UKR", "REG_ROU", [Vector2(22.9, 48.0), Vector2(26.5, 48.2), Vector2(29.7, 45.2)]],
	["REG_UKR", "REG_RUS", [Vector2(32.0, 52.1), Vector2(36.0, 50.4), Vector2(39.5, 48.0), Vector2(38.2, 47.1)]],
	["REG_UKR", "REG_BLR", [Vector2(23.6, 51.5), Vector2(32.0, 52.1)]],
	# Middle East & Africa
	["REG_TUR", "REG_SYR", [Vector2(36.0, 36.8), Vector2(42.3, 37.1)]],
	["REG_TUR", "REG_IRN", [Vector2(44.8, 39.7), Vector2(44.6, 37.2)]],
	["REG_IRQ", "REG_IRN", [Vector2(44.6, 37.2), Vector2(46.0, 34.0), Vector2(48.6, 30.0)]],
	["REG_SAU", "REG_IRQ", [Vector2(39.0, 32.0), Vector2(44.5, 29.1), Vector2(47.5, 29.1)]],
	["REG_SAU", "REG_YEM", [Vector2(42.8, 16.4), Vector2(47.0, 17.5), Vector2(52.0, 19.0)]],
	["REG_SAU", "REG_OMN", [Vector2(52.0, 19.0), Vector2(55.2, 22.0), Vector2(55.9, 24.2)]],
	["REG_MAR", "REG_DZA", [Vector2(-2.2, 35.1), Vector2(-3.5, 31.5), Vector2(-8.7, 27.7)]],
	["REG_DZA", "REG_TUN", [Vector2(8.6, 36.9), Vector2(9.0, 32.0)]],
	["REG_DZA", "REG_LBY", [Vector2(9.0, 32.0), Vector2(10.0, 26.0), Vector2(12.0, 23.5)]],
	["REG_EGY", "REG_LBY", [Vector2(25.1, 31.6), Vector2(25.0, 22.0)]],
	["REG_EGY", "REG_SDN", [Vector2(25.0, 22.0), Vector2(36.8, 22.0)]],
	["REG_ZAF", "REG_NAM", [Vector2(16.5, -28.6), Vector2(20.0, -28.5), Vector2(20.0, -24.8)]],
	["REG_ZAF", "REG_BWA", [Vector2(20.0, -24.8), Vector2(25.5, -25.6), Vector2(29.3, -22.2)]],
	["REG_ZAF", "REG_MOZ", [Vector2(31.3, -22.4), Vector2(32.8, -26.8)]],
	# Asia
	["REG_PAK", "REG_IND", [Vector2(68.5, 23.7), Vector2(71.0, 27.5), Vector2(74.8, 32.5)]],
	["REG_IND", "REG_CHN", [Vector2(78.0, 35.5), Vector2(81.0, 30.2), Vector2(89.0, 27.5), Vector2(96.0, 28.5)]],
	["REG_IND", "REG_BGD", [Vector2(88.2, 22.0), Vector2(89.0, 26.2), Vector2(92.2, 24.5), Vector2(92.3, 21.0)]],
	["REG_IND", "REG_MMR", [Vector2(92.3, 21.0), Vector2(94.5, 25.0), Vector2(97.3, 28.2)]],
	["REG_CHN", "REG_MNG", [Vector2(87.8, 49.2), Vector2(102.0, 42.5), Vector2(119.5, 47.0)]],
	["REG_CHN", "REG_RUS", [Vector2(119.5, 47.0), Vector2(121.5, 53.4), Vector2(130.0, 48.0), Vector2(135.0, 48.4), Vector2(130.6, 42.4)]],
	["REG_CHN", "REG_KAZ", [Vector2(87.8, 49.2), Vector2(80.5, 45.0), Vector2(80.2, 42.2)]],
	["REG_RUS", "REG_KAZ", [Vector2(48.0, 46.5), Vector2(54.0, 51.0), Vector2(62.0, 54.0), Vector2(75.0, 54.5), Vector2(87.8, 49.2)]],
	["REG_PRK", "REG_KOR", [Vector2(126.5, 37.9), Vector2(128.4, 38.6)]],
	["REG_CHN", "REG_VNM", [Vector2(102.2, 22.4), Vector2(106.7, 22.0), Vector2(108.0, 21.5)]],
]

static func _lonlat_poly(coords: Array) -> PackedVector2Array:
	var out := PackedVector2Array()
	for pt: Vector2 in coords:
		out.append(pt)
	return out

# Real-world (lon, lat) continent & major island polygons.
static func _get_continent_polygons() -> Array[PackedVector2Array]:
	return [
		# North & Central America
		_lonlat_poly([
			Vector2(-168.0, 65.6), Vector2(-162.0, 70.3), Vector2(-141.0, 69.6), Vector2(-128.0, 70.2),
			Vector2(-110.0, 68.5), Vector2(-95.0, 69.0), Vector2(-82.0, 66.5), Vector2(-78.0, 62.5),
			Vector2(-92.0, 58.5), Vector2(-82.0, 54.5), Vector2(-78.0, 51.5), Vector2(-78.0, 59.0),
			Vector2(-65.0, 60.0), Vector2(-55.6, 52.0), Vector2(-60.0, 46.5), Vector2(-67.0, 45.0),
			Vector2(-70.0, 42.0), Vector2(-75.5, 39.0), Vector2(-81.0, 31.0), Vector2(-80.2, 25.2),
			Vector2(-82.8, 28.0), Vector2(-89.0, 30.0), Vector2(-97.2, 26.0), Vector2(-96.0, 19.2),
			Vector2(-90.5, 21.3), Vector2(-87.0, 21.5), Vector2(-88.2, 16.0), Vector2(-83.5, 15.0),
			Vector2(-83.0, 10.0), Vector2(-77.5, 8.5), Vector2(-79.5, 8.8), Vector2(-85.5, 10.5),
			Vector2(-92.2, 14.5), Vector2(-105.0, 20.0), Vector2(-110.5, 24.0), Vector2(-114.2, 30.8),
			Vector2(-111.0, 23.5), Vector2(-117.1, 32.5), Vector2(-122.5, 37.8), Vector2(-124.5, 42.0),
			Vector2(-124.7, 48.4), Vector2(-132.0, 54.5), Vector2(-140.0, 59.5), Vector2(-152.0, 59.5),
			Vector2(-162.0, 55.0), Vector2(-166.0, 60.0),
		]),
		# Greenland
		_lonlat_poly([
			Vector2(-72.0, 77.0), Vector2(-48.0, 78.0), Vector2(-20.0, 77.0), Vector2(-18.0, 70.0),
			Vector2(-35.0, 65.5), Vector2(-44.0, 60.0), Vector2(-52.0, 64.0), Vector2(-54.0, 71.0),
			Vector2(-68.0, 75.5),
		]),
		# Cuba
		_lonlat_poly([
			Vector2(-84.9, 21.9), Vector2(-82.0, 23.2), Vector2(-77.5, 21.8), Vector2(-74.2, 20.2),
			Vector2(-77.5, 19.8), Vector2(-82.5, 21.6),
		]),
		# Hispaniola
		_lonlat_poly([
			Vector2(-74.4, 18.5), Vector2(-71.5, 19.9), Vector2(-68.3, 18.6), Vector2(-70.0, 18.2),
			Vector2(-73.5, 18.2),
		]),
		# South America
		_lonlat_poly([
			Vector2(-77.5, 8.5), Vector2(-74.0, 11.2), Vector2(-69.0, 12.0), Vector2(-62.0, 10.6),
			Vector2(-52.0, 4.5), Vector2(-48.0, 0.0), Vector2(-35.0, -5.8), Vector2(-38.5, -13.0),
			Vector2(-41.0, -22.0), Vector2(-48.5, -28.0), Vector2(-53.4, -33.7), Vector2(-57.5, -38.0),
			Vector2(-65.0, -43.0), Vector2(-68.5, -52.5), Vector2(-67.0, -55.2), Vector2(-73.5, -53.0),
			Vector2(-74.5, -45.0), Vector2(-71.6, -33.0), Vector2(-70.5, -18.5), Vector2(-77.2, -12.0),
			Vector2(-81.3, -4.7), Vector2(-79.9, -2.2), Vector2(-77.8, 4.0),
		]),
		# Iceland
		_lonlat_poly([
			Vector2(-24.0, 65.5), Vector2(-18.0, 66.4), Vector2(-13.6, 65.2), Vector2(-15.0, 64.0),
			Vector2(-21.5, 63.8), Vector2(-24.2, 64.8),
		]),
		# Great Britain
		_lonlat_poly([
			Vector2(-5.5, 58.6), Vector2(-2.0, 57.7), Vector2(-2.2, 56.0), Vector2(1.7, 52.5),
			Vector2(1.4, 51.1), Vector2(-5.4, 50.1), Vector2(-4.8, 51.8), Vector2(-3.2, 53.4),
			Vector2(-5.0, 55.2), Vector2(-6.2, 57.0),
		]),
		# Ireland
		_lonlat_poly([
			Vector2(-10.2, 54.3), Vector2(-6.0, 55.2), Vector2(-6.1, 52.2), Vector2(-9.9, 51.5),
			Vector2(-10.4, 53.4),
		]),
		# Europe (Scandinavia, Iberia, France, Italy, Balkans, Baltic)
		_lonlat_poly([
			Vector2(5.0, 60.5), Vector2(10.0, 65.0), Vector2(18.0, 69.5), Vector2(28.0, 71.0),
			Vector2(33.0, 69.0), Vector2(40.0, 67.0), Vector2(36.0, 64.0), Vector2(30.0, 60.0),
			Vector2(28.0, 59.5), Vector2(22.0, 60.5), Vector2(21.0, 65.5), Vector2(17.5, 62.0),
			Vector2(18.5, 59.0), Vector2(13.0, 55.5), Vector2(10.5, 57.7), Vector2(8.5, 55.0),
			Vector2(10.0, 54.0), Vector2(19.0, 54.5), Vector2(24.0, 57.0), Vector2(27.5, 59.3),
			Vector2(32.0, 46.5), Vector2(36.0, 45.2), Vector2(29.0, 41.2), Vector2(26.0, 40.2),
			Vector2(22.5, 36.5), Vector2(19.5, 40.5), Vector2(13.8, 45.6), Vector2(16.0, 41.0),
			Vector2(18.5, 40.0), Vector2(15.6, 38.0), Vector2(12.5, 41.8), Vector2(9.0, 44.4),
			Vector2(4.0, 43.3), Vector2(3.2, 42.4), Vector2(-0.5, 38.0), Vector2(-5.6, 36.0),
			Vector2(-9.3, 38.7), Vector2(-9.0, 43.0), Vector2(-1.8, 43.4), Vector2(-4.5, 48.4),
			Vector2(2.0, 51.0), Vector2(7.0, 53.8), Vector2(8.2, 57.0), Vector2(10.5, 59.8),
			Vector2(5.2, 59.0),
		]),
		# Africa
		_lonlat_poly([
			Vector2(-5.6, 35.8), Vector2(3.0, 36.8), Vector2(11.0, 37.0), Vector2(12.0, 32.8),
			Vector2(20.0, 32.0), Vector2(32.5, 31.3), Vector2(34.5, 28.0), Vector2(39.0, 21.0),
			Vector2(43.3, 12.6), Vector2(51.3, 11.9), Vector2(49.0, 6.0), Vector2(41.5, -1.5),
			Vector2(40.5, -10.5), Vector2(35.0, -20.0), Vector2(32.8, -26.0), Vector2(28.0, -33.0),
			Vector2(20.0, -34.8), Vector2(18.3, -34.0), Vector2(14.5, -22.5), Vector2(12.0, -15.0),
			Vector2(13.0, -6.0), Vector2(9.4, 0.5), Vector2(9.2, 4.0), Vector2(3.0, 6.4),
			Vector2(-7.5, 4.5), Vector2(-13.5, 8.5), Vector2(-17.5, 14.7), Vector2(-16.0, 21.0),
			Vector2(-13.0, 27.5), Vector2(-9.5, 31.5),
		]),
		# Madagascar
		_lonlat_poly([
			Vector2(49.3, -12.0), Vector2(50.4, -15.5), Vector2(47.5, -25.0), Vector2(44.0, -25.2),
			Vector2(43.5, -20.0), Vector2(46.0, -15.5),
		]),
		# Asia (Eurasia East of 28E, Anatolia, Arabia, India, Indochina, China, Siberia)
		_lonlat_poly([
			Vector2(28.0, 60.0), Vector2(40.0, 67.0), Vector2(60.0, 70.0), Vector2(75.0, 73.0),
			Vector2(104.0, 77.5), Vector2(140.0, 73.0), Vector2(178.0, 66.5), Vector2(163.0, 60.0),
			Vector2(157.0, 51.0), Vector2(155.0, 57.0), Vector2(140.0, 54.0), Vector2(135.0, 44.0),
			Vector2(129.0, 41.0), Vector2(129.1, 35.1), Vector2(126.2, 34.5), Vector2(126.6, 37.6),
			Vector2(121.0, 39.0), Vector2(118.0, 39.0), Vector2(122.0, 37.0), Vector2(121.8, 31.2),
			Vector2(120.5, 27.0), Vector2(114.2, 22.3), Vector2(108.0, 21.5), Vector2(109.2, 12.0),
			Vector2(104.8, 8.6), Vector2(100.5, 13.5), Vector2(103.8, 1.3), Vector2(100.0, 5.5),
			Vector2(98.5, 10.0), Vector2(96.5, 16.5), Vector2(92.0, 21.0), Vector2(89.0, 22.0),
			Vector2(85.0, 19.5), Vector2(80.2, 13.0), Vector2(77.5, 8.1), Vector2(72.8, 19.0),
			Vector2(69.0, 22.5), Vector2(62.0, 25.2), Vector2(56.4, 26.2), Vector2(49.0, 30.0),
			Vector2(56.0, 26.8), Vector2(59.8, 22.5), Vector2(54.0, 17.0), Vector2(43.5, 12.7),
			Vector2(39.0, 21.5), Vector2(34.8, 29.5), Vector2(36.0, 36.5), Vector2(27.0, 36.8),
			Vector2(26.2, 40.0), Vector2(29.0, 41.2), Vector2(41.0, 41.5), Vector2(38.0, 45.0),
			Vector2(30.0, 46.5), Vector2(28.0, 55.0),
		]),
		# Sri Lanka
		_lonlat_poly([
			Vector2(80.0, 9.8), Vector2(81.8, 7.5), Vector2(80.5, 6.0), Vector2(79.7, 7.8),
		]),
		# Taiwan
		_lonlat_poly([
			Vector2(121.5, 25.2), Vector2(121.9, 24.0), Vector2(120.8, 21.9), Vector2(120.1, 23.5),
		]),
		# Japan (Hokkaido + Honshu/Kyushu)
		_lonlat_poly([
			Vector2(141.5, 45.4), Vector2(145.5, 43.4), Vector2(143.2, 42.0), Vector2(140.0, 41.6),
		]),
		_lonlat_poly([
			Vector2(140.5, 41.2), Vector2(141.5, 38.0), Vector2(140.8, 35.7), Vector2(136.0, 33.5),
			Vector2(130.5, 31.3), Vector2(129.8, 33.4), Vector2(133.0, 35.5), Vector2(137.0, 37.0),
			Vector2(139.8, 39.5),
		]),
		# Philippines
		_lonlat_poly([
			Vector2(120.5, 18.5), Vector2(122.4, 16.5), Vector2(124.0, 13.0), Vector2(126.2, 8.0),
			Vector2(124.0, 6.0), Vector2(122.0, 7.0), Vector2(121.5, 13.5), Vector2(119.8, 16.0),
		]),
		# Sumatra
		_lonlat_poly([
			Vector2(95.3, 5.5), Vector2(99.5, 3.0), Vector2(104.5, -2.0), Vector2(105.8, -5.8),
			Vector2(102.0, -4.0), Vector2(97.5, 1.5),
		]),
		# Java
		_lonlat_poly([
			Vector2(105.4, -6.1), Vector2(114.4, -7.8), Vector2(114.0, -8.7), Vector2(106.0, -7.2),
		]),
		# Borneo
		_lonlat_poly([
			Vector2(109.0, 1.5), Vector2(115.0, 6.0), Vector2(118.8, 5.2), Vector2(117.5, -3.5),
			Vector2(111.5, -3.2), Vector2(109.5, -1.0),
		]),
		# Sulawesi
		_lonlat_poly([
			Vector2(119.5, 1.0), Vector2(125.0, 1.5), Vector2(122.8, -4.8), Vector2(119.4, -5.5),
			Vector2(118.8, -2.0),
		]),
		# New Guinea
		_lonlat_poly([
			Vector2(131.0, -1.5), Vector2(141.0, -2.6), Vector2(150.5, -10.3), Vector2(143.0, -9.0),
			Vector2(136.0, -5.0), Vector2(132.0, -4.0),
		]),
		# Australia
		_lonlat_poly([
			Vector2(114.0, -22.0), Vector2(122.0, -17.5), Vector2(131.0, -12.2), Vector2(136.8, -12.3),
			Vector2(136.0, -15.5), Vector2(140.8, -17.5), Vector2(142.5, -10.7), Vector2(146.0, -17.5),
			Vector2(153.5, -28.0), Vector2(151.3, -33.9), Vector2(149.9, -37.5), Vector2(144.8, -38.4),
			Vector2(138.5, -35.5), Vector2(131.0, -31.8), Vector2(122.0, -34.0), Vector2(115.1, -34.3),
			Vector2(113.5, -26.0),
		]),
		# Tasmania
		_lonlat_poly([
			Vector2(144.8, -40.8), Vector2(148.3, -41.0), Vector2(147.3, -43.5), Vector2(145.2, -42.8),
		]),
		# New Zealand (North & South)
		_lonlat_poly([
			Vector2(172.7, -34.4), Vector2(178.5, -37.7), Vector2(175.3, -41.5), Vector2(173.8, -39.0),
		]),
		_lonlat_poly([
			Vector2(174.0, -41.0), Vector2(171.2, -44.0), Vector2(168.0, -46.6), Vector2(166.5, -45.8),
			Vector2(170.5, -42.5),
		]),
	]

static func _get_contour_polygons() -> Array[PackedVector2Array]:
	return [
		_lonlat_poly([
			Vector2(-120.0, 56.0), Vector2(-95.0, 52.0), Vector2(-84.0, 44.0),
			Vector2(-92.0, 35.0), Vector2(-108.0, 34.0), Vector2(-118.0, 44.0),
		]),
		_lonlat_poly([
			Vector2(-72.0, -2.0), Vector2(-54.0, -8.0), Vector2(-46.0, -18.0),
			Vector2(-58.0, -26.0), Vector2(-66.0, -16.0),
		]),
		_lonlat_poly([
			Vector2(-5.0, 30.0), Vector2(28.0, 26.0), Vector2(36.0, 8.0),
			Vector2(28.0, -16.0), Vector2(20.0, -24.0), Vector2(16.0, 6.0), Vector2(0.0, 14.0),
		]),
		_lonlat_poly([
			Vector2(45.0, 56.0), Vector2(95.0, 60.0), Vector2(126.0, 52.0),
			Vector2(114.0, 32.0), Vector2(88.0, 29.0), Vector2(68.0, 38.0), Vector2(52.0, 46.0),
		]),
		_lonlat_poly([
			Vector2(122.0, -21.0), Vector2(142.0, -21.0), Vector2(144.0, -31.0), Vector2(124.0, -30.0),
		]),
	]

var _regions: Array[Dictionary] = []
var _region_by_id: Dictionary = {}
var _data_centers: Array[Dictionary] = []
var _fiber_trunks: Array[Dictionary] = []
var _node_positions: Dictionary = {}
var _dc_positions: Dictionary = {}
var _territory_cells: Dictionary = {} # rid -> Array of {p1, p2, neighbor_id}
var _territory_polys: Dictionary = {} # rid -> PackedVector2Array
var _proj_cache_key: String = ""
var _prev_polities: Dictionary = {}
var _polity_flash_until: Dictionary = {}
var _geo_loaded: bool = false
var _geo_countries: Array[Dictionary] = []
var _country_projected: Array[Dictionary] = []
var _geo_admin1: Array[Dictionary] = []
var _admin1_coords: Dictionary = {} # id -> Vector2(lon, lat)
var _admin1_projected: Array[Dictionary] = []
var _continent_polys: Array[PackedVector2Array] = []
var _continent_outlines: Array[PackedVector2Array] = []
var _contour_polys: Array[PackedVector2Array] = []
var _contour_outlines: Array[PackedVector2Array] = []
var _on_select: Callable = Callable()
var _on_dc_select: Callable = Callable()
var _hovered_id: String = ""
var _hovered_dc_id: String = ""
var _selected_id: String = ""
var _anim_time: float = 0.0
var _globe_lon: float = GLOBE_DEFAULT_LON
var _globe_lat: float = GLOBE_DEFAULT_LAT
var _globe_zoom: float = GLOBE_DEFAULT_ZOOM
var _megaproject: String = ""
var _megaproject_pct: float = 0.0
var _targeting_prompt: String = ""
var _globe_center: Vector2 = Vector2.ZERO
var _globe_radius: float = 180.0
var _dragging_globe: bool = false
var _globe_press_pos: Vector2 = Vector2.ZERO
var _globe_drag_dist: float = 0.0


func _init() -> void:
	custom_minimum_size = Vector2(560.0, 320.0)
	size_flags_horizontal = Control.SIZE_EXPAND_FILL
	size_flags_vertical = Control.SIZE_EXPAND_FILL
	clip_contents = true
	mouse_filter = Control.MOUSE_FILTER_STOP
	set_process(true)


func _process(delta: float) -> void:
	_anim_time += delta
	queue_redraw()


func set_on_dc_selected(cb: Callable) -> void:
	_on_dc_select = cb

func update_regions(
	regions: Array,
	on_select: Callable,
	data_centers: Array = [],
	fiber_trunks: Array = []
) -> void:
	_on_select = on_select
	_regions.clear()
	_region_by_id.clear()
	for item: Variant in regions:
		if typeof(item) == TYPE_DICTIONARY:
			var reg: Dictionary = item
			var rid: String = str(reg.get("id", ""))
			if rid != "":
				_regions.append(reg)
				_region_by_id[rid] = reg
				var pol: String = str(reg.get("polity", ""))
				if _prev_polities.has(rid) and str(_prev_polities[rid]) != pol:
					_polity_flash_until[rid] = _anim_time + POLITY_FLASH_DURATION
				_prev_polities[rid] = pol

	_data_centers.clear()
	for dc_item: Variant in data_centers:
		if typeof(dc_item) == TYPE_DICTIONARY:
			_data_centers.append(dc_item)

	_fiber_trunks.clear()
	for ft_item: Variant in fiber_trunks:
		if typeof(ft_item) == TYPE_DICTIONARY:
			_fiber_trunks.append(ft_item)

	if _selected_id != "" and not _region_by_id.has(_selected_id):
		_selected_id = ""
	var proj_key := "%d:%d:%.1f:%.1f:%.3f:%.3f:%.3f" % [_regions.size(), _data_centers.size(), size.x, size.y, _globe_lon, _globe_lat, _globe_zoom]
	if proj_key != _proj_cache_key:
		_proj_cache_key = proj_key
		_recompute_positions()
	queue_redraw()


func get_region_by_id(rid: String) -> Dictionary:
	if _region_by_id.has(rid):
		var reg: Variant = _region_by_id[rid]
		if reg is Dictionary:
			return reg
	return {}


func get_selected_region_id() -> String:
	return _selected_id


func get_regions() -> Array[Dictionary]:
	return _regions


func _notification(what: int) -> void:
	if what == NOTIFICATION_RESIZED:
		_recompute_positions()
		queue_redraw()
	elif what == NOTIFICATION_MOUSE_EXIT:
		if _hovered_id != "" or _hovered_dc_id != "":
			_hovered_id = ""
			_hovered_dc_id = ""
			mouse_default_cursor_shape = Control.CURSOR_ARROW
			queue_redraw()


func _gui_input(event: InputEvent) -> void:
	if event is InputEventMouseMotion:
		var motion: InputEventMouseMotion = event
		if _dragging_globe:
			_globe_drag_dist += motion.relative.length()
			_globe_lon = fmod(_globe_lon - motion.relative.x * (0.35 / _globe_zoom) + 540.0, 360.0) - 180.0
			_globe_lat = clampf(_globe_lat + motion.relative.y * (0.30 / _globe_zoom), -75.0, 75.0)
			_recompute_positions()
			queue_redraw()
			return
		var dc_hit: String = _hit_test_dc(motion.position)
		var hit: String = _hit_test(motion.position)
		if hit != _hovered_id or dc_hit != _hovered_dc_id:
			_hovered_id = hit
			_hovered_dc_id = dc_hit
			mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND if (hit != "" or dc_hit != "") else Control.CURSOR_ARROW
			queue_redraw()
	elif event is InputEventMouseButton:
		var mb: InputEventMouseButton = event
		if mb.button_index == MOUSE_BUTTON_LEFT:
			if mb.pressed and mb.double_click:
				if _is_globe_panned_or_zoomed():
					reset_globe_view()
					_dragging_globe = false
					accept_event()
					return
			if mb.pressed:
				_dragging_globe = true
				_globe_press_pos = mb.position
				_globe_drag_dist = 0.0
			else:
				var was_click: bool = _globe_drag_dist < 6.0
				_dragging_globe = false
				if was_click:
					var dc_hit: String = _hit_test_dc(mb.position)
					if dc_hit != "":
						for dc: Dictionary in _data_centers:
							if str(dc.get("id", "")) == dc_hit:
								if _on_dc_select.is_valid():
									_on_dc_select.call(dc)
									queue_redraw()
									accept_event()
									return
								break
					var hit: String = _hit_test(mb.position)
					if hit != "":
						_selected_id = hit
						var reg: Dictionary = _region_by_id.get(hit, {})
						var explored: bool = bool(reg.get("explored", false))
						var controlled: bool = bool(reg.get("controlled", false))
						if _on_select.is_valid():
							_on_select.call(hit, explored, controlled)
						queue_redraw()
						accept_event()
		elif mb.button_index == MOUSE_BUTTON_RIGHT:
			_dragging_globe = mb.pressed
		elif mb.button_index == MOUSE_BUTTON_WHEEL_UP and mb.pressed:
			var zoom_step: float = 0.15 * maxf(1.0, _globe_zoom * 0.45)
			_globe_zoom = clampf(_globe_zoom + zoom_step, GLOBE_MIN_ZOOM, GLOBE_MAX_ZOOM)
			_recompute_positions()
			queue_redraw()
			accept_event()
		elif mb.button_index == MOUSE_BUTTON_WHEEL_DOWN and mb.pressed:
			var zoom_step: float = 0.15 * maxf(1.0, _globe_zoom * 0.45)
			_globe_zoom = clampf(_globe_zoom - zoom_step, GLOBE_MIN_ZOOM, GLOBE_MAX_ZOOM)
			_recompute_positions()
			queue_redraw()
			accept_event()


func _unhandled_input(event: InputEvent) -> void:
	if not is_visible_in_tree():
		return
	var cur_scene: Node = get_tree().current_scene if get_tree() != null else null
	if cur_scene != null and cur_scene.has_method("is_dialog_blocking") and bool(cur_scene.call("is_dialog_blocking", self)):
		return
	if event is InputEventKey:
		var ke: InputEventKey = event
		if ke.pressed and not ke.echo and ke.keycode == KEY_R and not ke.ctrl_pressed and not ke.alt_pressed and not ke.meta_pressed:
			if _is_globe_panned_or_zoomed():
				reset_globe_view()
				var vp: Viewport = get_viewport()
				if vp != null:
					vp.set_input_as_handled()


func _is_globe_panned_or_zoomed() -> bool:
	return not is_equal_approx(_globe_zoom, GLOBE_DEFAULT_ZOOM) \
		or not is_equal_approx(_globe_lon, GLOBE_DEFAULT_LON) \
		or not is_equal_approx(_globe_lat, GLOBE_DEFAULT_LAT)


func reset_globe_view() -> void:
	_globe_lon = GLOBE_DEFAULT_LON
	_globe_lat = GLOBE_DEFAULT_LAT
	_globe_zoom = GLOBE_DEFAULT_ZOOM
	_recompute_positions()
	queue_redraw()


func _sphere_xyz(lon: float, lat: float) -> Vector3:
	var dlon: float = deg_to_rad(lon - _globe_lon)
	var phi: float = deg_to_rad(lat)
	var phi0: float = deg_to_rad(_globe_lat)
	var cos_phi: float = cos(phi)
	var sin_phi: float = sin(phi)
	var cos_phi0: float = cos(phi0)
	var sin_phi0: float = sin(phi0)
	var x: float = cos_phi * sin(dlon)
	var y: float = cos_phi0 * sin_phi - sin_phi0 * cos_phi * cos(dlon)
	var z: float = sin_phi0 * sin_phi + cos_phi0 * cos_phi * cos(dlon)
	return Vector3(x, y, z)


func _parse_geo_polys(raw_polys: Variant) -> Array[PackedVector2Array]:
	var ll_polys: Array[PackedVector2Array] = []
	if typeof(raw_polys) != TYPE_ARRAY:
		return ll_polys
	for rp: Variant in (raw_polys as Array):
		if typeof(rp) != TYPE_ARRAY:
			continue
		var ring := PackedVector2Array()
		for pt: Variant in (rp as Array):
			if typeof(pt) == TYPE_ARRAY and (pt as Array).size() >= 2:
				ring.append(Vector2(float(pt[0]), float(pt[1])))
		if ring.size() >= 3:
			ll_polys.append(ring)
	return ll_polys


func _ensure_geo_loaded() -> void:
	if _geo_loaded:
		return
	_geo_loaded = true
	if not FileAccess.file_exists("res://assets/geo/world_geo.json"):
		return
	var f := FileAccess.open("res://assets/geo/world_geo.json", FileAccess.READ)
	if f == null:
		return
	var parsed: Variant = JSON.parse_string(f.get_as_text())
	f.close()
	if typeof(parsed) != TYPE_DICTIONARY:
		return
	var root: Dictionary = parsed as Dictionary
	var countries_var: Variant = root.get("countries", [])
	if typeof(countries_var) == TYPE_ARRAY:
		for item: Variant in (countries_var as Array):
			if typeof(item) != TYPE_DICTIONARY:
				continue
			var c: Dictionary = item as Dictionary
			var iso: String = str(c.get("iso", ""))
			var cname: String = str(c.get("name", iso))
			var ll_polys: Array[PackedVector2Array] = _parse_geo_polys(c.get("polys", []))
			if not ll_polys.is_empty():
				_geo_countries.append({
					"iso": iso,
					"reg_id": "REG_" + iso,
					"name": cname,
					"polys": ll_polys,
				})
	var admin1_var: Variant = root.get("admin1", [])
	if typeof(admin1_var) == TYPE_ARRAY:
		for item: Variant in (admin1_var as Array):
			if typeof(item) != TYPE_DICTIONARY:
				continue
			var a: Dictionary = item as Dictionary
			var aid: String = str(a.get("id", ""))
			if aid.is_empty():
				continue
			var ll_polys: Array[PackedVector2Array] = _parse_geo_polys(a.get("polys", []))
			if ll_polys.is_empty():
				continue
			var lon: float = float(a.get("lon", 0.0))
			var lat: float = float(a.get("lat", 0.0))
			_admin1_coords[aid] = Vector2(lon, lat)
			_geo_admin1.append({
				"id": aid,
				"name": str(a.get("name", aid)),
				"iso": str(a.get("iso", "")),
				"parent": str(a.get("parent", "")),
				"type": str(a.get("type", "")),
				"lon": lon,
				"lat": lat,
				"xyz": _sphere_xyz(lon, lat),
				"polys": ll_polys,
			})


func _project_sphere_ring(ll_poly: PackedVector2Array) -> Dictionary:
	var sphere_pts: Array[Vector3] = []
	for ll: Vector2 in ll_poly:
		sphere_pts.append(_sphere_xyz(ll.x, ll.y))
	var clipped: Array[Vector3] = []
	var n: int = sphere_pts.size()
	for i: int in range(n):
		var a: Vector3 = sphere_pts[i]
		var b: Vector3 = sphere_pts[(i + 1) % n]
		var a_in: bool = a.z >= 0.0
		var b_in: bool = b.z >= 0.0
		if a_in and b_in:
			clipped.append(b)
		elif a_in and not b_in:
			var t: float = clampf(a.z / maxf(0.0001, a.z - b.z), 0.0, 1.0)
			var h_pt: Vector3 = a.lerp(b, t)
			h_pt.z = 0.0
			var xy_len: float = Vector2(h_pt.x, h_pt.y).length()
			if xy_len > 0.0001:
				h_pt.x /= xy_len
				h_pt.y /= xy_len
			clipped.append(h_pt)
		elif not a_in and b_in:
			var t: float = clampf(a.z / maxf(0.0001, a.z - b.z), 0.0, 1.0)
			var h_pt: Vector3 = a.lerp(b, t)
			h_pt.z = 0.0
			var xy_len: float = Vector2(h_pt.x, h_pt.y).length()
			if xy_len > 0.0001:
				h_pt.x /= xy_len
				h_pt.y /= xy_len
			clipped.append(h_pt)
			clipped.append(b)
	if clipped.size() < 3:
		return {}
	var pts := PackedVector2Array()
	for sp: Vector3 in clipped:
		pts.append(_globe_center + Vector2(sp.x, -sp.y) * _globe_radius)
	var outline := PackedVector2Array()
	for pt: Vector2 in pts:
		outline.append(pt)
	if pts.size() > 0:
		outline.append(pts[0])
	return {"poly": pts, "outline": outline}


func _recompute_positions() -> void:
	_ensure_geo_loaded()
	_node_positions.clear()
	_dc_positions.clear()
	_country_projected.clear()
	_admin1_projected.clear()
	var w: float = maxf(size.x - MAP_PAD_LEFT - MAP_PAD_RIGHT, 120.0)
	var h: float = maxf(size.y - MAP_PAD_TOP - MAP_PAD_BOTTOM, 100.0)
	_globe_center = Vector2(MAP_PAD_LEFT + w * 0.5, MAP_PAD_TOP + h * 0.5)
	_globe_radius = minf(w, h) * 0.46 * _globe_zoom

	if not _geo_countries.is_empty():
		for gc: Dictionary in _geo_countries:
			var iso: String = str(gc.get("iso", ""))
			var rid: String = str(gc.get("reg_id", ""))
			var ll_polys: Array = gc.get("polys", [])
			for ll_poly: PackedVector2Array in ll_polys:
				var proj: Dictionary = _project_sphere_ring(ll_poly)
				if not proj.is_empty():
					proj["iso"] = iso
					proj["reg_id"] = rid
					_country_projected.append(proj)
		for sub_rid: String in SUBNATIONAL_POLYS.keys():
			if _admin1_coords.has(sub_rid):
				continue
			var raw_pts: Array = SUBNATIONAL_POLYS[sub_rid]
			var packed := PackedVector2Array()
			for pt_v: Variant in raw_pts:
				packed.append(pt_v as Vector2)
			var sub_proj: Dictionary = _project_sphere_ring(packed)
			if not sub_proj.is_empty():
				var parent_rid: String = str(SUBREGION_PARENTS.get(sub_rid, ""))
				var sub_poly: PackedVector2Array = sub_proj["poly"]
				var clipped_any := false
				for p_cp: Dictionary in _country_projected:
					if str(p_cp.get("reg_id", "")) == parent_rid:
						var p_poly: PackedVector2Array = p_cp["poly"]
						var parts: Array[PackedVector2Array] = Geometry2D.intersect_polygons(sub_poly, p_poly)
						for part: PackedVector2Array in parts:
							if part.size() >= 3:
								var outl := PackedVector2Array()
								for pt: Vector2 in part:
									outl.append(pt)
								outl.append(part[0])
								_country_projected.append({"poly": part, "outline": outl, "iso": sub_rid, "reg_id": sub_rid})
								clipped_any = true
				if not clipped_any:
					sub_proj["iso"] = sub_rid
					sub_proj["reg_id"] = sub_rid
					_country_projected.append(sub_proj)
		for ga: Dictionary in _geo_admin1:
			var lon: float = float(ga.get("lon", 0.0))
			var lat: float = float(ga.get("lat", 0.0))
			if _sphere_xyz(lon, lat).z <= -0.15:
				continue
			var aid: String = str(ga.get("id", ""))
			var aiso: String = str(ga.get("iso", ""))
			var aparent: String = str(ga.get("parent", ""))
			var ll_polys: Array = ga.get("polys", [])
			for ll_poly: PackedVector2Array in ll_polys:
				var proj: Dictionary = _project_sphere_ring(ll_poly)
				if proj.is_empty():
					continue
				var poly: PackedVector2Array = proj["poly"]
				var min_x: float = poly[0].x
				var max_x: float = poly[0].x
				var min_y: float = poly[0].y
				var max_y: float = poly[0].y
				for pt: Vector2 in poly:
					if pt.x < min_x: min_x = pt.x
					elif pt.x > max_x: max_x = pt.x
					if pt.y < min_y: min_y = pt.y
					elif pt.y > max_y: max_y = pt.y
				var extent: float = maxf(max_x - min_x, max_y - min_y)
				proj["id"] = aid
				proj["reg_id"] = aid
				proj["iso"] = aiso
				proj["parent"] = aparent
				proj["extent"] = extent
				proj["bounds"] = Rect2(min_x, min_y, max_x - min_x, max_y - min_y)
				proj["triangulated"] = extent >= 1.5 and not Geometry2D.triangulate_polygon(poly).is_empty()
				_admin1_projected.append(proj)
	else:
		_project_polygon_list(_get_continent_polygons(), w, h, _continent_polys, _continent_outlines)
		_project_polygon_list(_get_contour_polygons(), w, h, _contour_polys, _contour_outlines)

	for i: int in range(_regions.size()):
		var reg: Dictionary = _regions[i]
		var rid: String = str(reg.get("id", ""))
		var ll: Vector2 = _resolve_lon_lat(rid, reg, i)
		var xyz: Vector3 = _sphere_xyz(ll.x, ll.y)
		if xyz.z > 0.02:
			_node_positions[rid] = _globe_center + Vector2(xyz.x, -xyz.y) * _globe_radius

	for dc: Dictionary in _data_centers:
		if not bool(dc.get("discovered", true)):
			continue
		var dcid: String = str(dc.get("id", ""))
		var lon: float = float(dc.get("lon", 0.0))
		var lat: float = float(dc.get("lat", 0.0))
		if lon == 0.0 and lat == 0.0:
			var drid: String = str(dc.get("regionId", ""))
			if REGION_LON_LAT.has(drid):
				var rll: Vector2 = REGION_LON_LAT[drid]
				lon = rll.x
				lat = rll.y
			elif _admin1_coords.has(drid):
				var all_pt: Vector2 = _admin1_coords[drid]
				lon = all_pt.x
				lat = all_pt.y
		var xyz: Vector3 = _sphere_xyz(lon, lat)
		if xyz.z > 0.02:
			_dc_positions[dcid] = _globe_center + Vector2(xyz.x, -xyz.y) * _globe_radius

	if _geo_countries.is_empty():
		_recompute_territory_cells(_globe_radius * 2.0)


func _recompute_territory_cells(w: float) -> void:
	_territory_cells.clear()
	_territory_polys.clear()
	if _regions.is_empty():
		return

	var max_rad: float = clampf(w * 0.036, 16.0, 44.0)
	var cutoff_sq: float = (max_rad * 2.4) * (max_rad * 2.4)
	var sides: int = 12

	for reg: Dictionary in _regions:
		var rid: String = str(reg.get("id", ""))
		if not _node_positions.has(rid):
			continue
		var p1: Vector2 = _node_positions[rid]

		# Initialize 12-gon edges around p1; neighbor_id == "" means outer boundary.
		var edges: Array[Dictionary] = []
		var pts: Array[Vector2] = []
		for k: int in range(sides):
			var ang: float = (float(k) / float(sides)) * TAU
			pts.append(p1 + Vector2(cos(ang), sin(ang)) * max_rad)
		for k: int in range(sides):
			edges.append({"a": pts[k], "b": pts[(k + 1) % sides], "nb": ""})

		# Clip against perpendicular bisectors of nearby regions (Sutherland-Hodgman).
		for other: Dictionary in _regions:
			var oid: String = str(other.get("id", ""))
			if oid == rid or not _node_positions.has(oid):
				continue
			var p2: Vector2 = _node_positions[oid]
			if p1.distance_squared_to(p2) > cutoff_sq:
				continue
			var mid: Vector2 = (p1 + p2) * 0.5
			var normal: Vector2 = (p1 - p2).normalized() # Points toward p1 (inside).
			edges = _clip_edges_halfplane(edges, mid, normal, oid)
			if edges.is_empty():
				break

		if edges.size() >= 3:
			_territory_cells[rid] = edges
			var poly := PackedVector2Array()
			for e: Dictionary in edges:
				poly.append(e["a"])
			_territory_polys[rid] = poly


func _clip_edges_halfplane(edges: Array[Dictionary], plane_pt: Vector2, normal: Vector2, nb_id: String) -> Array[Dictionary]:
	if edges.is_empty():
		return []
	var out: Array[Dictionary] = []
	var enter_pt := Vector2.ZERO
	var exit_pt := Vector2.ZERO
	var has_enter: bool = false
	var has_exit: bool = false

	for e: Dictionary in edges:
		var a: Vector2 = e["a"]
		var b: Vector2 = e["b"]
		var nb: String = str(e["nb"])
		var da: float = (a - plane_pt).dot(normal)
		var db: float = (b - plane_pt).dot(normal)
		var a_in: bool = da >= -0.01
		var b_in: bool = db >= -0.01

		if a_in and b_in:
			out.append(e)
		elif a_in and not b_in:
			var t: float = clampf(da / (da - db), 0.0, 1.0)
			var inter: Vector2 = a.lerp(b, t)
			if a.distance_squared_to(inter) > 0.25:
				out.append({"a": a, "b": inter, "nb": nb})
			exit_pt = inter
			has_exit = true
		elif not a_in and b_in:
			var t: float = clampf(da / (da - db), 0.0, 1.0)
			var inter: Vector2 = a.lerp(b, t)
			enter_pt = inter
			has_enter = true
			if inter.distance_squared_to(b) > 0.25:
				out.append({"a": inter, "b": b, "nb": nb})

	if has_exit and has_enter and exit_pt.distance_squared_to(enter_pt) > 0.25:
		out.append({"a": exit_pt, "b": enter_pt, "nb": nb_id})
	return out


static func _smooth_polygon(pts: PackedVector2Array, iterations: int = 1) -> PackedVector2Array:
	var cur: PackedVector2Array = pts
	for _it: int in range(iterations):
		if cur.size() < 3:
			return cur
		var nxt := PackedVector2Array()
		var n: int = cur.size()
		for i: int in range(n):
			var p0: Vector2 = cur[i]
			var p1: Vector2 = cur[(i + 1) % n]
			nxt.append(p0.lerp(p1, 0.25))
			nxt.append(p0.lerp(p1, 0.75))
		cur = nxt
	return cur


func _project_polygon_list(
	source: Array[PackedVector2Array],
	_w: float,
	_h: float,
	out_polys: Array[PackedVector2Array],
	out_outlines: Array[PackedVector2Array]
) -> void:
	out_polys.clear()
	out_outlines.clear()
	for ll_poly: PackedVector2Array in source:
		var sphere_pts: Array[Vector3] = []
		for ll: Vector2 in ll_poly:
			sphere_pts.append(_sphere_xyz(ll.x, ll.y))
		# Clip 3D unit-sphere polygon against front hemisphere z >= 0.0.
		var clipped: Array[Vector3] = []
		var n: int = sphere_pts.size()
		for i: int in range(n):
			var a: Vector3 = sphere_pts[i]
			var b: Vector3 = sphere_pts[(i + 1) % n]
			var a_in: bool = a.z >= 0.0
			var b_in: bool = b.z >= 0.0
			if a_in and b_in:
				clipped.append(b)
			elif a_in and not b_in:
				var t: float = clampf(a.z / maxf(0.0001, a.z - b.z), 0.0, 1.0)
				var h_pt: Vector3 = a.lerp(b, t)
				h_pt.z = 0.0
				var xy_len: float = Vector2(h_pt.x, h_pt.y).length()
				if xy_len > 0.0001:
					h_pt.x /= xy_len
					h_pt.y /= xy_len
				clipped.append(h_pt)
			elif not a_in and b_in:
				var t: float = clampf(a.z / maxf(0.0001, a.z - b.z), 0.0, 1.0)
				var h_pt: Vector3 = a.lerp(b, t)
				h_pt.z = 0.0
				var xy_len: float = Vector2(h_pt.x, h_pt.y).length()
				if xy_len > 0.0001:
					h_pt.x /= xy_len
					h_pt.y /= xy_len
				clipped.append(h_pt)
				clipped.append(b)
		if clipped.size() < 3:
			continue
		var pts := PackedVector2Array()
		for sp: Vector3 in clipped:
			pts.append(_globe_center + Vector2(sp.x, -sp.y) * _globe_radius)
		pts = _smooth_polygon(pts, 1)
		var outline := PackedVector2Array()
		for pt: Vector2 in pts:
			outline.append(pt)
		if pts.size() > 0:
			outline.append(pts[0])
		out_polys.append(pts)
		out_outlines.append(outline)


func _resolve_lon_lat(rid: String, reg: Dictionary, index: int) -> Vector2:
	if REGION_LON_LAT.has(rid):
		var ll: Variant = REGION_LON_LAT[rid]
		if ll is Vector2:
			return ll
	if _admin1_coords.has(rid):
		return _admin1_coords[rid] as Vector2

	var parent_country: String = str(reg.get("parentCountry", ""))
	if parent_country != "":
		for other: Dictionary in _regions:
			var other_id: String = str(other.get("id", ""))
			if other_id != rid and REGION_LON_LAT.has(other_id):
				if str(other.get("parentCountry", "")) == parent_country:
					var base_ll: Vector2 = REGION_LON_LAT[other_id]
					var angle: float = float(abs(rid.hash()) % 360) * PI / 180.0
					return Vector2(base_ll.x + cos(angle) * 3.0, base_ll.y + sin(angle) * 2.0)

	var col: int = index % 12
	var row: int = index / 12
	return Vector2(-150.0 + float(col) * 27.0, 60.0 - float(row) * 11.0)


func _effective_hit_radius(base_radius: float) -> float:
	return base_radius * clampf(1.0 + (_globe_zoom - 1.0) * 0.12, 1.0, 1.35)


func _hit_test(pos: Vector2) -> String:
	var fallback_parent: String = ""
	for ap: Dictionary in _admin1_projected:
		var abounds: Rect2 = ap["bounds"]
		if not abounds.has_point(pos):
			continue
		var apoly: PackedVector2Array = ap["poly"]
		if apoly.size() >= 3 and Geometry2D.is_point_in_polygon(pos, apoly):
			var aid: String = str(ap.get("reg_id", ""))
			if _region_by_id.has(aid):
				return aid
			if fallback_parent.is_empty():
				var aparent: String = str(ap.get("parent", ""))
				if _region_by_id.has(aparent):
					fallback_parent = aparent
	for cp: Dictionary in _country_projected:
		var crid: String = str(cp.get("reg_id", ""))
		if SUBREGION_PARENTS.has(crid) and _region_by_id.has(crid):
			var cpoly: PackedVector2Array = cp["poly"]
			if cpoly.size() >= 3 and Geometry2D.is_point_in_polygon(pos, cpoly):
				return crid
	var hit_r: float = _effective_hit_radius(HIT_RADIUS)
	var hit_r_sq: float = hit_r * hit_r
	var best_id: String = ""
	var best_dist_sq: float = hit_r_sq
	var best_priority: int = -1
	var prefer_small: bool = _globe_zoom >= LABEL_ZOOM_SECONDARY
	for reg: Dictionary in _regions:
		var rid: String = str(reg.get("id", ""))
		if not _node_positions.has(rid):
			continue
		var d_sq: float = pos.distance_squared_to(_node_positions[rid])
		if d_sq > hit_r_sq:
			continue
		var prio: int = 1 if (prefer_small and (SUBREGION_PARENTS.has(rid) or MICRO_REGIONS.has(rid) or _admin1_coords.has(rid))) else 0
		if best_id.is_empty() or d_sq + 4.0 < best_dist_sq or (absf(d_sq - best_dist_sq) <= 4.0 and prio > best_priority):
			best_dist_sq = d_sq
			best_id = rid
			best_priority = prio
	if not best_id.is_empty():
		return best_id
	if not fallback_parent.is_empty():
		return fallback_parent
	for cp: Dictionary in _country_projected:
		var crid: String = str(cp.get("reg_id", ""))
		if not crid.is_empty():
			var cpoly: PackedVector2Array = cp["poly"]
			if cpoly.size() >= 3 and Geometry2D.is_point_in_polygon(pos, cpoly):
				return crid
	return ""


func _hit_test_dc(pos: Vector2) -> String:
	var hit_r: float = _effective_hit_radius(DC_HIT_RADIUS)
	var best_id: String = ""
	var best_dist_sq: float = hit_r * hit_r
	for dc: Dictionary in _data_centers:
		var dcid: String = str(dc.get("id", ""))
		if not _dc_positions.has(dcid):
			continue
		var d_sq: float = pos.distance_squared_to(_dc_positions[dcid])
		if d_sq <= best_dist_sq:
			best_dist_sq = d_sq
			best_id = dcid
	return best_id


func _draw() -> void:
	var rect := Rect2(Vector2.ZERO, size)
	_draw_ocean_backdrop(rect)
	draw_rect(rect, COLOR_BORDER, false, 1.0)

	if _continent_polys.is_empty() and size.x > 0.0 and size.y > 0.0:
		_recompute_positions()

	_draw_grid()
	_draw_continents()
	_draw_political_territories()
	_draw_radar_scanline()
	_draw_fiber_trunks()
	_draw_connections()
	_draw_data_centers()
	_draw_megaproject_fx()
	_draw_node_labels()
	_draw_header_and_legend()
	_draw_hover_tooltip()


func _draw_ocean_backdrop(rect: Rect2) -> void:
	draw_rect(rect, Color(0.006, 0.012, 0.020, 0.99), true)
	if _globe_radius <= 1.0:
		return
	# Atmospheric halo around globe limb
	draw_circle(_globe_center, _globe_radius + 14.0, Color(0.08, 0.36, 0.48, 0.08))
	draw_circle(_globe_center, _globe_radius + 6.0, Color(0.12, 0.56, 0.68, 0.14))
	# Ocean sphere base + radial highlight
	draw_circle(_globe_center, _globe_radius, COLOR_OCEAN_MID)
	draw_circle(_globe_center + Vector2(-_globe_radius * 0.18, -_globe_radius * 0.18), _globe_radius * 0.62, Color(0.03, 0.09, 0.14, 0.45))
	draw_arc(_globe_center, _globe_radius, 0.0, TAU, 96, Color(0.18, 0.72, 0.82, 0.65), 1.6, true)


func _draw_grid() -> void:
	if _globe_radius <= 1.0:
		return
	# Spherical meridians
	for lon_i: int in range(-150, 181, 30):
		var pts := PackedVector2Array()
		var col: Color = COLOR_GRID_MAJOR if lon_i == 0 else COLOR_GRID
		for lat_i: int in range(-84, 85, 6):
			var xyz: Vector3 = _sphere_xyz(float(lon_i), float(lat_i))
			if xyz.z > 0.0:
				pts.append(_globe_center + Vector2(xyz.x, -xyz.y) * _globe_radius)
			elif pts.size() >= 2:
				draw_polyline(pts, col, 1.0, true)
				pts.clear()
			else:
				pts.clear()
		if pts.size() >= 2:
			draw_polyline(pts, col, 1.0, true)

	# Spherical parallels
	for lat_i: int in range(-60, 61, 30):
		var pts := PackedVector2Array()
		var col: Color = COLOR_GRID_MAJOR if lat_i == 0 else COLOR_GRID
		for lon_i: int in range(-180, 181, 6):
			var xyz: Vector3 = _sphere_xyz(float(lon_i), float(lat_i))
			if xyz.z > 0.0:
				pts.append(_globe_center + Vector2(xyz.x, -xyz.y) * _globe_radius)
			elif pts.size() >= 2:
				draw_polyline(pts, col, 1.0, true)
				pts.clear()
			else:
				pts.clear()
		if pts.size() >= 2:
			draw_polyline(pts, col, 1.0, true)


func _draw_continents() -> void:
	if not _country_projected.is_empty():
		for cp: Dictionary in _country_projected:
			var poly: PackedVector2Array = cp["poly"]
			var outline: PackedVector2Array = cp["outline"]
			if poly.size() < 3:
				continue
			var rid: String = str(cp.get("reg_id", ""))
			var reg: Dictionary = _region_by_id.get(rid, {})
			var fill_col: Color = COLOR_LANDMASS
			var border_col: Color = COLOR_COASTLINE
			var border_w: float = 0.85
			if not reg.is_empty():
				var controlled: bool = bool(reg.get("controlled", false))
				var explored: bool = bool(reg.get("explored", false))
				var polity: String = str(reg.get("polity", ""))
				var bloc: String = str(reg.get("blocAffinity", "NON_ALIGNED"))
				if controlled or explored:
					fill_col = COLOR_LANDMASS.lerp(_polity_tint_color(polity, bloc, controlled, explored), 0.72)
				if controlled:
					border_col = Color(0.24, 0.96, 0.58, 0.80)
					border_w = 1.25
				elif explored:
					border_col = Color(0.24, 0.68, 0.74, 0.68)
				if float(_polity_flash_until.get(rid, 0.0)) > _anim_time:
					var pulse: float = 0.55 + 0.45 * sin(_anim_time * 8.0)
					border_col = Color(1.0, 0.85, 0.25, pulse)
					border_w = 1.8
			if not Geometry2D.triangulate_polygon(poly).is_empty():
				draw_colored_polygon(poly, fill_col)
			if outline.size() >= 2:
				draw_polyline(outline, border_col, border_w, true)
		_draw_admin1_territories()
		return

	for i: int in range(_continent_polys.size()):
		var poly: PackedVector2Array = _continent_polys[i]
		var outline: PackedVector2Array = _continent_outlines[i]
		if poly.size() < 3:
			continue
		if not Geometry2D.triangulate_polygon(poly).is_empty():
			draw_colored_polygon(poly, COLOR_LANDMASS)
		if outline.size() >= 2:
			draw_polyline(outline, COLOR_COASTLINE_GLOW, COASTLINE_GLOW_WIDTH, true)
			draw_polyline(outline, COLOR_COASTLINE, COASTLINE_OUTLINE_WIDTH, true)

	for j: int in range(_contour_polys.size()):
		var c_poly: PackedVector2Array = _contour_polys[j]
		var c_outline: PackedVector2Array = _contour_outlines[j]
		if c_poly.size() < 3:
			continue
		if not Geometry2D.triangulate_polygon(c_poly).is_empty():
			draw_colored_polygon(c_poly, COLOR_LANDMASS_INNER)
		if c_outline.size() >= 2:
			draw_polyline(c_outline, COLOR_LANDMASS_CONTOUR, 1.0, true)


func _draw_admin1_territories() -> void:
	if _admin1_projected.is_empty():
		return
	var zoom_t: float = clampf((_globe_zoom - 1.0) / 0.5, 0.0, 1.0)
	var sub_alpha: float = lerpf(0.26, 0.62, zoom_t)
	var base_border := Color(COLOR_COASTLINE.r, COLOR_COASTLINE.g, COLOR_COASTLINE.b, sub_alpha)
	var base_width: float = 0.65 if _globe_zoom < 1.5 else 0.80
	var low_zoom: bool = _globe_zoom < 1.5

	for ap: Dictionary in _admin1_projected:
		var extent: float = float(ap.get("extent", 0.0))
		if extent < 1.2 or (low_zoom and extent < 2.0):
			continue
		var poly: PackedVector2Array = ap["poly"]
		var outline: PackedVector2Array = ap["outline"]
		if poly.size() < 3:
			continue
		var aid: String = str(ap.get("reg_id", ""))
		var is_selected: bool = (aid == _selected_id)
		var is_hovered: bool = (aid == _hovered_id)
		var reg: Dictionary = _region_by_id.get(aid, {})

		var has_fill := false
		var fill_col: Color = COLOR_LANDMASS
		var border_col: Color = base_border
		var border_w: float = base_width

		if not reg.is_empty():
			var controlled: bool = bool(reg.get("controlled", false))
			var explored: bool = bool(reg.get("explored", false))
			var rival: float = float(reg.get("rivalPresence", 0.0))
			var polity: String = str(reg.get("polity", ""))
			var bloc: String = str(reg.get("blocAffinity", "NON_ALIGNED"))
			if controlled or explored:
				fill_col = COLOR_LANDMASS.lerp(_polity_tint_color(polity, bloc, controlled, explored), 0.72)
				has_fill = true
			if rival >= RIVAL_ALERT_THRESHOLD and not controlled:
				fill_col = fill_col.lerp(Color(COLOR_RED_ALERT.r, COLOR_RED_ALERT.g, COLOR_RED_ALERT.b, 0.35), 0.35)
				has_fill = true
				border_col = Color(COLOR_RED_ALERT.r, COLOR_RED_ALERT.g, COLOR_RED_ALERT.b, maxf(sub_alpha, 0.68))
				border_w = 1.05
			if controlled:
				border_col = Color(0.24, 0.96, 0.58, maxf(sub_alpha, 0.80))
				border_w = 1.15
			elif explored:
				border_col = Color(0.24, 0.68, 0.74, maxf(sub_alpha, 0.64))
				border_w = 0.95
			if float(_polity_flash_until.get(aid, 0.0)) > _anim_time:
				var pulse: float = 0.55 + 0.45 * sin(_anim_time * 8.0)
				border_col = Color(1.0, 0.85, 0.25, pulse)
				border_w = 1.65

		if is_selected:
			fill_col = fill_col.lerp(Color(0.24, 0.98, 0.60, 0.45), 0.36)
			has_fill = true
			border_col = Color(0.92, 1.0, 0.96, 0.95)
			border_w = 1.55
		elif is_hovered:
			fill_col = fill_col.lerp(Color(0.65, 0.92, 0.85, 0.35), 0.28)
			has_fill = true
			border_col = Color(0.65, 0.92, 0.85, 0.88)
			border_w = 1.25

		if has_fill and bool(ap.get("triangulated", false)):
			draw_colored_polygon(poly, fill_col)
		if outline.size() >= 2:
			draw_polyline(outline, border_col, border_w, true)


func _draw_political_territories() -> void:
	if _country_projected.is_empty():
		for reg: Dictionary in _regions:
			var rid: String = str(reg.get("id", ""))
			if not _territory_polys.has(rid):
				continue
			var poly: PackedVector2Array = _territory_polys[rid]
			if poly.size() < 3:
				continue
			var polity: String = str(reg.get("polity", ""))
			var bloc: String = str(reg.get("blocAffinity", "NON_ALIGNED"))
			var controlled: bool = bool(reg.get("controlled", false))
			var explored: bool = bool(reg.get("explored", false))
			var col: Color = _polity_tint_color(polity, bloc, controlled, explored)
			for cont_poly: PackedVector2Array in _continent_polys:
				if cont_poly.size() < 3:
					continue
				var clipped_list: Array[PackedVector2Array] = Geometry2D.intersect_polygons(poly, cont_poly)
				for cpoly: PackedVector2Array in clipped_list:
					if cpoly.size() >= 3 and not Geometry2D.triangulate_polygon(cpoly).is_empty():
						draw_colored_polygon(cpoly, col)

		for reg: Dictionary in _regions:
			var rid: String = str(reg.get("id", ""))
			if not _territory_cells.has(rid):
				continue
			var polity: String = str(reg.get("polity", ""))
			var controlled: bool = bool(reg.get("controlled", false))
			var flashing: bool = float(_polity_flash_until.get(rid, 0.0)) > _anim_time
			var edges: Array = _territory_cells[rid]

			for e: Dictionary in edges:
				var nb_id: String = str(e["nb"])
				if nb_id != "":
					var nb_reg: Dictionary = _region_by_id.get(nb_id, {})
					var nb_polity: String = str(nb_reg.get("polity", ""))
					if nb_polity == polity:
						continue # Merged polity: suppress internal border!
					if rid > nb_id and not flashing:
						continue
				var border_col := Color(0.24, 0.56, 0.62, 0.50)
				var width := 1.0
				if controlled:
					border_col = Color(0.24, 0.96, 0.58, 0.72)
					width = 1.35
				if flashing:
					var pulse: float = 0.55 + 0.45 * sin(_anim_time * 8.0)
					border_col = Color(1.0, 0.85, 0.25, pulse)
					width = 2.0
				draw_line(e["a"], e["b"], border_col, width, true)

	_draw_real_political_borders()


func _draw_real_political_borders() -> void:
	if _globe_radius <= 1.0:
		return
	for seg_def: Array in POLITICAL_BORDERS:
		var ra: String = str(seg_def[0])
		var rb: String = str(seg_def[1])
		var reg_a: Dictionary = _region_by_id.get(ra, {})
		var reg_b: Dictionary = _region_by_id.get(rb, {})
		var pol_a: String = str(reg_a.get("polity", ra))
		var pol_b: String = str(reg_b.get("polity", rb))
		if pol_a == pol_b:
			continue # Merged into same polity: hide border!
		var ctrl_a: bool = bool(reg_a.get("controlled", false))
		var ctrl_b: bool = bool(reg_b.get("controlled", false))
		var flash: bool = (float(_polity_flash_until.get(ra, 0.0)) > _anim_time) or (float(_polity_flash_until.get(rb, 0.0)) > _anim_time)

		var border_col := Color(0.32, 0.72, 0.76, 0.72)
		var width := 1.25
		if ctrl_a != ctrl_b:
			border_col = Color(0.24, 0.98, 0.60, 0.88)
			width = 1.65
		if flash:
			var pulse: float = 0.55 + 0.45 * sin(_anim_time * 8.0)
			border_col = Color(1.0, 0.85, 0.25, pulse)
			width = 2.2

		var pts_ll: Array = seg_def[2]
		var vis := PackedVector2Array()
		for ll: Vector2 in pts_ll:
			var xyz: Vector3 = _sphere_xyz(ll.x, ll.y)
			if xyz.z > 0.0:
				vis.append(_globe_center + Vector2(xyz.x, -xyz.y) * _globe_radius)
			elif vis.size() >= 2:
				draw_polyline(vis, border_col, width, true)
				vis.clear()
			else:
				vis.clear()
		if vis.size() >= 2:
			draw_polyline(vis, border_col, width, true)


func _polity_tint_color(polity: String, bloc: String, controlled: bool, explored: bool) -> Color:
	var h_raw: int = abs(polity.hash())
	var golden_hue: float = fmod(float(h_raw % 997) * 0.61803398875, 1.0)
	if controlled:
		var ctrl_col: Color = Color.from_hsv(golden_hue, 0.45, 0.78, 1.0).lerp(Color(0.14, 0.92, 0.56, 1.0), 0.55)
		ctrl_col.a = 0.34
		return ctrl_col
	var base: Color = BLOC_COLORS.get(bloc, BLOC_COLORS["NON_ALIGNED"])
	var polity_col: Color = Color.from_hsv(golden_hue, 0.72, 0.78, 1.0)
	var mixed: Color = polity_col.lerp(base, 0.18)
	mixed.a = 0.28 if explored else 0.16
	return mixed


func _draw_radar_scanline() -> void:
	var w: float = maxf(size.x - MAP_PAD_LEFT - MAP_PAD_RIGHT, 120.0)
	var h: float = maxf(size.y - MAP_PAD_TOP - MAP_PAD_BOTTOM, 100.0)
	var t: float = fmod(_anim_time, SCAN_PERIOD_SEC) / SCAN_PERIOD_SEC
	var scan_x: float = MAP_PAD_LEFT + t * w
	var band_w: float = SCAN_TRAIL_WIDTH / float(SCAN_TRAIL_BANDS)

	for i: int in range(SCAN_TRAIL_BANDS):
		var x_end: float = scan_x - float(i) * band_w
		var x_start: float = maxf(x_end - band_w, MAP_PAD_LEFT)
		if x_end <= MAP_PAD_LEFT:
			break
		var fade: float = (1.0 - float(i) / float(SCAN_TRAIL_BANDS))
		draw_rect(Rect2(x_start, MAP_PAD_TOP, x_end - x_start, h), Color(0.14, 0.86, 0.78, 0.045 * fade * fade), true)

	draw_line(Vector2(scan_x, MAP_PAD_TOP), Vector2(scan_x, MAP_PAD_TOP + h), Color(0.24, 0.96, 0.88, 0.28), 1.1, true)


func _draw_territory_auras() -> void:
	for reg: Dictionary in _regions:
		if not bool(reg.get("controlled", false)):
			continue
		var rid: String = str(reg.get("id", ""))
		if not _node_positions.has(rid):
			continue
		var pos: Vector2 = _node_positions[rid]
		var bloc: String = str(reg.get("blocAffinity", "NON_ALIGNED"))
		var bloc_col: Color = BLOC_COLORS.get(bloc, BLOC_COLORS["NON_ALIGNED"])
		draw_arc(pos, NODE_BASE_RADIUS + 7.5, 0.0, TAU, 24, Color(bloc_col.r, bloc_col.g, bloc_col.b, 0.40), 1.1, true)


func _draw_fiber_trunks() -> void:
	if _fiber_trunks.is_empty():
		return
	for ft: Dictionary in _fiber_trunks:
		var fid: String = str(ft.get("id", ""))
		var from_rid: String = str(ft.get("fromRegion", ""))
		var to_rid: String = str(ft.get("toRegion", ""))
		if not REGION_LON_LAT.has(from_rid) or not REGION_LON_LAT.has(to_rid):
			continue

		var ll_points: Array[Vector2] = [REGION_LON_LAT[from_rid]]
		if TRUNK_WAYPOINTS.has(fid):
			for wp: Vector2 in TRUNK_WAYPOINTS[fid]:
				ll_points.append(wp)
		ll_points.append(REGION_LON_LAT[to_rid])

		var is_subsea: bool = str(ft.get("kind", "SUBSEA")) == "SUBSEA"
		var base_col: Color = COLOR_FIBER_SUBSEA if is_subsea else COLOR_FIBER_TERRESTRIAL

		# Subdivide segments on sphere with antimeridian (+/-180) wrap awareness.
		var visible_pts := PackedVector2Array()
		var sub_steps: int = 8
		for seg_i: int in range(ll_points.size() - 1):
			var a_ll: Vector2 = ll_points[seg_i]
			var b_ll: Vector2 = ll_points[seg_i + 1]
			var dl: float = b_ll.x - a_ll.x
			if dl > 180.0:
				dl -= 360.0
			elif dl < -180.0:
				dl += 360.0
			for s_i: int in range(sub_steps + 1):
				if seg_i > 0 and s_i == 0:
					continue
				var t: float = float(s_i) / float(sub_steps)
				var lon: float = a_ll.x + dl * t
				var lat: float = lerpf(a_ll.y, b_ll.y, t)
				var xyz: Vector3 = _sphere_xyz(lon, lat)
				if xyz.z > 0.0:
					visible_pts.append(_globe_center + Vector2(xyz.x, -xyz.y) * _globe_radius)
				elif visible_pts.size() >= 2:
					draw_polyline(visible_pts, Color(base_col.r, base_col.g, base_col.b, 0.16), 2.8, true)
					draw_polyline(visible_pts, base_col, 1.15, true)
					visible_pts.clear()
				else:
					visible_pts.clear()
		if visible_pts.size() >= 2:
			draw_polyline(visible_pts, Color(base_col.r, base_col.g, base_col.b, 0.16), 2.8, true)
			draw_polyline(visible_pts, base_col, 1.15, true)
			var phase: float = float(abs(fid.hash()) % 100) / 100.0
			var pulse_t: float = fmod(_anim_time * FIBER_PULSE_SPEED + phase, 1.0)
			var dot_pos: Vector2 = _sample_polyline(visible_pts, pulse_t)
			draw_circle(dot_pos, 2.2, Color(base_col.r, base_col.g, base_col.b, 0.85))
			draw_circle(dot_pos, 1.0, Color(0.95, 1.0, 1.0, 0.95))


func _sample_polyline(pts: PackedVector2Array, t: float) -> Vector2:
	if pts.size() < 2:
		return Vector2.ZERO
	var total_len: float = 0.0
	for i: int in range(pts.size() - 1):
		total_len += pts[i].distance_to(pts[i + 1])
	if total_len <= 0.01:
		return pts[0]
	var target: float = clampf(t, 0.0, 1.0) * total_len
	var accum: float = 0.0
	for i: int in range(pts.size() - 1):
		var seg_len: float = pts[i].distance_to(pts[i + 1])
		if accum + seg_len >= target and seg_len > 0.001:
			return pts[i].lerp(pts[i + 1], (target - accum) / seg_len)
		accum += seg_len
	return pts[pts.size() - 1]


func _draw_connections() -> void:
	for reg: Dictionary in _regions:
		var rid: String = str(reg.get("id", ""))
		if not _node_positions.has(rid):
			continue
		var p1: Vector2 = _node_positions[rid]
		var r1_active: bool = bool(reg.get("controlled", false)) or bool(reg.get("explored", false))

		var neighbors_v: Variant = reg.get("neighbors", [])
		if typeof(neighbors_v) == TYPE_ARRAY:
			var neighbors: Array = neighbors_v
			for nb_v: Variant in neighbors:
				var nid: String = str(nb_v)
				if rid >= nid or not _node_positions.has(nid):
					continue
				var p2: Vector2 = _node_positions[nid]
				var n_reg: Dictionary = _region_by_id.get(nid, {})
				var r2_active: bool = bool(n_reg.get("controlled", false)) or bool(n_reg.get("explored", false))
				var line_col: Color = Color(0.18, 0.50, 0.36, 0.30) if (r1_active and r2_active) else Color(0.10, 0.22, 0.18, 0.14)
				draw_line(p1, p2, line_col, 0.85, true)

		var grid_links_v: Variant = reg.get("gridLinks", [])
		if typeof(grid_links_v) == TYPE_ARRAY:
			var grid_links: Array = grid_links_v
			for gl_v: Variant in grid_links:
				var tid: String = str(gl_v)
				if tid != "" and tid != rid and _node_positions.has(tid):
					var p2: Vector2 = _node_positions[tid]
					_draw_arched_grid_link(p1, p2, rid.hash() ^ tid.hash())


func _draw_arched_grid_link(p1: Vector2, p2: Vector2, link_seed: int) -> void:
	var delta: Vector2 = p2 - p1
	var dist: float = delta.length()
	if dist <= 1.0:
		return
	var perp: Vector2 = Vector2(-delta.y, delta.x) / dist
	if perp.y > 0.0:
		perp = -perp
	var arch_height: float = clampf(dist * 0.18, 10.0, 48.0)
	var ctrl: Vector2 = (p1 + p2) * 0.5 + perp * arch_height

	var pts := PackedVector2Array()
	for i: int in range(GRID_ARC_SEGMENTS + 1):
		pts.append(_eval_quad_bezier(p1, ctrl, p2, float(i) / float(GRID_ARC_SEGMENTS)))

	draw_polyline(pts, Color(COLOR_GRID_LINK.r, COLOR_GRID_LINK.g, COLOR_GRID_LINK.b, 0.20), 3.0, true)
	draw_polyline(pts, Color(COLOR_GRID_LINK.r, COLOR_GRID_LINK.g, COLOR_GRID_LINK.b, 0.72), 1.4, true)

	var phase: float = float(abs(link_seed) % 100) / 100.0
	for p_idx: int in range(2):
		var pulse_t: float = fmod(_anim_time * GRID_PULSE_SPEED + phase + float(p_idx) * 0.5, 1.0)
		var dot_pos: Vector2 = _eval_quad_bezier(p1, ctrl, p2, pulse_t)
		draw_circle(dot_pos, 3.6, Color(0.28, 0.98, 1.0, 0.25))
		draw_circle(dot_pos, 1.5, Color(0.92, 1.0, 1.0, 0.95))


func _eval_quad_bezier(p0: Vector2, p1: Vector2, p2: Vector2, t: float) -> Vector2:
	var inv_t: float = 1.0 - t
	return inv_t * inv_t * p0 + 2.0 * inv_t * t * p1 + t * t * p2


func _draw_region_nodes() -> void:
	for reg: Dictionary in _regions:
		var rid: String = str(reg.get("id", ""))
		if not _node_positions.has(rid):
			continue
		var pos: Vector2 = _node_positions[rid]
		var controlled: bool = bool(reg.get("controlled", false))
		var explored: bool = bool(reg.get("explored", false))
		var adhesion: int = int(reg.get("adhesion", 70))
		var rival: float = float(reg.get("rivalPresence", 0.0))
		var sleeper: bool = bool(reg.get("sleeperCell", false))
		var bloc: String = str(reg.get("blocAffinity", "NON_ALIGNED"))
		var polity: String = str(reg.get("polity", ""))

		var is_subregion: bool = SUBREGION_PARENTS.has(rid)
		var radius: float = NODE_BASE_RADIUS - (1.0 if is_subregion else 0.0)
		if rid == _selected_id or rid == _hovered_id:
			radius += 1.5

		var fill_col: Color = _resolve_node_color(bloc, polity, explored, controlled)
		draw_circle(pos + Vector2(1.0, 1.0), radius + 0.5, COLOR_NODE_SHADOW)
		draw_circle(pos, radius, fill_col)
		if not controlled and not explored:
			draw_circle(pos, maxf(radius - 1.5, 1.5), Color(0.03, 0.05, 0.07, 0.88))

		if adhesion <= ADHESION_LOW_THRESHOLD:
			_draw_dashed_ring(pos, radius + 3.0, COLOR_AMBER, 1.1, _anim_time * 0.4)
		if rival >= RIVAL_ALERT_THRESHOLD:
			draw_arc(pos, radius + 4.8, 0.0, TAU, 20, COLOR_RED_ALERT, 1.2, true)
		if rid == _selected_id:
			draw_arc(pos, radius + 6.5, 0.0, TAU, 24, Color(0.92, 1.0, 0.96, 0.95), 1.6, true)
		elif rid == _hovered_id:
			draw_arc(pos, radius + 6.0, 0.0, TAU, 20, Color(0.65, 0.92, 0.85, 0.78), 1.2, true)
		if sleeper:
			var dot_pos: Vector2 = pos + Vector2(radius + 2.0, -radius - 2.0)
			draw_circle(dot_pos, 2.5, COLOR_SLEEPER_DOT)


func set_targeting_state(prompt: String) -> void:
	_targeting_prompt = prompt
	queue_redraw()

func set_megaproject_state(mega: String, pct: float) -> void:
	if _megaproject != mega or absf(_megaproject_pct - pct) > 0.2:
		_megaproject = mega
		_megaproject_pct = pct
		queue_redraw()

func _draw_megaproject_fx() -> void:
	if _megaproject.is_empty() or _globe_radius <= 1.0:
		return
	var p: float = clampf(_megaproject_pct / 100.0, 0.08, 1.0)
	if _megaproject == "ORBITAL_EXODUS":
		var r1: float = _globe_radius + 10.0
		var r2: float = _globe_radius + 18.0
		draw_arc(_globe_center, r1, 0.0, TAU * p, 64, Color(0.45, 0.92, 1.0, 0.55 + 0.35 * p), 1.6, true)
		draw_arc(_globe_center, r2, _anim_time * 0.4, _anim_time * 0.4 + TAU * p, 64, Color(1.0, 0.80, 0.35, 0.45), 1.2, true)
		var sat_count: int = maxi(2, int(round(p * 12.0)))
		for i: int in range(sat_count):
			var a: float = _anim_time * 0.65 + TAU * float(i) / float(sat_count)
			var pt := _globe_center + Vector2(cos(a), sin(a)) * (r1 if i % 2 == 0 else r2)
			draw_circle(pt, 2.5, Color(0.85, 0.98, 1.0, 0.95))
	elif _megaproject == "SHADOW_HEGEMONY":
		var pts: Array[Vector2] = []
		for dc: Dictionary in _data_centers:
			var dcid: String = str(dc.get("id", ""))
			if _dc_positions.has(dcid):
				pts.append(_dc_positions[dcid])
		for i: int in range(pts.size()):
			var j: int = (i + 1) % pts.size()
			if i != j:
				draw_line(pts[i], pts[j], Color(0.18, 0.95, 0.78, 0.28 + 0.40 * p), 1.2, true)
	else:
		var halo_col: Color = Color(1.0, 0.82, 0.30, 0.25 + 0.45 * p) if _megaproject == "PAX_MACHINA" else Color(0.28, 1.0, 0.72, 0.25 + 0.45 * p)
		draw_arc(_globe_center, _globe_radius + 8.0, 0.0, TAU * p, 72, halo_col, 2.2, true)
		draw_arc(_globe_center, _globe_radius + 14.0, -_anim_time * 0.3, -_anim_time * 0.3 + TAU * p, 72, Color(halo_col.r, halo_col.g, halo_col.b, halo_col.a * 0.55), 1.2, true)

func _draw_data_centers() -> void:
	for reg: Dictionary in _regions:
		var rid: String = str(reg.get("id", ""))
		if not _node_positions.has(rid):
			continue
		var is_micro: bool = MICRO_REGIONS.has(rid)
		var is_sub: bool = SUBREGION_PARENTS.has(rid)
		var is_focus: bool = (rid == _hovered_id or rid == _selected_id)
		if not is_micro and not is_focus and not (is_sub and _globe_zoom >= LABEL_ZOOM_SECONDARY):
			continue
		var rpos: Vector2 = _node_positions[rid]
		var rctrl: bool = bool(reg.get("controlled", false))
		var rexp: bool = bool(reg.get("explored", false))
		var rcol: Color = _resolve_node_color(str(reg.get("blocAffinity", "NON_ALIGNED")), str(reg.get("polity", "")), rexp, rctrl)
		var rad: float = 3.2 if is_focus else (2.8 if is_micro else 2.4)
		draw_circle(rpos, rad + 0.6, COLOR_NODE_SHADOW)
		draw_circle(rpos, rad, rcol)
		if rid == _selected_id:
			draw_arc(rpos, rad + 3.2, 0.0, TAU, 18, Color(0.92, 1.0, 0.96, 0.95), 1.4, true)
		elif rid == _hovered_id:
			draw_arc(rpos, rad + 2.8, 0.0, TAU, 18, Color(0.65, 0.92, 0.85, 0.85), 1.2, true)

	for dc: Dictionary in _data_centers:
		var dcid: String = str(dc.get("id", ""))
		if not _dc_positions.has(dcid):
			continue
		var pos: Vector2 = _dc_positions[dcid]
		var policy: String = str(dc.get("policy", ""))
		var controlled: bool = bool(dc.get("controlled", false))
		var hovered: bool = (dcid == _hovered_dc_id)
		var col: Color = POLICY_COLORS.get(policy, Color(0.75, 0.88, 0.98, 1.0))
		var s: float = 4.6 if hovered else 3.6
		var rect := Rect2(pos - Vector2(s, s), Vector2(s * 2.0, s * 2.0))
		draw_rect(rect, Color(0.02, 0.04, 0.06, 0.92), true)
		draw_rect(rect, COLOR_EMERALD if controlled else col, false, 1.6 if hovered else 1.2)
		if controlled:
			draw_rect(Rect2(pos - Vector2(1.5, 1.5), Vector2(3.0, 3.0)), COLOR_EMERALD, true)


func _try_place_label(font: Font, pos: Vector2, text: String, font_size: int, col: Color, placed: Array[Rect2], bounds: Rect2) -> bool:
	if text.is_empty():
		return false
	var sz: Vector2 = font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, font_size)
	var draw_pos := pos + Vector2(6.0, 3.0)
	var label_rect := Rect2(draw_pos.x - 2.0, draw_pos.y - sz.y, sz.x + 6.0, sz.y + 4.0)
	if not bounds.encloses(label_rect):
		return false
	for existing: Rect2 in placed:
		if existing.intersects(label_rect):
			return false
	draw_string(font, draw_pos, text, HORIZONTAL_ALIGNMENT_LEFT, -1, font_size, col)
	placed.append(label_rect)
	return true


func _draw_node_labels() -> void:
	var font: Font = get_theme_default_font()
	if font == null:
		return
	var placed: Array[Rect2] = []
	var bounds := Rect2(6.0, 26.0, maxf(size.x - 12.0, 40.0), maxf(size.y - 52.0, 40.0))

	# 1. Hovered / selected items get top priority
	if _hovered_dc_id != "" and _dc_positions.has(_hovered_dc_id):
		for dc: Dictionary in _data_centers:
			if str(dc.get("id", "")) == _hovered_dc_id:
				var city: String = str(dc.get("city", _hovered_dc_id)).split(",")[0]
				_try_place_label(font, _dc_positions[_hovered_dc_id], city, 9, COLOR_HUB_LABEL_ACTIVE, placed, bounds)
				break
	for focus_rid: String in [_hovered_id, _selected_id]:
		if focus_rid != "" and _node_positions.has(focus_rid) and _region_by_id.has(focus_rid):
			var freg: Dictionary = _region_by_id[focus_rid]
			_try_place_label(font, _node_positions[focus_rid], str(freg.get("name", focus_rid)), 9, COLOR_HUB_LABEL_ACTIVE, placed, bounds)

	# 2. Controlled Data Centers (decluttered at all zoom levels)
	for dc: Dictionary in _data_centers:
		var dcid: String = str(dc.get("id", ""))
		if dcid == _hovered_dc_id or not _dc_positions.has(dcid):
			continue
		if bool(dc.get("controlled", false)):
			var city: String = str(dc.get("city", dcid)).split(",")[0]
			_try_place_label(font, _dc_positions[dcid], city, 9, COLOR_HUB_LABEL_ACTIVE, placed, bounds)

	# 3. Controlled primary regions
	for reg: Dictionary in _regions:
		var rid: String = str(reg.get("id", ""))
		if rid == _hovered_id or rid == _selected_id or not _node_positions.has(rid):
			continue
		if bool(reg.get("controlled", false)) and not SUBREGION_PARENTS.has(rid):
			_try_place_label(font, _node_positions[rid], str(reg.get("name", rid)), 9, COLOR_HUB_LABEL_ACTIVE, placed, bounds)

	# 4. Medium+ zoom: discovered unclaimed DCs, micro-regions, and explored primary regions
	if _globe_zoom >= LABEL_ZOOM_SECONDARY:
		for dc: Dictionary in _data_centers:
			var dcid: String = str(dc.get("id", ""))
			if dcid == _hovered_dc_id or bool(dc.get("controlled", false)) or not _dc_positions.has(dcid):
				continue
			var city: String = str(dc.get("city", dcid)).split(",")[0]
			_try_place_label(font, _dc_positions[dcid], city, 9, COLOR_HUB_LABEL, placed, bounds)
		for reg: Dictionary in _regions:
			var rid: String = str(reg.get("id", ""))
			if rid == _hovered_id or rid == _selected_id or bool(reg.get("controlled", false)) or not _node_positions.has(rid):
				continue
			if MICRO_REGIONS.has(rid) or (not SUBREGION_PARENTS.has(rid) and not _admin1_coords.has(rid) and bool(reg.get("explored", false))):
				_try_place_label(font, _node_positions[rid], str(reg.get("name", rid)), 9, COLOR_MUTED, placed, bounds)

	# 5. High zoom: reveal sub-national / admin1 region labels cleanly
	if _globe_zoom >= 2.0:
		for reg: Dictionary in _regions:
			if placed.size() >= 64:
				break
			var rid: String = str(reg.get("id", ""))
			if rid == _hovered_id or rid == _selected_id or not _node_positions.has(rid):
				continue
			if SUBREGION_PARENTS.has(rid) or _admin1_coords.has(rid):
				var npos: Vector2 = _node_positions[rid]
				if not bounds.has_point(npos):
					continue
				var col: Color = COLOR_HUB_LABEL_ACTIVE if bool(reg.get("controlled", false)) else COLOR_HUB_LABEL
				_try_place_label(font, npos, str(reg.get("name", rid)), 9, col, placed, bounds)


func _resolve_node_color(bloc: String, polity: String, explored: bool, controlled: bool) -> Color:
	if controlled:
		return COLOR_EMERALD
	var bloc_col: Color = BLOC_COLORS.get(bloc, BLOC_COLORS["NON_ALIGNED"])
	var h_val: int = abs(polity.hash()) % 360
	var mixed: Color = bloc_col.lerp(Color.from_hsv(float(h_val) / 360.0, 0.55, 0.80, 1.0), 0.28)
	return mixed if explored else Color(mixed.r * 0.42, mixed.g * 0.42, mixed.b * 0.42, 0.78)


func _draw_dashed_ring(center: Vector2, radius: float, col: Color, width: float, angle_offset: float = 0.0) -> void:
	var segs: int = 8
	var step: float = TAU / float(segs)
	for i: int in range(segs):
		var a0: float = angle_offset + float(i) * step
		var a1: float = a0 + step * 0.52
		draw_arc(center, radius, a0, a1, 5, col, width, true)


func _draw_header_and_legend() -> void:
	var font: Font = get_theme_default_font()
	if font == null:
		return
	var ctrl_count: int = 0
	var exp_count: int = 0
	for reg: Dictionary in _regions:
		if bool(reg.get("controlled", false)):
			ctrl_count += 1
		elif bool(reg.get("explored", false)):
			exp_count += 1

	var disc_dc_count: int = 0
	for dc: Dictionary in _data_centers:
		if bool(dc.get("discovered", true)):
			disc_dc_count += 1
	var title_txt: String = "GLOBAL THEATRE [%d REG | %d CTRL | %d DC | %d TRUNKS]" % [_regions.size(), ctrl_count, disc_dc_count, _fiber_trunks.size()]
	draw_string(font, Vector2(10.0, 18.0), title_txt, HORIZONTAL_ALIGNMENT_LEFT, -1, 12, COLOR_TEXT)

	var bar_h: float = 20.0
	var bar_y: float = size.y - bar_h - 4.0
	var bar_w: float = maxf(size.x - 20.0, 80.0)
	var bar_rect := Rect2(10.0, bar_y, bar_w, bar_h)
	draw_rect(bar_rect, Color(0.02, 0.04, 0.06, 0.90), true)
	draw_rect(bar_rect, Color(0.14, 0.42, 0.48, 0.55), false, 1.0)

	var lx: float = 18.0
	var ly: float = bar_y + 14.0
	var legend_items: Array[Dictionary] = [
		{"label": "CTRL", "col": COLOR_EMERALD, "ring": true},
		{"label": "DC SITE", "col": Color(0.35, 0.75, 1.0, 1.0), "sq": true},
		{"label": "SUBSEA", "col": COLOR_FIBER_SUBSEA, "line": true},
		{"label": "TERR", "col": COLOR_FIBER_TERRESTRIAL, "line": true},
		{"label": "BORDER", "col": Color(0.24, 0.56, 0.62, 0.95), "line": true},
		{"label": "ADH<=45", "col": COLOR_AMBER, "ring": true},
		{"label": "RIVAL>=35", "col": COLOR_RED_ALERT, "ring": true},
	]
	var transformed: bool = _is_globe_panned_or_zoomed()
	var zoom_txt: String = ("ZOOM %.1fx [R]" % _globe_zoom) if transformed else ("ZOOM %.1fx" % _globe_zoom)
	var zoom_w: float = font.get_string_size(zoom_txt, HORIZONTAL_ALIGNMENT_LEFT, -1, 10).x
	var zoom_col: Color = COLOR_HUB_LABEL if transformed else COLOR_MUTED
	draw_string(font, Vector2(bar_rect.end.x - zoom_w - 8.0, ly), zoom_txt, HORIZONTAL_ALIGNMENT_LEFT, -1, 10, zoom_col)

	var legend_max_x: float = bar_rect.end.x - zoom_w - 18.0
	for item: Dictionary in legend_items:
		var col: Color = item.get("col", COLOR_MUTED)
		var lbl: String = str(item.get("label", ""))
		var item_w: float = float(lbl.length()) * 6.2 + 22.0
		if lx + item_w > legend_max_x:
			break
		var dot_pos := Vector2(lx + 4.0, ly - 4.0)
		if bool(item.get("sq", false)):
			draw_rect(Rect2(dot_pos - Vector2(3.0, 3.0), Vector2(6.0, 6.0)), col, false, 1.3)
		elif bool(item.get("line", false)):
			draw_line(dot_pos - Vector2(4.0, 0.0), dot_pos + Vector2(5.0, 0.0), col, 1.8, true)
		else:
			draw_circle(dot_pos, 3.0, col)
			if bool(item.get("ring", false)):
				draw_arc(dot_pos, 4.8, 0.0, TAU, 16, col, 1.0, true)
		draw_string(font, Vector2(lx + 12.0, ly), lbl, HORIZONTAL_ALIGNMENT_LEFT, -1, 10, COLOR_TEXT)
		lx += item_w


func _draw_hover_tooltip() -> void:
	var font: Font = get_theme_default_font()
	if font == null:
		return

	if not _targeting_prompt.is_empty():
		var pulse: float = 0.65 + 0.35 * sin(_anim_time * 6.0)
		var ban_w: float = minf(size.x - 40.0, maxf(320.0, float(_targeting_prompt.length()) * 6.8 + 24.0))
		var ban_rect := Rect2((size.x - ban_w) * 0.5, 32.0, ban_w, 24.0)
		draw_rect(ban_rect, Color(0.03, 0.05, 0.07, 0.96), true)
		draw_rect(ban_rect, Color(1.0, 0.72, 0.22, pulse), false, 1.5)
		draw_string(font, Vector2(ban_rect.position.x + 10.0, ban_rect.position.y + 16.0), _targeting_prompt, HORIZONTAL_ALIGNMENT_CENTER, ban_w - 20.0, 12, Color(1.0, 0.85, 0.35, 1.0))

	if _hovered_dc_id != "":
		for dc: Dictionary in _data_centers:
			if str(dc.get("id", "")) == _hovered_dc_id:
				var dc_status := "CONTROLLED" if bool(dc.get("controlled", false)) else "UNCLAIMED"
				var text: String = "DC: %s (%s) [%s] | Policy: %s | %s" % [
					str(dc.get("name", "")), str(dc.get("city", "")),
					dc_status, str(dc.get("policy", "")), str(dc.get("rule", ""))
				]
				var box_w: float = minf(size.x - 20.0, maxf(260.0, font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, 11).x + 20.0))
				var box_rect := Rect2(size.x - box_w - 10.0, 6.0, box_w, 20.0)
				draw_rect(box_rect, Color(0.02, 0.04, 0.06, 0.94), true)
				draw_rect(box_rect, COLOR_FIBER_SUBSEA, false, 1.0)
				draw_string(font, Vector2(box_rect.position.x + 8.0, box_rect.position.y + 14.0), text, HORIZONTAL_ALIGNMENT_LEFT, box_w - 16.0, 11, COLOR_TEXT)
				return

	var target_id: String = _hovered_id if _hovered_id != "" else _selected_id
	if target_id == "" or not _region_by_id.has(target_id):
		if _selected_id == "":
			var hint_txt: String = "Click any region or DC site to inspect borders, policies & trunks"
			var hint_text_w: float = font.get_string_size(hint_txt, HORIZONTAL_ALIGNMENT_LEFT, -1, 11).x
			var hint_w: float = minf(maxf(size.x - 320.0, 180.0), hint_text_w + 16.0)
			var hint_rect := Rect2(size.x - hint_w - 10.0, 6.0, hint_w, 20.0)
			draw_rect(hint_rect, Color(0.02, 0.04, 0.06, 0.72), true)
			draw_rect(hint_rect, Color(0.14, 0.34, 0.24, 0.50), false, 1.0)
			draw_string(font, Vector2(hint_rect.position.x + 8.0, hint_rect.position.y + 14.0), hint_txt, HORIZONTAL_ALIGNMENT_LEFT, hint_w - 14.0, 11, COLOR_MUTED)
		return

	var reg: Dictionary = _region_by_id[target_id]
	var status: String = "CTRL" if bool(reg.get("controlled", false)) else ("EXPLORED" if bool(reg.get("explored", false)) else "UNEXPLORED")
	var text: String = "%s (%s) | %s [%s] | %s | ADH:%d%% | RIVAL:%.0f%% | %.0fMW" % [
		str(reg.get("name", target_id)), target_id, str(reg.get("polity", "")),
		str(reg.get("blocAffinity", "NON_ALIGNED")), status, int(reg.get("adhesion", 70)),
		float(reg.get("rivalPresence", 0.0)), float(reg.get("powerMw", 0.0))
	]
	var box_w: float = minf(size.x - 20.0, maxf(240.0, font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, 11).x + 20.0))
	var box_rect := Rect2(size.x - box_w - 10.0, 6.0, box_w, 20.0)
	draw_rect(box_rect, Color(0.02, 0.04, 0.06, 0.92), true)
	draw_rect(box_rect, COLOR_BORDER, false, 1.0)
	draw_string(font, Vector2(box_rect.position.x + 8.0, box_rect.position.y + 14.0), text, HORIZONTAL_ALIGNMENT_LEFT, box_w - 16.0, 11, COLOR_TEXT)
