## 1. Python Agent Runtime Setup

- [x] 1.1 Confirm Python 3.14 environment can import `google-adk`, `a2a-sdk`, `fastapi`, and `httpx` from the root project environment.
- [x] 1.2 Add Python package layout for shared config loading, shared A2A helpers, Agent1 service, and Agent2 service.
- [x] 1.3 Implement a secret-safe config loader that reads `configs/config.yaml` locally and never prints, returns, stores, or includes secret values in model prompts.
- [x] 1.4 Add Python test coverage for config redaction and required metadata extraction.

## 2. Finance Agent2

- [x] 2.1 Implement Agent2 as a Python Google ADK Agent with a salary query capability.
- [x] 2.2 Expose Agent2 as an A2A-compatible service with an Agent Card and JSON-RPC message endpoint.
- [x] 2.3 Implement Agent2 salary query tool with in-memory demo salary records for `E1001` and `E1002`.
- [x] 2.4 Enforce the data-level rule that `source_employee_id` MUST equal `target_employee_id`.
- [x] 2.5 Add Agent2 tests for authorized self-query, denied other-employee query, missing metadata, and Agent Card discovery.

## 3. R&D Agent1

- [x] 3.1 Implement Agent1 as a Python Google ADK Agent representing the R&D requester.
- [x] 3.2 Expose Agent1 as an A2A-compatible service with an Agent Card and JSON-RPC message endpoint.
- [x] 3.3 Implement Agent1 salary-query collaboration flow that forwards required metadata to Agent2 over A2A using the A2A Python SDK client.
- [x] 3.4 Ensure Agent1 does not include API keys, private keys, or raw config content in downstream metadata or model prompts.
- [x] 3.5 Add Agent1 tests for metadata preservation and downstream denial propagation.

## 4. Go Gateway Refactor

- [x] 4.1 Add gateway configuration for Agent1 and Agent2 A2A endpoint URLs with local defaults `127.0.0.1:9001` and `127.0.0.1:9002`.
- [x] 4.2 Replace in-process Go Agent executors with a remote A2A client interface.
- [x] 4.3 Implement Go outbound A2A `SendMessage` calls to Python Agent services using the existing A2A Go SDK.
- [x] 4.4 Preserve gateway-layer authorization before outbound routing.
- [x] 4.5 Preserve audit logging for allow, deny, and downstream failure outcomes without recording secrets or raw finance data.
- [x] 4.6 Update Go unit tests to use a fake remote A2A client for success, denial, and downstream failure paths.

## 5. Integration Verification

- [x] 5.1 Add local run commands or scripts for starting Python Agent2, Python Agent1, and the Go gateway.
- [x] 5.2 Add a smoke workflow for `E1001 -> E1001` that returns a successful salary summary.
- [x] 5.3 Add a smoke workflow for `E1001 -> E1002` that returns a denial with `salary_query_limited_to_self`.
- [x] 5.4 Verify `/registry/agents` and Agent Card endpoints do not expose DeepSeek keys or raw `configs/config.yaml` content.
- [x] 5.5 Verify `/audit/logs` records decisions and reasons without secrets or raw salary tables.

## 6. Documentation

- [x] 6.1 Update `README.md` with the three-service topology, Python 3.14 runtime, and Go gateway commands.
- [x] 6.2 Update `docs/architecture/system-analysis.md` if implementation changes the scenario flow or A2A call path.
- [x] 6.3 Document the local-only secret rule for `configs/config.yaml` and note that private keys/API keys must not be uploaded to model prompts.
