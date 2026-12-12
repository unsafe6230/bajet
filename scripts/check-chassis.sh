#!/usr/bin/env bash
# Chassis drift check.
#
# Everything listed in scripts/chassis.manifest is shared verbatim with the
# sibling Bonkos repository. scripts/chassis.manifest pins the hash of each file,
# so an edit that is not mirrored — or a shared file that quietly grew an
# application-specific line — fails here instead of surfacing as a bug months
# later.
#
# Files that legitimately exist in only one repository are named in
# scripts/local-scripts.txt. A new script that is in neither list fails, because
# the alternative is a gate that silently applies to one application only.
#
# After mirroring an intentional change, run: just chassis-refresh
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

manifest="scripts/chassis.manifest"
local_list="scripts/local-scripts.txt"

[[ -f "$manifest" ]] || { printf 'check-chassis: missing %s\n' "$manifest" >&2; exit 1; }
[[ -f "$local_list" ]] || { printf 'check-chassis: missing %s\n' "$local_list" >&2; exit 1; }

fail=0

mapfile -t listed < <(awk 'NF >= 2 { print $2 }' "$manifest")
if [[ ${#listed[@]} -eq 0 ]]; then
  printf 'check-chassis: %s lists no files\n' "$manifest" >&2
  exit 1
fi

# 1. Every listed file exists.
missing=()
for path in "${listed[@]}"; do
  [[ -f "$path" ]] || missing+=("$path")
done
if [[ ${#missing[@]} -gt 0 ]]; then
  printf 'check-chassis: listed in %s but missing:\n' "$manifest" >&2
  printf '  %s\n' "${missing[@]}" >&2
  fail=1
fi

# 2. Every listed file still has the pinned hash. GNU and BSD differ on the flag
# that suppresses per-file output, so only the exit status is used.
if command -v sha256sum >/dev/null 2>&1; then
  sha_check() { sha256sum --check --quiet "$manifest"; }
else
  sha_check() { shasum -a 256 --check --quiet "$manifest"; }
fi
if ! diff_report="$(sha_check 2>&1)"; then
  printf 'check-chassis: shared files differ from %s:\n' "$manifest" >&2
  printf '%s\n' "$diff_report" | sed 's/^/  /' >&2
  fail=1
fi

# 3. Every script is accounted for: shared (manifest) or local (local-scripts.txt).
mapfile -t declared < <(awk 'NF >= 1 && $1 !~ /^#/ { print $1 }' "$local_list")
undeclared=()
for path in scripts/*.sh; do
  name="$(basename "$path")"
  [[ " ${declared[*]} " == *" $name "* ]] && continue
  printf '%s\n' "${listed[@]}" | grep -qxF "scripts/$name" && continue
  undeclared+=("$name")
done
if [[ ${#undeclared[@]} -gt 0 ]]; then
  printf '%s\n' "check-chassis: scripts neither shared nor declared local:" >&2
  printf '  scripts/%s\n' "${undeclared[@]}" >&2
  printf '%s\n' "  Add each one to scripts/chassis.manifest (shared, mirror it) or to" \
    "  scripts/local-scripts.txt (this repository only)." >&2
  fail=1
fi

# 4. No stale entries in local-scripts.txt.
stale=()
for name in "${declared[@]}"; do
  [[ -f "scripts/$name" ]] || stale+=("$name")
done
if [[ ${#stale[@]} -gt 0 ]]; then
  printf 'check-chassis: declared local but gone: %s\n' "${stale[*]}" >&2
  fail=1
fi

if (( fail != 0 )); then
  exit 1
fi
printf 'chassis files match %s (%d shared, %d local)\n' \
  "$manifest" "${#listed[@]}" "${#declared[@]}"
