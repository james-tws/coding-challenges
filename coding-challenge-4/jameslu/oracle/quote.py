#!/usr/bin/env python3
"""Independent reference implementation ("oracle") of Coding Challenge #4.

Written from the brief (README.md sections 2.1-2.8) only. Deliberately plain.

Usage:  python3 -I oracle/quote.py <data-folder> < orders.jsonl > quotes.jsonl

Standard library only. Integer arithmetic only. Never reads the clock.
See NOTES.md for every ambiguity resolved here.
"""
import csv
import datetime
import heapq
import json
import os
import re
import sys
import unicodedata
from decimal import Decimal

# ---------------------------------------------------------------------------
# 2.2 name normalisation
# ---------------------------------------------------------------------------

# The prefix list is part of the brief's rule (2.2 step 4), not a data value.
PREFIXES = ["Tỉnh", "Thành phố", "TP", "Quận", "Q", "Huyện", "H", "Thị xã",
            "TX", "Phường", "P", "Xã", "X", "Thị trấn", "TT"]
_PREFIXES_LOWER = sorted(
    (unicodedata.normalize("NFC", unicodedata.normalize("NFC", p).lower()) for p in PREFIXES),
    key=len, reverse=True)

_norm_cache = {}


def norm(name):
    """2.2: NFC, trim + collapse spaces, ignore case, drop one leading prefix."""
    if name in _norm_cache:
        return _norm_cache[name]
    s = unicodedata.normalize("NFC", name)
    s = " ".join(s.split())                      # trim, collapse every whitespace run
    s = unicodedata.normalize("NFC", s.lower())  # ignore case
    for p in _PREFIXES_LOWER:
        if s.startswith(p):
            rest = s[len(p):]
            # "a prefix counts only when a dot, a space, or both follow it"
            if rest.startswith(". ") or rest.startswith(" ."):
                s = rest[2:]
                break
            if rest.startswith(".") or rest.startswith(" "):
                s = rest[1:]
                break
    s = s.strip()
    _norm_cache[name] = s
    return s


# ---------------------------------------------------------------------------
# JSON helpers: tell whole numbers exactly
# ---------------------------------------------------------------------------

def whole(v):
    """Return the int value if v is a JSON whole number, else None.
    bool is not a number; 1500.0 is whole; 1.5 is not; strings and null are not."""
    if isinstance(v, bool):
        return None
    if isinstance(v, int):
        return v
    if isinstance(v, Decimal):
        if not v.is_finite():
            return None
        if v == v.to_integral_value():
            return int(v)
        return None
    return None


def parse_date(s):
    return datetime.date.fromisoformat(s)


# ---------------------------------------------------------------------------
# Data loading
# ---------------------------------------------------------------------------

def load_json(folder, name):
    with open(os.path.join(folder, name), encoding="utf-8") as f:
        return json.load(f, parse_float=Decimal)


def as_int(v, what):
    w = whole(v)
    if w is None:
        raise ValueError("data value %s is not a whole number: %r" % (what, v))
    return w


class Data:
    def __init__(self, folder):
        fees = load_json(folder, "fees.json")
        self.first_block_g = as_int(fees["first_block_g"], "first_block_g")
        self.extra_block_g = as_int(fees["extra_block_g"], "extra_block_g")
        self.lanes = {}
        for lane, d in fees["lanes"].items():
            self.lanes[lane] = {
                "first_block": as_int(d["first_block"], lane),
                "per_extra_block": as_int(d["per_extra_block"], lane),
                "vehicle": d["vehicle"],
                "transit_days": as_int(d["transit_days"], lane),
            }
        self.fuel = {}
        for veh, d in fees["fuel"].items():
            self.fuel[veh] = (d["type"], as_int(d["reference_price"], veh))
        self.step_pct = as_int(fees["surcharge_percent_per_step"], "step")
        self.cap_pct = as_int(fees["cap_percent"], "cap")

        # provinces and regions, keyed by normalised name
        self.province = {}  # norm -> canonical
        for p in load_json(folder, "provinces.json"):
            self.province[norm(p)] = p
        self.region = {}  # norm(province) -> norm(region)
        for p, r in load_json(folder, "regions.json").items():
            self.region[norm(p)] = norm(r)

        # fuel boards sorted by date
        boards = []
        for b in load_json(folder, "fuel-prices.json"):
            boards.append((parse_date(b["effective_from"]),
                           {k: as_int(v, k) for k, v in b.items()
                            if k in ("petrol", "diesel")}))
        boards.sort(key=lambda x: x[0])
        self.fuel_boards = boards

        # capacity boards: (date, {"motorbike": {norm hub: grams}, "truck": {...}})
        cboards = []
        for b in load_json(folder, "capacity.json"):
            cboards.append((parse_date(b["effective_from"]), {
                "motorbike": {norm(k): as_int(v, k) * 1000
                              for k, v in b["motorbike_kg_per_day"].items()},
                "truck": {norm(k): as_int(v, k) * 1000
                          for k, v in b["truck_kg_per_day"].items()},
            }))
        cboards.sort(key=lambda x: x[0])
        self.cap_boards = cboards

        # mapping
        self.old_rows = {}       # (p, d, w) norm -> (new_prov_norm, new_ward_norm)
        self.new_addr = {}       # (p, w) norm -> depot old province norm
        self.prov_after = {}     # old province norm -> new province norm
        merger = None
        with open(os.path.join(folder, "mapping.csv"), encoding="utf-8", newline="") as f:
            for row in csv.DictReader(f):
                op, od, ow = norm(row["old_province"]), norm(row["old_district"]), norm(row["old_ward"])
                np_, nw = norm(row["new_province"]), norm(row["new_ward"])
                self.old_rows[(op, od, ow)] = (np_, nw)
                self.new_addr[(np_, nw)] = op
                self.prov_after[op] = np_
                d = parse_date(row["effective_from"].strip())
                if merger is None or d < merger:
                    merger = d
        self.merger = merger

        # roads
        roads = load_json(folder, "roads.json")
        self.roads_from = parse_date(roads["effective_from"])
        self.motorbike_max_km = as_int(roads["motorbike_max_km"], "motorbike_max_km")
        self.extra_day_km = as_int(roads["extra_day_km"], "extra_day_km")
        self.graph = {}
        for r in roads["roads"]:
            a, b, km = norm(r["from"]), norm(r["to"]), as_int(r["km"], "km")
            self.graph.setdefault(a, []).append((b, km))
            self.graph.setdefault(b, []).append((a, km))
        self._dist_cache = {}

    # ----- one "latest board on or before the date" lookup ------------------
    @staticmethod
    def board_on(boards, day):
        found = None
        for d, b in boards:
            if d <= day:
                found = b
            else:
                break
        return found

    # ----- shortest route (Dijkstra), cached per pair -----------------------
    def distance(self, a, b):
        if a == b:
            return 0
        key = (a, b) if a <= b else (b, a)
        if key in self._dist_cache:
            return self._dist_cache[key]
        result = None
        if a in self.graph and b in self.graph:
            best = {a: 0}
            heap = [(0, a)]
            while heap:
                d, u = heapq.heappop(heap)
                if d > best.get(u, d):
                    continue
                if u == b:
                    result = d
                    break
                for v, km in self.graph[u]:
                    nd = d + km
                    if v not in best or nd < best[v]:
                        best[v] = nd
                        heapq.heappush(heap, (nd, v))
        self._dist_cache[key] = result
        return result


# ---------------------------------------------------------------------------
# Engine
# ---------------------------------------------------------------------------

KEYS = ["order_id", "status", "lane", "chargeable_g", "base", "surcharge",
        "total", "distance_km", "pickup_date", "promised_date", "duplicate",
        "reason"]


def rejected(order_id, reason):
    out = {k: None for k in KEYS}
    out["order_id"] = order_id
    out["status"] = "rejected"
    out["duplicate"] = False
    out["reason"] = reason
    return out


def text(v):
    """A district/ward value as a string, or None when absent/null/empty."""
    if not isinstance(v, str) or not v.strip():
        return None
    return v


class Engine:
    def __init__(self, data):
        self.data = data
        self.used = {}   # (vehicle, hub norm, date) -> grams used
        self.seen = {}   # order_id -> first output dict

    def handle(self, order):
        oid = order.get("order_id")
        if oid in self.seen:
            out = dict(self.seen[oid])
            out["duplicate"] = True
            return out
        out = self.quote(order)
        self.seen[oid] = out
        return out

    def quote(self, o):
        D = self.data
        oid = o["order_id"]
        day = parse_date(o["created_at"])
        frm, to = o["from"], o["to"]
        after_merger = day >= D.merger

        # ---- input checks, in order (2.2 step 5) --------------------------
        if day < D.fuel_boards[0][0]:
            return rejected(oid, "NO_PRICE_BOARD")
        for a in (frm, to):
            if norm(a["province"]) not in D.province:
                return rejected(oid, "UNKNOWN_PROVINCE")
        if not after_merger:
            for a in (frm, to):
                if text(a.get("district")) is None:
                    return rejected(oid, "MISSING_DISTRICT")
        weight = whole(o.get("weight_g"))
        if weight is None or weight <= 0:
            return rejected(oid, "BAD_WEIGHT")
        dims_keys = ("length_cm", "width_cm", "height_cm")
        dims_given = [o.get(k) for k in dims_keys if o.get(k) is not None]
        dims = None
        if dims_given:
            dims = [whole(o.get(k)) for k in dims_keys]
            if any(x is None or x <= 0 for x in dims):
                return rejected(oid, "BAD_DIMENSIONS")

        # ---- addresses: (province norm, district-or-ward key, depot) ------
        # before the merger: province + district, ward ignored
        # from the merger: converted to (new province, new ward)
        addrs = []
        if after_merger:
            for a in (frm, to):   # mapping checks: from first, then to
                p = norm(a["province"])
                dist = text(a.get("district"))
                ward = a.get("ward")
                wn = norm(ward) if isinstance(ward, str) else None
                if dist is not None:   # old format
                    row = D.old_rows.get((p, norm(dist), wn))
                    if row is None:
                        return rejected(oid, "UNKNOWN_WARD")
                    addrs.append((row[0], row[1], p))
                else:                  # new format
                    depot = D.new_addr.get((p, wn))
                    if depot is None:
                        return rejected(oid, "UNKNOWN_NEW_ADDRESS")
                    addrs.append((p, wn, depot))
        else:
            for a in (frm, to):
                p = norm(a["province"])
                addrs.append((p, norm(a["district"]), p))

        (fp, fsub, fdepot), (tp, tsub, tdepot) = addrs

        # ---- lane (AC-01) -------------------------------------------------
        if fp != tp:
            lane = "SAME_REGION" if D.region.get(fp) == D.region.get(tp) else "CROSS_REGION"
        elif fsub == tsub:
            lane = "LOCAL"
        else:
            lane = "SAME_PROVINCE"
        lane_cfg = D.lanes[lane]
        vehicle = lane_cfg["vehicle"]

        # ---- distance rule (AC-10) ----------------------------------------
        distance_km = None
        extra_days = 0
        if day >= D.roads_from:
            distance_km = D.distance(fdepot, tdepot)
            if distance_km is None:
                return rejected(oid, "NO_ROUTE")
            vehicle = "motorbike" if distance_km <= D.motorbike_max_km else "truck"
            extra_days = distance_km // D.extra_day_km

        # ---- chargeable weight and base fee (AC-02) -----------------------
        chargeable = weight
        if dims is not None:
            prod = dims[0] * dims[1] * dims[2]
            volume_g = -(-prod // 5)       # rounded up to a gram
            chargeable = max(weight, volume_g)
        base = lane_cfg["first_block"]
        if chargeable > D.first_block_g:
            over = chargeable - D.first_block_g
            blocks = -(-over // D.extra_block_g)
            base += blocks * lane_cfg["per_extra_block"]

        # ---- fuel surcharge and total (AC-03), board by order date --------
        fuel_type, ref = D.fuel[vehicle]
        price = D.board_on(D.fuel_boards, day)[fuel_type]
        steps = (price - ref) // 1000 if price > ref else 0
        pct = min(steps * D.step_pct, D.cap_pct)
        surcharge = base * pct // 100                 # rounded down
        total = (base + surcharge + 500) // 1000 * 1000  # nearest 1,000, half up

        # ---- dispatch (AC-05) ---------------------------------------------
        def hub_on(d):
            if vehicle == "truck":
                return D.region.get(fp)
            # motorbike: hub of the origin province on day d
            if d >= D.merger:
                return D.prov_after.get(fp, fp)
            return fp

        def capacity(d):
            board = D.board_on(D.cap_boards, d)
            if board is None:
                return 0
            return board[vehicle].get(hub_on(d), 0)

        if chargeable > capacity(day):
            return rejected(oid, "TOO_HEAVY")
        d = day
        while True:
            hub = hub_on(d)
            key = (vehicle, hub, d)
            if self.used.get(key, 0) + chargeable <= capacity(d):
                self.used[key] = self.used.get(key, 0) + chargeable
                break
            d += datetime.timedelta(days=1)
        pickup = d
        promised = pickup + datetime.timedelta(days=lane_cfg["transit_days"] + extra_days)

        return {
            "order_id": oid,
            "status": "quoted",
            "lane": lane,
            "chargeable_g": chargeable,
            "base": base,
            "surcharge": surcharge,
            "total": total,
            "distance_km": distance_km,
            "pickup_date": pickup.isoformat(),
            "promised_date": promised.isoformat(),
            "duplicate": False,
            "reason": None,
        }


def main():
    folder = sys.argv[1] if len(sys.argv) > 1 else "data"
    engine = Engine(Data(folder))
    out = sys.stdout
    for line in sys.stdin:
        if not line.strip():
            continue
        order = json.loads(line, parse_float=Decimal)
        res = engine.handle(order)
        out.write(json.dumps({k: res[k] for k in KEYS}, ensure_ascii=False) + "\n")
    out.flush()


if __name__ == "__main__":
    main()
