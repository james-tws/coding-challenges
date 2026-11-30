# Instructions for the AI assistant

This folder is James Lu's submission for Coding Challenge #4 (Merger Day quote
engine). The brief is `../README.md`. These instructions are part of the
submission: the brief asks us to keep the files we gave the assistant.

## Roles

- **James decides.** Design choices, interpretations of the brief and what gets
  committed are James's calls. The assistant proposes, with reasons, and waits.
- **The assistant implements and checks**, test first, and says plainly what it
  has not verified.
- Chat with James in Vietnamese. Write code, docs and commit messages in English.

## Source of truth

1. `../README.md` (the brief). Re-read the relevant section before writing a rule.
2. `docs/requirements.md`. Every rule has a row and a test. Before coding a rule,
   find its row; if it has none, add one and tell James. Update the row's status
   (`planned` → `red` → `green`) in the same commit as the test or the code.
3. Interpretations (`I-xx` in the matrix) are coded only after James approves them.
   A new ambiguity becomes a new `I-xx` row, not a silent choice.

## Rules for the code

- **No value from `../data/` in the code.** Fees, block sizes, fuel settings,
  regions, capacities, roads, the merger date and the roads date are read from the
  data folder. Lane names and reason codes come from the brief and may be constants.
- **Never read the system clock** in the engine. The order date chooses the rules.
- **Money and weights are whole numbers.** No floating point anywhere in pricing.
  Round only where 2.2 says: volume up, surcharge down, total half up to 1,000.
- **One function each** for: name normalisation, "latest board on or before a
  date", shortest route. Pricing steps (lane, chargeable weight, base, surcharge,
  total) are separate functions.
- Data is loaded once per run. Distances are cached per depot pair. Input is read
  and output written one line at a time, buffered.
- Prefer the simplest design that is obviously correct. The engine is a single
  sequential pass with its state (hub bookings, first output per `order_id`) in
  one place.
- Design for the live rule change: a new fee, rounding, reason code or vehicle
  should touch one place.

## Workflow

- **Test first.** Commit the failing test (`test(...)`), then the code that makes
  it pass (`feat(...)` / `fix(...)`). Do not merge the two into one commit.
- A test that proves a rule uses values worked out by hand from the brief, not
  values copied from the engine's own output.
- After every change, run the full test suite and the worked examples. Report the
  actual result, including failures.
- Before saying a rule is done, also check it against at least one data set with
  values different from `../data/` (requirements §11).
- Do not commit, push or open a PR unless James asks.

## Logging AI work

Keep `docs/ai-log.md` current as the work happens, not at the end:

- what James asked for and what the assistant produced;
- how it was checked (tests, hand calculation, review by James, independent
  reviewer);
- **every mistake the assistant made**, how it was found, and what changed.
  Record mistakes honestly, including small ones and wrong advice.

## Before the Deadline

- One day before the Deadline, a fresh AI session that has not seen this
  conversation reviews the submission as the judge would: the brief's rubric in
  hand, trying to break the engine with its own data and orders. Its findings are
  fixed before the Deadline.
- Never give James a predicted score.
