# Oracle session (2026-12-08): the full instructions

A separate AI session (Claude Code subagent, Claude Opus 5.5) was started with
only this prompt. It had not seen our conversation. It produced the independent Python oracle in `oracle/` and its notes `oracle/NOTES.md`.

The prompt is verbatim, except that local paths are shortened: `<repo>` is the
root of the challenge repository and `<scratchpad>` a temporary folder outside
it. The isolation rules in it were followed by instruction; no tool enforced
them.

---

You are writing an independent reference implementation ("oracle") of a coding-challenge brief. It will be diffed line by line against another team member's engine, so its value comes from being written from the brief alone.

STRICT ISOLATION RULES
- You may read ONLY these paths:
  - <repo>/coding-challenge-4/README.md (the brief; read all of it carefully, several times)
  - <repo>/coding-challenge-4/data/ (example data)
  - <repo>/coding-challenge-4/examples/worked-examples.json (22 worked examples with expected output)
  - <repo>/coding-challenge-4/load/data/ (another data folder)
- Do NOT read, list, grep or open anything else under <repo>/coding-challenge-4/jameslu/ except the folder you write into (below). Do not read git history. Do not look at other challenge folders.
- Write only inside <repo>/coding-challenge-4/jameslu/oracle/ (create it). Do not run git commands that change anything.

WHAT TO BUILD
- <repo>/coding-challenge-4/jameslu/oracle/quote.py: a plain, deliberately simple Python 3.9 implementation, standard library only (unicodedata for NFC, json, csv, heapq...). Usage: `python3 -I oracle/quote.py <data-folder> < orders.jsonl > quotes.jsonl`. It implements everything in sections 2.1–2.8 of the brief: lanes, name normalisation, chargeable weight, base fee, fuel surcharge, total, input checks in order, dispatch with per-hub per-day capacity in arrival order, TOO_HEAVY, the merger (mapping, old/new address formats, UNKNOWN_WARD, UNKNOWN_NEW_ADDRESS, hub after merger, slipping orders), the distance rule (depots, shortest route over roads both ways, NO_ROUTE, motorbike_max_km, extra days), duplicates by order_id. Read every value (fees, dates, capacities, roads, merger date, roads date) from the data folder; hardcode none. Never read the system clock.
- Integer arithmetic only, no floats anywhere in money or weights. Note that JSON numbers like 1500.0 count as whole numbers but 1.5 does not; parse JSON so that you can tell exactly (e.g. json.loads with parse_float=decimal.Decimal), and treat true/false as not numbers.
- Output: exactly one JSON line per non-blank input line, keys in this order: order_id, status, lane, chargeable_g, base, surcharge, total, distance_km, pickup_date, promised_date, duplicate, reason. Use json.dumps(obj, ensure_ascii=False) (default separators ", " and ": ").
- Prefer the most literal reading of the brief. Whenever the brief is ambiguous or silent and you had to choose, write it down.

CHECK YOURSELF
- Write <repo>/coding-challenge-4/jameslu/oracle/check_examples.py that runs each block of worked-examples.json from empty state (a fresh process per block) against data/ and compares every field. Make all 22 lines match. If one does not, re-read the brief rather than special-casing.
- Run `python3 -I oracle/quote.py <path-to>/load/data` on a few hand-made lines too.

REPORT
- Write <repo>/coding-challenge-4/jameslu/oracle/NOTES.md: how to run it, and a numbered list of every ambiguity you resolved and how (cite the brief's section), plus anything in the brief you found contradictory.
- In your final message: the files you wrote, the worked-example result (N/22), and the ambiguity list. Keep it concise.
