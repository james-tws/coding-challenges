#!/usr/bin/env bash
# Runs a scenario file against run.sh, each block from empty hubs, and diffs
# every field of every line.
#
#   ./examples.sh [scenario-file] [data-folder]
#
# Defaults: ../examples/worked-examples.json and the data/ copy next to this script.
# Paths given as arguments are resolved against the caller's working directory.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
scenario_file="${1:-$here/../examples/worked-examples.json}"
data="${2:-$here/data}"

(cd "$here" && go build -o bin/scenario ./cmd/scenario) >&2
exec "$here/bin/scenario" "$scenario_file" "$here/run.sh" "$data"
