#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

GATEWAY_HOST="${GATEWAY_HOST:-127.0.0.1}"
GATEWAY_PORT="${GATEWAY_PORT:-8080}"
AGENT1_URL="${AGENT1_URL:-http://127.0.0.1:9001}"
AGENT2_URL="${AGENT2_URL:-http://127.0.0.1:9002}"
PKI_STORE="${PKI_STORE:-certs/development}"
REQUIRE_AGENT_CERT="${REQUIRE_AGENT_CERT:-0}"

cert_flag=()
if [[ "$REQUIRE_AGENT_CERT" == "1" ]]; then
  cert_flag=(--require-agent-cert)
fi

exec go run ./cmd/trustmesh \
  --host "$GATEWAY_HOST" \
  --port "$GATEWAY_PORT" \
  --agent1-url "$AGENT1_URL" \
  --agent2-url "$AGENT2_URL" \
  --pki-store "$PKI_STORE" \
  "${cert_flag[@]}"
