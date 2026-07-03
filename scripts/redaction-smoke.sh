#!/usr/bin/env bash
set -euo pipefail
GO_BIN="${GO_BIN:-go}"
"$GO_BIN" test ./internal/core/safety
echo "redaction smoke passed"
