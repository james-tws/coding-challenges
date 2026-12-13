# jameslu - Merger Day quote engine (Coding Challenge #4)

This is a quote engine for Mini Delivery/works. It reads orders as JSON lines and
writes one quote per line: lane, chargeable weight, base fee, fuel surcharge,
total, pickup date and promised date. Orders on both sides of the 1 July 2025
province merger work, and so do orders after the distance rule starts.

## Team Members

- James Lu (solo): design decisions, review, presentation. Implementation was
  done with an AI coding assistant; see [Working with AI](#working-with-ai).

## How to Run

You need Go 1.22 or newer. Nothing else is needed: the one dependency
(`golang.org/x/text`, for Unicode NFC) is vendored, so the build needs no
network.

```bash
./run.sh < orders.jsonl > quotes.jsonl              # data from ./data, else the data/ copy next to run.sh
./run.sh ../load/data < orders.jsonl                # data from a folder you name
```

On first use `run.sh` builds `bin/quote`, and it rebuilds it whenever the source
changes. The data folder is resolved against your working directory
(interpretation I-19). A blank input line gets no answer. A line that breaks the
input promises of README 2.7 (for example, not JSON) stops the run: the quotes
written so far are kept, stderr names the line, and the exit code is 1 (I-24).
A broken data folder fails at load with exit code 2 (I-18).

## How to Test

```bash
go test ./...                 # unit tests, every scenario set in process, source checks
./examples.sh                 # the 22 worked examples through run.sh, each block from empty hubs
./datasets.sh                 # the worked examples and every data set under testdata/ through run.sh
./crosscheck.sh 5000 10       # engine vs the independent oracle on random orders (needs Python 3.9+)
./bench.sh                    # the 1M load test: time, peak memory, line count, invariants
./mutate.sh                   # 15 deliberate bugs, one at a time: do the tests notice? (about a minute)
```

`./examples.sh [scenario-file] [data-folder]` runs any file in the
worked-examples format against any data folder. That is the format we expect for
the judge's live-change scenario (I-22).

The full output of every command above is in
[`docs/demo-transcript.md`](docs/demo-transcript.md).

## Approach

The engine is one sequential pass. The order date picks the rule set, and every
value comes from the data folder.

```
 stdin line
     │
     ▼
 order.Parse ── exact JSON numbers (no float), names normalised once (names.Normalize)
     │
     ▼
 Engine.Quote ── order_id seen before? ──yes──► first answer again, duplicate: true
     │ no
     ▼
 RulesFor(order date) ── fuel board on or before the date, or NO_PRICE_BOARD
     │                    Merged     = date ≥ effective_from of mapping.csv
     │                    DistanceOn = date ≥ effective_from of roads.json
     ▼
 input checks, in order ── UNKNOWN_PROVINCE, MISSING_DISTRICT (before the merger),
     │                      BAD_WEIGHT, BAD_DIMENSIONS
     ▼
 resolve(from), resolve(to) ── before the merger: as given, district decides LOCAL
     │                          from it: convert old format / look up new format
     │                          (UNKNOWN_WARD, UNKNOWN_NEW_ADDRESS); find the depot
     ▼
 pricing.Lane ──► route.ShortestRoute (DistanceOn only: NO_ROUTE, vehicle, extra days)
     │
     ▼
 pricing.Chargeable ──► pricing.Base ──► pricing.Surcharge ──► pricing.Total
     │
     ▼
 dispatch ── TOO_HEAVY against the hub and board of the order date
     │       then day by day from the order date: hub of that day, board of that day,
     │       book the first day with room
     ▼
 quote.AppendJSON ──► stdout (buffered, flushed whenever no input is waiting)
```

| Package | What it does |
|---|---|
| `cmd/quote` | stdin to stdout, one line at a time, buffered |
| `internal/engine` | `RulesFor`, the input checks, `resolve`, `Price`, `dispatch`, the first answer per `order_id` |
| `internal/pricing` | the five pricing steps as pure functions |
| `internal/route` | Dijkstra over two-way roads, cached per depot pair |
| `internal/names` | the one name normalisation: NFC, spaces, case, one leading prefix |
| `internal/dataset` | loads and checks a data folder once; `Boards.LatestOnOrBefore` |
| `internal/order`, `internal/quote`, `internal/num`, `internal/date` | input line, output line, exact numbers, calendar days |
| `internal/check`, `internal/scenario`, `internal/codecheck` | test tools: invariant checker, scenario runner, source checks |

### How the merger date is handled, and why

The merger date is the `effective_from` of `mapping.csv`, and the start of the
distance rule is the `effective_from` of `roads.json`. Both are read at load.
`RulesFor(orderDate)` turns them into two independent flags, `Merged` and
`DistanceOn`. Fuel prices come from the board on or before the order date. Every
step reads these rules, and none of them reads a date of its own.

- **Before the merger** nothing is converted. Both addresses need a district, the
  district decides LOCAL, and the depot is the province. This is backward
  compatibility rule 1: the price of an old order is exactly what it would be
  with no mapping at all. `TestBC01OldOrdersKeepTheirPrice` checks it against a
  copy of the data with an empty mapping.
- **From the merger**, an address with a district is in the old format. It is
  converted through the mapping, and its depot is the old province. An address
  without one is a new address of the mapping, and its depot is the old province
  of its wards. LOCAL then means the same province and the same ward. This gives
  rule 2: the old and the new form of a place get the same quote.
  `TestBC02OldAndNewAddressesGiveTheSameQuote` checks it in two runs from the same
  state.
- **Dispatch looks at the pickup day, not the order date.** For each candidate
  day the engine takes that day's hub and that day's capacity board. So an old
  Bình Dương order that slips to 1 July takes room in the Hồ Chí Minh hub, while
  its lane and price stay those of its order date (I-21).

Why flags instead of one engine per period: the two dates are independent. A
judge's data set can put the roads date before the merger. Our data set DS-A
does this, and no code path assumes an order. A new dated rule would be one more
flag in `RulesFor`, read from its own file.

### Design choices

- **Every fee, block size, fuel setting, region, capacity, road and date comes
  from the data folder.** `go test ./internal/codecheck` fails if any string or
  decimal literal outside the tests equals a value from `data/` or `load/data/`.
  The words and numbers that the brief itself fixes are allowed only at named
  places, each with its reason: the lane names and the two vehicles; the volume
  divisor 5, the 1,000 VND step and rounding and 100 for percent in the
  constant block of `internal/pricing`; calendar and digit arithmetic in
  `internal/date` and `internal/num`; and the invariant checker in
  `internal/check`, which restates the rounding on its own. The check has one
  blind spot: 0 to 3 are allowed everywhere because code needs them, and the
  example data uses them too (transit days, a 3 % step). The data sets with
  other values (DS-A … DS-E) are what catch a hardcoded one of those.
- **Pricing steps are separate pure functions** (`Lane`, `Chargeable`, `Base`,
  `Surcharge`, `Total`). Money and weights are `int64` from parsing to output.
  JSON numbers are read exactly from their tokens, so `1500.0` is whole, `1.5`
  is not, and `1e400` does not overflow into a wrong answer. Rounding happens
  only in the three places that 2.2 names.
- **One lookup, `Boards.LatestOnOrBefore`, serves both fuel and capacity.**
  Boards are sorted at load, so a file listed out of date order still works.
- **Service design:** data is loaded once. Each shortest route is searched once
  per depot pair, and `route.Searches()` makes that testable. The first answer
  per `order_id` is kept in a map keyed by the exact id. Bookings live in a map
  keyed by (vehicle, hub, day). Input is read one line at a time and output is
  buffered. Output is flushed whenever no more input is waiting, so a caller
  that waits for each answer gets it straight away.
- **Nothing reads the clock.** `go test ./internal/codecheck` fails if any
  non-test file imports `time`.
- **Why Go.** One binary that starts fast, exact `int64` arithmetic, and a
  standard library that already reads JSON and CSV. The only dependency is
  `golang.org/x/text` for Unicode NFC. It is also the language James used in
  Challenge 3, so the time went into the rules, not the tools.

### Where a rule change goes

| Change | Where |
|---|---|
| A fee, block size, transit time, reference price, step or cap | the data folder only |
| A new rounding rule | `internal/pricing` (constants at the top, `Total`) |
| A new input check or reason | a constant in `engine.go` and one entry in the `inputChecks` list, in its place in the order |
| A new dated rule | a flag in `RulesFor`, read from its data file |
| A third vehicle | the choice of vehicle in `Price` and the hub in `dispatch.hub` (two places), plus the data |

### Interpretations

Where the brief can be read more than one way, the choice is recorded as I-01 …
I-26 in [`docs/requirements.md`](docs/requirements.md#13-interpretations).
James approved each one before it was coded. The ones that change answers:

- A district or ward counts as missing when it is absent, `null` or blank (I-01).
  A dimension counts as given when its key is there and is not `null` (I-03).
- TOO_HEAVY compares the chargeable weight with the hub and board of the order
  date (I-09, I-10).
- The same depot is 0 km, even for a depot that has no roads (I-13).
- The transit days stay those of the lane when the distance rule picks another
  vehicle (I-20).
- A motorbike hub missing from the board has 0 room, so the order is TOO_HEAVY.
  This only happens when the data breaks its promises (I-26).

A separate implementation, written without seeing our code, made the same
choices on its own (see [Tests and reliability](#tests-and-reliability)).

## The scale question

*Next year the sale brings 20,000,000 orders in one day, on several machines.
Which parts can run in parallel, which must keep the order of arrival, and where
does the state live?*

First, a measurement. This engine runs 1M orders in about 4.4 s on one laptop (see Performance).
Scaled linearly, 20M would take about 90 s on one core, so throughput alone does
not need several machines. The real limits are memory and availability. At the
last garbage collection of the 1M run the whole live heap was about 250 MB
(`GODEBUG=gctrace=1`), most of it the first answer for each of the 950,116
distinct ids. That grows with the number of ids, so 20M
ids would need in the order of 5 GB. One machine is also one point of failure on
the busiest day of the year. Both figures are estimates from the 1M run, not
measurements at 20M.

The rest of this section is a design. Only the single-process version is built.

**What runs in parallel.** Everything that depends only on the order and the
data runs on as many workers as we like, with the data folder copied to each:
parsing, the input checks, name normalisation, address conversion, depots, the
route (an all-pairs table for at most 63 depots, worked out once), lane, base
fee, surcharge and total. TOO_HEAVY also belongs here, because it reads only the
capacity board, not the bookings.

**What must keep the order of arrival.** Two things, each in order only within
its own key:

1. *The first answer per `order_id`.* Which occurrence comes first decides the
   answer. The order matters only among lines with the same id.
2. *Booking room per hub and day.* The pickup day of an order depends on every
   earlier order of the same hub. The order matters only among orders of the
   same hub.

No single global order of 20M orders is needed. Each key needs one ordered
stream.

**Where the state lives.**

```
 orders ─► log partitioned by hash(order_id)
             │
             ▼
     [1] first-answer store, one owner per id partition  (state: order_id → answer)
             │ first occurrence                 │ repeat: wait for the first answer,
             ▼                                  ▼ reply with duplicate: true
     [2] stateless workers: checks, addresses, route, price, TOO_HEAVY
             │ rejected: answer now ─────────────────────► back to [1], output
             │ quoted so far
             ▼
     log partitioned by booking key: region (truck) or new province (motorbike)
             │
             ▼
     [3] hub ledger, one owner per partition  (state: (vehicle, hub, day) → grams)
             │ pickup day, promised date
             ▼
           answer ─► back to [1], output
```

- **Stage [1] owns the first-answer store**, partitioned by `hash(order_id)`. Each
  partition handles its ids in the order of its log. A repeat never reaches the
  later stages: it waits for the first answer and is printed again with
  `duplicate: true`. So a repeat with different content never takes room.
- **Stage [3] owns the hub ledger**, partitioned by booking key. The key is the
  region for a truck. For a motorbike it is the province the order's hub becomes
  from the merger date. This matters because a pre-merger order can slip into
  the merged hub: a Bình Dương order picked up on 1 July books Hồ Chí Minh. A
  key of "Bình Dương" for the old hub would split one hub's day across two
  owners. Keyed by the merged province, Bình Dương and Hồ Chí Minh always share
  an owner. The arrival order of a hub is the order of its partition's log.
- **What "arrival" means across machines.** Two orders of one hub can sit in
  different `order_id` partitions, so stages [1] and [2] may hand them to the
  ledger in another order than the one in which they came in. In this design
  the order of arrival at a hub is the order of its ledger log. If the business
  needs the order of entry instead, the entry point stamps each order with a
  sequence number, and each ledger books in that order, holding an order back
  until every partition has passed its number (a watermark). That costs
  latency, so we would add it only if asked.
- **How far this parallelises.** There are at most 3 truck partitions and 34
  motorbike partitions: one sequential stream per hub group. 20M orders in a
  day are about 230 a second on average. Our whole engine, parsing and pricing
  included, ran about 230,000 orders a second on one core (1M in 4.4 s). So even
  if half of all orders went to one hub (Hồ Chí Minh on 11.11) at 100 times the
  average rate, one ledger owner would keep up. This is an estimate from the 1M
  run; we did not measure a ledger on its own.
- **Recovery.** Each owner would commit its log offset together with its state
  (store or ledger). Replaying after a crash would then neither book twice nor
  change a first answer.
- **The data folder** is read-only and copied to every worker. A new folder
  (a new fuel board) is a new version; each order uses the version in force when
  it arrived.
- **Output order.** If the line-for-line contract of `run.sh` must hold, one last
  step puts the answers back in input order by ingestion offset. Otherwise the
  answers are keyed by `order_id`.

The single-process engine is this design with every partition in one place.
The first-answer map is stage [1], `Price` is stage [2], and the `booked` map
in `dispatch` is stage [3].

## Tests and reliability

| Layer | What it checks | Evidence |
|---|---|---|
| Unit tests | each step, written before its code (the commit history shows `test(...)` before `feat(...)`) | `go test ./...` |
| Required tests | backward compatibility rules 1 and 2, a hub that fills up, a duplicate order, a route that is not the direct road | `TestBC01…`, `TestBC02…`, `TestAHubFillsUp`, `TestADuplicateOrder`, `TestShortestRouteIsNotTheDirectRoad` |
| Worked examples | the brief's 22 orders in 19 blocks | `./examples.sh`: 19/19 blocks, 22/22 lines |
| Our own data sets | other dates (roads before the merger), fees, capacities, road graphs and names; 111 lines with values worked out by hand | `testdata/`, `./datasets.sh` |
| Judge-review data sets | two data sets built by a separate AI session acting as a strict judge (merger after the roads date in one, before it in the other); 120 lines it worked out by hand | `testdata/judge-j1`, `testdata/judge-j2`, run by `./datasets.sh` and `go test` |
| Boundary table | for every date in the data: the day before, the day, the day after, and an order that slips across it | [`requirements.md` §11](docs/requirements.md#11-data-sets-we-build-the-judges-use-their-own) |
| Invariant checker | booked weight per hub and day within capacity, duplicates equal their first line, rounding, dates, key order | `cmd/check`; clean on the 1M run |
| Independent oracle | a plain Python engine written from the brief by a separate AI session that never saw our code | `./crosscheck.sh 5000 10`: 0 differing lines on 350,000 random orders over 7 data folders (all but `judge-j2`, whose fractional kg the oracle does not read), and identical output on the 1M file |
| Source checks | no data value in the code (brief numbers only at named places; 0–3 left to the data sets), no clock | `go test ./internal/codecheck` |
| Mutation checks | deliberate bugs, planted one at a time, to see whether the tests notice | `./mutate.sh`: 15/15 caught by `go test` or the cross-check. It first checks that both pass with no bug planted. Earlier, 33 bugs were planted by hand in Phases 2–4, and all were caught except two that cannot change any answer; those are recorded in the AI log, not scripted |

### Our data sets

The values in `testdata/ds-*/data/` are made up by us to break hardcoded
assumptions. They are not real fees, prices or roads. Each set copies
`provinces.json` and `regions.json` from the example data and changes the rest:

| Set | What it changes |
|---|---|
| DS-A | merger on 2025-08-15 with roads from 2025-08-10, so the distance rule starts **before** the merger; other fuel boards, listed out of order; other fees |
| DS-B | other block sizes, fees and step (4 %), and a 5 % cap that two steps pass |
| DS-C | capacity boards that change while orders slip, a retired hub, a merged hub larger than both |
| DS-D | a road graph whose shortest routes take several hops, a disconnected component, a depot with no roads, and a route of exactly one extra day |
| DS-E | the example data, with names that differ by prefix, case, spacing and NFD |
| judge-j1, judge-j2 | built by the judge-review session, not by us ([`docs/judge-review.md`](docs/judge-review.md)): other block sizes, step, cap, dates, capacities and roads, and most fees |

The mapping rows in DS-D (Hải Dương, Hậu Giang, Cà Mau, …) follow the shape of
the real 2025 merger, but they are test data, not a checked copy of it.

## Performance

`./bench.sh` on an Apple M2 Pro (16 GB), Go 1.27, `./run.sh ../load/data` on
the 1M file. Over twelve runs on three days it took 4.31–5.05 s, with a
peak resident memory of 420–476 MB. Every run printed 1,000,000 lines, and the
invariant checker found 0 violations. The latest three runs are in the demo
transcript. About half the peak is garbage-collector headroom: with `GOGC=50`
the peak is 367 MB at the same speed.

## Trade-offs and limitations

- **One sequential pass, not a pipeline.** It is the simplest design that is
  clearly correct. It is 14 times under the time limit, and the order of arrival
  is the line order. The price is that one process uses one core.
- **State in memory.** The first-answer map and the bookings last for one run,
  as the brief asks. Nothing is persisted.
- **Broken input stops the run** (I-24) instead of guessing. The brief promises
  valid lines, and a skipped line would shift every later answer.
- **The test tools reuse our loader.** The invariant checker reuses our data
  loader and input parser (and so our name normalisation), and works out hubs
  on its own. The oracle
  shares nothing with our code.
- **The oracle's isolation was set by instruction.** The separate AI session was
  told not to open our code and was given only the brief, the data and the
  worked examples. No tool enforced this.

## Challenges faced

- **Reading the brief exactly.** Many rules hinge on a few words: "on or after",
  "full 1,000 VND", "every started block", "the hub its province has on that
  day". We wrote one row per rule in [`docs/requirements.md`](docs/requirements.md)
  before any code, and recorded every reading the brief left open as an
  interpretation for James to decide.
- **Dates that move independently.** The worked examples all use one set of
  dates, so a bug that assumes the merger comes before the roads date would
  pass all of them. We found this kind of risk with our own data sets and the
  boundary table, not with the examples.
- **The slipping order.** An order priced under the old rules but picked up
  under the new hub is where the two halves of the engine meet. It is tested at
  every merger boundary we have.

## What We Learned

- Hand-worked expected values catch what self-consistent tests cannot. A second
  implementation written from the brief alone found no differences, which is
  real evidence because it shared none of our code.
- Mutation checks are the honest way to ask "would this test notice?". They
  found a gap in our random generator, which never produced a parcel that
  exactly fills a hub.
- Lessons carried over from Challenge 3 (see [`docs/plan.md`](docs/plan.md)):
  read each challenge's own rubric, and back every claim in the README with a
  command that reproduces it.

## With More Time, We Would...

- Build our own `roads.json` for all 63 provinces from map data (a creative
  bonus idea in the brief).
- Add a streaming mode that shows the scale design across processes: workers
  for stage [2] and one goroutine per hub group for stage [3].
- Fuzz `order.Parse` and `names.Normalize` with Go's built-in fuzzing.

## Working with AI

We used **Claude Code (Claude Opus 5.5)** throughout. The day-by-day record,
including every mistake the assistant made, is in
[`docs/ai-log.md`](docs/ai-log.md).

**What we gave it.** We gave it the brief, the data, the worked examples and the
season rules. We also gave it the Challenge 3 judge review, to learn from. Its
standing instructions are in [`CLAUDE.md`](CLAUDE.md), kept in the repository as
the brief asks. The main ones:

- James decides; the assistant proposes and waits.
- Tests come first, with values worked out by hand.
- No value from `data/` in the code, and no clock.
- Log every mistake.

Two separate AI sessions were started with their own prompts, kept verbatim in
[`docs/prompts/`](docs/prompts/): the one that wrote the oracle from the brief
alone, and a strict judge review the day before the Deadline
([`docs/judge-review.md`](docs/judge-review.md)).

**What it did.** It drafted the requirement matrix, the plan and the
interpretations. It wrote the tests first and then the code, built the data
sets with hand-worked values, the invariant checker, the benchmark and these
documents. It also started a separate AI session that wrote the oracle from the
brief alone.

**What James did.** James chose the language (Go), the processing model (one
sequential pass), the temporal model (independent date flags) and to work solo.
He approved the plan and each interpretation (I-01 … I-26) before it was coded,
reviewed each phase, and decided every commit.

**How we checked its work.**

- Tests used values worked out by hand from the brief, never copied from the
  engine's output.
- Every phase ended with a full test run and the worked examples.
- When tests passed on their first run, mutation checks followed.
- The independent oracle and the invariant checker covered 350,000 random
  orders and the 1M file.
- The source checks fail on a data value in the code (0 to 3 aside, which the
  data sets cover) or on a clock call.

**One mistake it made, and how we found it.** While setting up the scenario
runner, the assistant said the worked examples had 14 blocks. It wrote that
number into a test and into the plan, from memory of its own earlier summary.
The file has 19 blocks (22 orders). Its own new test failed with "want 14
blocks, got 19", and a separate script recounted the file. Since then, every
count in a test or a document is taken from the file and checked a second way.
The same habit caught a later slip: a draft of the requirements said 99
hand-worked lines where the files hold 111.
