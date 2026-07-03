#!/usr/bin/env bash
set -euo pipefail
GO_BIN="${GO_BIN:-go}"
if [[ "$GO_BIN" == */* ]]; then
  GOFMT_BIN="${GOFMT_BIN:-$(dirname "$GO_BIN")/gofmt}"
else
  GOFMT_BIN="${GOFMT_BIN:-gofmt}"
fi
export GO_BIN
"$GO_BIN" mod verify
"$GO_BIN" fmt ./cmd/... ./internal/... >/dev/null
"$GOFMT_BIN" -l cmd internal | tee /tmp/webcli-gofmt.out
test ! -s /tmp/webcli-gofmt.out
jq empty schemas/*.schema.json
"$GO_BIN" test ./...
"$GO_BIN" vet ./...
bash scripts/schema-output-smoke.sh
bash scripts/docs-examples-smoke.sh
bash scripts/secret-smoke.sh
bash scripts/redaction-smoke.sh
echo "verify passed"
