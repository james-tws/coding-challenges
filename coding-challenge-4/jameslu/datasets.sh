#!/usr/bin/env bash
# Runs the worked examples and every data set under testdata/ against run.sh.
#   ./datasets.sh
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
status=0
echo "== worked examples"
"$here/examples.sh" || status=1
for file in "$here"/testdata/*/scenarios.json; do
  dir="$(dirname "$file")"
  set_name="$(basename "$dir")"
  data="$dir/data"
  [ -d "$data" ] || data="$here/data"
  echo "== $set_name"
  "$here/examples.sh" "$file" "$data" | grep -v '^PASS' || status=1
done
exit $status
