# Demo transcript

The output of every check in the README, run on 2026-12-13 on an Apple M2 Pro
(16 GB) from the `jameslu/` folder. Each block shows the command and its full
output, unedited except where marked. Regenerate any block by running its
command.

## Toolchain

```console
$ go version
go version go1.27.3 darwin/arm64
(exit 0)
```

```console
$ python3 --version
Python 3.9.6
(exit 0)
```

## Unit tests, scenario sets and source checks

```console
$ go vet ./... && go test -count=1 ./...
?   	mergerday/cmd/check	[no test files]
ok  	mergerday/cmd/quote	0.863s
?   	mergerday/cmd/scenario	[no test files]
ok  	mergerday/internal/check	0.806s
ok  	mergerday/internal/codecheck	0.801s
ok  	mergerday/internal/dataset	0.868s
ok  	mergerday/internal/date	0.782s
ok  	mergerday/internal/engine	0.833s
ok  	mergerday/internal/names	0.782s
ok  	mergerday/internal/num	0.777s
ok  	mergerday/internal/order	0.784s
ok  	mergerday/internal/pricing	0.781s
ok  	mergerday/internal/quote	0.816s
ok  	mergerday/internal/route	0.554s
ok  	mergerday/internal/scenario	0.486s
(exit 0)
```

## The 22 worked examples through run.sh

```console
$ ./examples.sh
PASS order-0001
PASS order-0002
PASS order-0003
PASS order-0004
PASS order-0005
PASS order-0006
PASS order-0011 to 0013
PASS order-0015
PASS order-0016 and 0017
PASS order-0007
PASS order-0008
PASS order-0009
PASS order-0010
PASS order-0014
PASS order-0018
PASS order-0019
PASS order-0020
PASS order-0021
PASS order-0022

19/19 blocks pass, 22/22 lines match
(exit 0)
```

## Every scenario set through run.sh

PASS lines are left out by the `grep`; any failing block would be printed with its differing fields. `judge-j1` and `judge-j2` are the data sets of the pre-deadline judge review.

```console
$ ./datasets.sh | grep -v '^PASS'
== worked examples

19/19 blocks pass, 22/22 lines match
== boundaries

7/7 blocks pass, 30/30 lines match
== ds-a

20/20 blocks pass, 33/33 lines match
== ds-b

8/8 blocks pass, 9/9 lines match
== ds-c

2/2 blocks pass, 15/15 lines match
== ds-d

2/2 blocks pass, 12/12 lines match
== ds-e

3/3 blocks pass, 12/12 lines match
== judge-j1

11/11 blocks pass, 106/106 lines match
== judge-j2

1/1 blocks pass, 14/14 lines match
(exit 0)
```

## Engine vs the independent oracle on random orders, with the invariant checker

`crosscheck.sh` prints a `DIFF` line for any output line where the engine and the
oracle differ, and a `CHECK` line for any invariant violation. Neither appears.
It skips `judge-j2`, whose fractional kg the oracle does not read.

```console
$ ./crosscheck.sh 5000 10
done jameslu/data: 10 x 5000 orders; last: 5000 lines: 2772 quoted, 1962 rejected, 266 duplicates; 521 hub-days; 0 violations
done load/data: 10 x 5000 orders; last: 5000 lines: 2860 quoted, 1884 rejected, 256 duplicates; 676 hub-days; 0 violations
done ds-a/data: 10 x 5000 orders; last: 5000 lines: 2074 quoted, 2697 rejected, 229 duplicates; 556 hub-days; 0 violations
done ds-b/data: 10 x 5000 orders; last: 5000 lines: 2772 quoted, 1962 rejected, 266 duplicates; 521 hub-days; 0 violations
done ds-c/data: 10 x 5000 orders; last: 5000 lines: 2205 quoted, 2530 rejected, 265 duplicates; 667 hub-days; 0 violations
done ds-d/data: 10 x 5000 orders; last: 5000 lines: 2603 quoted, 2155 rejected, 242 duplicates; 550 hub-days; 0 violations
done judge-j1/data: 10 x 5000 orders; last: 5000 lines: 987 quoted, 3751 rejected, 262 duplicates; 358 hub-days; 0 violations
(exit 0)
```

## The 1M load test

```console
$ ./bench.sh '' '' 3
machine: Darwin arm64; orders: 1000000 lines in bin/orders-1m.jsonl
run 1: 4.60 s wall, 420 MB peak
run 2: 4.75 s wall, 469 MB peak
run 3: 4.77 s wall, 426 MB peak
output: 1000000 lines
1000000 lines: 940437 quoted, 9679 rejected, 49884 duplicates; 49 hub-days; 0 violations
(exit 0)
```

## Mutation check

Each line is one deliberate bug, planted alone, then `go test ./...` and a short
cross-check. The script first checks that both pass with no bug planted.
Mutation 15 cannot change any answer, so only the source check catches it.

```console
$ ./mutate.sh
 1  capacity board of the order date, not of the pickup day go test: FAIL  crosscheck: FAIL  caught
 2  no new hub after the merger                             go test: FAIL  crosscheck: FAIL  caught
 3  nothing booked                                          go test: FAIL  crosscheck: FAIL  caught
 4  cap ignored                                             go test: FAIL  crosscheck: FAIL  caught
 5  dot after a prefix kept                                 go test: FAIL  crosscheck: FAIL  caught
 6  Dijkstra keeps the longer path                          go test: FAIL  crosscheck: FAIL  caught
 7  merger a day late                                       go test: FAIL  crosscheck: FAIL  caught
 8  distance rule starts on the merger date                 go test: FAIL  crosscheck: FAIL  caught
 9  extra days rounded up                                   go test: FAIL  crosscheck: FAIL  caught
10  motorbike limit exclusive                               go test: FAIL  crosscheck: FAIL  caught
11  total rounded half down                                 go test: FAIL  crosscheck: FAIL  caught
12  exact fill is TOO_HEAVY                                 go test: FAIL  crosscheck: FAIL  caught
13  a day cannot be filled exactly                          go test: FAIL  crosscheck: FAIL  caught
14  a data number (first_block_g) in the code               go test: FAIL  crosscheck: FAIL  caught
15  the engine imports time                                 go test: FAIL  crosscheck: pass  caught

15/15 mutations caught
(exit 0)
```

## Test before code in the history

Every `feat(...)` or `fix(...)` commit follows the `test(...)` commit for the same package, and the test commit was seen failing first. `feat(bench)` is a measuring script with no unit test of its own; it runs the invariant checker on its output. `test(datasets)`, `test(oracle)` and `test(mutate)` add tests only.

```console
$ git log --reverse --format='%h %s' -- . | grep -E ' (test|feat|fix)\('
acca760 test(scenario): compare quote lines field by field and load scenario files
5de8b78 feat(scenario): scenario runner and examples.sh
21aed43 test(date): parse, format and add calendar days
8995149 feat(date): calendar day type with no clock
8232cd7 test(num): exact whole-number parsing and saturating arithmetic
c3f5f1e feat(num): exact JSON number reader without floating point
cc48ebd test(names): one normalisation for every name
e92f8f0 feat(names): NFC, spaces, case and one leading prefix
b5b6492 test(dataset): latest board on or before a date, loading and checking a data folder
504da4f feat(dataset): dated boards and a checked data loader
48df35e test(order): parse an input line, weight and dimension rules
f7c4a7e feat(order): parse an input line without deciding any check
f94ddd6 test(quote): output line in the brief's layout
b5c9a78 feat(quote): write the output line with fixed key order
1e039c6 test(pricing): lane, chargeable weight, base fee, surcharge and total by hand
0a52df6 feat(pricing): pricing steps as pure functions
8cbfe8f test(route): shortest route that is not the direct road, no route, cache per pair
6e325f4 feat(route): Dijkstra over two-way roads with a per-pair cache
214433b test(engine): rule set by order date, ordered checks, addresses and distance rule
1c652aa feat(engine): rule set, input and mapping checks, route and price
88d5353 test(engine): TOO_HEAVY, pickup day, duplicates and backward compatibility
4502004 feat(engine): dispatch per hub and day and first answer per order_id
9c8e153 test(quote-cmd): stdin to stdout one line at a time
e4d50a2 feat(quote-cmd): wire the engine to stdin and stdout
e571827 test(datasets): DS-A to DS-E and boundary scenarios with hand-worked values
82d1732 test(check): invariants over a run, hub capacity per day
df76e0f feat(check): invariant checker and its command
e9f1f78 test(codecheck): no data value in the code, no clock
16d2bd2 test(oracle): independent oracle, random orders and cross-check script
5d2903d feat(bench): 1M load test with timing, peak memory and invariant check
7b91dbd test(codecheck): allow brief numbers only at named places
43aeba2 fix(pricing): name the percent divisor
5524afb test(datasets): the judge review's data sets J1 and J2
7c9e812 test(mutate): scripted mutation check with a clean baseline
(exit 0)
```
