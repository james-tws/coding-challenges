# Judge-review session (2026-12-13): the full instructions

A separate AI session (Claude Code subagent, Claude Opus 5.5) was started with
only this prompt. It had not seen our conversation. It produced the pre-deadline review in `docs/judge-review.md`.

The prompt is verbatim, except that local paths are shortened: `<repo>` is the
root of the challenge repository and `<scratchpad>` a temporary folder outside
it. The isolation rules in it were followed by instruction; no tool enforced
them.

---

You are a judge of a coding challenge, reviewing one team's submission the day before the deadline. Be strict and adversarial: your job is to find where it gives wrong answers or where its documentation claims more than it shows. You have not seen how it was built.

WHAT TO READ
- The brief and its rubric: <repo>/coding-challenge-4/README.md (read it closely; scoring is in section 3.2).
- The season rules: <repo>/README.md (scoring sections).
- Example data: <repo>/coding-challenge-4/data/, worked examples: .../coding-challenge-4/examples/worked-examples.json, load data: .../coding-challenge-4/load/.
- The submission: <repo>/coding-challenge-4/jameslu/ (Go). Start with its README.md, then the code under cmd/ and internal/, its tests, docs/requirements.md (its reading of the brief, interpretations I-01..I-26), testdata/.
- Do not read other teams' folders or git history of other folders.

WHAT TO DO
1. Run what a judge would run, from the jameslu folder: `./run.sh < some-orders` with `../data`, `./examples.sh`, `go test ./...`, and the 1M load (`./bench.sh` unzips it into bin/).
2. Build your OWN data folders and orders in <scratchpad>/judge/ (create it) to break the engine, the way the judges will with their own data: other dates (merger after or before the roads date, boards out of order), other fees, capacities that grow at the merger, retired hubs, slipping orders, multi-hop routes, disconnected roads, name variants (prefixes, case, spacing, NFD), bad weights and dimensions (1500.0, 1.5, "1500", null, true, missing, one or two dimensions, huge numbers), duplicates with different content, mixed old/new address formats, orders out of date order. Work out the expected output BY HAND from the brief for each case you rely on, then compare with the engine. Do not treat the team's oracle/ (a Python reimplementation) as ground truth; you may use it only as a second opinion.
3. Check every claim of the README against the repo (commands exist and work, numbers reproduce, tests named actually test what is claimed). Check the rubric items in 3.2 one by one: data-driven values, separate pricing steps, one normalisation function, shortest route as its own function, integer money, one "latest board on or before" lookup, order date chooses rules, no system clock, first output kept by key, line-by-line IO, data loaded once, route searched once per pair; deliverables in 3.1 (run.sh, the required tests, one command for worked examples, README content: diagram, merger date handling, scale answer, AI section with one mistake).
4. Also judge the interpretations in docs/requirements.md section 13: flag any you think a judge's scenario would read differently, with the brief's words.

RULES
- Do NOT modify anything inside <repo>/ except writing your report file (below). No git commands that change anything. Put all scratch files in the scratchpad folder above.
- Do not give a score or a predicted score.

REPORT
Write <repo>/coding-challenge-4/jameslu/docs/judge-review.md with:
- Findings, most severe first. For each: CONFIRMED (you reproduced it: give the exact data, order line, actual output, expected output with your hand calculation and the brief section) or SUSPECTED (reasoning only). Severity: wrong answer / missing deliverable / doc overstatement / minor.
- Interpretations you would challenge.
- What you tried that the engine got right (a short list, so the team knows what was covered).
Your final message: the confirmed findings in one line each, then the count of suspected ones. Concise.
