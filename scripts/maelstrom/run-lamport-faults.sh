#!/usr/bin/env bash
set -euo pipefail

if [[ -z "${MAELSTROM_BIN:-}" ]]; then
  echo "MAELSTROM_BIN is required for Maelstrom integration runs." >&2
  exit 1
fi

run_dir="$(mktemp -d)"
bin_path="$run_dir/lamport-node"

trap 'rm -rf "$run_dir"' EXIT

go build -o "$bin_path" ./exercises/lamport/cmd/node

export LAMPORT_SNAPSHOT_DIR="$run_dir/snapshots"

"$MAELSTROM_BIN" test \
  -w broadcast \
  --bin "$bin_path" \
  --node-count 5 \
  --time-limit 15 \
  --rate 40 \
  --latency 100 \
  --log-stderr

go run ./exercises/lamport/cmd/checker --run-dir "$LAMPORT_SNAPSHOT_DIR"
