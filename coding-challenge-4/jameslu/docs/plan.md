# Implementation plan: Merger Day quote engine

Written 2026-12-01 after reading the brief, the example data, the worked examples,
the 1M load file and the judge's review of our Challenge 3. Decisions are in
`requirements.md` §14; every rule below refers to a row of `requirements.md`.

- **Timebox:** 6–8 hours of build (brief), plus presentation preparation.
- **Deadline:** _to be confirmed by James_. Every scored commit must be in before it.
- **Status of this plan:** approved by James on 2026-12-01.

---

## 1. What Challenge 3 taught us

| # | What went wrong in Challenge 3 | Cost | Rule for Challenge 4 |
|---|---|---|---|
| L1 | A saga across "modules as services" created interleavings; compensation did not know which attempt owned a claim, so a duplicate attempt freed a BUSY driver | ~16 of the 22 lost points (critical AC-09 rule) | Simplest design that makes the invariant obvious: one sequential pass, all state in one engine value |
| L2 | Tests repeated one two-operation race 1,000×; the judge composed schedules we never tried | Concurrency tests 1/3, edge cases 2/3 | The Challenge 4 equivalent of "the judge's own interleavings" is **the judge's own data folder and scenarios**. Test every rule on data sets with other values and other date orders, and diff against an independent implementation |
| L3 | The offer deadline was enforced only by a timer callback, not in the accept decision | AC-05 −1 | Each temporal rule is decided in the function that uses it, from a date read from data. No indirect or implied dates |
| L4 | No metrics; no demo transcript | −1, −1 | Submit a transcript: worked examples, required tests, 1M benchmark (time, peak memory) |
| L5 | A fix landed after the Deadline and earned nothing | −1 | A fresh-session judge review one day before the Deadline; fix and push before it |
| L6 | 0 presentation / Q&A points while others earned up to 22 | Largest gap in the total | The presentation is 30 % here. Rehearse the demo, the Q&A and the 10-minute live rule change |
| L7 | The assistant predicted 83–95; the judge gave 78 | Wrong expectations | No predicted scores. Report only what was run and what was not |

What Challenge 3 did well and we keep: test-first commit pairs (TDD bonus), explicit
interpretations, a concrete scale section, ADR-style "why" in the README.

## 2. Architecture

```
stdin ─► read line ─► seen? ──yes──► first output, duplicate=true ─────────────────► stdout
                        │ no
                        ▼
                  parse order (exact whole numbers)
                        ▼
                  rules := RuleSetFor(order.date)        merged, distanceOn, fuel board
                        ▼
                  input checks      NO_PRICE_BOARD → UNKNOWN_PROVINCE → MISSING_DISTRICT → BAD_WEIGHT → BAD_DIMENSIONS
                        ▼
                  resolve addresses  (merged) old/new format → mapping → UNKNOWN_WARD / UNKNOWN_NEW_ADDRESS
                        ▼
                  route              (distanceOn) depots → ShortestRoute (cached) → NO_ROUTE
                        ▼
                  price (pure)       Lane → Vehicle → Chargeable → Base → Surcharge → Total
                        ▼
                  dispatch (state)   TOO_HEAVY → PickupDay (hub + board per day) → book → PromisedDate
                        ▼
                  format + remember first output by order_id ─────────────────────────► stdout
```

- **One engine value** owns the hub ledger `map[hub]map[day]grams` and the
  `seen map[order_id]Quote`. Nothing else holds state.
- **Rule set from the order date.** `merged = date >= mapping.effective_from`,
  `distanceOn = date >= roads.effective_from`, computed independently, so a data
  folder that puts roads before the merger still works (I-14).
- **One function each** for: `Normalize(name)`, `LatestOnOrBefore(boards, date)`
  (fuel and capacity), `ShortestRoute(a, b)`, and each pricing step.
- **Data loaded once** into indexes keyed by normalised names; checked at load (I-18).
- **Live rule change** touches one place: a new fee is one pricing step, a new
  reason is one check in the ordered check list, a new vehicle is data plus the
  vehicle-choice function.

### Go layout

```
jameslu/
  run.sh                 builds bin/quote if stale, then runs it (I-19)
  examples.sh            runs any scenario file (default: ../examples/worked-examples.json) and diffs
  go.mod, vendor/        golang.org/x/text only
  data/                  copy of ../data (I-19)
  cmd/quote/             stdin → stdout
  cmd/scenario/          scenario runner: each block from a fresh engine, field-by-field diff
  internal/names/        Normalize
  internal/dataset/      load + validate data folder, LatestOnOrBefore, mapping indexes
  internal/order/        line → Order; exact whole-number parsing via json.Number
  internal/route/        ShortestRoute (Dijkstra) + per-pair cache
  internal/pricing/      Lane, Vehicle, Chargeable, Base, Surcharge, Total (pure)
  internal/engine/       RuleSet, checks, address resolution, dispatch ledger, dedupe
  internal/quote/        output struct with fixed key order
  testdata/ds-*/         our own data sets (§11 of requirements)
  docs/                  requirements, plan, ai-log
```

---

## 3. Step-by-step plan

Each step is a **test commit** (`test(...)`, red) followed by a **code commit**
(`feat(...)`, green). Test values are worked out by hand from the brief. After each
step: `go test ./...` and `./examples.sh`, result reported as run.

### Phase 0: Foundation (≈ 0.5 h)

| Step | Work | Rows | Done when |
|---|---|---|---|
| 0.1 | James approves I-01 … I-22 and this plan; confirm the Deadline | §13, §14 | Decisions recorded in `requirements.md` |
| 0.2 | `go mod init`, vendor `x/text`, copy `data/`, `run.sh`, `.gitignore` for `bin/` | IO-02, DEL-01 | `./run.sh < /dev/null` prints nothing, exits 0 |
| 0.3 | Scenario runner + `examples.sh`; 22 worked examples committed as the first red test | DEL-03, I-22 | Runner prints `0/19 blocks pass` with a readable field diff |

### Phase 1: Primitives (≈ 1.5 h)

| Step | Work | Rows | Key test cases |
|---|---|---|---|
| 1.1 | `names.Normalize` | N-01…N-06, I-04, I-05 | `Quận 1`=`Q.1`=`Q. 1`=`q 1`; `Q1`≠`1`; `Hà Nội`, `Huế` keep their H; `TP. Quận 1` drops only `TP`; NFD input; `HCM`≠`Hồ Chí Minh`; every prefix with `.`, ` `, `. ` |
| 1.2 | `LatestOnOrBefore` generic over fuel and capacity boards | T-01, I-16 | before first board → none; on a board date → that board; unsorted input; duplicate date → load error |
| 1.3 | Data loader + validation; indexes for provinces, regions, mapping (old key, new key, old province → new province, new ward → depot) | T-02, T-04, I-06, I-07, I-11, I-18 | loads `../data` and `../load/data`; differing merger dates → error; fractional-gram capacity → error |
| 1.4 | Order parsing with exact whole numbers | V-05, V-06, I-02, I-03, I-17 | `1500`, `1500.0`, `1.5e3` OK; missing, `null`, `"1500"`, `true`, `1.5`, `0`, `-1`, `-0` → BAD_WEIGHT; 1 or 2 dimensions → BAD_DIMENSIONS; all `null` → none; 20-digit weight does not overflow |
| 1.5 | Output formatter | IO-03…IO-08 | exact key order; integers not floats; rejected line has the eight nulls; `order_id` with quotes, `<`, Unicode echoed exactly |

### Phase 2: Pricing, pure functions (≈ 1 h)

| Step | Work | Rows | Key test cases |
|---|---|---|---|
| 2.1 | `Lane` (district rule and ward rule as inputs, not dates) | P-01, P-02, M-05 | four lanes; same district other ward pre-merger → LOCAL |
| 2.2 | `Chargeable` | P-04, P-05 | 30×20×20 → 2,400; 10×10×11 → 220; 1×1×1 → 1; volume < weight |
| 2.3 | `Base` | P-06 | exactly `first_block_g`; +1 g; 2,200 g → 3 blocks; other block sizes from DS-B |
| 2.4 | `Surcharge` | P-07…P-10 | ref, ref+999, ref+1,000, cap reached; truncation (450, 1,020) |
| 2.5 | `Total` | P-11, P-12 | 36,050 → 36,000; x500 → up; x499 → down |

### Phase 3: Temporal rules and addresses (≈ 1.5 h)

| Step | Work | Rows | Key test cases |
|---|---|---|---|
| 3.1 | `RuleSetFor(date)` + ordered input checks, both addresses per check | V-01…V-04, V-07, M-06, T-02, T-03 | multi-failure orders report the earliest; `to` early failure beats `from` late failure; day before / on / after each data date |
| 3.2 | Address resolution after the merger: old/new format, mapping checks `from` then `to` | M-01…M-05, M-07, I-01, I-08 | mixed formats in one order; retired province in new format; ward missing on old format |
| 3.3 | `ShortestRoute` + cache | X-02, X-03, X-07, I-13 | **route that is not the direct road (required)**; road listed B→A only; disconnected component; same absent depot → 0 |
| 3.4 | Depot, vehicle by distance, extra days | X-01, X-04…X-06, I-14, I-20 | exactly `motorbike_max_km` → motorbike; 499/500/1,630 km; order dated before roads picked up after → lane vehicle, null distance |

### Phase 4: Dispatch and service (≈ 1 h)

| Step | Work | Rows | Key test cases |
|---|---|---|---|
| 4.1 | Hub for (order, day); TOO_HEAVY on the order date | D-01, D-07, D-08, M-08, M-10, I-09, I-10, I-12 | weight = capacity → quoted; bulky light parcel uses chargeable |
| 4.2 | Pickup-day search, hub and board per candidate day | D-02…D-05, D-09, M-09, I-21 | **hub that fills up (required)**; exact fill; rejected order takes no room; slip across a board change; slip across the merger (0016/0017) |
| 4.3 | Promised date | D-06 | transit 0; month and year boundaries |
| 4.4 | Dedupe | S-01, S-02, I-15 | **duplicate (required)**: of a quoted and of a rejected order, with a different weight, takes no room |
| 4.5 | Backward compatibility tests | BC-01, BC-02 | **BC-01 (required)**: pre-merger orders priced with the real mapping and with an empty one are identical except dispatch; **BC-02 (required)**: old vs new address in two runs from the same state, all fields but `order_id` equal |

Exit of Phase 4: all 22 worked examples pass.

### Phase 5: Defend against the judges' data (≈ 1.5 h)

This replaces Challenge 3's "1,000 repetitions": we control the inputs the judge
will vary.

| Step | Work | Done when |
|---|---|---|
| 5.1 | Data sets DS-A … DS-E (`requirements.md` §11), each with a hand-computed scenario file run by `examples.sh` | all pass; DS-A has roads **before** the merger |
| 5.2 | Boundary table: for each data date (each fuel board, each capacity board, merger, roads) test day −1, the day, day +1, and a pickup that crosses it | every cell has a test |
| 5.3 | Invariant checker over any run: per (hub, day) booked ≤ capacity; pickup ≥ order date; duplicates equal their first line; total is a multiple of 1,000 | runs on the 1M output and on random runs |
| 5.4 | Independent oracle: a **fresh AI session** writes a plain Python implementation from the brief alone (no access to our code); a random order generator (prefix variants, bad numbers, duplicates, dates around every boundary, both formats); diff line by line on all data sets | 0 unexplained differences; each difference resolved against the brief and logged in `ai-log.md` |
| 5.5 | Grep check: no number or name from `data/` in `internal/`; no `time.Now` in the engine | T-03, T-04 script passes |

### Phase 6: Scale (≈ 0.5 h)

| Step | Work | Done when |
|---|---|---|
| 6.1 | `bench.sh`: unzip, `/usr/bin/time -l ./run.sh ../load/data < orders-1m.jsonl`, line count, invariant check | wall time and peak RSS recorded (target well below 60 s) |
| 6.2 | Only if needed: profile (`pprof`), buffered I/O, fewer allocations; parallel pipeline only as a last resort, with James's approval | target met |

### Phase 7: Documentation (≈ 1 h)

| Step | Work | Rows |
|---|---|---|
| 7.1 | README (season template): how to run and test, engine diagram, **merger date handling and why**, interpretations summary, trade-offs | DEL-04, DEL-06 |
| 7.2 | **Scale question** (20M orders, several machines): parallel = parse, validate, address, route, price (stateless, data replicated); ordered = booking per hub (partition the ledger by hub; order of arrival kept per partition via a log with an offset); state = ledger per hub-partition + dedupe store keyed by `order_id` (partitioned by id hash, checked before booking); a pre-merger order that slips changes hub, so routing to a partition is by (hub, day), with the cross-partition case explained | DEL-04 |
| 7.3 | **Working with AI**: what we gave it (`CLAUDE.md`, requirements, this plan), what it did vs what James did, how it was checked, one real mistake and how it was found (from `ai-log.md`) | DEL-05 |
| 7.4 | `docs/demo-transcript.md`: output of tests, worked examples, data sets, oracle diff, benchmark | L4 |

### Phase 8: Judge review before the Deadline (≈ 0.5 h, Deadline −1 day)

| Step | Work |
|---|---|
| 8.1 | Fresh AI session, brief + rubric only, tries to break the engine with its own data and orders |
| 8.2 | Fix findings test-first; rerun everything; push the final commit before the Deadline |

### Phase 9: Presentation (after the Deadline, 30 % of the score)

| Step | Work |
|---|---|
| 9.1 | Slides for 10–15 min: problem (1), demo (5), design and trade-offs (3), lessons and AI (2) |
| 9.2 | Demo script: worked examples, order-0016/0017 slip across the merger, BC-02 old vs new address, order-0020 shortest route, 1M benchmark live |
| 9.3 | **Live rule change rehearsal**, 10-minute timer each, on a throwaway branch, scenario file written first. Candidates: no pickup on Sundays; new reason `TOO_LARGE` for a long side; third vehicle (van) by distance; remote-area fee per province; volume divisor from data; total rounded to 500; surcharge on base + a new fee; hub closed on holidays from a data file |
| 9.4 | Q&A list: why sequential; why flags not epochs; why hub per candidate day; what breaks at 20M; how AI was checked; the mistake it made |
| 9.5 | Optional: Community Assist reviews on other teams' PRs |

### Optional, only after Phase 8 is green

- Creative bonus: our own `roads.json` for all 63 provinces, with sources in the README.

---

## 4. Risks

| Risk | Mitigation |
|---|---|
| Judge data differs in values and date order | Phase 5: our own data sets, boundary table, independent oracle |
| A misread rule passes all 22 examples | Every rule has a row and a hand-computed test; interpretations approved by James |
| Live change touches many files | Pipeline of small steps; rehearsal in 9.3 |
| Time overrun | Phases 0–4 and 7.1–7.3 are the minimum submission; Phase 5 is the next priority; the optional item is cut first |
