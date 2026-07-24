#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

PYTHON_BIN="${PYTHON_BIN:-.venv/bin/python}"
AGENT1_HOST="${AGENT1_HOST:-127.0.0.1}"
AGENT1_PORT="${AGENT1_PORT:-9001}"
AGENT2_URL="${AGENT2_URL:-http://127.0.0.1:9002}"

exec "$PYTHON_BIN" -m agents.research_agent.app \
  --host "$AGENT1_HOST" \
  --port "$AGENT1_PORT" \
  --finance-url "$AGENT2_URL"
