#!/usr/bin/env bash
# Seed a demo household. Re-running is a no-op; --reset removes the database.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

bin="${BAJET_BIN:-build/bajet}"
if [[ ! -x "$bin" ]]; then
  mkdir -p build
  go build -o "$bin" ./cmd/bajet
fi

"$bin" demo seed "$@"
