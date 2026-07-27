#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

PYTHON_BIN="${PYTHON_BIN:-.venv/bin/python}"
AGENT1_HOST="${AGENT1_HOST:-127.0.0.1}"
AGENT1_PORT="${AGENT1_PORT:-9001}"
AGENT2_URL="${AGENT2_URL:-http://127.0.0.1:9002}"
AUTHORIZATION_URL="${AUTHORIZATION_URL:-http://127.0.0.1:8080/agents/authorization-center}"
AGENT_CERT="${AGENT_CERT:-}"
REQUEST_AUTHORIZATION_CREDENTIAL="${REQUEST_AUTHORIZATION_CREDENTIAL:-0}"

authz_args=()
if [[ "$REQUEST_AUTHORIZATION_CREDENTIAL" == "1" ]]; then
  authz_args=(--request-authorization-credential --authorization-url "$AUTHORIZATION_URL")
  if [[ "$AGENT_CERT" != "" ]]; then
    authz_args+=(--agent-cert "$AGENT_CERT")
  fi
fi

exec "$PYTHON_BIN" -m agents.research_agent.app \
  --host "$AGENT1_HOST" \
  --port "$AGENT1_PORT" \
  --finance-url "$AGENT2_URL" \
  "${authz_args[@]}"
