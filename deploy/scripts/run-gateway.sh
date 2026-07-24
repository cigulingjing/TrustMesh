#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

GATEWAY_HOST="${GATEWAY_HOST:-127.0.0.1}"
GATEWAY_PORT="${GATEWAY_PORT:-8080}"
AGENT1_URL="${AGENT1_URL:-http://127.0.0.1:9001}"
AGENT2_URL="${AGENT2_URL:-http://127.0.0.1:9002}"

exec go run ./cmd/trustmesh \
  --host "$GATEWAY_HOST" \
  --port "$GATEWAY_PORT" \
  --agent1-url "$AGENT1_URL" \
  --agent2-url "$AGENT2_URL"
