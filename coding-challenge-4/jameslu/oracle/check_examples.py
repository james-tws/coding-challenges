#!/usr/bin/env python3
"""Run every block of examples/worked-examples.json through oracle/quote.py.

Each block runs in a fresh process (empty hubs, no seen order_ids) against
../data/. Every field, its JSON type and the key order are compared.

Usage:  python3 -I oracle/check_examples.py [examples.json] [data-folder]
"""
import json
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.normpath(os.path.join(HERE, "..", ".."))
EXAMPLES = sys.argv[1] if len(sys.argv) > 1 else os.path.join(ROOT, "examples", "worked-examples.json")
DATA = sys.argv[2] if len(sys.argv) > 2 else os.path.join(ROOT, "data")
QUOTE = os.path.join(HERE, "quote.py")

KEYS = ["order_id", "status", "lane", "chargeable_g", "base", "surcharge",
        "total", "distance_km", "pickup_date", "promised_date", "duplicate",
        "reason"]


def same(a, b):
    return type(a) is type(b) and a == b


def main():
    with open(EXAMPLES, encoding="utf-8") as f:
        blocks = json.load(f)
    passed = failed = 0
    for block in blocks:
        stdin = "".join(json.dumps(o, ensure_ascii=False) + "\n" for o in block["orders"])
        proc = subprocess.run([sys.executable, "-I", QUOTE, DATA], input=stdin,
                              capture_output=True, text=True, encoding="utf-8")
        if proc.returncode != 0:
            print("ERROR in block %s:\n%s" % (block["name"], proc.stderr))
            failed += len(block["expected"])
            continue
        lines = [l for l in proc.stdout.splitlines()]
        if len(lines) != len(block["expected"]):
            print("FAIL %s: %d lines, expected %d" % (block["name"], len(lines), len(block["expected"])))
        for i, exp in enumerate(block["expected"]):
            got = json.loads(lines[i]) if i < len(lines) else {}
            bad = [k for k in KEYS if not same(got.get(k, "<missing>"), exp[k])]
            if list(got.keys()) != KEYS:
                bad.append("<key order>")
            if bad:
                failed += 1
                print("FAIL %s: %s" % (exp["order_id"], ", ".join(
                    "%s got %r want %r" % (k, got.get(k), exp.get(k)) for k in bad)))
            else:
                passed += 1
                print("ok   %s" % exp["order_id"])
    print("%d/%d lines match" % (passed, passed + failed))
    sys.exit(0 if failed == 0 else 1)


if __name__ == "__main__":
    main()
