#!/usr/bin/env bash
# Frontend dependency gate (PILLARS.md §5).
#
# `bun audit` fails on every advisory, including moderate and low findings that
# only exist inside the build toolchain and never reach a running server. A gate
# that can never be green gets ignored, so this script keeps the rule sharp:
#
#   * anything high or critical fails, always;
#   * anything not recorded in scripts/audit-allowlist-bun.txt fails;
#   * entries in that allow-list that are gone also fail, so it cannot rot.
#
# Every allow-listed advisory needs a recorded deviation in PILLARS.md.
set -uo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

allowlist="scripts/audit-allowlist-bun.txt"
if [[ ! -f "$allowlist" ]]; then
  printf 'check-bun-audit: missing %s\n' "$allowlist" >&2
  exit 1
fi
mapfile -t allowed < <(grep -vE '^[[:space:]]*(#|$)' "$allowlist" | awk '{print $1}')

json="$(bun audit --json 2>/dev/null | grep -E '^\{' | head -1)"
if [[ -z "$json" ]]; then
  printf 'check-bun-audit: bun audit produced no JSON; the scan itself failed\n' >&2
  exit 1
fi

# One line per advisory: "<GHSA> <severity> <package>".
findings="$(printf '%s' "$json" | bun -e '
  const input = await Bun.stdin.text();
  const parsed = JSON.parse(input);
  for (const [pkg, advisories] of Object.entries(parsed)) {
    for (const advisory of advisories) {
      const id = (advisory.url || "").split("/").pop();
      console.log([id, (advisory.severity || "unknown").toLowerCase(), pkg].join(" "));
    }
  }
')"

if [[ -z "$findings" ]]; then
  printf 'check-bun-audit: no advisories\n'
  exit 0
fi

failed=0
while read -r id severity pkg; do
  [[ -z "${id:-}" ]] && continue
  case "$severity" in
    high | critical)
      printf 'check-bun-audit: %s %s (%s) — high or critical is never allowed\n' \
        "$severity" "$id" "$pkg" >&2
      failed=1
      continue
      ;;
  esac
  if ! printf '%s\n' "${allowed[@]}" | grep -qx "$id"; then
    printf 'check-bun-audit: %s %s (%s) has no recorded deviation\n' \
      "$severity" "$id" "$pkg" >&2
    failed=1
  fi
done <<<"$findings"

# The allow-list must not outlive the advisory it excuses.
for id in "${allowed[@]}"; do
  if ! printf '%s\n' "$findings" | awk '{print $1}' | grep -qx "$id"; then
    printf 'check-bun-audit: %s is allow-listed but no longer reported; remove it\n' "$id" >&2
    failed=1
  fi
done

if ((failed)); then
  exit 1
fi

printf 'check-bun-audit: %d advisory(ies), all allow-listed with a recorded deviation\n' \
  "$(printf '%s\n' "$findings" | grep -c .)"
