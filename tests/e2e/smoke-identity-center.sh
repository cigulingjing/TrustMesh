#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

PKI_STORE="$(mktemp -d "${TMPDIR:-/tmp}/trustmesh-pki-smoke.XXXXXX")"
cleanup() {
  rm -rf "$PKI_STORE"
}
trap cleanup EXIT

assert_contains() {
  local text="$1"
  local expected="$2"
  if ! grep -F "$expected" <<<"$text" >/dev/null; then
    echo "Expected output to contain: $expected" >&2
    echo "$text" >&2
    exit 1
  fi
}

assert_secret_safe() {
  local text="$1"
  if grep -E 'PRIVATE KEY|BEGIN EC PRIVATE KEY|BEGIN PRIVATE KEY' <<<"$text" >/dev/null; then
    echo "identity-center output exposed private key material" >&2
    echo "$text" >&2
    exit 1
  fi
}

ca_output="$(go run ./cmd/identity-center init-ca --store "$PKI_STORE")"
assert_contains "$ca_output" '"certificate_path"'
assert_secret_safe "$ca_output"

agent1_output="$(
  go run ./cmd/identity-center issue-agent \
    --store "$PKI_STORE" \
    --agent-id agent1 \
    --agent-name "研发部门 Agent1" \
    --department "研发部" \
    --employee-id E1001
)"
assert_contains "$agent1_output" '"agent_id": "agent1"'
assert_contains "$agent1_output" '"status": "active"'
assert_secret_safe "$agent1_output"

agent2_output="$(
  go run ./cmd/identity-center issue-agent \
    --store "$PKI_STORE" \
    --agent-id agent2 \
    --agent-name "财务部门 Agent2" \
    --department "财务部"
)"
assert_contains "$agent2_output" '"agent_id": "agent2"'
assert_secret_safe "$agent2_output"

verify_output="$(
  go run ./cmd/identity-center verify-agent \
    --store "$PKI_STORE" \
    --agent-id agent1 \
    --cert "$PKI_STORE/agents/agent1/agent.cert.pem"
)"
assert_contains "$verify_output" '"valid": true'
assert_contains "$verify_output" '"authenticated_agent": "agent1"'
assert_secret_safe "$verify_output"

show_output="$(go run ./cmd/identity-center show-agent --store "$PKI_STORE" --agent-id agent1)"
assert_contains "$show_output" '"fingerprint_sha256"'
assert_secret_safe "$show_output"

echo "identity-center smoke completed without exposing private key material."
