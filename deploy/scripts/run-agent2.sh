#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

PYTHON_BIN="${PYTHON_BIN:-.venv/bin/python}"
AGENT2_HOST="${AGENT2_HOST:-127.0.0.1}"
AGENT2_PORT="${AGENT2_PORT:-9002}"

exec "$PYTHON_BIN" -m agents.finance_agent.app \
  --host "$AGENT2_HOST" \
  --port "$AGENT2_PORT"
