#!/usr/bin/env bash
# The 11.11 load test (README 2.8.2): times ./run.sh on the 1M orders, reports
# peak memory, counts the output lines and runs the invariant checker on them.
#
#   ./bench.sh [orders.jsonl] [data-folder] [runs]
#
# Defaults: ../load/orders-1m.jsonl (unzipped into bin/ from the .gz if it is
# not there), ../load/data, 1 run. The engine is built before the clock starts.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
load="$here/../load"
orders="${1:-}"
data="${2:-$load/data}"
runs="${3:-1}"

if [[ -z "$orders" ]]; then
  if [[ -f "$load/orders-1m.jsonl" ]]; then
    orders="$load/orders-1m.jsonl"
  else
    orders="$here/bin/orders-1m.jsonl"
    if [[ ! -f "$orders" ]]; then
      mkdir -p "$here/bin"
      echo "unzipping $load/orders-1m.jsonl.gz into bin/" >&2
      gunzip -c "$load/orders-1m.jsonl.gz" > "$orders.tmp" && mv "$orders.tmp" "$orders"
    fi
  fi
fi

"$here/run.sh" "$data" < /dev/null                     # build now, not inside the timing
(cd "$here" && go build -o bin/check ./cmd/check)
out="$here/bin/quotes-bench.jsonl"

if /usr/bin/time -l true 2>/dev/null; then timeflag=-l    # macOS: max resident set size in bytes
else timeflag=-v; fi                                     # GNU time: in kilobytes

echo "machine: $(uname -sm); orders: $(wc -l < "$orders" | tr -d ' ') lines in ${orders#"$here"/}"
for run in $(seq 1 "$runs"); do
  start=$(date +%s.%N 2>/dev/null || date +%s)
  /usr/bin/time "$timeflag" "$here/run.sh" "$data" < "$orders" > "$out" 2> "$here/bin/time.txt"
  end=$(date +%s.%N 2>/dev/null || date +%s)
  if [[ "$timeflag" == -l ]]; then
    peak_mb=$(awk '/maximum resident set size/ {printf "%d", $1/1048576}' "$here/bin/time.txt")
  else
    peak_mb=$(awk -F: '/Maximum resident set size/ {printf "%d", $2/1024}' "$here/bin/time.txt")
  fi
  printf 'run %d: %.2f s wall, %s MB peak\n' "$run" "$(echo "$end - $start" | bc)" "$peak_mb"
done

echo "output: $(wc -l < "$out" | tr -d ' ') lines"
"$here/bin/check" "$data" "$orders" "$out" | tail -1
