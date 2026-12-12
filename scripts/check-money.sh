#!/usr/bin/env bash
# Money never becomes a float and never stays a bare int64 in generated SQL.
#
# Two rules, both mechanical:
#   1. A migration column whose name says money may not use a floating type.
#   2. A sqlc struct field named *_minor must be money.Amount, not int64.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

fail=0

float_columns="$(
  find db/migrations -name '*.sql' -print0 |
    xargs -0 -r awk '
      tolower($0) ~ /_(minor|amount|balance)[a-z0-9_]*[[:space:]]+(real|float|double)/ {
        printf "%s:%d: %s\n", FILENAME, FNR, $0
      }
    '
)"
if [[ -n "$float_columns" ]]; then
  printf '%s\n' "money columns must be INTEGER, not floating point:" "$float_columns" >&2
  fail=1
fi

mapfile -t sqlc_dirs < <(find internal -type d -name sqlc)
if [[ ${#sqlc_dirs[@]} -eq 0 ]]; then
  printf 'check-money: no generated sqlc packages found\n' >&2
  exit 1
fi

raw_fields="$(rg -n '\b[A-Za-z0-9_]*Minor\s+int64\b' "${sqlc_dirs[@]}" --glob '*.go' || true)"
if [[ -n "$raw_fields" ]]; then
  printf '%s\n' "sqlc fields named *Minor must use money.Amount:" "$raw_fields" >&2
  printf '%s\n' "Add a per-column override in sqlc.yaml." >&2
  fail=1
fi

if (( fail != 0 )); then
  exit 1
fi
printf 'money columns are integer and sqlc keeps money.Amount (%d packages)\n' "${#sqlc_dirs[@]}"
