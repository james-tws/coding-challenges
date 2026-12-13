#!/usr/bin/env bash
# Mutation check: plants one deliberate bug at a time in the engine and asks
# whether the tests notice. A bug is "caught" when `go test ./...` or the
# cross-check against the oracle fails with it in place.
#
#   ./mutate.sh            # every mutation, about 15 minutes (the cross-check is the slow part)
#   ./mutate.sh 3 12       # only mutations 3 and 12
#
# Each mutation replaces one exact piece of code (which must occur exactly
# once in its file), so the list does not depend on line numbers. The file is
# restored after each run, and on exit whatever happens. Needs Python 3.9+.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
backup="$(mktemp -d)"
restore() {
  if [[ -n "${current:-}" && -f "$backup/file" ]]; then cp "$backup/file" "$current"; fi
  current=""
}
trap 'restore; rm -rf "$backup"' EXIT

# number | file | code to replace | replacement | what the bug is
mutations=(
  '1|internal/engine/dispatch.go|e.capacity(s.vehicle, s.hub, day)-|e.capacity(s.vehicle, s.hub, orderDate)-|capacity board of the order date, not of the pickup day'
  '2|internal/engine/dispatch.go|if day >= e.data.Mapping.Date {|if false {|no new hub after the merger'
  '3|internal/engine/dispatch.go|e.booked[s] += p.ChargeableG|_ = s|nothing booked'
  '4|internal/pricing/pricing.go|, fees.CapPercent)|, 1<<30)|cap ignored'
  '5|internal/names/names.go|". "|" "|dot after a prefix kept'
  '6|internal/route/route.go|next < d|next > d|Dijkstra keeps the longer path'
  '7|internal/engine/engine.go|Merged:     day >= e.data.Mapping.Date|Merged:     day > e.data.Mapping.Date|merger a day late'
  '8|internal/engine/engine.go|DistanceOn: day >= e.data.Roads.Date|DistanceOn: day >= e.data.Mapping.Date|distance rule starts on the merger date'
  '9|internal/engine/price.go|int(km / e.data.Roads.ExtraDayKm)|int((km + e.data.Roads.ExtraDayKm - 1) / e.data.Roads.ExtraDayKm)|extra days rounded up'
  '10|internal/engine/price.go|km <= e.data.Roads.MotorbikeMaxKm|km < e.data.Roads.MotorbikeMaxKm|motorbike limit exclusive'
  '11|internal/pricing/pricing.go|TotalRoundsVND/2|TotalRoundsVND/2-1|total rounded half down'
  '12|internal/engine/dispatch.go|p.ChargeableG > e.capacity|p.ChargeableG >= e.capacity|exact fill is TOO_HEAVY'
  '13|internal/engine/dispatch.go|p.ChargeableG <= e.capacity|p.ChargeableG < e.capacity|a day cannot be filled exactly'
  '14|internal/pricing/pricing.go|if chargeableG <= fees.FirstBlockG {|if chargeableG <= 1000 {|a data number (first_block_g) in the code'
  '15|internal/engine/engine.go|import (|import (\n\t_ "time"|the engine imports time'
)

replace() { # file old new: replace the one occurrence of old with new
  python3 -I - "$1" "$2" "$3" <<'EOF'
import sys
path, old, new = sys.argv[1], sys.argv[2], sys.argv[3].replace("\\n", "\n").replace("\\t", "\t")
src = open(path, encoding="utf-8").read()
n = src.count(old)
if n != 1:
    sys.exit(f"{path}: the code to replace occurs {n} times, not once: {old!r}")
open(path, "w", encoding="utf-8").write(src.replace(old, new))
EOF
}

# Without a planted bug both layers must pass, or no result below means anything.
go test -count=1 ./... >/dev/null 2>&1 || { echo "go test fails with no mutation: fix that first" >&2; exit 2; }
./crosscheck.sh 1500 2 >/dev/null 2>&1 || { echo "crosscheck.sh fails with no mutation: fix that first" >&2; exit 2; }

selected=" $* "
caught=0
total=0
for m in "${mutations[@]}"; do
  IFS='|' read -r num file old new what <<<"$m"
  if [[ $# -gt 0 && "$selected" != *" $num "* ]]; then continue; fi
  total=$((total + 1))
  current="$file"
  cp "$file" "$backup/file"
  replace "$file" "$old" "$new"
  tests=pass
  go test -count=1 ./... >/dev/null 2>&1 || tests=FAIL
  cross=pass
  ./crosscheck.sh 1500 2 >/dev/null 2>&1 || cross=FAIL
  restore
  verdict="NOT CAUGHT"
  if [[ $tests == FAIL || $cross == FAIL ]]; then verdict=caught; caught=$((caught + 1)); fi
  printf '%2s  %-55s go test: %-4s  crosscheck: %-4s  %s\n' "$num" "$what" "$tests" "$cross" "$verdict"
done
echo
echo "$caught/$total mutations caught"
[[ $caught -eq $total ]]
