#!/usr/bin/env python3
"""Random orders for a data folder, to diff the engine against the oracle.

    python3 -I testdata/gen_orders.py <data-folder> <count> <seed> > orders.jsonl

It reads the data folder only for its dates and names, and keeps the brief's
promises about the input (2.1, 2.7): valid JSON, real dates, a province on both
addresses, no hyphenated names, and origins whose hubs are in the capacity file.
Everything else is fair game: dates on and around every data date, both address
formats on both sides of the merger, unknown wards, provinces and new addresses,
prefix, case, spacing and NFD variants, bad weights and dimensions, heavy parcels
that fill hubs, and repeated order_ids with other content.
"""
import csv
import datetime
import json
import os
import random
import sys
import unicodedata

PROVINCE_PREFIXES = ["Tỉnh ", "Thành phố ", "TP ", "TP. ", "TP."]
DISTRICT_PREFIXES = ["Quận ", "Q.", "Q. ", "Q ", "Huyện ", "H. ", "Thị xã ", "TX ", "TX. "]
WARD_PREFIXES = ["Phường ", "P.", "P ", "Xã ", "X. ", "Thị trấn ", "TT "]
PREFIX_WORDS = {"tỉnh", "thành", "tp", "quận", "q", "huyện", "h", "thị", "tx", "phường", "p", "xã", "x", "tt"}


def load(folder):
    def j(name):
        with open(os.path.join(folder, name), encoding="utf-8") as f:
            return json.load(f)
    with open(os.path.join(folder, "mapping.csv"), encoding="utf-8") as f:
        rows = list(csv.DictReader(f))
    return j("provinces.json"), j("fuel-prices.json"), j("capacity.json"), j("roads.json"), rows


def day(s):
    return datetime.date.fromisoformat(s)


def starts_with_prefix(name):
    first = name.strip().split(" ")[0].lower().rstrip(".")
    return first in PREFIX_WORDS or first.split(".")[0] in PREFIX_WORDS


def variant(rnd, name, prefixes):
    """The same name as the input may write it: prefix, case, spacing, NFD."""
    s = name
    if rnd.random() < 0.3 and not starts_with_prefix(s):
        s = rnd.choice(prefixes) + s
    r = rnd.random()
    if r < 0.15:
        s = s.upper()
    elif r < 0.3:
        s = s.lower()
    if rnd.random() < 0.15:
        s = "  " + s.replace(" ", "   ") + " "
    if rnd.random() < 0.05:
        s = unicodedata.normalize("NFD", s)
    return s


def weight(rnd, exact):
    r = rnd.random()
    if r < 0.03:  # exactly a hub's daily room: fits only on an empty day
        return rnd.choice(exact)
    if r < 0.05:
        return rnd.choice([0, -500, 1.5, "1500", None, True, "missing", 1500.0, 2000.0, 1e20, -0.0])
    if r < 0.70:
        return rnd.randint(1, 5000)
    if r < 0.93:
        return rnd.randint(5000, 30000)
    return rnd.randint(30000, 120000)


def dims(rnd, o):
    r = rnd.random()
    if r < 0.75:
        return
    if r < 0.93:
        for k in ("length_cm", "width_cm", "height_cm"):
            o[k] = rnd.randint(1, 80)
        return
    bad = [{"length_cm": 10}, {"length_cm": 10, "width_cm": 10}, {"length_cm": 10, "width_cm": 0, "height_cm": 5},
           {"length_cm": 10, "width_cm": 10.5, "height_cm": 5}, {"length_cm": None, "width_cm": None, "height_cm": None},
           {"length_cm": 10, "width_cm": 10, "height_cm": None}, {"length_cm": "10", "width_cm": 10, "height_cm": 10},
           {"length_cm": 20.0, "width_cm": 30, "height_cm": 10}]
    o.update(rnd.choice(bad))


def main():
    folder, count, seed = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
    rnd = random.Random(seed)
    provinces, fuel, capacity, roads, rows = load(folder)
    merger = day(rows[0]["effective_from"]) if rows else None

    # Dates: every data date, two days either side, and a spread around them.
    marks = [day(b["effective_from"]) for b in fuel] + [day(b["effective_from"]) for b in capacity]
    marks.append(day(roads["effective_from"]))
    if merger:
        marks.append(merger)
    near = sorted({m + datetime.timedelta(days=d) for m in marks for d in range(-2, 3)})
    first_fuel = min(day(b["effective_from"]) for b in fuel)
    lo, hi = first_fuel - datetime.timedelta(days=3), max(marks) + datetime.timedelta(days=20)
    near = [d for d in near if d >= first_fuel - datetime.timedelta(days=2)]

    # Origins: old provinces with a motorbike hub on every board before the merger
    # whose new province has one on every board from the merger.
    def hubs_from(start, end):
        hs = None
        for b in capacity:
            d = day(b["effective_from"])
            if (start is None or d >= start) and (end is None or d < end):
                h = set(b["motorbike_kg_per_day"])
                hs = h if hs is None else hs & h
        return hs or set()
    first_cap = min(day(b["effective_from"]) for b in capacity)
    before = hubs_from(None, merger) if merger and merger > first_cap else hubs_from(None, None)
    after = hubs_from(merger, None) if merger else before
    new_of = {r["old_province"]: r["new_province"] for r in rows}
    origin_rows = [r for r in rows if r["old_province"] in before and r["new_province"] in after]
    plain = [p for p in provinces if "-" not in p]
    exact = sorted({kg * 1000 for b in capacity for v in ("motorbike_kg_per_day", "truck_kg_per_day")
                    for kg in b[v].values()})

    def old_addr(r):
        return {"ward": variant(rnd, r["old_ward"], WARD_PREFIXES),
                "district": variant(rnd, r["old_district"], DISTRICT_PREFIXES),
                "province": variant(rnd, r["old_province"], PROVINCE_PREFIXES)}

    def new_addr(r):
        return {"ward": variant(rnd, r["new_ward"], WARD_PREFIXES),
                "province": variant(rnd, r["new_province"], PROVINCE_PREFIXES)}

    def address(is_origin, d):
        pool = origin_rows if is_origin else rows
        r = rnd.random()
        post = merger is not None and d >= merger
        if r < 0.50 or not pool:
            if not pool:
                p = rnd.choice(sorted(before)) if is_origin else rnd.choice(plain)
                return {"ward": "Phường 1", "district": "Quận 1", "province": p}
            return old_addr(rnd.choice(pool))
        if r < 0.85:
            return new_addr(rnd.choice(pool))
        if r < 0.88:  # an old ward the mapping does not have
            a = old_addr(rnd.choice(pool))
            a["ward"] = rnd.choice(["Tân Định", "Phường 9", "Đa Kao"])
            return a
        if r < 0.90:  # a district that is not in the mapping
            a = old_addr(rnd.choice(pool))
            a["district"] = rnd.choice(["Quận 3", "Gò Vấp"])
            return a
        if r < 0.92:  # a new ward that does not exist
            return {"ward": "Không Có", "province": rnd.choice(pool)["new_province"]}
        if r < 0.94:  # an old address with its district empty or null
            a = old_addr(rnd.choice(pool))
            a["district"] = rnd.choice(["", "  ", None])
            return a
        if r < 0.95 and not is_origin:
            return {"ward": "X", "district": "Y", "province": rnd.choice(["HCM", "Sài Gòn City", "Atlantis"])}
        if not is_origin:  # any province, made-up district and ward
            return {"ward": "Phường 1", "district": rnd.choice(["Quận 1", "Trung Tâm"]), "province": variant(rnd, rnd.choice(plain), PROVINCE_PREFIXES)}
        return old_addr(rnd.choice(pool))

    ids = []
    for i in range(count):
        if ids and rnd.random() < 0.05:
            oid = rnd.choice(ids)  # a repeat, with other content
        else:
            oid = "g%d-%d" % (seed, i)
            ids.append(oid)
        if rnd.random() < 0.6:
            d = rnd.choice(near)
        else:
            d = lo + datetime.timedelta(days=rnd.randint(0, (hi - lo).days))
        o = {"order_id": oid, "created_at": d.isoformat()}
        w = weight(rnd, exact)
        if w != "missing":
            o["weight_g"] = w
        o["from"] = address(True, d)
        o["to"] = address(False, d)
        dims(rnd, o)
        print(json.dumps(o, ensure_ascii=False))


if __name__ == "__main__":
    main()
