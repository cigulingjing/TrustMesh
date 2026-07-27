#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

GATEWAY_HOST="${GATEWAY_HOST:-127.0.0.1}"
GATEWAY_PORT="${GATEWAY_PORT:-8080}"
AGENT1_URL="${AGENT1_URL:-http://127.0.0.1:9001}"
AGENT2_URL="${AGENT2_URL:-http://127.0.0.1:9002}"
PKI_STORE="${PKI_STORE:-certs/development}"
AUTHORIZATION_STORE="${AUTHORIZATION_STORE:-certs/development/authorization}"
AUTHORIZATION_PUBLIC_KEY="${AUTHORIZATION_PUBLIC_KEY:-$AUTHORIZATION_STORE/authorization.pub.pem}"
REQUIRE_AGENT_CERT="${REQUIRE_AGENT_CERT:-0}"
REQUIRE_AUTHORIZATION_CREDENTIAL="${REQUIRE_AUTHORIZATION_CREDENTIAL:-0}"

cert_flag=()
if [[ "$REQUIRE_AGENT_CERT" == "1" ]]; then
  cert_flag=(--require-agent-cert)
fi

authz_flag=()
if [[ "$REQUIRE_AUTHORIZATION_CREDENTIAL" == "1" ]]; then
  authz_flag=(--require-authorization-credential)
fi

exec go run ./cmd/trustmesh \
  --host "$GATEWAY_HOST" \
  --port "$GATEWAY_PORT" \
  --agent1-url "$AGENT1_URL" \
  --agent2-url "$AGENT2_URL" \
  --pki-store "$PKI_STORE" \
  --authorization-store "$AUTHORIZATION_STORE" \
  --authorization-public-key "$AUTHORIZATION_PUBLIC_KEY" \
  "${cert_flag[@]}" \
  "${authz_flag[@]}"
