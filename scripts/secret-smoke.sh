#!/usr/bin/env bash
set -euo pipefail

ROOT="${WEBCLI_SECRET_SMOKE_ROOT:-"$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"}"

patterns=(
  '-----BEGIN (RSA |DSA |EC |OPENSSH |PGP )?PRIVATE KEY-----'
  '(^|[^A-Za-z0-9_-])sk-[A-Za-z0-9_-]{20,}([^A-Za-z0-9_-]|$)'
  '(^|[^A-Za-z0-9_])github_pat_[A-Za-z0-9_]{40,}([^A-Za-z0-9_]|$)'
  '(^|[^A-Za-z0-9_])ghp_[A-Za-z0-9]{36,}([^A-Za-z0-9_]|$)'
  '(^|[^A-Z0-9])AKIA[0-9A-Z]{16}([^A-Z0-9]|$)'
)

tmp="$(mktemp)"
out="$(mktemp)"
trap 'rm -f "$tmp" "$out"' EXIT
find "$ROOT" \( -path "$ROOT/.git" -o -path "$ROOT/.cache" -o -path "$ROOT/dist" \) -prune -o -type f -print0 >"$tmp"
for pattern in "${patterns[@]}"; do
  if LC_ALL=C xargs -0 -r grep -I -n -E -e "$pattern" -- <"$tmp" >"$out" 2>/dev/null; then
    cat "$out" >&2
    echo "secret smoke failed" >&2
    exit 1
  fi
done
echo "secret smoke passed"
