#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

PKI_STORE="$(mktemp -d "${TMPDIR:-/tmp}/trustmesh-pki-rpc.XXXXXX")"
CLIENT_STORE="$(mktemp -d "${TMPDIR:-/tmp}/trustmesh-agent-material.XXXXXX")"
GATEWAY_PORT="${GATEWAY_PORT:-18080}"
GATEWAY_URL="http://127.0.0.1:${GATEWAY_PORT}"
GATEWAY_PID=""

# cleanup 停止本脚本启动的网关进程并删除临时密钥目录。
cleanup() {
  if [[ -n "$GATEWAY_PID" ]]; then
    kill -- "-$GATEWAY_PID" 2>/dev/null || kill "$GATEWAY_PID" 2>/dev/null || true
    wait "$GATEWAY_PID" 2>/dev/null || true
  fi
  rm -rf "$PKI_STORE" "$CLIENT_STORE"
}
trap cleanup EXIT

# assert_contains 校验命令输出中包含预期文本。
assert_contains() {
  local text="$1"
  local expected="$2"
  if ! grep -F "$expected" <<<"$text" >/dev/null; then
    echo "Expected output to contain: $expected" >&2
    echo "$text" >&2
    exit 1
  fi
}

# assert_secret_safe 校验展示输出没有直接打印私钥正文。
assert_secret_safe() {
  local text="$1"
  if grep -E 'PRIVATE KEY|BEGIN EC PRIVATE KEY|BEGIN PRIVATE KEY' <<<"$text" >/dev/null; then
    echo "identity enrollment smoke output exposed private key material" >&2
    echo "$text" >&2
    exit 1
  fi
}

# wait_http 等待 HTTP 服务完成启动。
wait_http() {
  local url="$1"
  local attempt
  for attempt in {1..60}; do
    if curl -fsS "$url" >/dev/null 2>&1; then
      return
    fi
    sleep 0.5
  done
  echo "Timed out waiting for $url" >&2
  exit 1
}

go run ./cmd/identity-center init-ca --store "$PKI_STORE" >/dev/null

setsid env PKI_STORE="$PKI_STORE" GATEWAY_PORT="$GATEWAY_PORT" deploy/scripts/run-gateway.sh >"$CLIENT_STORE/gateway.log" 2>&1 &
GATEWAY_PID="$!"
wait_http "$GATEWAY_URL/healthz"
wait_http "$GATEWAY_URL/agents/identity-center/.well-known/agent-card.json"

enroll_output="$(
  go run ./cmd/demo-client \
    --mode enroll-agent \
    --base-url "$GATEWAY_URL" \
    --agent-id agent9 \
    --agent-name "测试 Agent9" \
    --department "测试部" \
    --employee-id E9009 \
    --key-out "$CLIENT_STORE/agent9.key.pem" \
    --cert-out "$CLIENT_STORE/agent9.cert.pem"
)"
assert_contains "$enroll_output" "IDENTITY_ENROLL_COMPLETED"
assert_contains "$enroll_output" '"private_key_received": true'
assert_contains "$enroll_output" '"certificate_received": true'
assert_secret_safe "$enroll_output"

grep -F "BEGIN EC PRIVATE KEY" "$CLIENT_STORE/agent9.key.pem" >/dev/null
grep -F "BEGIN CERTIFICATE" "$CLIENT_STORE/agent9.cert.pem" >/dev/null

verify_output="$(
  go run ./cmd/identity-center verify-agent \
    --store "$PKI_STORE" \
    --agent-id agent9 \
    --cert "$CLIENT_STORE/agent9.cert.pem"
)"
assert_contains "$verify_output" '"valid": true'
assert_contains "$verify_output" '"authenticated_agent": "agent9"'
assert_secret_safe "$verify_output"

echo "identity-center A2A enrollment smoke completed without printing private key material."
