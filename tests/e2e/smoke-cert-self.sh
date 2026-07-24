#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

GATEWAY_URL="${GATEWAY_URL:-http://127.0.0.1:8080}"
PKI_STORE="${PKI_STORE:-certs/development}"
AGENT_CERT="${AGENT_CERT:-$PKI_STORE/agents/agent1/agent.cert.pem}"

go run ./cmd/demo-client \
  --base-url "$GATEWAY_URL" \
  --target-employee-id E1001 \
  --agent-cert "$AGENT_CERT"
