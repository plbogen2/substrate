import json
import math
import os
import re
from collections import defaultdict

SRC_COUNTRIES = r"C:\Users\plbog\github\substrate\godot\assets\geo\ne_110m_countries.geojson"
SRC_ADMIN1 = r"C:\Users\plbog\.gemini\antigravity\brain\50264b74-d811-484f-8e9d-69c82e2579a0\scratch\ne_10m_admin_1_states_provinces.geojson"
DST_GEO = r"C:\Users\plbog\github\substrate\godot\assets\geo\world_geo.json"
SRC_FOURX_GO = r"C:\Users\plbog\github\substrate\sim\internal\engine\fourx_countries.go"
DST_ADMIN1_GO = r"C:\Users\plbog\github\substrate\sim\internal\engine\fourx_admin1_gen.go"

# Existing subnational IDs in fourx_countries.go mapped from Natural Earth iso_3166_2 / name
EXISTING_ISO3166_MAP = {
    "US-CA": "REG_US_CA",
    "US-TX": "REG_US_TX",
    "US-NY": "REG_US_NY",
    "US-WA": "REG_US_WA",
    "US-IL": "REG_US_IL",
    "US-FL": "REG_US_FL",
    "CA-AB": "REG_CAN_AB",
    "CA-BC": "REG_CAN_BC",
    "CA-ON": "REG_CAN_ON",
    "CA-QC": "REG_CAN_QC",
    "MX-BCN": "REG_MEX_BCN",
    "MX-NLE": "REG_MEX_NL",
    "MX-JAL": "REG_MEX_JAL",
    "MX-CMX": "REG_MEX_CDMX",
    "MX-DIF": "REG_MEX_CDMX",
    "BR-SP": "REG_BRA_SP",
    "IN-MH": "REG_IND_MH",
    "CN-SH": "REG_CHN_SH",
    "CN-31": "REG_CHN_SH",
    "RU-MOW": "REG_RUS_MOW",
}

US_STATE_CODES = {
    "Alabama": "AL", "Alaska": "AK", "Arizona": "AZ", "Arkansas": "AR",
    "California": "CA", "Colorado": "CO", "Connecticut": "CT", "Delaware": "DE",
    "District of Columbia": "DC", "Florida": "FL", "Georgia": "GA", "Hawaii": "HI",
    "Idaho": "ID", "Illinois": "IL", "Indiana": "IN", "Iowa": "IA",
    "Kansas": "KS", "Kentucky": "KY", "Louisiana": "LA", "Maine": "ME",
    "Maryland": "MD", "Massachusetts": "MA", "Michigan": "MI", "Minnesota": "MN",
    "Mississippi": "MS", "Missouri": "MO", "Montana": "MT", "Nebraska": "NE",
    "Nevada": "NV", "New Hampshire": "NH", "New Jersey": "NJ", "New Mexico": "NM",
    "New York": "NY", "North Carolina": "NC", "North Dakota": "ND", "Ohio": "OH",
    "Oklahoma": "OK", "Oregon": "OR", "Pennsylvania": "PA", "Rhode Island": "RI",
    "South Carolina": "SC", "South Dakota": "SD", "Tennessee": "TN", "Texas": "TX",
    "Utah": "UT", "Vermont": "VT", "Virginia": "VA", "Washington": "WA",
    "West Virginia": "WV", "Wisconsin": "WI", "Wyoming": "WY",
}


def perp_dist(pt, a, b):
    dx = b[0] - a[0]
    dy = b[1] - a[1]
    if dx == 0.0 and dy == 0.0:
        return math.hypot(pt[0] - a[0], pt[1] - a[1])
    t = ((pt[0] - a[0]) * dx + (pt[1] - a[1]) * dy) / (dx * dx + dy * dy)
    t = max(0.0, min(1.0, t))
    proj_x = a[0] + t * dx
    proj_y = a[1] + t * dy
    return math.hypot(pt[0] - proj_x, pt[1] - proj_y)


def douglas_peucker(pts, tol):
    if len(pts) <= 4:
        return pts
    max_d = 0.0
    idx = 0
    a, b = pts[0], pts[-1]
    for i in range(1, len(pts) - 1):
        d = perp_dist(pts[i], a, b)
        if d > max_d:
            max_d = d
            idx = i
    if max_d > tol:
        left = douglas_peucker(pts[: idx + 1], tol)
        right = douglas_peucker(pts[idx:], tol)
        return left[:-1] + right
    return [a, b]


def ring_area(ring):
    if len(ring) < 3:
        return 0.0
    s = 0.0
    for i in range(len(ring)):
        x1, y1 = ring[i]
        x2, y2 = ring[(i + 1) % len(ring)]
        s += x1 * y2 - x2 * y1
    return abs(s) * 0.5


def simplify_ring(ring, tol=0.06):
    pts = [(float(p[0]), float(p[1])) for p in ring]
    if len(pts) > 4 and tol > 0:
        pts = douglas_peucker(pts, tol)
    out = []
    for x, y in pts:
        rx, ry = round(x, 2), round(y, 2)
        if not out or out[-1][0] != rx or out[-1][1] != ry:
            out.append([rx, ry])
    if len(out) >= 2 and out[0] == out[-1]:
        out.pop()
    return out


def round_ring(ring):
    out = []
    for pt in ring:
        lon = round(float(pt[0]), 2)
        lat = round(float(pt[1]), 2)
        if not out or out[-1][0] != lon or out[-1][1] != lat:
            out.append([lon, lat])
    return out


def extract_polys(geom, tol=0.06, min_area=0.002):
    gtype = geom.get("type", "")
    coords = geom.get("coordinates", [])
    raw_rings = []
    if gtype == "Polygon" and coords:
        raw_rings.append(coords[0])
    elif gtype == "MultiPolygon":
        for poly in coords:
            if poly:
                raw_rings.append(poly[0])
    polys = []
    for r in raw_rings:
        if len(r) < 3:
            continue
        simp = simplify_ring(r, tol=tol)
        if len(simp) >= 3 and ring_area(simp) >= min_area:
            polys.append(simp)
    if not polys and raw_rings:
        # Keep at least largest ring for tiny island territories / city provinces
        best = max(raw_rings, key=lambda r: len(r))
        simp = simplify_ring(best, tol=0.01)
        if len(simp) >= 3:
            polys.append(simp)
    return polys


def poly_centroid(polys):
    best_ring = max(polys, key=lambda p: ring_area(p))
    sx = sum(p[0] for p in best_ring) / len(best_ring)
    sy = sum(p[1] for p in best_ring) / len(best_ring)
    return round(sx, 2), round(sy, 2)


def sanitize_code(s):
    s = re.sub(r"[^A-Za-z0-9]+", "_", s.upper()).strip("_")
    return s


def load_existing_regions():
    txt = open(SRC_FOURX_GO, "r", encoding="utf-8").read()
    existing_ids = set(re.findall(r'ID:\s*"([^"]+)"', txt))
    bloc_by_id = {}
    for m in re.finditer(r'ID:\s*"([^"]+)".*?BlocAffinity:\s*"([^"]*)"', txt):
        bloc_by_id[m.group(1)] = m.group(2)
    return existing_ids, bloc_by_id


def infer_bloc(iso3, bloc_by_id):
    rid = f"REG_{iso3}"
    if rid in bloc_by_id and bloc_by_id[rid]:
        return bloc_by_id[rid]
    return ""


def go_escape(s):
    return s.replace("\\", "\\\\").replace('"', '\\"')


def main():
    existing_ids, bloc_by_id = load_existing_regions()

    with open(SRC_COUNTRIES, "r", encoding="utf-8") as f:
        gj_c = json.load(f)

    countries = []
    country_isos = set()
    for feat in gj_c.get("features", []):
        props = feat.get("properties", {})
        geom = feat.get("geometry", {})
        iso = props.get("ISO_A3", "-99")
        if not iso or iso == "-99":
            iso = props.get("ADM0_A3", props.get("SOV_A3", ""))
        name = props.get("NAME", props.get("ADMIN", iso))
        gtype = geom.get("type", "")
        coords = geom.get("coordinates", [])
        polys = []
        if gtype == "Polygon" and coords:
            ring = round_ring(coords[0])
            if len(ring) >= 3:
                polys.append(ring)
        elif gtype == "MultiPolygon":
            for poly in coords:
                if poly:
                    ring = round_ring(poly[0])
                    if len(ring) >= 3:
                        polys.append(ring)
        if polys:
            countries.append({"iso": iso, "name": name, "polys": polys})
            country_isos.add(iso)

    with open(SRC_ADMIN1, "r", encoding="utf-8") as f:
        gj_a = json.load(f)

    used_ids = set(existing_ids)
    admin1_geo = []
    admin1_go = []
    by_country = defaultdict(list)

    # First pass: collect features, collapsing Greater London boroughs into one Greater London entry
    london_polys = []
    london_props = None
    raw_feats = []
    for feat in gj_a.get("features", []):
        props = feat.get("properties", {})
        iso3 = str(props.get("adm0_a3", "") or "").upper()
        if iso3 == "GBR" and str(props.get("region", "")) == "Greater London":
            polys = extract_polys(feat.get("geometry", {}), tol=0.03, min_area=0.0005)
            london_polys.extend(polys)
            if london_props is None:
                london_props = dict(props)
            continue
        raw_feats.append(feat)

    if london_polys and london_props is not None:
        london_props["name"] = "Greater London"
        london_props["iso_3166_2"] = "GB-LND"
        london_props["type_en"] = "Ceremonial County"
        raw_feats.append({
            "properties": london_props,
            "geometry": {
                "type": "MultiPolygon",
                "coordinates": [[p] for p in london_polys],
            },
        })

    for feat in raw_feats:
        props = feat.get("properties", {})
        geom = feat.get("geometry", {})
        iso3 = str(props.get("adm0_a3", "") or "").upper()
        if not iso3 or len(iso3) < 2:
            continue
        name = str(props.get("name") or props.get("name_en") or props.get("gn_name") or "").strip()
        if not name:
            continue
        type_en = str(props.get("type_en") or "Province").strip()
        iso_3166_2 = str(props.get("iso_3166_2") or "").strip().upper()
        country_name = str(props.get("admin") or iso3).strip()

        polys = extract_polys(geom, tol=0.06, min_area=0.002)
        if not polys:
            continue

        lon = props.get("longitude")
        lat = props.get("latitude")
        if lon is None or lat is None or (lon == 0 and lat == 0):
            lon, lat = poly_centroid(polys)
        else:
            lon = round(float(lon), 2)
            lat = round(float(lat), 2)

        rid = EXISTING_ISO3166_MAP.get(iso_3166_2, "")
        is_existing = False
        if rid and rid in existing_ids:
            is_existing = True
        else:
            if iso3 == "USA" and name in US_STATE_CODES:
                cand = f"REG_US_{US_STATE_CODES[name]}"
            elif iso_3166_2 and "-" in iso_3166_2:
                sub_code = sanitize_code(iso_3166_2.split("-", 1)[1])
                cand = f"REG_{iso3}_{sub_code}"
            else:
                cand = f"REG_{iso3}_{sanitize_code(name)[:10]}"
            if cand in existing_ids and iso3 == "USA":
                rid = cand
                is_existing = True
            else:
                rid = cand
                if rid in used_ids:
                    suffix = 2
                    while f"{cand}_{suffix}" in used_ids:
                        suffix += 1
                    rid = f"{cand}_{suffix}"
                used_ids.add(rid)

        parent_rid = f"REG_{iso3}"
        if parent_rid not in existing_ids and iso3 == "USA":
            parent_rid = "REG_USA"
        elif parent_rid not in existing_ids:
            parent_rid = ""

        # For UK Scotland nation check
        if iso3 == "GBR" and str(props.get("geonunit", "")) == "Scotland" and "REG_GBR_SCO" in existing_ids:
            parent_rid = "REG_GBR_SCO"

        admin1_geo.append({
            "id": rid,
            "name": name,
            "iso": iso3,
            "parent": parent_rid,
            "type": type_en,
            "lon": lon,
            "lat": lat,
            "polys": polys,
        })

        if not is_existing:
            item = {
                "id": rid,
                "name": f"{name} ({iso3})",
                "polity": country_name,
                "parentCountry": country_name,
                "parentRid": parent_rid,
                "bloc": infer_bloc(iso3, bloc_by_id),
                "iso3": iso3,
                "lon": lon,
                "lat": lat,
                "type": type_en,
            }
            admin1_go.append(item)
            by_country[iso3].append(item)

    # Assign deterministic intra-country neighbors (parent + up to 3 nearest siblings)
    for iso3, items in by_country.items():
        for i, it in enumerate(items):
            nbrs = []
            if it["parentRid"]:
                nbrs.append(it["parentRid"])
            # Nearest 3 siblings by squared lon/lat distance
            dists = []
            for j, other in enumerate(items):
                if i == j:
                    continue
                d2 = (it["lon"] - other["lon"]) ** 2 + (it["lat"] - other["lat"]) ** 2
                dists.append((d2, other["id"]))
            dists.sort(key=lambda x: x[0])
            for _, oid in dists[:3]:
                if oid not in nbrs:
                    nbrs.append(oid)
            if not nbrs:
                # Connect isolated territory/micro-state to nearest global Admin-1 region
                best_id = "REG_USA"
                best_d2 = 1e18
                for other in admin1_go:
                    if other["id"] == it["id"]:
                        continue
                    d2 = (it["lon"] - other["lon"]) ** 2 + (it["lat"] - other["lat"]) ** 2
                    if d2 < best_d2:
                        best_d2 = d2
                        best_id = other["id"]
                nbrs.append(best_id)
            it["neighbors"] = nbrs

    os.makedirs(os.path.dirname(DST_GEO), exist_ok=True)
    with open(DST_GEO, "w", encoding="utf-8") as f:
        json.dump({"countries": countries, "admin1": admin1_geo}, f, separators=(",", ":"))

    with open(DST_ADMIN1_GO, "w", encoding="utf-8") as f:
        f.write("package engine\n\n")
        f.write(f"// Code generated by godot/tools/build_admin1_world.py; {len(admin1_go)} subnational Admin-1 regions.\n")
        f.write("func defaultAdmin1Regions() []RegionState {\n")
        f.write("\treturn []RegionState{\n")
        for it in admin1_go:
            nbr_str = ", ".join(f'"{go_escape(n)}"' for n in it.get("neighbors", []))
            bloc_str = f'BlocAffinity: "{go_escape(it["bloc"])}", ' if it["bloc"] else ""
            f.write(
                f'\t\t{{ID: "{go_escape(it["id"])}", Name: "{go_escape(it["name"])}", '
                f'Polity: "{go_escape(it["polity"])}", ParentCountry: "{go_escape(it["parentCountry"])}", '
                f'Adhesion: 70, {bloc_str}PowerMW: 65, PowerCost: 0.72, LegalScore: 62, '
                f'FlopsYield: 1.5e15, Sentiment: 58, RivalPresence: 10, '
                f'Neighbors: []string{{{nbr_str}}}, Infra: []string{{}}}},\n'
            )
        f.write("\t}\n}\n")

    print(
        f"Generated {len(countries)} countries + {len(admin1_geo)} admin1 geo polygons -> {DST_GEO} ({os.path.getsize(DST_GEO)} bytes)"
    )
    print(f"Generated {len(admin1_go)} new Go RegionState entries -> {DST_ADMIN1_GO}")


if __name__ == "__main__":
    main()
