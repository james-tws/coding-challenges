# Judge review (pre-deadline, 2026-12-13)

A strict review of the `jameslu` submission against the brief (`../README.md`,
rubric in 3.2) and the season rules. The reviewer did not see how the
submission was built. Nothing in the repository was changed except this file.
No score is given.

> Added by the team after the review: the reviewer worked in a temporary
> folder outside the repository. We copied its two data sets and their 120
> hand-worked lines into the repository unchanged, as `testdata/judge-j1/` and
> `testdata/judge-j2/` (source blocks in `testdata/judge/`), so `./datasets.sh`
> and `go test ./...` now run them. The prompt the reviewer was given is
> `docs/prompts/judge.md`. Our response to each finding is in `docs/ai-log.md`.

## What was run

| Command | Result |
|---|---|
| `go test -count=1 ./...` | all packages ok |
| `./examples.sh` | 19/19 blocks, 22/22 lines |
| `./datasets.sh` | boundaries 30/30, DS-A 33/33, DS-B 9/9, DS-C 15/15, DS-D 12/12, DS-E 12/12 (111 hand-worked lines, as claimed) |
| `./bench.sh` | 4.25 s wall, 472 MB peak, 1,000,000 lines, 0 violations |
| Fresh `git archive` clone, empty Go cache, `./run.sh ../load/data < orders-1m.jsonl` | 7.2 s, including the first build |
| Oracle on the 1M file | byte-identical to the engine (`cmp`), as claimed |
| `./crosscheck.sh 2000 2` | 0 differences, 0 violations on 6 data folders |
| Interactive test: write one line, read one answer, stdin still open | each answer arrives before the next line is sent |
| `run.sh` from `/tmp` with no argument | falls back to the `data/` copy next to the script, as documented (I-19) |
| 8 parallel first runs of `run.sh` in a fresh clone | all exit 0, all answered (no build race) |
| Own data sets J1 and J2, 120 orders with expected values worked out by hand from the brief | **120/120 match** |

## Findings, most severe first

No wrong answer was found. There are no missing deliverables. The findings are
documentation overstatements and robustness risks.

### F-1 CONFIRMED: doc overstatement. The "no data value in the code" check has holes, and the README describes it as stronger than it is

README, Design choices: "`internal/codecheck` fails the build if any string or
decimal literal outside the tests equals a value from `data/` or `load/data/`.
The few numbers and words that the brief itself fixes are listed there [...]:
lane names, the two vehicles, the volume divisor 5, the 1,000 VND step and
rounding, and 100 for percent."

- It is a `go test` test. It does not fail `go build`, and `run.sh` builds
  without running it.
- `allowedInts` in `internal/codecheck/codecheck_test.go` is
  `{0, 1, 2, 3, 5, 10, 100, 500, 1000}`. Several of these are values in the
  example data: `first_block_g` 1000, `extra_block_g` 500,
  `surcharge_percent_per_step` 3, and `transit_days` 0–3. The README list leaves
  out 0–3, 10 and 500.
- Reproduced in a scratch clone (`clone/`, not the repository). In
  `internal/pricing/pricing.go`, `fees.FirstBlockG`, `fees.ExtraBlockG` and
  `fees.SurchargePercentPerStep` were replaced with the literals `1000`, `500`
  and `3`. The results:
  - `go test ./internal/codecheck/` reported **ok**.
  - `./examples.sh` reported **19/19 blocks pass**.
  - Only the DS-B scenario test (`TestScenarioSets`) and
    `TestBaseReadsBlockSizesFromData` failed.
- So the protection that actually exists comes from the other-data-set tests,
  not from the source check that the README credits. Suggested fix: name the
  exact allow-list in the README and say that the data-set tests cover the
  overlap. Also replace "fails the build" with "fails `go test`".

### F-2 CONFIRMED behaviour, risk only: one malformed line stops the whole run (I-24)

The input below is the line together with its exit code and stderr:

```
{"order_id":7,"created_at":"2025-06-30","weight_g":1500,"from":{...},"to":{...}}
  -> exit 1, stderr "quote: line 2: json: cannot unmarshal number into ... order_id"
{"order_id":"a",...,"from":{"district":"Quận 1","ward":5,"province":"Hồ Chí Minh"},...}
  -> exit 1, no output at all for this or any later line
```

The brief promises that these lines cannot occur (2.7: "`order_id`,
`created_at`, `from` and `to` are always right"; district and ward are
"optional string"), so this is not a wrong answer. The risk is the size of the
failure: if any judge scenario has one line that is even slightly off-promise
(for example a numeric ward), every later line of that file is lost. A
per-line fallback would limit the damage to one line. Options are to treat a
non-string district or ward as missing, or to print a rejected line and carry
on. This is a design choice the team has documented; it is flagged so they can
defend it at the demo.

### F-3 CONFIRMED: minor. Data with decimal km, fuel prices or reference prices refuses to load

`dataset.whole` rejects any non-integer number in `fees.json`,
`fuel-prices.json` and `roads.json`, and the engine exits 2 with no output
(I-18). A `roads.json` built "from a map or a geocoding service" (2.5) could
plausibly carry `85.5` km, and then the whole scenario produces nothing. The
example data and the integer `distance_km` in the output make this unlikely.
Still, refusing to start is the harshest possible response. Capacity already
accepts decimal kg.

### F-4 SUSPECTED: doc overstatement. The mutation-check counts cannot be reproduced

The README's test table says "7 bugs in pricing, 13 in rules and routes, 13 in
dispatch and the command, 15 for the Phase 5 layers; each caught, apart from
two". No script, patch set or log output in the repository backs this. A grep
for "mutat" over `*.sh`, `*.go` and `*.py` finds nothing. The only evidence is
the prose in `docs/ai-log.md`. The README's own lesson says to "back every
claim in the README with a command that reproduces it", and this claim breaks
that rule. A judge can only take it on trust.

### F-5 SUSPECTED: minor doc overstatement. "250 MB for the first-answer map"

The scale section says: "Keeping the first answer per `order_id` took about
250 MB live for 950,000 ids". Per the AI log, the measurement was the **total**
live heap at the last GC (248 MB, "mostly the first answer"). It was not a
measurement of that map. The 5 GB projection for 20M ids rests on this
attribution. The difference is probably small, because the bookings map and
the route cache are tiny, but the sentence states as measured something that
was inferred.

### F-6 SUSPECTED: minor, Working with AI. The highlighted mistake is the weakest one in the log

The README's "one mistake" is a block count (14 vs 19) that the assistant's own
new test caught at once. `docs/ai-log.md` has a more telling case: the random
generator never produced an exact-fill weight, so the cross-check missed an
"exact fill is TOO_HEAVY" bug that only the hand-made sets and mutation checks
found. That one shows *how the work was checked*, which is what 3.1 asks for.
Consider leading with it.

## Interpretations I would challenge (docs/requirements.md §13)

- **I-10 (TOO_HEAVY uses chargeable weight).** 2.3.4 says "An order **heavier**
  than the daily capacity of its hub". A judge could read "heavier" as the
  actual `weight_g`. The team's reading is defensible: room is counted in
  chargeable weight (2.3.2), and with actual weight a bulky, light parcel would
  never fit any day. It is the most likely reading to differ on a scenario with
  big dimensions. Be ready to explain it.
- **I-24 (a broken line stops the run).** See F-2. The brief's promise makes
  this legal, but the failure is disproportionate.
- **I-26 (motorbike hub missing from the board means TOO_HEAVY).** The example
  data itself maps Kiên Giang to An Giang, and no capacity board lists An
  Giang. A post-merger, post-roads order from Phú Quốc to Phú Quốc (same depot,
  0 km, motorbike) is therefore TOO_HEAVY. The brief promises that "orders only
  use hubs that are in the file", so a judge should not send it. If one does,
  any answer is arguable, and TOO_HEAVY is the literal one.
- **I-12 (a slipping truck order keeps the region of its old province).** This
  only matters if a judge's mapping merges across regions. The brief says
  "Truck hubs do not change", which supports the team. Post-merger orders, by
  contrast, use the region of the *new* province, both for the lane and for the
  truck hub. With a cross-region merger, an old order that slips and a new
  order from the same place would book different truck hubs. Low risk, because
  real 2025 mergers stay within these three regions.
- **I-18, applied to decimal data values.** See F-3.
- No disagreement with I-01–I-09, I-11, I-13–I-17, I-19–I-23 and I-25. I-13
  (same depot absent from roads is 0 km) and I-20 (transit days stay the
  lane's) follow the brief's wording directly.

## Rubric 3.1 / 3.2 check

| Item | Verdict | Evidence |
|---|---|---|
| `run.sh` per 2.7 | yes | `./data` or the first argument; one line in, one line out |
| Tests for BC rule 1 and BC rule 2 | yes | `TestBC01OldOrdersKeepTheirPrice` compares against a data copy with an empty mapping. `TestBC02OldAndNewAddressesGiveTheSameQuote` uses two fresh engines from the same state, including a slipping case |
| Tests for a hub filling up, a duplicate, a non-direct route | yes | `TestAHubFillsUp`, `TestADuplicateOrder` (the duplicate takes no room), `TestShortestRouteIsNotTheDirectRoad` (110 vs 120) |
| One command for the worked examples | yes | `./examples.sh` (each block from empty hubs) |
| README: diagram, merger date handling and why, scale answer, AI section with one mistake, instruction files kept | yes | `CLAUDE.md` kept; see F-6 on the choice of mistake |
| Every value read from data | yes in behaviour (J1/J2 change every fee, block, step, cap, date, capacity, road and the lane vehicles). The source check is weaker than stated (F-1) |
| Separate pricing steps | yes | `pricing.Lane/Chargeable/Base/Surcharge/Total` |
| One normalisation function | yes | `names.Normalize`, used for every input name and data name |
| Shortest route as its own function | yes | `route.ShortestRoute` (Dijkstra) |
| Integer money, rounding only in the three places | yes | `int64` throughout; exact token parsing, no float |
| One "latest board on or before" lookup | yes | `Boards.LatestOnOrBefore` serves fuel (order date) and capacity (pickup day) |
| Order date chooses the rules; both dates read from data, handled alike | yes | `RulesFor`: `Merged` and `DistanceOn` flags |
| No clock | yes | no `time` import (codecheck `TestNoClock`) |
| First output kept by key | yes | `seen` map keyed by the exact `order_id` |
| Line-by-line IO | yes | verified interactively |
| Data loaded once; distance searched once per pair | yes | `dataset.Load` once; route cache keyed by the sorted pair, with `Searches()` tested |
| 1M in under 60 s | yes | 4.25 s warm, 7.2 s from a cold clone including the build |
| TDD claim (test commit before feat commit) | consistent with `git log` for this folder |

## What I tried that the engine got right

All of the following matched values worked out by hand from the brief. That is
120 lines over two own data sets: J1 (merger 2025-08-01 *after* roads
2025-07-20) and J2 (merger 2025-06-15 *before* roads 2025-10-01).

- **Data shape.** Fuel and capacity boards listed out of date order. Mapping
  with prefixed data names ("Tỉnh Bình Dương", "Thành phố Thủ Dầu Một"). CRLF
  mapping. Province, region and capacity keys spelled differently across files
  ("Thành phố Hồ Chí Minh", "TP. Hồ Chí Minh", " NAM ", "nam"). Fractional-kg
  capacity (2.5 kg). Fuel type names other than petrol and diesel.
- **Fees and fuel.** Other fees and block sizes: 2000/250 and 500/1000 g.
  Lanes whose data vehicle differs from the diagram (SAME_PROVINCE truck,
  SAME_REGION motorbike). Step 2 % with cap 7 %, and step 5 % with cap 12 %.
  999 VND above the reference gives no step. Exact half-up totals (25,500 to
  26,000 and 16,500 to 17,000). Volume rounding up (6,851/5 to 1,371). An exact
  first-block boundary.
- **Dates and boards.** The fuel board on, before and after its date; the order
  date (not the pickup day) picks the fuel price. The day before, the day of
  and the day after the roads date (distance null, then a number).
  NO_PRICE_BOARD before the first fuel board.
- **Capacity and dispatch.**
  - Hub exact fill, and one gram over.
  - A rejected order takes no room.
  - Orders arriving out of date order.
  - Capacity growing at the merger and again on a later board.
  - TOO_HEAVY judged on the order date's hub and board, even when a later
    board is bigger.
  - A retired hub (Bình Dương): a pre-merger order that slips to the merger day
    books the merged Hồ Chí Minh hub and keeps its old price.
  - A hub retired on the merger date, with the merged hub on a board of its own.
- **Routes.**
  - Multi-hop shortest routes (45 via Bình Dương instead of 50 direct; 100 and
    115 over two hops; 110 with ties).
  - Disconnected components give NO_ROUTE.
  - The same depot is 0 km.
  - Exactly `motorbike_max_km` means motorbike; 31 against a limit of 30 means
    truck.
  - Extra days per full `extra_day_km`, including exactly 1×.
  - The motorbike hub is the new province, not the depot.
- **Merger and address formats.**
  - Pre-merger LOCAL by district, with the ward ignored (an unknown ward still
    quotes).
  - Post-merger LOCAL by new ward (two old wards into one new ward).
  - SAME_PROVINCE after the merger for one old district split into two new
    wards.
  - Mixed old and new formats in one order.
  - The old and new form of one place give the same quote in one run.
  - Mapping check order: `from` before `to` across UNKNOWN_WARD and
    UNKNOWN_NEW_ADDRESS. A new province combined with an old district and ward
    gives UNKNOWN_WARD. An old province in the new format gives
    UNKNOWN_NEW_ADDRESS. A missing ward in either format is rejected. Mapping
    checks run before NO_ROUTE. MISSING_DISTRICT applies only before the
    merger.
- **Input checks.**
  - Weights: `1500.0`, `1e3` and `10.0e2` are whole. `1.5`, `"1500"`, `null`,
    `true`, a missing key, `0`, `-5`, `1500.5`, `[1000]` and `{}` all give
    BAD_WEIGHT.
  - Huge numbers (`1e30`, `99999999999999999999`, and 100000³ cm) give
    TOO_HEAVY with no overflow.
  - Dimensions: one or two given, null mixed with given, `"10"`, `0`, `10.5`
    and `false` all give BAD_DIMENSIONS. All three null means no dimensions.
  - Check order: NO_PRICE_BOARD, then UNKNOWN_PROVINCE, then MISSING_DISTRICT,
    then BAD_WEIGHT, then BAD_DIMENSIONS, each looking at both addresses.
- **Names.** `Q.1`, `Q. 1`, `q 1` and `Quận 1` are the same; `Q1` is not. `P.`,
  `TP`, `Tp`, `TP.` and `Thành phố` with double spaces work, as do NFD input,
  upper and lower case, and leading, trailing and inner extra spaces.
  `TP.HCM` gives UNKNOWN_PROVINCE.
- **Duplicates.** The same id with different content repeats the first line
  and takes no room. A duplicate of a rejected order repeats the rejection.
  `D1`, `d1` and `D1 ` are three different orders. A duplicate dated before
  the first fuel board still repeats the first quote.
- **IO.** Blank lines and a missing final newline are handled, answers come
  one line at a time while stdin stays open, and parallel cold starts work.
