# Requirement matrix: Merger Day quote engine

Every sentence of the brief that states a rule has one row here, with the
worked examples that show it and the test that proves it. A rule is done only
when its test exists and passes. If the brief and this file ever disagree, the
brief wins and this file is fixed first.

- **Source:** `coding-challenge-4/README.md` (section numbers below refer to it).
- **Status:** `planned` → `red` (failing test committed) → `green`.
- **WE:** worked examples in `examples/worked-examples.json` that exercise the rule.
- **Interpretations** (`I-xx`) record how we read an ambiguous sentence, and why.
  Each one also has a test.

Passing the 22 worked examples is necessary, not sufficient: the judges run their
own data folder and their own scenarios. Section 11 lists the data sets we build to
catch what the examples cannot.

---

## 1. Input and output (2.7)

| ID | Rule | Edge cases to test | WE | Test | Status |
|---|---|---|---|---|---|
| IO-01 | `run.sh` reads one JSON order per line on stdin, writes one quote per line on stdout, in input order | empty input → empty output; last line without newline; CRLF line ends (I-17) | `cmd/quote/main_test.go`, `./examples.sh` | green |
| IO-02 | Data folder is `./data`, or the first argument | relative path resolved against the caller's working directory, not the script's | `./examples.sh` (data argument); manual check from another directory | green |
| IO-03 | Quoted line: `status:"quoted"`, the eight quote values filled, `reason:null` | `internal/quote/quote_test.go`, `./examples.sh` | green |
| IO-04 | Rejected line keeps `order_id` and `duplicate`; `status:"rejected"`, a `reason`, the eight quote values `null` | `internal/quote/quote_test.go`, `./examples.sh` | green |
| IO-05 | `distance_km` is `null` before the distance rule | `internal/quote/quote_test.go`, `./examples.sh` | green |
| IO-06 | Numbers are JSON integers (`36000`, never `36000.0`) | `internal/quote/quote_test.go`, `./examples.sh` | green |
| IO-07 | Output keys in the brief's order: `order_id, status, lane, chargeable_g, base, surcharge, total, distance_km, pickup_date, promised_date, duplicate, reason` | `internal/quote/quote_test.go`, `./examples.sh` | green |
| IO-08 | `order_id` is echoed exactly as given | ids with spaces, Unicode, `<`/`&`, quotes | `internal/quote/quote_test.go`, `./examples.sh` | green |

## 2. Name normalisation (2.2.1)

One function normalises every name: province, district and ward, from the data
and from the input. Comparisons always use the normalised form.

| ID | Rule | Edge cases to test | WE | Test | Status |
|---|---|---|---|---|---|
| N-01 | Unicode NFC first | an NFD input name equals its NFC data name (defensive: the brief promises NFC) | `internal/names/names_test.go` | green |
| N-02 | Trim, collapse every run of whitespace to one space | leading/trailing tabs, double spaces inside | `internal/names/names_test.go` | green |
| N-03 | Ignore case, including Vietnamese letters | `ĐỒNG NAI` = `Đồng Nai`, `hồ chí minh` | `internal/names/names_test.go` | green |
| N-04 | Drop **one** leading prefix from the list: Tỉnh, Thành phố, TP, Quận, Q, Huyện, H, Thị xã, TX, Phường, P, Xã, X, Thị trấn, TT | `TP. Quận 1` drops only `TP` | `internal/names/names_test.go` | green |
| N-05 | A prefix counts only when a dot, a space, or both follow it | `Quận 1` = `Q.1` = `Q. 1` = `q 1`; `Q1` is **not** `1`; `Hà Nội` keeps its `H`; `Huế` keeps its `H` | `internal/names/names_test.go` | green |
| N-06 | No abbreviation expansion | `HCM` is not `Hồ Chí Minh` → UNKNOWN_PROVINCE | `internal/names/names_test.go` | green |

## 3. Pricing (2.2)

Each step is its own function, in this order: lane → chargeable weight → base fee
→ surcharge → total.

| ID | Rule | Edge cases to test | WE | Test | Status |
|---|---|---|---|---|---|
| P-01 | Lane: different province → `CROSS_REGION` if regions differ, else `SAME_REGION` | `internal/pricing/pricing_test.go` | green (`Lane`; the rule set picks district or ward in 3.1) |
| P-02 | Lane: same province, different district (before merger) → `SAME_PROVINCE`, same district → `LOCAL` | ward is ignored before the merger | `internal/pricing/pricing_test.go` | green (`Lane`; the rule set picks district or ward in 3.1) |
| P-03 | Vehicle of a lane comes from `fees.json` (`lanes.<LANE>.vehicle`), until the distance rule | `internal/engine/price_test.go` | green |
| P-04 | `volume_g = L × W × H / 5`, rounded **up** to a gram | `10×10×11 / 5 = 220` exactly; `1×1×1 / 5 = 1` | `internal/pricing/pricing_test.go` | green |
| P-05 | `chargeable = max(weight_g, volume_g)`; no dimensions → `weight_g` | volume smaller than weight | `internal/pricing/pricing_test.go` | green |
| P-06 | Base = `first_block` for the first `first_block_g`, plus `per_extra_block` per **started** `extra_block_g` | exactly `first_block_g` → no extra block; `first_block_g + 1` → one block; exact multiple | `internal/pricing/pricing_test.go` | green |
| P-07 | Fuel price: motorbike follows the fuel named by `fees.fuel.motorbike.type`, truck by `fees.fuel.truck.type` | read the field name from data, so a third vehicle needs no code change | `internal/engine/price_test.go` | green |
| P-08 | Fuel board chosen by the **order date** (latest on or before) | order dated on a board's `effective_from` uses that board | `internal/engine/price_test.go` | green |
| P-09 | Steps = full 1,000 VND above the reference; surcharge % = `steps × surcharge_percent_per_step`, capped at `cap_percent` | price = reference → 0; reference + 999 → 0; reference + 1,000 → 1 step; far above → cap | `internal/pricing/pricing_test.go` | green |
| P-10 | Surcharge = `base × percent / 100`, rounded **down** | non-integer result truncated, never rounded | `internal/pricing/pricing_test.go` | green |
| P-11 | Total = base + surcharge, rounded to the nearest 1,000 VND, **half up** | `x500` rounds up; `x499` down | `internal/pricing/pricing_test.go` | green |
| P-12 | Every intermediate value is a whole number; money never touches floating point | `internal/pricing/pricing_test.go` | green (`num` + saturating integer pricing; no float anywhere) |

## 4. Input checks (2.2.5, 2.7)

The first failing check wins. Each check looks at **both** addresses before the
next check runs.

| ID | Rule | Edge cases to test | WE | Test | Status |
|---|---|---|---|---|---|
| V-01 | Order: NO_PRICE_BOARD → UNKNOWN_PROVINCE → MISSING_DISTRICT (before merger only) → BAD_WEIGHT → BAD_DIMENSIONS | an order failing several checks reports the earliest; `to` failing an early check beats `from` failing a later one | `internal/engine/price_test.go` | green |
| V-02 | NO_PRICE_BOARD: dated before the first fuel board | dated exactly on the first board → priced | `internal/engine/price_test.go` | green |
| V-03 | UNKNOWN_PROVINCE: province (normalised) not in `provinces.json` | applies before and after the merger | `internal/engine/price_test.go` | green |
| V-04 | MISSING_DISTRICT: before the merger, district missing on either address (I-01) | after the merger a missing district means new format, not an error | `internal/engine/price_test.go` | green |
| V-05 | BAD_WEIGHT unless `weight_g` is a positive whole number (I-02) | missing, `null`, `"1500"`, `true`, `1.5`, `0`, `-1`, `-0` → BAD; `1500.0` → OK | `internal/order/order_test.go`, `internal/engine/price_test.go` | green |
| V-06 | BAD_DIMENSIONS when at least one dimension is given and not all three are positive whole numbers (I-03) | one or two dimensions; a `null` dimension counts as missing; all three `null` → no dimensions | `internal/order/order_test.go`, `internal/engine/price_test.go` | green |
| V-07 | The ward is not used before the merger | a pre-merger ward absent from the mapping is still quoted | `internal/engine/price_test.go` | green |

## 5. Dispatch (2.3)

| ID | Rule | Edge cases to test | WE | Test | Status |
|---|---|---|---|---|---|
| D-01 | Motorbike hub = origin province; truck hub = origin region | `internal/engine/dispatch_test.go` | green |
| D-02 | Pickup day = first day from the order date on with room for the chargeable weight, per hub and per day, in arrival order | `internal/engine/dispatch_test.go` | green |
| D-03 | A day may be filled exactly | 60 kg hub, 60 kg booked → fits | `internal/engine/dispatch_test.go` | green |
| D-04 | A rejected order takes no room | a TOO_HEAVY or NO_ROUTE order between two bookings | `internal/engine/dispatch_test.go` | green |
| D-05 | Capacity board chosen by the **pickup day**, not the order date | board raises capacity on the day an order slips into | `internal/engine/dispatch_test.go` | green |
| D-06 | Promised date = pickup day + lane `transit_days` (+ distance days, X-05) | `transit_days: 0` → same day; month and year boundaries | `internal/engine/dispatch_test.go` | green |
| D-07 | TOO_HEAVY: chargeable weight greater than the capacity of the hub on the **order date**; it is the last check (I-10) | weight equal to capacity → quoted | `internal/engine/dispatch_test.go` | green |
| D-08 | Capacity is in kg, weights in g: compare in grams | `internal/engine/dispatch_test.go` | green |
| D-09 | Orders arriving later with an earlier date still fill that earlier day | out-of-order dates in one run | `internal/engine/dispatch_test.go` | green |

## 6. Merger day (2.4)

The merger date is the `effective_from` of `mapping.csv`, read from the file.

| ID | Rule | Edge cases to test | WE | Test | Status |
|---|---|---|---|---|---|
| M-01 | Dated on or after the merger: convert **both** addresses before working out the lane | dated exactly on the merger date | `internal/engine/price_test.go` | green |
| M-02 | Address with a district = old format; no district (absent or empty) = new format | one order mixing both formats | `internal/engine/price_test.go` | green |
| M-03 | New format: (province, ward) must be a new address of the mapping, else UNKNOWN_NEW_ADDRESS | ward missing; retired province such as `Bình Dương` in new format | `internal/engine/price_test.go` | green |
| M-04 | Old format after the merger: (province, district, ward) must be a row of the mapping, else UNKNOWN_WARD | ward missing on an old-format address | `internal/engine/price_test.go` | green |
| M-05 | After the merger, LOCAL = same new province and same new ward | two old wards merged into one new ward → LOCAL | `internal/engine/price_test.go` | green |
| M-06 | Before the merger: no conversion, district required on both, district rule for LOCAL | `internal/engine/price_test.go` | green |
| M-07 | Mapping checks run after the input checks; `from` before `to` | `from` UNKNOWN_NEW_ADDRESS beats `to` UNKNOWN_WARD | `internal/engine/price_test.go` | green |
| M-08 | From the merger date a motorbike order uses the hub of its new province | `internal/engine/dispatch_test.go` | green |
| M-09 | An older order that slips to or past the merger date is picked up from the hub its province has **on that day**; lane and price unchanged (I-06) | Bình Dương order slipping to the merger day books Hồ Chí Minh | `internal/engine/dispatch_test.go` | green |
| M-10 | Truck hubs do not change (I-12) | `internal/engine/dispatch_test.go` | green |

## 7. Backward compatibility (2.4, AC-07) — two required tests

| ID | Rule | How the test works | Test | Status |
|---|---|---|---|---|
| BC-01 | An order dated before the merger keeps addresses, lane, base, surcharge, total, vehicle and transit days exactly as if there were no mapping | `TestBC01OldOrdersKeepTheirPrice`, `TestBC01ASlippingOrderChangesOnlyItsHubAndDates` | green |
| BC-02 | After the merger, the old and the new address of a place give the same quote apart from `order_id` | `TestBC02OldAndNewAddressesGiveTheSameQuote` | green |

## 8. Distance rule (2.5, AC-10)

From the `effective_from` of `roads.json`.

| ID | Rule | Edge cases to test | WE | Test | Status |
|---|---|---|---|---|---|
| X-01 | Depot: old format → its province; new format → the old province of the wards that became its ward (from the mapping) | `internal/engine/price_test.go` | green |
| X-02 | Distance = shortest route over any number of roads; roads go both ways; same depot = 0 km | the shortest route is **not** the direct road (required test); a road listed only as B→A | `internal/route/route_test.go`, `internal/engine/price_test.go` | green |
| X-03 | NO_ROUTE when no route joins the depots; a depot absent from `roads.json` has no route to another depot; runs after the mapping checks | same depot that is absent from `roads.json` → 0 km, not NO_ROUTE (I-13) | `internal/route/route_test.go`, `internal/engine/price_test.go` | green |
| X-04 | Motorbike when distance ≤ `motorbike_max_km`, else truck; the vehicle picks fuel and hub; motorbike hub = new province, not the depot; lane and base unchanged | distance exactly at the limit → motorbike | `internal/engine/price_test.go` | green |
| X-05 | Promised date + 1 day per **full** `extra_day_km` of distance | 499 → 0, 500 → 1, 1,630 → 3 | `internal/engine/price_test.go` | green |
| X-06 | Dated before the rule: lane vehicle, no extra days, `distance_km: null`, whenever picked up | pre-rule order picked up after the rule date | `internal/engine/price_test.go`, `internal/engine/dispatch_test.go` | green |
| X-07 | A distance is searched once per pair of depots (cache) | `internal/route/route_test.go` | green (`Searches()` counts one search per pair) |

## 9. Running as a service (2.8)

| ID | Rule | Edge cases to test | Test | Status |
|---|---|---|---|---|
| S-01 | A repeated `order_id` (quoted **or** rejected) prints its first line again with `duplicate: true`, even if the rest differs (required test) | `internal/engine/dispatch_test.go` | green |
| S-02 | A duplicate takes no capacity | `internal/engine/dispatch_test.go` | green |
| S-03 | 1,000,000 orders from `load/` in under 60 s on a laptop | `./bench.sh` (unzips into `bin/`, builds first, times `./run.sh ../load/data`, counts lines, runs the invariant checker) | green (2026-12-08, Apple M2 Pro, 16 GB, Go 1.27: 4.33–4.40 s over 3 runs, 439–462 MB peak RSS; 1,000,000 lines; 0 violations. Live heap at the last GC 248 MB, mostly the first answer per `order_id`; the rest is GC headroom: `GOGC=50` gives 367 MB at the same speed. No tuning needed, so step 6.2 was skipped) |

## 10. Temporal and data-driven design (1.2, 2.1, 3.2)

| ID | Rule | How we check it | Status |
|---|---|---|---|
| T-01 | One "latest board on or before the date" lookup serves fuel and capacity | single function, used by both; unit test with unsorted boards | green (`dataset.Boards.LatestOnOrBefore`, `internal/dataset/board_test.go`; used for capacity in 4.2) |
| T-02 | The order date chooses the rule set; merger and roads dates are read from data and handled the same way | engine runs correctly on data sets with other dates, including roads **before** the merger (section 11) | green (`TestRoadsBeforeTheMerger`, `TestRulesFollowTheDatesInTheData`; DS-A with roads before the merger and fuel boards listed out of order; boundary table in section 11) |
| T-03 | Nothing reads the system clock | test or lint rule that fails on any clock call in the engine | green (`internal/codecheck`: no non-test file imports `time`) |
| T-04 | No value from `data/` appears in the code | grep the source for every number and name in `data/`; run all tests on a second data set with different values | green (`internal/codecheck` scans every string and decimal literal outside tests against every value of `data/` and `load/data/`, numbers the brief fixes allowed only at named places (5, 1,000 and 100 only in the `pricing` constant block; judge review F-1); 0–3 allowed everywhere, so hardcoded small values are left to data sets DS-A … DS-D and judge-j1/j2) |
| T-05 | A quote depends only on the order, the data files, and the earlier orders of the run | same input twice → identical output | green (`TestSameInputSameOutput`, every scenario set) |
| T-06 | Data is loaded once per run | green (`cmd/quote` loads the folder once, then reads lines) |

## 11. Data sets we build (the judges use their own)

The example data shares one set of dates and prices. A bug that hardcodes or
mis-orders them passes every worked example. These data sets exist to break that.
Expected outputs are worked out by hand for the key cases. Proposed: a second,
deliberately simple implementation written from the brief alone, in a fresh AI
session that never sees our code, run against the same random orders and diffed
line by line. Every difference is resolved against the brief.

| Set | What changes | Catches |
|---|---|---|
| DS-A | Merger on another date (e.g. 2025-08-15), roads **before** the merger, different fuel boards and reference prices | hardcoded dates; assuming merger < roads |
| DS-B | Other block sizes, fees, step % and a low cap so the cap is reached | hardcoded fees, cap not applied |
| DS-C | Capacity boards that change while orders slip; a retired hub; a merged hub larger than both | board looked up by order date instead of pickup day; wrong hub after the merger |
| DS-D | Road graph with multi-hop shortest paths, a disconnected component, a depot with no roads | Dijkstra bugs; NO_ROUTE edge cases |
| DS-E | Names with every prefix, mixed case, extra spaces, NFD | normalisation |

**Status (Phase 5, 2026-12-08): green.** Each set is `testdata/<set>/` with its
`data/` (DS-E and the boundary set use the example data) and a `scenarios.json` in
the worked-examples format. `testdata/build_scenarios.py` writes the scenario
files; every expected value in it was worked out by hand, with the working in a
comment next to the line. `go test ./cmd/quote` runs every set in process;
`./datasets.sh` runs them through `run.sh`.

| Set | Blocks | Lines |
|---|---:|---:|
| DS-A (with its boundary blocks) | 20 | 33 |
| DS-B | 8 | 9 |
| DS-C | 2 | 15 |
| DS-D | 2 | 12 |
| DS-E | 3 | 12 |
| Boundaries of the example data | 7 | 30 |

**Boundary table.** For each date in a data folder: the day before, the day,
the day after, and an order that slips across it (order ids).

| Date | Day −1 | Day | Day +1 | Slips across |
|---|---|---|---|---|
| Example fuel 06-26 (first) | x04 NO_PRICE_BOARD | x05 | x06 | n/a (nothing is priced before it) |
| Example fuel 07-03 | x07 | x10 | x11 | x09 keeps 06-26's price |
| Example fuel 08-28 | x12 | x15 | x16 | x14 keeps 07-03's price |
| Example capacity 06-01 (first, before fuel) | x01 | x02 | x03 | n/a (all NO_PRICE_BOARD) |
| Example capacity 07-01 = merger | x17, x19 TOO_HEAVY | x20 | x21 | x18 into the HCM hub; x23, x24 use the 60 kg board |
| Example roads 09-01 | x26 | x29 | x30 | x28 stays a truck, no distance |
| DS-A fuel 05-10 (first) | a01 NO_PRICE_BOARD | a02 | ab01 | n/a |
| DS-A fuel 08-01 | a03 | a04 | ab02 | ab12 keeps 05-10's price |
| DS-A fuel 10-01 | ab05 | a11, a12 | ab06 | — |
| DS-A roads 08-10 (before the merger) | a05 | a06 | ab03 | ab09 stays a truck, no distance |
| DS-A capacity 08-15 = merger | a13, a18 TOO_HEAVY, a19, a21 | a08, a09, a15 … a17, a20 UNKNOWN_WARD | ab04 | a14 into the HCM hub |

**Invariant checker** (`internal/check`, `cmd/check`): one line per order with
its `order_id`; repeats print the first line with `duplicate: true`; key order and
whole numbers; nulls and a known reason on a rejected line; total = base +
surcharge rounded half up; surcharge within the cap; chargeable ≥ weight;
pickup ≥ order date; promised = pickup + transit + extra days; distance only from
the roads date; booked weight per vehicle, hub and day within that day's board,
with the hub worked out by the checker. Clean on the 1M run; on a deliberately
broken engine that books nothing it reports the overfull hubs.

**Independent oracle** (`oracle/`): a plain Python implementation written by a
fresh AI session from the brief, the example data and the worked examples only,
never shown our code. Its own notes and the ambiguities it resolved are in
`oracle/NOTES.md`. `./crosscheck.sh` generates random orders for every data
folder (`testdata/gen_orders.py`), runs the engine and the oracle, diffs line by
line and runs the invariant checker. Results on 2026-12-08: 300,000 random orders
(6 data folders × 10 seeds × 5,000), 0 differing lines, 0 violations; the 1M load
file, identical output; all 111 hand-computed lines above pass on both.

## 12. Deliverables (3.1 and the season README)

| ID | Deliverable | Status |
|---|---|---|
| DEL-01 | `run.sh` as in 2.7 | green |
| DEL-02 | Tests: BC-01, BC-02, a hub that fills up, a duplicate order, a route that is not the direct road | green (hub fills: `TestAHubFillsUp`; duplicate: `TestADuplicateOrder`; not the direct road: `TestShortestRouteIsNotTheDirectRoad`; BC-01, BC-02) |
| DEL-03 | One command that runs `examples/worked-examples.json` against the engine, each block from empty hubs | green (`./examples.sh`: 19/19 blocks, 22/22 lines) |
| DEL-04 | README: diagram of the engine; how the merger date is handled and why; answer to the scale question (what runs in parallel, what keeps arrival order, where state lives, for 20M orders on several machines) | green (`README.md`: Approach, How the merger date is handled, The scale question) |
| DEL-05 | README: how we worked with AI — what we gave it (instruction files kept in the repo), what it did, what we did, how we checked, **one real mistake and how we found it** (from `docs/ai-log.md`) | green (`README.md`: Working with AI) |
| DEL-06 | Season README template sections (team, how to run, how to test, approach, trade-offs, AI tools) | green (`README.md`; the PR description is written after the Deadline) |
| DEL-07 | TDD commit history: a failing-test commit before each implementation commit | green so far (`docs/demo-transcript.md`, last section); keep it for every later change |
| DEL-08 | Every commit before the Deadline; PR opened after it | in progress (commits up to `09f3454` pushed to the fork on 2026-12-13; PR after the Deadline) |
| DEL-09 | Live rule change rehearsed: several 10-minute mock changes, each touching one place | planned |

## 13. Interpretations

These are the places where the brief can be read more than one way. Each records
our reading and why. **James decides each one before it is coded.**

| ID | Question | Our reading | Why |
|---|---|---|---|
| I-01 | What counts as a missing district or ward? | Absent, `null`, or empty after trimming | 2.4.1 says "absent or empty"; whitespace-only is empty after step 2 of normalisation |
| I-02 | Which JSON numbers are whole? | Any number token whose exact value is an integer: `1500`, `1500.0`, `1.5e3`. Parse the token exactly (no float), so `1e400` or 20-digit values are handled | 2.7 defines whole by value ("`1500` and `1500.0` are the same"). Huge values become TOO_HEAVY through saturating arithmetic, never an overflow |
| I-03 | When are dimensions "given"? | A dimension is given when its key is present and not `null`. None given → no dimensions | 2.7: "A dimension that is `null` counts as missing" |
| I-04 | How is a prefix followed by "a dot, a space, or both" consumed? | Drop the prefix and the dots and spaces that follow it, only if at least one follows | Covers `Q.1`, `Q. 1`, `q 1`; `Q1` keeps its `Q` |
| I-05 | Does prefix order matter (`TX` vs `Thị xã`)? | No. With the dot/space rule, no prefix in the list can match where a longer one should | Checked pair by pair; see the AI log for why this was first claimed otherwise |
| I-06 | What is the hub of an old province on or after the merger? | The new province its mapping rows go to; a province with no rows keeps itself | 2.1: all wards of an old province go to one new province, so the hub is known from the province alone, without the ward (which is not used before the merger) |
| I-07 | Where do new provinces get their region? | `regions.json`, by the new province's name | 2.1: the 34 new names are among the 63 |
| I-08 | After the merger, which check rejects a new-format address in a retired province? | UNKNOWN_PROVINCE if the name is not in `provinces.json`, else UNKNOWN_NEW_ADDRESS | Input checks run before mapping checks (2.4.5) |
| I-09 | Is the TOO_HEAVY hub the one of the order date even for slipping orders? | Yes, hub and board of the order date | 2.3.4 says "on the order date"; capacities never shrink, so the order then fits some later day |
| I-10 | TOO_HEAVY: actual or chargeable weight? | Chargeable | Room is counted in chargeable weight (2.3.2). With actual weight, a bulky light parcel could pass the check and then never fit any day |
| I-11 | Can capacity be fractional kg? | Read it exactly and convert to grams; reject the data set at load if it is not a whole number of grams | Keeps every value whole (2.2.4) |
| I-12 | Truck hub for a pre-merger order that slips past the merger | Region of its original province | 2.4.6: "Truck hubs do not change" |
| I-13 | Same depot, absent from `roads.json` | 0 km, quoted | 2.5.2 "the same depot is 0 km"; 2.5.3 only denies a route "to any other depot" |
| I-14 | Distance rule before the merger (if the data puts roads first) | Depot = province, motorbike hub = the order's province (its new province only if it slips past the merger) | 2.5 and 2.4.6 applied together; the brief's data puts roads after the merger, but the judges' data need not |
| I-15 | Duplicate key | The exact `order_id` string, not normalised | 2.8.1 "the same `order_id`" |
| I-16 | Board files not sorted, or two boards on one date | Sort by date at load; reject two boards on one date as a data error | "latest on or before" needs an order |
| I-17 | Blank lines, CRLF | Skip blank lines (no output); strip `\r` | 2.7 promises valid JSON per line; this only guards against a trailing newline or Windows files |
| I-18 | Broken data (merger dates differ between rows, unknown vehicle, lane missing) | Fail at load with a clear message on stderr and a non-zero exit | Better than silently wrong quotes for a million orders |
| I-19 | Where is the data folder when `run.sh` is called from another directory? | The argument is resolved against the caller's working directory. With no argument, `./data` of the caller; if that does not exist, the `data/` copy next to `run.sh` | 2.7 says `./data`; the load command `./run.sh load/data` is relative to wherever the judge stands |
| I-20 | Transit days when the distance rule picks another vehicle | Still the lane's `transit_days`, plus the distance days | 2.5.4 "the lane and the base fee do not change"; order-0019 (truck, SAME_PROVINCE) is promised 1 day later |
| I-21 | Hub during the pickup-day search | Recomputed for each candidate day, together with that day's capacity board | 2.4.6 and order-0017: day 06-30 books Bình Dương, day 07-01 books Hồ Chí Minh |
| I-22 | Format of the judge's live-change scenario file | The format of `examples/worked-examples.json` (blocks, each from empty hubs); our runner takes any file and any data folder | 3.1 asks for one command for the worked examples; the judge "runs a scenario file" |
| I-23 | Layout of an output line | Exactly the brief's example layout: `{"key": value, "key": value}` with a space after each `:` and `,`; non-ASCII text written as is, not `\u` escaped. Approved by James on 2026-12-01 | Any JSON parser reads it the same; a text diff against the brief's lines also matches |
| I-24 | An input line that breaks the promises of 2.7 (not JSON; no `order_id`, `created_at`, `from`, `to` or province; a `created_at` that is not a real date) | Write every line quoted so far, name the line number on stderr, exit 1. Approved by James on 2026-12-08 | Same rule as I-18 for data: a silent skip would shift every later answer by one line, and a made-up reason would be a wrong quote |
| I-25 | Pickup search that never finds room (only possible when the data breaks its promises: a hub shrinks, or a hub an order uses is missing) | Search at most 3,660 days from the order date, then stop as in I-24. Approved by James on 2026-12-08 | Under the promises of 2.1 the search always ends: capacity never shrinks and TOO_HEAVY already rejected what cannot fit |
| I-26 | A motorbike order whose hub is not on the capacity board (only possible when the data breaks the 2.1 promise that orders use hubs in the file; the example mapping sends Kiên Giang to An Giang and no board lists An Giang) | The hub's room is 0, so the order is TOO_HEAVY. Approved by James on 2026-12-08 | The literal reading of 2.3.4 (heavier than the daily capacity of its hub); the independent oracle chose the same without seeing our code; it never stops the run. Found by the oracle's notes, `oracle/NOTES.md` |

## 14. Decisions

Taken by James on 2026-12-01:

1. **Language: Go**, `golang.org/x/text` vendored for NFC so the build needs no network.
2. **Processing model: one sequential pass.** All state (hub ledger, first output
   per `order_id`) lives in one engine value. Parallelism is only the answer to the
   scale question, unless the 1M benchmark misses its target.
3. **Temporal model: a rule set derived from the order date with independent
   flags** (`merged`, `distanceOn`), each read from data. No engine per epoch.
4. **Solo; James presents.**

5. **Data folder:** a copy of the example data ships in `jameslu/data` (I-19).
6. **Interpretations I-01 … I-22 approved** as written in section 13, together
   with `docs/plan.md` (James, 2026-12-01).
   I-23 approved on 2026-12-01; I-24, I-25 and I-26 approved on 2026-12-08.

Still open:

7. ~~The Deadline date~~ **Deadline: 2026-12-14** (James, 2026-12-13; time of day not given, so every commit is pushed to the fork on 2026-12-13 or early on 2026-12-14). Phase 8 judge review runs on 2026-12-13.
8. Bonuses once the core is green: our own `roads.json` for all 63 provinces
   (creative), Community Assist (+5, peer reviews after the Deadline).
