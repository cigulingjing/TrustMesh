#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
LOG_DIR="${TMPDIR:-/tmp}/trustmesh-flow-test.$$"
RUN_LIVE_A2A="${RUN_LIVE_A2A:-0}"
RUN_ADK_AGENT_A2A="${RUN_ADK_AGENT_A2A:-0}"
RUN_CERT_A2A="${RUN_CERT_A2A:-0}"

cd "$ROOT_DIR"
mkdir -p "$LOG_DIR"

PIDS=()
LIVE_STACK_STARTED=0

# cleanup 停止脚本启动的后台服务并清理临时日志目录。
cleanup() {
  local pid
  for pid in "${PIDS[@]:-}"; do
    if kill -0 "$pid" 2>/dev/null || kill -0 -- "-$pid" 2>/dev/null; then
      kill -- "-$pid" 2>/dev/null || kill "$pid" 2>/dev/null || true
      wait "$pid" 2>/dev/null || true
    fi
  done
  rm -rf "$LOG_DIR"
}
trap cleanup EXIT

# require_command 确认测试依赖命令存在。
require_command() {
  local name="$1"
  if ! command -v "$name" >/dev/null 2>&1; then
    echo "Missing required command: $name" >&2
    exit 1
  fi
}

# require_file 确认关键文件存在，避免目录迁移后测试静默跳过。
require_file() {
  local path="$1"
  if [[ ! -f "$path" ]]; then
    echo "Missing required file: $path" >&2
    exit 1
  fi
}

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

# wait_http 等待 HTTP 服务返回成功响应。
wait_http() {
  local url="$1"
  local name="$2"
  local attempt
  for attempt in {1..60}; do
    if curl -fsS "$url" >/dev/null 2>&1; then
      return
    fi
    sleep 0.5
  done
  echo "Timed out waiting for $name at $url" >&2
  exit 1
}

# start_service 启动一个后台服务，并把日志写入临时目录。
start_service() {
  local name="$1"
  shift
  setsid "$@" >"$LOG_DIR/$name.log" 2>&1 &
  PIDS+=("$!")
}

# run_static_checks 校验当前目录结构、Go/Python 单元测试和 OpenSpec 变更。
run_static_checks() {
  echo "[static] Checking repository structure"
  require_file "AGENTS.md"
  require_file "README.md"
  require_file "cmd/trustmesh/main.go"
  require_file "cmd/demo-client/main.go"
  require_file "cmd/identity-center/main.go"
  require_file "src/trustmesh/gateway/server.go"
  require_file "src/trustmesh/authorization/authz.go"
  require_file "src/trustmesh/identity/pki.go"
  require_file "agents/research_agent/app.py"
  require_file "agents/finance_agent/app.py"
  require_file "agents/requester_agent/app.py"
  require_file "tests/unit/python/test_agent1.py"
  require_file "tests/e2e/smoke-self.sh"
  require_file "tests/e2e/smoke-cert-self.sh"
  require_file "tests/e2e/smoke-identity-center.sh"
  require_file "tests/e2e/smoke-identity-rpc-enrollment.sh"

  echo "[static] Running Go tests"
  go test ./...

  echo "[static] Running identity-center smoke"
  tests/e2e/smoke-identity-center.sh

  echo "[static] Running identity-center A2A enrollment smoke"
  tests/e2e/smoke-identity-rpc-enrollment.sh

  echo "[static] Running Python tests"
  .venv/bin/python -m unittest discover -s tests/unit/python
}

# start_live_stack 启动 Agent2、Agent1 和 Go Gateway，供多个端到端分支复用。
start_live_stack() {
  if [[ "$LIVE_STACK_STARTED" == "1" ]]; then
    return
  fi

  echo "[live] Starting Python Agent2"
  start_service "agent2" deploy/scripts/run-agent2.sh
  wait_http "http://127.0.0.1:9002/.well-known/agent-card.json" "Agent2"

  echo "[live] Starting Python Agent1"
  start_service "agent1" deploy/scripts/run-agent1.sh
  wait_http "http://127.0.0.1:9001/.well-known/agent-card.json" "Agent1"

  echo "[live] Starting Go Gateway"
  start_service "gateway" deploy/scripts/run-gateway.sh
  wait_http "http://127.0.0.1:8080/healthz" "Go Gateway"

  LIVE_STACK_STARTED=1
}

# run_live_a2a_checks 验证 demo-client 发起的 A2A 成功、拒绝和 secret-safe 路径。
run_live_a2a_checks() {
  start_live_stack

  echo "[live] Testing E1001 -> E1001 allow path"
  local self_output
  self_output="$(tests/e2e/smoke-self.sh)"
  assert_contains "$self_output" "TASK_STATE_COMPLETED"
  assert_contains "$self_output" '"decision": "allow"'
  assert_contains "$self_output" "工资汇总"

  echo "[live] Testing E1001 -> E1002 deny path"
  local denied_output
  denied_output="$(tests/e2e/smoke-denied.sh)"
  assert_contains "$denied_output" "TASK_STATE_FAILED"
  assert_contains "$denied_output" '"decision": "deny"'
  assert_contains "$denied_output" "salary_query_limited_to_self"

  echo "[live] Checking gateway responses for secret-safe output"
  tests/e2e/check-secret-safe.sh
}

# run_adk_agent_a2a_checks 使用真实 ADK 请求端 Agent 通过 A2A Python SDK 请求网关。
run_adk_agent_a2a_checks() {
  require_file "configs/config.yaml"
  start_live_stack

  echo "[adk-agent] Testing Agent requester E1001 -> E1001 allow path"
  local allow_output
  allow_output="$(
    .venv/bin/python -m agents.requester_agent.app \
      --gateway-url "http://127.0.0.1:8080" \
      --config "configs/config.yaml" \
      --source-employee-id E1001 \
      --target-employee-id E1001
  )"
  assert_contains "$allow_output" "TASK_STATE_COMPLETED"
  assert_contains "$allow_output" '"decision": "allow"'
  assert_contains "$allow_output" "工资汇总"

  echo "[adk-agent] Testing Agent requester E1001 -> E1002 deny path"
  local denied_output
  denied_output="$(
    .venv/bin/python -m agents.requester_agent.app \
      --gateway-url "http://127.0.0.1:8080" \
      --config "configs/config.yaml" \
      --source-employee-id E1001 \
      --target-employee-id E1002
  )"
  assert_contains "$denied_output" "TASK_STATE_FAILED"
  assert_contains "$denied_output" '"decision": "deny"'
  assert_contains "$denied_output" "salary_query_limited_to_self"
}

# run_certificate_a2a_checks 启用网关证书认证并验证 demo-client 携带 Agent 证书的请求。
run_certificate_a2a_checks() {
  if [[ "$LIVE_STACK_STARTED" == "1" ]]; then
    echo "RUN_CERT_A2A=1 cannot share an already-started live stack; run it without RUN_LIVE_A2A/RUN_ADK_AGENT_A2A." >&2
    exit 1
  fi

  local pki_store="$LOG_DIR/pki"
  echo "[cert-a2a] Preparing temporary PKI store"
  go run ./cmd/identity-center init-ca --store "$pki_store" >/dev/null
  go run ./cmd/identity-center issue-agent \
    --store "$pki_store" \
    --agent-id agent1 \
    --agent-name "研发部门 Agent1" \
    --department "研发部" \
    --employee-id E1001 >/dev/null
  go run ./cmd/identity-center issue-agent \
    --store "$pki_store" \
    --agent-id agent2 \
    --agent-name "财务部门 Agent2" \
    --department "财务部" >/dev/null

  echo "[cert-a2a] Starting Python Agent2"
  start_service "cert-agent2" deploy/scripts/run-agent2.sh
  wait_http "http://127.0.0.1:9002/.well-known/agent-card.json" "Agent2"

  echo "[cert-a2a] Starting Python Agent1"
  start_service "cert-agent1" deploy/scripts/run-agent1.sh
  wait_http "http://127.0.0.1:9001/.well-known/agent-card.json" "Agent1"

  echo "[cert-a2a] Starting Go Gateway with certificate authentication"
  start_service "cert-gateway" env PKI_STORE="$pki_store" REQUIRE_AGENT_CERT=1 deploy/scripts/run-gateway.sh
  wait_http "http://127.0.0.1:8080/healthz" "Go Gateway"
  LIVE_STACK_STARTED=1

  echo "[cert-a2a] Testing certificate-authenticated E1001 -> E1001 allow path"
  local cert_output
  cert_output="$(PKI_STORE="$pki_store" tests/e2e/smoke-cert-self.sh)"
  assert_contains "$cert_output" "TASK_STATE_COMPLETED"
  assert_contains "$cert_output" '"decision": "allow"'
  assert_contains "$cert_output" "工资汇总"
}

require_command go
require_command curl
require_command setsid
require_file ".venv/bin/python"

if [[ "$RUN_CERT_A2A" == "1" && ( "$RUN_LIVE_A2A" == "1" || "$RUN_ADK_AGENT_A2A" == "1" ) ]]; then
  echo "RUN_CERT_A2A=1 starts a certificate-authenticated live stack; run it separately from RUN_LIVE_A2A/RUN_ADK_AGENT_A2A." >&2
  exit 1
fi

run_static_checks

if [[ "$RUN_LIVE_A2A" == "1" ]]; then
  run_live_a2a_checks
else
  echo "Skipping live A2A checks. Run with RUN_LIVE_A2A=1 to start Agent1, Agent2, and Go Gateway."
fi

if [[ "$RUN_ADK_AGENT_A2A" == "1" ]]; then
  run_adk_agent_a2a_checks
else
  echo "Skipping ADK requester Agent A2A checks. Run with RUN_ADK_AGENT_A2A=1 to start the live stack and send A2A via Python SDK."
fi

if [[ "$RUN_CERT_A2A" == "1" ]]; then
  run_certificate_a2a_checks
else
  echo "Skipping certificate-authenticated A2A checks. Run with RUN_CERT_A2A=1 to start the live stack with Agent certificate authentication."
fi

echo "TrustMesh flow test completed."
