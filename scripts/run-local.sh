#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
node "$ROOT/frontend/scripts/write-module-manifest.mjs"
cd "$ROOT/backend"
exec go run ./cmd/praxis-plugins
