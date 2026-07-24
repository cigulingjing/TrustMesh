#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

PKI_STORE="${PKI_STORE:-certs/development}"

go run ./cmd/identity-center issue-agent \
  --store "$PKI_STORE" \
  --agent-id agent1 \
  --agent-name "研发部门 Agent1" \
  --department "研发部" \
  --employee-id E1001 \
  --update \
  --force

go run ./cmd/identity-center issue-agent \
  --store "$PKI_STORE" \
  --agent-id agent2 \
  --agent-name "财务部门 Agent2" \
  --department "财务部" \
  --update \
  --force
