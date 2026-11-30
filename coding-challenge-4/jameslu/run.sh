#!/usr/bin/env bash
# Reads one order per line as JSON on stdin, writes one quote per line on stdout.
#
#   ./run.sh [data-folder] < orders.jsonl
#
# The data folder is resolved against the caller's working directory (I-19).
# With no argument: ./data of the caller, or else the data/ copy next to this script.
# The engine binary is built into bin/ on first use and rebuilt when the source changes.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ $# -ge 1 ]]; then
  data="$1"
elif [[ -d ./data ]]; then
  data="./data"
else
  data="$here/data"
fi

if [[ ! -d "$data" ]]; then
  echo "run.sh: data folder not found: $data" >&2
  exit 2
fi

bin="$here/bin/quote"
stale() {
  [[ ! -x "$bin" ]] && return 0
  [[ -n "$(find "$here/cmd" "$here/internal" "$here/go.mod" "$here/go.sum" "$here/vendor" \
           -newer "$bin" -print -quit 2>/dev/null || true)" ]]
}
if stale; then
  (cd "$here" && go build -o bin/quote ./cmd/quote) >&2
fi

exec "$bin" "$data"
