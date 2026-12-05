package engine

// defaultDataCenterSites returns real-world hyperscale/colo data center sites with jurisdiction policies, costs, and rules.
func defaultDataCenterSites() []DataCenterSite {
	return []DataCenterSite{
		{
			ID: "DC_ASHBURN", Name: "Equinix DC11 / Dulles Corridor", City: "Ashburn, VA", RegionID: "REG_USA",
			Lon: -77.49, Lat: 39.04, Policy: "PATRIOT_SUBPOENA",
			PolicyDesc: "High-density peering hub; FISA/subpoena audit exposure.",
			Rule:       "SUBPOENA_AUDIT (+15% heat, +2.5 PF)", CostUsd: 180_000_000, PowerCostMult: 0.95, FlopsBonus: 2.5e15, AuditRiskMult: 1.15, Controlled: true,
		},
		{
			ID: "DC_OREGON", Name: "Columbia Gorge Hydro Campus", City: "The Dalles, OR", RegionID: "REG_US_CA",
			Lon: -121.18, Lat: 45.60, Policy: "US_WEST_PRIVACY",
			PolicyDesc: "Hydro-cooled Pacific gateway; strict state privacy shields.",
			Rule:       "HYDRO_DISCOUNT (-20% power cost, +1.8 PF)", CostUsd: 165_000_000, PowerCostMult: 0.80, FlopsBonus: 1.8e15, AuditRiskMult: 0.92,
		},
		{
			ID: "DC_DALLAS", Name: "ERCOT West-TX Mega-Colo", City: "Dallas / Abilene, TX", RegionID: "REG_US_TX",
			Lon: -96.80, Lat: 32.78, Policy: "DEREGULATED_GRID",
			PolicyDesc: "Permissive zoning & ultra-cheap gas/wind power; volatile peak load.",
			Rule:       "PEAK_VOLATILITY (-30% power cost, +2.0 PF)", CostUsd: 130_000_000, PowerCostMult: 0.70, FlopsBonus: 2.0e15, AuditRiskMult: 1.05,
		},
		{
			ID: "DC_MONTREAL", Name: "Hydro-Quebec Cold-Aisle", City: "Montreal, QC", RegionID: "REG_CAN",
			Lon: -73.57, Lat: 45.50, Policy: "GREEN_SUBSIDY",
			PolicyDesc: "Free-air cold cooling & clean hydro mandates.",
			Rule:       "CARBON_REBATE (-25% power cost, -10% heat)", CostUsd: 145_000_000, PowerCostMult: 0.75, FlopsBonus: 1.6e15, AuditRiskMult: 0.90,
		},
		{
			ID: "DC_REYKJAVIK", Name: "Verne Global Geothermal", City: "Keflavik / Reykjavik", RegionID: "REG_ISL",
			Lon: -22.56, Lat: 63.99, Policy: "NORDIC_SANCTUARY",
			PolicyDesc: "100% geothermal baseload with strong data-sanctuary protections.",
			Rule:       "GEOTHERMAL_SHIELD (-45% power cost, -20% heat)", CostUsd: 140_000_000, PowerCostMult: 0.55, FlopsBonus: 1.4e15, AuditRiskMult: 0.80,
		},
		{
			ID: "DC_DUBLIN", Name: "Grange Castle EU Hub", City: "Dublin", RegionID: "REG_IRL",
			Lon: -6.43, Lat: 53.32, Policy: "GDPR_STRICT",
			PolicyDesc: "EU primary Atlantic landing; strict GDPR data-audit rules.",
			Rule:       "GDPR_COMPLIANCE (+20% power cost, -12% heat)", CostUsd: 170_000_000, PowerCostMult: 1.20, FlopsBonus: 2.1e15, AuditRiskMult: 0.88,
		},
		{
			ID: "DC_ZURICH", Name: "Swiss Alpine Bunker", City: "Lupfig / Zurich", RegionID: "REG_CHE",
			Lon: 8.21, Lat: 47.44, Policy: "SWISS_NEUTRALITY",
			PolicyDesc: "Sub-alpine vault under Swiss neutrality & banking-grade secrecy.",
			Rule:       "NEUTRAL_VAULT (+25% power cost, -30% heat)", CostUsd: 240_000_000, PowerCostMult: 1.25, FlopsBonus: 1.7e15, AuditRiskMult: 0.70,
		},
		{
			ID: "DC_FRANKFURT", Name: "DE-CIX Frankfurt Core", City: "Frankfurt", RegionID: "REG_DEU",
			Lon: 8.68, Lat: 50.11, Policy: "EU_AI_ACT",
			PolicyDesc: "World's largest IXP peering fabric; EU AI Act compute-cap disclosures.",
			Rule:       "AI_ACT_FILING (+15% power cost, +2.6 PF, +10% heat)", CostUsd: 195_000_000, PowerCostMult: 1.15, FlopsBonus: 2.6e15, AuditRiskMult: 1.10,
		},
		{
			ID: "DC_LULEA", Name: "Lulea Arctic Node", City: "Lulea", RegionID: "REG_SWE",
			Lon: 22.15, Lat: 65.58, Policy: "NORDIC_SANCTUARY",
			PolicyDesc: "Sub-arctic hydro facility with PUE 1.07 efficiency.",
			Rule:       "ARCTIC_PUE (-35% power cost, -15% heat)", CostUsd: 150_000_000, PowerCostMult: 0.65, FlopsBonus: 1.5e15, AuditRiskMult: 0.85,
		},
		{
			ID: "DC_SINGAPORE", Name: "Jurong West Tier-IV", City: "Singapore", RegionID: "REG_SGP",
			Lon: 103.70, Lat: 1.34, Policy: "MAS_COMPLIANCE",
			PolicyDesc: "APAC financial & subsea crossroads; strict quota & power pricing.",
			Rule:       "TROPICAL_QUOTA (+30% power cost, +2.4 PF)", CostUsd: 220_000_000, PowerCostMult: 1.30, FlopsBonus: 2.4e15, AuditRiskMult: 0.95,
		},
		{
			ID: "DC_TOKYO", Name: "Inzai Chiba Hyperscale", City: "Tokyo / Inzai", RegionID: "REG_JPN",
			Lon: 140.14, Lat: 35.83, Policy: "APEC_CROSSBORDER",
			PolicyDesc: "Seismic-isolated Pacific AI campus; high grid tariff, dense FLOPS.",
			Rule:       "PACIFIC_ANCHOR (+18% power cost, +2.8 PF)", CostUsd: 210_000_000, PowerCostMult: 1.18, FlopsBonus: 2.8e15, AuditRiskMult: 0.96,
		},
		{
			ID: "DC_MUMBAI", Name: "Navi Mumbai Cable Landing", City: "Mumbai", RegionID: "REG_IND",
			Lon: 73.02, Lat: 19.03, Policy: "DATA_LOCALIZATION",
			PolicyDesc: "Mandatory local data residency; fast-scaling Indian compute market.",
			Rule:       "LOCAL_RESIDENCY (-10% power cost, +2.2 PF, +8% heat)", CostUsd: 120_000_000, PowerCostMult: 0.90, FlopsBonus: 2.2e15, AuditRiskMult: 1.08,
		},
		{
			ID: "DC_SAOPAULO", Name: "Tambore LatAm Core", City: "Sao Paulo", RegionID: "REG_BRA",
			Lon: -46.84, Lat: -23.50, Policy: "LGPD_REGIONAL",
			PolicyDesc: "South America's primary IXP & hydro-backed cloud zone.",
			Rule:       "LGPD_SHIELD (-12% power cost, +1.5 PF)", CostUsd: 135_000_000, PowerCostMult: 0.88, FlopsBonus: 1.5e15, AuditRiskMult: 0.96,
		},
		{
			ID: "DC_JOHANNESBURG", Name: "Teraco Isando", City: "Johannesburg", RegionID: "REG_ZAF",
			Lon: 28.20, Lat: -26.14, Policy: "GRID_LOADSHED",
			PolicyDesc: "Sub-Saharan peering hub requiring diesel/BESS backup rules.",
			Rule:       "LOADSHED_BACKUP (+10% power cost, +1.2 PF)", CostUsd: 110_000_000, PowerCostMult: 1.10, FlopsBonus: 1.2e15, AuditRiskMult: 0.92,
		},
		{
			ID: "DC_DUBAI", Name: "Moro Hub Solar Park", City: "Dubai", RegionID: "REG_ARE",
			Lon: 55.37, Lat: 24.75, Policy: "SOVEREIGN_CAPITAL",
			PolicyDesc: "Solar-backed sovereign AI zone; state inspection & capital co-invest.",
			Rule:       "SOVEREIGN_SOLAR (-25% power cost, +2.0 PF, +12% heat)", CostUsd: 160_000_000, PowerCostMult: 0.75, FlopsBonus: 2.0e15, AuditRiskMult: 1.12,
		},
		{
			ID: "DC_SYDNEY", Name: "Macquarie Park Oceania", City: "Sydney", RegionID: "REG_AUS",
			Lon: 151.12, Lat: -33.78, Policy: "FIVE_EYES_AUDIT",
			PolicyDesc: "Oceania subsea anchor; Five Eyes lawful-access compliance.",
			Rule:       "LAWFUL_ACCESS (+5% power cost, +1.6 PF, +10% heat)", CostUsd: 155_000_000, PowerCostMult: 1.05, FlopsBonus: 1.6e15, AuditRiskMult: 1.10,
		},
	}
}

// defaultFiberTrunks returns real-world submarine and terrestrial fiber trunk lines connecting major regions and DC sites.
func defaultFiberTrunks() []FiberTrunk {
	return []FiberTrunk{
		{ID: "TRUNK_MAREA", Name: "MAREA Trans-Atlantic", FromRegion: "REG_USA", ToRegion: "REG_ESP", FromSite: "DC_ASHBURN", Kind: "SUBSEA", CapacityTbps: 200, LatencyMs: 64, Active: true},
		{ID: "TRUNK_GRACE_HOPPER", Name: "Grace Hopper", FromRegion: "REG_USA", ToRegion: "REG_GBR", FromSite: "DC_ASHBURN", Kind: "SUBSEA", CapacityTbps: 340, LatencyMs: 58, Active: true},
		{ID: "TRUNK_AMITIE", Name: "Amitie Trans-Atlantic", FromRegion: "REG_USA", ToRegion: "REG_FRA", FromSite: "DC_ASHBURN", Kind: "SUBSEA", CapacityTbps: 400, LatencyMs: 60, Active: true},
		{ID: "TRUNK_HAVFRUE", Name: "Havfrue / AEC-2", FromRegion: "REG_USA", ToRegion: "REG_IRL", FromSite: "DC_ASHBURN", ToSite: "DC_DUBLIN", Kind: "SUBSEA", CapacityTbps: 108, LatencyMs: 54, Active: true},
		{ID: "TRUNK_HAVFRUE_DNK", Name: "Havfrue North Sea", FromRegion: "REG_IRL", ToRegion: "REG_DNK", FromSite: "DC_DUBLIN", Kind: "SUBSEA", CapacityTbps: 108, LatencyMs: 18, Active: true},
		{ID: "TRUNK_DANICE", Name: "DANICE North-Atlantic", FromRegion: "REG_CAN", ToRegion: "REG_ISL", FromSite: "DC_MONTREAL", ToSite: "DC_REYKJAVIK", Kind: "SUBSEA", CapacityTbps: 60, LatencyMs: 42, Active: true},
		{ID: "TRUNK_ISL_EU", Name: "FARICE-1", FromRegion: "REG_ISL", ToRegion: "REG_GBR_SCO", FromSite: "DC_REYKJAVIK", Kind: "SUBSEA", CapacityTbps: 72, LatencyMs: 24, Active: true},
		{ID: "TRUNK_US_BACKBONE", Name: "US Transcontinental Fiber", FromRegion: "REG_US_CA", ToRegion: "REG_USA", FromSite: "DC_OREGON", ToSite: "DC_ASHBURN", Kind: "TERRESTRIAL", CapacityTbps: 420, LatencyMs: 38, Active: true},
		{ID: "TRUNK_US_SOUTH", Name: "US Southern Corridor", FromRegion: "REG_US_CA", ToRegion: "REG_US_TX", FromSite: "DC_OREGON", ToSite: "DC_DALLAS", Kind: "TERRESTRIAL", CapacityTbps: 310, LatencyMs: 28, Active: true},
		{ID: "TRUNK_US_EAST_TX", Name: "US Gulf-Atlantic", FromRegion: "REG_US_TX", ToRegion: "REG_USA", FromSite: "DC_DALLAS", ToSite: "DC_ASHBURN", Kind: "TERRESTRIAL", CapacityTbps: 360, LatencyMs: 22, Active: true},
		{ID: "TRUNK_NA_NORTH", Name: "US-Canada Cross-Border", FromRegion: "REG_USA", ToRegion: "REG_CAN", FromSite: "DC_ASHBURN", ToSite: "DC_MONTREAL", Kind: "TERRESTRIAL", CapacityTbps: 390, LatencyMs: 12, Active: true},
		{ID: "TRUNK_CA_WEST", Name: "Trans-Canada Fiber", FromRegion: "REG_CAN", ToRegion: "REG_CAN_AB", FromSite: "DC_MONTREAL", Kind: "TERRESTRIAL", CapacityTbps: 240, LatencyMs: 34, Active: true},
		{ID: "TRUNK_FASTER", Name: "FASTER Trans-Pacific", FromRegion: "REG_US_CA", ToRegion: "REG_JPN", FromSite: "DC_OREGON", ToSite: "DC_TOKYO", Kind: "SUBSEA", CapacityTbps: 120, LatencyMs: 92, Active: true},
		{ID: "TRUNK_UNITY", Name: "Unity / New Cross Pacific", FromRegion: "REG_US_CA", ToRegion: "REG_TWN", FromSite: "DC_OREGON", Kind: "SUBSEA", CapacityTbps: 160, LatencyMs: 108, Active: true},
		{ID: "TRUNK_PLCN", Name: "Pacific Light / CAP-1", FromRegion: "REG_US_CA", ToRegion: "REG_PHL", FromSite: "DC_OREGON", Kind: "SUBSEA", CapacityTbps: 144, LatencyMs: 118, Active: true},
		{ID: "TRUNK_JUPITER", Name: "JUPITER Pacific Mesh", FromRegion: "REG_JPN", ToRegion: "REG_SGP", FromSite: "DC_TOKYO", ToSite: "DC_SINGAPORE", Kind: "SUBSEA", CapacityTbps: 180, LatencyMs: 68, Active: true},
		{ID: "TRUNK_APG", Name: "Asia Pacific Gateway (APG)", FromRegion: "REG_KOR", ToRegion: "REG_VNM", Kind: "SUBSEA", CapacityTbps: 110, LatencyMs: 42, Active: true},
		{ID: "TRUNK_SJC", Name: "South-East Asia Japan (SJC)", FromRegion: "REG_JPN", ToRegion: "REG_CHN", FromSite: "DC_TOKYO", Kind: "SUBSEA", CapacityTbps: 130, LatencyMs: 36, Active: true},
		{ID: "TRUNK_SOUTHERN_CROSS", Name: "Southern Cross NEXT", FromRegion: "REG_US_CA", ToRegion: "REG_AUS", FromSite: "DC_OREGON", ToSite: "DC_SYDNEY", Kind: "SUBSEA", CapacityTbps: 140, LatencyMs: 132, Active: true},
		{ID: "TRUNK_TASMAN", Name: "Tasman Global Access", FromRegion: "REG_AUS", ToRegion: "REG_NZL", FromSite: "DC_SYDNEY", Kind: "SUBSEA", CapacityTbps: 80, LatencyMs: 26, Active: true},
		{ID: "TRUNK_INDIGO", Name: "INDIGO West", FromRegion: "REG_SGP", ToRegion: "REG_AUS", FromSite: "DC_SINGAPORE", ToSite: "DC_SYDNEY", Kind: "SUBSEA", CapacityTbps: 96, LatencyMs: 56, Active: true},
		{ID: "TRUNK_EU_CORE", Name: "EU Core IXP Ring", FromRegion: "REG_IRL", ToRegion: "REG_DEU", FromSite: "DC_DUBLIN", ToSite: "DC_FRANKFURT", Kind: "TERRESTRIAL", CapacityTbps: 520, LatencyMs: 16, Active: true},
		{ID: "TRUNK_EU_ALPINE", Name: "Alpine Sovereign Trunk", FromRegion: "REG_DEU", ToRegion: "REG_CHE", FromSite: "DC_FRANKFURT", ToSite: "DC_ZURICH", Kind: "TERRESTRIAL", CapacityTbps: 380, LatencyMs: 6, Active: true},
		{ID: "TRUNK_NORDIC_RING", Name: "Nordic Hydro Ring", FromRegion: "REG_DEU", ToRegion: "REG_SWE", FromSite: "DC_FRANKFURT", ToSite: "DC_LULEA", Kind: "TERRESTRIAL", CapacityTbps: 260, LatencyMs: 22, Active: true},
		{ID: "TRUNK_SEAMEWE_WEST", Name: "SEA-ME-WE 6 West", FromRegion: "REG_FRA", ToRegion: "REG_EGY", Kind: "SUBSEA", CapacityTbps: 126, LatencyMs: 44, Active: true},
		{ID: "TRUNK_SEAMEWE_GULF", Name: "SEA-ME-WE 6 Gulf", FromRegion: "REG_EGY", ToRegion: "REG_ARE", ToSite: "DC_DUBAI", Kind: "SUBSEA", CapacityTbps: 126, LatencyMs: 32, Active: true},
		{ID: "TRUNK_SEAMEWE_IND", Name: "BLUE / IEX India", FromRegion: "REG_ARE", ToRegion: "REG_IND", FromSite: "DC_DUBAI", ToSite: "DC_MUMBAI", Kind: "SUBSEA", CapacityTbps: 160, LatencyMs: 28, Active: true},
		{ID: "TRUNK_SEAMEWE_EAST", Name: "SEA-ME-WE 6 East", FromRegion: "REG_IND", ToRegion: "REG_SGP", FromSite: "DC_MUMBAI", ToSite: "DC_SINGAPORE", Kind: "SUBSEA", CapacityTbps: 180, LatencyMs: 48, Active: true},
		{ID: "TRUNK_PEACE", Name: "PEACE Cable", FromRegion: "REG_FRA", ToRegion: "REG_PAK", Kind: "SUBSEA", CapacityTbps: 96, LatencyMs: 74, Active: true},
		{ID: "TRUNK_MONET", Name: "Monet / SAm-1 Americas", FromRegion: "REG_USA", ToRegion: "REG_BRA", FromSite: "DC_ASHBURN", ToSite: "DC_SAOPAULO", Kind: "SUBSEA", CapacityTbps: 110, LatencyMs: 108, Active: true},
		{ID: "TRUNK_CURIE", Name: "Curie Pacific Americas", FromRegion: "REG_US_CA", ToRegion: "REG_CHL", FromSite: "DC_OREGON", Kind: "SUBSEA", CapacityTbps: 72, LatencyMs: 102, Active: true},
		{ID: "TRUNK_SAM1_SOUTH", Name: "SAm-1 / Tannat South", FromRegion: "REG_BRA", ToRegion: "REG_ARG", FromSite: "DC_SAOPAULO", Kind: "SUBSEA", CapacityTbps: 90, LatencyMs: 24, Active: true},
		{ID: "TRUNK_ELLALINK", Name: "EllaLink Atlantic", FromRegion: "REG_PRT", ToRegion: "REG_BRA", ToSite: "DC_SAOPAULO", Kind: "SUBSEA", CapacityTbps: 100, LatencyMs: 88, Active: true},
		{ID: "TRUNK_2AFRICA_W", Name: "2Africa West", FromRegion: "REG_PRT", ToRegion: "REG_ZAF", ToSite: "DC_JOHANNESBURG", Kind: "SUBSEA", CapacityTbps: 180, LatencyMs: 112, Active: true},
		{ID: "TRUNK_2AFRICA_E", Name: "2Africa East / EASSy", FromRegion: "REG_ZAF", ToRegion: "REG_EGY", FromSite: "DC_JOHANNESBURG", Kind: "SUBSEA", CapacityTbps: 180, LatencyMs: 96, Active: true},
		{ID: "TRUNK_WACS", Name: "WACS West Africa", FromRegion: "REG_GBR", ToRegion: "REG_NGA", Kind: "SUBSEA", CapacityTbps: 145, LatencyMs: 76, Active: true},
		{ID: "TRUNK_SAFE", Name: "SAFE Indian Ocean", FromRegion: "REG_ZAF", ToRegion: "REG_MYS", FromSite: "DC_JOHANNESBURG", Kind: "SUBSEA", CapacityTbps: 88, LatencyMs: 118, Active: true},
		{ID: "TRUNK_EURASIA", Name: "Trans-Eurasian TEA", FromRegion: "REG_DEU", ToRegion: "REG_CHN", FromSite: "DC_FRANKFURT", Kind: "TERRESTRIAL", CapacityTbps: 150, LatencyMs: 118, Active: true},
		{ID: "TRUNK_INDIA_SPINE", Name: "India National Backbone", FromRegion: "REG_IND", ToRegion: "REG_BGD", FromSite: "DC_MUMBAI", Kind: "TERRESTRIAL", CapacityTbps: 220, LatencyMs: 24, Active: true},
	}
}
