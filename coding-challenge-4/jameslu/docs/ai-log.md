# AI log

How James worked with the AI assistant (Claude Code, Claude Opus 5.5) on this
challenge. Entries are written as the work happens. The README's "AI Tools Used"
section is a summary of this file.

## What the assistant was given

- The brief (`../README.md`), the example data and the worked examples.
- The season README (rules, scoring, bonuses).
- The lessons from Challenge 3: the judge's review of our submission and the
  leaderboard.
- The instruction file [`../CLAUDE.md`](../CLAUDE.md).

## Entries

| Date | Asked | Assistant did | James did | How it was checked |
|---|---|---|---|---|
| 2026-11-20 | Plan for Challenge 4 that avoids the Challenge 3 mistakes | Read the brief and the Challenge 3 review; proposed a plan | Chose to start with the requirement matrix | — |
| 2026-11-20 | Requirement matrix and instruction file before any code | Wrote `docs/requirements.md` (one row per rule, edge cases, interpretations, data sets to build) and `CLAUDE.md` | Reviews every row against the brief | Pending James's review |
| 2026-12-01 | Read the brief, discuss the architecture, take lessons from Challenge 3, write a step-by-step plan | Re-read the brief, data, 22 worked examples and the 1M load file (all dated 2025-11-11, ~5 % duplicate ids, ~50 % new-format addresses); summarised the Challenge 3 review; proposed options with a recommendation; added I-19 … I-22; wrote `docs/plan.md` | Chose Go, one sequential pass, a rule set with independent date flags, solo with James presenting | Interpretations I-20 and I-21 checked against worked examples 0019 and 0016/0017 by hand; plan pending James's approval |
| 2026-12-01 | Approve the plan and I-01 … I-22; start Phase 0 | `go.mod` (Go 1.22 floor), `data/` copy, `run.sh` (I-19 path rules, rebuilds `bin/quote` when source changes), skeleton `cmd/quote`, scenario runner (`internal/scenario`, `cmd/scenario`, `examples.sh`). Tests for the runner written first and seen failing (build error), then the runner. Vendoring `x/text` moved to step 1.1, because `go mod tidy` drops a module nothing imports yet | Approved the plan and the interpretations | `go vet`, `go test ./...` pass; `./examples.sh` reports 0/19 blocks, exit 1 (expected red); runner checked by hand with fake engines: a `36000.0` total and a wrong date are both reported per field, a correct line passes with exit 0, an engine error is reported; `run.sh` works from another directory and rejects a missing data folder with exit 2 |
| 2026-12-01 | Phase 1: primitives | Tests first for `date`, `num`, `names`, `dataset` (boards + loader), `order`, `quote`; all seen failing (build errors), then the code. Exact JSON number reader (no float, saturates beyond int64); loader checks broken data (I-18); `x/text` pinned to v0.22.0 because v0.44.0 needs Go 1.26 and would have raised our Go floor; vendored. Proposed I-23 (output layout) | Asked for Phase 1; approved I-23 | `go vet`, `go test ./...` pass, also offline with `GOPROXY=off`; every broken-data case checked to fail for its own reason (error text read, not only "an error"); loader also run on `../load/data`; test values from the brief's worked examples, not from engine output |
| 2026-12-01 | Phase 2: pricing steps | Tests first for `Lane`, `Chargeable`, `Base`, `Surcharge`, `Total` with values worked out by hand from the brief and worked examples 0001–0021, plus data sets with other block sizes, step and cap; seen failing (build error), then `internal/pricing`. The brief's fixed rules (volume ÷ 5, 1,000 VND step, 1,000 VND rounding) are named constants in one place | Asked for Phase 2 | `go vet`, `go test ./...` pass. Mutation check by hand: 7 deliberate bugs (total truncated, surcharge rounded to nearest, step off by one, first-block boundary, weight ignored, unit ignored, cap ignored); 6 caught. The surviving one (`<=` → `<` at the first block) gives the same result, because 0 extra grams make 0 started blocks, so it is not a gap in the tests |
| 2026-12-01 | Phase 3: rule set, checks, addresses, route | Tests first for `route` (shortest route, required "not the direct road" case, no route, cache per pair) and `engine.Price` (rule-set flags at every data date, the ordered input checks, mapping checks `from` then `to`, distance rule, roads **before** the merger via a rewritten `roads.json`); seen failing, then `internal/route` (Dijkstra + cache) and `internal/engine` (`RulesFor`, an ordered list of input checks, `resolve`, `Price`). Expected values worked out by hand, including the 1,630 km route of order-0021 hop by hop | Asked for Phase 3 | All tests pass. They passed on the first run, so a mutation check followed: 13 deliberate bugs (date boundaries, motorbike limit, check order, depot, ward vs district, fuel of the wrong vehicle, extra days rounded up, `to` unchecked, Dijkstra order, cache direction); 12 caught. The survivor swaps `from` and `to` for the lane, which is symmetric, so it changes nothing |

## Mistakes the assistant made

| Date | Mistake | How it was found | What changed |
|---|---|---|---|
| 2026-11-20 | In the first plan it said prefixes must be tried longest first (`Thị xã` before `TX`) | While writing the matrix, it checked every pair of prefixes: because a prefix only counts when a dot or space follows, no prefix can match where a longer one should, so the order does not matter | Interpretation I-05; a normalisation test will cover each pair |
| 2026-12-01 | Said the worked examples have 14 blocks and wrote that number into the runner test and the plan; the file has 19 blocks (22 orders) | The new test `TestLoadWorkedExamples` failed with "want 14 blocks, got 19"; recounted the file with a separate script | Test and plan corrected to 19. Lesson: a count in a test comes from the file, checked by a second means, not from memory of an earlier summary |
| (Challenge 3) | Advised that real infrastructure is penalised, based on Challenge 2; the Challenge 3 winner used Postgres, Redpanda and Redis | Reading the Challenge 3 leaderboard | The assistant now reads each challenge's own rubric instead of carrying over the last one |
