#!/usr/bin/env bash
# SQLite-specific rules (PILLARS.md §4, PLAN A2/A7/A14).
#
#   1. The default DSN must keep WAL and a busy timeout.
#   2. Feature code never reads the wall clock directly; the clock is injected.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

fail=0
dsn="internal/platform/database/database.go"

if ! rg -q 'journal_mode\(WAL\)' "$dsn"; then
  printf 'check-sqlite: %s must set journal_mode(WAL)\n' "$dsn" >&2
  fail=1
fi
if ! rg -q 'busy_timeout\(' "$dsn"; then
  printf 'check-sqlite: %s must set busy_timeout\n' "$dsn" >&2
  fail=1
fi

hits="$(rg -n 'time\.Now\(' internal/features --glob '*.go' --glob '!*_test.go' || true)"
if [[ -n "$hits" ]]; then
  printf '%s\n' "feature code must take an injected clock, not time.Now:" "$hits" >&2
  fail=1
fi

if (( fail != 0 )); then
  exit 1
fi
printf 'sqlite DSN keeps WAL + busy_timeout; no time.Now in feature code\n'
