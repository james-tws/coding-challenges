#!/usr/bin/env python3
"""Writes testdata/judge-j1/scenarios.json and testdata/judge-j2/scenarios.json.

The blocks in j1_blocks.py and j2_blocks.py, and the data folders judge-j1/data
and judge-j2/data, were built by the pre-deadline judge-review session
(docs/prompts/judge.md), which worked out every expected value by hand from the
brief. They are kept as that session wrote them; only the data paths were made
relative. This script changes the format only, to the one of
examples/worked-examples.json. Nothing here runs the engine.

An order is either a dict or a raw JSON line (kept as is, so number tokens such
as 1e30 or 10.0e2 reach the engine unchanged). An expected value is a tuple
(lane, chargeable_g, base, surcharge, total, distance_km, pickup, promised), a
reason, or {"e": one of those, "dup": True} for a repeated order_id.

    python3 -I testdata/judge/build.py
"""
import json
import os

HERE = os.path.dirname(os.path.abspath(__file__))
TESTDATA = os.path.dirname(HERE)


def blocks(name):
    env = {"__file__": os.path.join(HERE, name)}
    with open(os.path.join(HERE, name), encoding="utf-8") as f:
        exec(f.read(), env)
    return env["BLOCKS"]


def expected(order_id, e):
    dup = False
    if isinstance(e, dict):
        e, dup = e["e"], e["dup"]
    if isinstance(e, str):
        line = {"order_id": order_id, "status": "rejected", "lane": None, "chargeable_g": None,
                "base": None, "surcharge": None, "total": None, "distance_km": None,
                "pickup_date": None, "promised_date": None, "duplicate": dup, "reason": e}
    else:
        lane, chargeable, base, surcharge, total, km, pickup, promised = e
        line = {"order_id": order_id, "status": "quoted", "lane": lane, "chargeable_g": chargeable,
                "base": base, "surcharge": surcharge, "total": total, "distance_km": km,
                "pickup_date": pickup, "promised_date": promised, "duplicate": dup, "reason": None}
    return json.dumps(line, ensure_ascii=False)


def write(src, out):
    parts = []
    for name, _data, rows in blocks(src):
        orders, lines = [], []
        for order, e in rows:
            if isinstance(order, str):
                raw, order_id = order, json.loads(order)["order_id"]
            else:
                raw, order_id = json.dumps(order, ensure_ascii=False), order["order_id"]
            orders.append("      " + raw)
            lines.append("      " + expected(order_id, e))
        parts.append('  {\n    "name": %s,\n    "orders": [\n%s\n    ],\n    "expected": [\n%s\n    ]\n  }'
                     % (json.dumps(name), ",\n".join(orders), ",\n".join(lines)))
    path = os.path.join(TESTDATA, out, "scenarios.json")
    with open(path, "w", encoding="utf-8") as f:
        f.write("[\n" + ",\n".join(parts) + "\n]\n")
    print(path, sum(len(r) for _, _, r in blocks(src)), "lines")


write("j1_blocks.py", "judge-j1")
write("j2_blocks.py", "judge-j2")
