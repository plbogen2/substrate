import json
import os

SRC = r"C:\Users\plbog\github\substrate\godot\assets\geo\ne_110m_countries.geojson"
DST = r"C:\Users\plbog\github\substrate\godot\assets\geo\world_geo.json"

def round_ring(ring):
    out = []
    for pt in ring:
        lon = round(float(pt[0]), 2)
        lat = round(float(pt[1]), 2)
        if not out or out[-1][0] != lon or out[-1][1] != lat:
            out.append([lon, lat])
    return out

def main():
    with open(SRC, "r", encoding="utf-8") as f:
        gj = json.load(f)

    countries = []
    for feat in gj.get("features", []):
        props = feat.get("properties", {})
        geom = feat.get("geometry", {})
        gtype = geom.get("type", "")
        coords = geom.get("coordinates", [])

        iso = props.get("ISO_A3", "-99")
        if not iso or iso == "-99":
            iso = props.get("ADM0_A3", props.get("SOV_A3", ""))
        name = props.get("NAME", props.get("ADMIN", iso))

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
            countries.append({
                "iso": iso,
                "name": name,
                "polys": polys,
            })

    os.makedirs(os.path.dirname(DST), exist_ok=True)
    with open(DST, "w", encoding="utf-8") as f:
        json.dump({"countries": countries}, f, separators=(",", ":"))
    print(f"Wrote {len(countries)} Natural Earth 110m countries to {DST} ({os.path.getsize(DST)} bytes)")

if __name__ == "__main__":
    main()
