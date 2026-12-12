#!/usr/bin/env bash
# Generated SQL is committed so `go build` works without running a generator.
# This gate regenerates into the working tree and fails when the checked-in
# output changed, so the queries reviewed in a pull request are the queries
# that ship.
#
# The comparison is taken against a snapshot rather than HEAD: the repository
# may have no commits yet, and a gate that only works after a commit would
# block the first verified change.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

snapshot="$(mktemp -d)"
trap 'rm -rf "$snapshot"' EXIT

mapfile -t generated < <(
  printf 'db/schema.sql\n'
  find internal -type d \( -name sqlc -o -name sqlcprobe \) -print
)

for path in "${generated[@]}"; do
  mkdir -p "$snapshot/$(dirname "$path")"
  cp -R "$path" "$snapshot/$path"
done

go run ./cmd/schema
go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate

fail=0
for path in "${generated[@]}"; do
  if ! diff -r "$snapshot/$path" "$path"; then
    fail=1
  fi
done

if (( fail != 0 )); then
  printf 'check-sqlc: generated SQL is stale; run "just sqlc-generate" and commit the result\n' >&2
  exit 1
fi

printf 'sqlc output is current\n'
