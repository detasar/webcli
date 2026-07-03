#!/usr/bin/env bash
set -euo pipefail
GO_BIN="${GO_BIN:-go}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
"$GO_BIN" build -trimpath -o "$tmp/webcli" ./cmd/webcli
"$tmp/webcli" --cache-dir "$tmp/cache" sync --site openai-docs --json | jq empty
"$tmp/webcli" --cache-dir "$tmp/cache" search --site openai-docs "responses api" --json | jq empty
"$tmp/webcli" --cache-dir "$tmp/cache" show --site openai-docs api/docs/guides/migrate-to-responses --json | jq empty
"$tmp/webcli" --cache-dir "$tmp/cache" snapshot --site openai-docs --jsonl >"$tmp/snapshot.jsonl"
test -s "$tmp/snapshot.jsonl"
jq -c . "$tmp/snapshot.jsonl" >/dev/null
"$tmp/webcli" --cache-dir "$tmp/cache" eval --site openai-docs --queries testdata/eval/openai-docs.jsonl --json | jq -e '.summary.critical_failed == 0' >/dev/null
"$tmp/webcli" connector --site openai-docs --json | jq -e '.motto == "CLI is the new MCP" and (.commands | length) >= 10' >/dev/null
"$tmp/webcli" doctor --json | jq -e '.schema_version == "1.0"' >/dev/null
"$tmp/webcli" schema list --json | jq -e '.schemas[] | select(.name == "agent-connector")' >/dev/null
echo "schema output smoke passed"
