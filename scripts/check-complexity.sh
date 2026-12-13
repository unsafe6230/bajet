#!/usr/bin/env bash
# Cognitive complexity and nesting are review signals, not line budgets.
# New offenders fail; grandfathered functions may only shrink.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

threshold=15
nesting_ceiling=8
baseline="scripts/complexity-baseline.tsv"
nesting_baseline="scripts/nesting-baseline.tsv"

# Generated sqlc output is machine-written and excluded; tests measure
# fixtures, not the code under review.
mapfile -t files < <(git ls-files --cached --others --exclude-standard -- "*.go" | grep -v '/sqlc/' | grep -v '_test.go$')
if [[ ${#files[@]} -eq 0 ]]; then
  printf 'check-complexity: no Go files found\n' >&2
  exit 1
fi

for required in "$baseline" "$nesting_baseline"; do
  if [[ ! -f "$required" ]]; then
    printf 'check-complexity: missing %s\n' "$required" >&2
    exit 1
  fi
done

current="$(go tool gocognit -over "$threshold" \
  -f '{{.Complexity}}	{{.PkgName}}	{{.FuncName}}	{{.Pos}}' \
  "${files[@]}" 2>/dev/null | grep -v '^gocognit:' || true)"

fail=0
report=""

# Pass 1: is this function already known, and did it grow?
while IFS=$'\t' read -r score pkg fn pos; do
  [[ -z "${score:-}" ]] && continue
  allowed="$(awk -F'\t' -v p="$pkg" -v f="$fn" '$1 == p && $2 == f { print $3 }' "$baseline")"
  if [[ -z "$allowed" ]]; then
    report+="$(printf 'new   %3s      %s %s  %s' "$score" "$pkg" "$fn" "$pos")"$'\n'
    fail=1
  elif (( score > allowed )); then
    report+="$(printf 'grew  %3s > %-3s  %s %s  %s' "$score" "$allowed" "$pkg" "$fn" "$pos")"$'\n'
    fail=1
  fi
done <<< "$current"

# Pass 2: the baseline only ratchets down. Report entries that are now clean.
current_keys="$(printf '%s\n' "$current" | awk -F'\t' 'NF >= 3 { print $2 "\t" $3 }')"
stale=""
while IFS=$'\t' read -r pkg fn allowed; do
  [[ -z "${pkg:-}" || "$pkg" == \#* ]] && continue
  if ! grep -qxF "$pkg"$'\t'"$fn" <<< "$current_keys"; then
    stale+="  $pkg $fn  (was $allowed, now under $threshold)"$'\n'
  fi
done < "$baseline"

if [[ -n "$report" ]]; then
  printf '%s\n' \
    "Cognitive complexity over $threshold (see Pillars §8, Function Shape):" \
    "$report" \
    "Split by level of abstraction, not by line count. Reduce nesting instead of" \
    "extracting a helper that takes the caller's state as parameters." >&2
fi

if [[ -n "$stale" ]]; then
  printf '%s\n' "Baseline entries that can be removed from $baseline:" "$stale"
fi

# Deep nesting cannot be fixed by extraction, so it gets its own guard.
# stderr carries tool download and build chatter, not findings. Merging it into
# the report made a cold cache look like a nesting violation.
nestif_log="$(mktemp)"
trap 'rm -f "$nestif_log"' EXIT
if ! nesting="$(go tool nestif --min "$nesting_ceiling" "${files[@]}" 2>"$nestif_log")"; then
  printf 'check-complexity: nestif failed to run:\n%s\n' "$(cat "$nestif_log")" >&2
  exit 1
fi
# Nesting has no per-function baseline because the ceiling is a shape, not a
# score. Ported bank parsers are the exception: their bodies are the legacy
# bodies, and rewriting them would be a parsing change. Each entry pins one
# file, the snippet nestif named, and the weight; it may only shrink.
nesting_report=""
nesting_keys=""
while IFS= read -r line; do
  [[ -z "$line" ]] && continue
  parsed="$(printf '%s\n' "$line" | sed -n \
    's|^\([^:]*\):[0-9]*:[0-9]*: `\(.*\)` has complex nested blocks (complexity: \([0-9]*\))$|\1\t\2\t\3|p')"
  if [[ -z "$parsed" ]]; then
    nesting_report+="  $line"$'\n'
    fail=1
    continue
  fi
  IFS=$'\t' read -r file snippet weight <<< "$parsed"
  allowed="$(awk -F'\t' -v f="$file" -v s="$snippet" '$1 == f && $2 == s { print $3 }' "$nesting_baseline")"
  nesting_keys+="$file"$'\t'"$snippet"$'\n'
  if [[ -z "$allowed" ]]; then
    nesting_report+="  new   $weight  $file  \`$snippet\`"$'\n'
    fail=1
  elif (( weight > allowed )); then
    nesting_report+="  grew  $weight > $allowed  $file  \`$snippet\`"$'\n'
    fail=1
  fi
done <<< "$nesting"

if [[ -n "$nesting_report" ]]; then
  printf '%s\n' "Nesting weight over $nesting_ceiling:" "$nesting_report" >&2
  printf '%s\n' "Flatten with an early continue or a guard clause." >&2
  fail=1
fi

stale_nesting=""
while IFS=$'\t' read -r file snippet allowed; do
  [[ -z "${file:-}" || "$file" == \#* ]] && continue
  if ! grep -qxF "$file"$'\t'"$snippet" <<< "$nesting_keys"; then
    stale_nesting+="  $file  \`$snippet\`  (was $allowed, now under $nesting_ceiling)"$'\n'
  fi
done < "$nesting_baseline"
if [[ -n "$stale_nesting" ]]; then
  printf 'Nesting baseline entries that can be removed from %s:\n%s' \
    "$nesting_baseline" "$stale_nesting"
fi

exit "$fail"
