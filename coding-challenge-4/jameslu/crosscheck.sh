#!/usr/bin/env bash
# Diffs the engine against the independent oracle (oracle/quote.py) on random
# orders for every data folder, and runs the invariant checker on the engine's
# output.
#
#   ./crosscheck.sh [orders-per-run] [seeds]      defaults: 3000 orders, 5 seeds
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
count="${1:-3000}"
seeds="${2:-5}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
(cd "$here" && go build -o bin/quote ./cmd/quote && go build -o bin/check ./cmd/check)

# Every data folder, except testdata/judge-j2: its capacities are fractions of
# a kg (2.5), which our engine reads as whole grams but the oracle rejects at
# load (oracle/NOTES.md, item 25), so the two cannot be compared there.
folders=("$here/data" "$here/../load/data")
for d in "$here"/testdata/*/data; do
  [[ "$d" == */judge-j2/data ]] || folders+=("$d")
done

status=0
for data in "${folders[@]}"; do
  name="$(basename "$(dirname "$data")")/$(basename "$data")"
  for seed in $(seq 1 "$seeds"); do
    python3 -I "$here/testdata/gen_orders.py" "$data" "$count" "$seed" > "$work/in"
    "$here/bin/quote" "$data" < "$work/in" > "$work/engine"
    python3 -I "$here/oracle/quote.py" "$data" < "$work/in" > "$work/oracle"
    if ! cmp -s "$work/engine" "$work/oracle"; then
      status=1
      n="$(diff "$work/engine" "$work/oracle" | grep -c '^<' || true)"
      echo "DIFF $name seed $seed: $n lines differ; first:"
      diff "$work/engine" "$work/oracle" | head -4 | cut -c1-400
      line="$(diff "$work/engine" "$work/oracle" | head -1 | sed 's/[^0-9].*//')"
      echo "  input: $(sed -n "${line}p" "$work/in")"
      mkdir -p "$here/bin/diffs" && cp "$work/in" "$here/bin/diffs/$(echo "$name" | tr / -)-$seed.jsonl"
    fi
    if ! "$here/bin/check" "$data" "$work/in" "$work/engine" > "$work/check"; then
      status=1
      echo "CHECK $name seed $seed:"; head -5 "$work/check"
    fi
  done
  echo "done $name: $seeds x $count orders; last: $(tail -1 "$work/check")"
done
exit $status
