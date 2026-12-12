#!/usr/bin/env bash
# UI gate: the dashboard is built from Nuxt UI components, not raw markup.
#
# Fails when resources/js/**/*.vue (excluding components/ui, which wraps Nuxt UI)
# contains interactive or tabular HTML tags, literal colours, raw colour classes,
# a direct fetch, or Indonesian copy outside resources/js/i18n.
#
# scripts/ui-allowlist.txt holds the exceptions: "path|regex|reason".
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

allowlist="scripts/ui-allowlist.txt"
[[ -f "$allowlist" ]] || { printf 'check-ui: missing %s\n' "$allowlist" >&2; exit 1; }
command -v rg >/dev/null 2>&1 || { printf 'check-ui: ripgrep (rg) is required\n' >&2; exit 1; }

tag_pattern='<(table|thead|tbody|tfoot|tr|th|td|button|input|select|option|textarea|dialog)\b'
colour_literal='#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\('
colour_class='(bg|text|border|ring|fill|stroke)-(white|black|gray|slate|zinc|neutral)-?[0-9]*'
copy_pattern='\b(Simpan|Batal|Tambah|Hapus|Rekening|Pos|Sisa)\b'

allow_paths=()
allow_regex=()
while IFS='|' read -r path regex reason; do
  [[ -z "${path:-}" || "$path" == \#* ]] && continue
  [[ -z "${regex:-}" || -z "${reason:-}" ]] && {
    printf 'check-ui: %s: want "path|regex|reason", got "%s"\n' "$allowlist" "$path" >&2
    exit 1
  }
  allow_paths+=("$path")
  allow_regex+=("$regex")
done <"$allowlist"

allowed() {
  local file="$1" line="$2"
  local index
  for index in "${!allow_regex[@]}"; do
    if [[ "$file" == ${allow_paths[$index]} || "$file" == *${allow_paths[$index]}* ]] &&
      [[ "$line" =~ ${allow_regex[$index]} ]]; then
      return 0
    fi
  done
  return 1
}

fail=0
report() {
  local label="$1" findings="$2"
  [[ -z "$findings" ]] && return 0
  local line
  while IFS= read -r line; do
    local file="${line%%:*}"
    allowed "$file" "$line" && continue
    printf '%s: %s\n' "$label" "$line" >&2
    fail=1
  done <<<"$findings"
}

vue_files() {
  rg --files resources/js --glob '*.vue' --glob '!components/ui/**'
}

scan() {
  local pattern="$1"
  local files
  mapfile -t files < <(vue_files)
  [[ ${#files[@]} -eq 0 ]] && return 0
  rg -n --no-heading -e "$pattern" "${files[@]}" || true
}

report "raw element" "$(scan "$tag_pattern")"
report "literal colour" "$(scan "$colour_literal")"
report "raw colour class" "$(scan "$colour_class")"
report "hardcoded copy" "$(scan "$copy_pattern")"

fetch_findings="$(rg -n --no-heading -e '\bfetch\(' resources/js \
  --glob '*.vue' --glob '*.ts' --glob '!*.test.ts' --glob '!**/lib/http.ts' || true)"
report "direct fetch" "$fetch_findings"

if ((fail != 0)); then
  printf '\n%s\n' "Use the Nuxt UI component (docs/UI.md §2) or add an explicit entry to $allowlist." >&2
  exit 1
fi

printf 'ui markup matches docs/UI.md\n'
