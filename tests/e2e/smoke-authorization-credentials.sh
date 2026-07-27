#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

GATEWAY_URL="${GATEWAY_URL:-http://127.0.0.1:8080}"
AGENT2_URL="${AGENT2_URL:-http://127.0.0.1:9002}"
PKI_STORE="${PKI_STORE:-certs/development}"
AUTHORIZATION_STORE="${AUTHORIZATION_STORE:-certs/development/authorization}"
AGENT_CERT="${AGENT_CERT:-$PKI_STORE/agents/agent1/agent.cert.pem}"
TMP_DIR="${TMPDIR:-/tmp}/trustmesh-authz-smoke.$$"

cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

mkdir -p "$TMP_DIR"

assert_contains() {
  local text="$1"
  local expected="$2"
  if ! grep -F "$expected" <<<"$text" >/dev/null; then
    echo "Expected output to contain: $expected" >&2
    echo "$text" >&2
    exit 1
  fi
}

echo "[authz] Requesting credential from authorization-center"
credential_output="$(
  go run ./cmd/demo-client \
    --base-url "$GATEWAY_URL" \
    --mode issue-credential \
    --agent-cert "$AGENT_CERT" \
    --target-employee-id E1001 \
    --credential-out "$TMP_DIR/authorization.credential"
)"
assert_contains "$credential_output" "AUTHORIZATION_CREDENTIAL_ISSUED"
assert_contains "$credential_output" '"credential_received": true'

echo "[authz] Testing Agent1 obtains credential and Agent2 accepts self salary query"
allow_output="$(
  go run ./cmd/demo-client \
    --base-url "$GATEWAY_URL" \
    --target-employee-id E1001
)"
assert_contains "$allow_output" "TASK_STATE_COMPLETED"
assert_contains "$allow_output" '"decision": "allow"'
assert_contains "$allow_output" "工资汇总"

echo "[authz] Testing Agent2 authorization credential denial cases"
.venv/bin/python tests/e2e/authorization_credential_cases.py \
  --agent2-url "$AGENT2_URL" \
  --authorization-store "$AUTHORIZATION_STORE"
