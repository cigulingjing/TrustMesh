#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

PYTHON_BIN="${PYTHON_BIN:-.venv/bin/python}"
AGENT2_HOST="${AGENT2_HOST:-127.0.0.1}"
AGENT2_PORT="${AGENT2_PORT:-9002}"
AUTHORIZATION_PUBLIC_KEY="${AUTHORIZATION_PUBLIC_KEY:-certs/development/authorization/authorization.pub.pem}"
REQUIRE_AUTHORIZATION_CREDENTIAL="${REQUIRE_AUTHORIZATION_CREDENTIAL:-0}"

authz_args=()
if [[ "$REQUIRE_AUTHORIZATION_CREDENTIAL" == "1" ]]; then
  authz_args=(--require-authorization-credential --authorization-public-key "$AUTHORIZATION_PUBLIC_KEY")
fi

exec "$PYTHON_BIN" -m agents.finance_agent.app \
  --host "$AGENT2_HOST" \
  --port "$AGENT2_PORT" \
  "${authz_args[@]}"
