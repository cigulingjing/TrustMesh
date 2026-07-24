#!/usr/bin/env bash
set -euo pipefail

GATEWAY_URL="${GATEWAY_URL:-http://127.0.0.1:8080}"
PATTERN='api[_-]?key|private[_-]?key|secret|token|password|credential|configs?/config.yaml'

payload="$(
  curl -fsS "$GATEWAY_URL/registry/agents"
  curl -fsS "$GATEWAY_URL/agents/agent1/.well-known/agent-card.json"
  curl -fsS "$GATEWAY_URL/agents/agent2/.well-known/agent-card.json"
  curl -fsS "$GATEWAY_URL/audit/logs"
)"

if printf '%s' "$payload" | grep -E -i "$PATTERN" >/dev/null; then
  echo "Sensitive field name or local config path found in gateway responses." >&2
  exit 1
fi

echo "Gateway registry, Agent Cards, and audit logs do not expose common sensitive field names or local config paths."
