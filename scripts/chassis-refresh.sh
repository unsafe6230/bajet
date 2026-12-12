#!/usr/bin/env bash
# Rewrite scripts/chassis.manifest after an intentional shared change.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

manifest="scripts/chassis.manifest"

files=(
  chassis/justfile
  scripts/build-app.sh
  scripts/check-bun-audit.sh
  scripts/check-chassis.sh
  scripts/check-complexity.sh
  scripts/check-determinism.sh
  scripts/check-feature-slices.sh
  scripts/check-go-format.sh
  scripts/check-icons.sh
  scripts/check-observability.sh
  scripts/check-secrets.sh
  scripts/check-sqlc.sh
  scripts/check-vuln.sh
  scripts/chassis-refresh.sh
  scripts/next-version.sh
  scripts/shape.sh
  scripts/smoke-csp.sh
)

missing=()
for path in "${files[@]}"; do
  [[ -f "$path" ]] || missing+=("$path")
done
if [[ ${#missing[@]} -gt 0 ]]; then
  printf 'chassis-refresh: missing files, refusing to write a partial manifest:\n' >&2
  printf '  %s\n' "${missing[@]}" >&2
  exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
  sha256sum "${files[@]}" >"$manifest"
else
  shasum -a 256 "${files[@]}" >"$manifest"
fi

printf 'chassis-refresh: wrote %s (%d files)\n' "$manifest" "${#files[@]}"
