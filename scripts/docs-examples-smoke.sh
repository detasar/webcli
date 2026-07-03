#!/usr/bin/env bash
set -euo pipefail
grep -F 'webcli sync --site openai-docs --json' README.md >/dev/null
grep -F 'webcli search --site openai-docs "responses api" --json' README.md >/dev/null
grep -F 'webcli snapshot --site openai-docs --jsonl' README.md >/dev/null
echo "docs examples smoke passed"
