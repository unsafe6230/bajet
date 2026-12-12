#!/usr/bin/env bash
# Reachable-vulnerability gate (PILLARS.md §5).
#
# govulncheck has no exclude flag, so the allow-list lives in
# scripts/audit-allowlist-go.txt. Every entry there must have a recorded
# deviation in PILLARS.md, and an advisory that is not listed fails the gate.
set -uo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

allowlist="scripts/audit-allowlist-go.txt"
if [[ ! -f "$allowlist" ]]; then
  printf 'check-vuln: missing %s\n' "$allowlist" >&2
  exit 1
fi
mapfile -t allowed < <(grep -vE '^[[:space:]]*(#|$)' "$allowlist" | awk '{print $1}')

output="$(go run golang.org/x/vuln/cmd/govulncheck@latest ./... 2>&1)"
status=$?

if (( status == 0 )); then
  printf 'check-vuln: no reachable vulnerabilities\n'
  exit 0
fi

if ! printf '%s\n' "$output" | grep -q 'Your code is affected'; then
  # Not a finding: the scan itself failed (database, network, build).
  printf '%s\n' "$output"
  exit 1
fi

unexpected=0
while IFS= read -r id; do
  [[ -z "$id" ]] && continue
  if ! printf '%s\n' "${allowed[@]}" | grep -qx "$id"; then
    printf 'check-vuln: %s is reachable with no recorded deviation\n' "$id"
    unexpected=1
  fi
done < <(printf '%s\n' "$output" |
  grep -oE 'Vulnerability #[0-9]+: GO-[0-9]{4}-[0-9]+' |
  sed 's/.*: //' | sort -u)

if (( unexpected )); then
  printf '%s\n' "$output"
  exit 1
fi
printf 'check-vuln: only recorded deviations are reachable\n'
