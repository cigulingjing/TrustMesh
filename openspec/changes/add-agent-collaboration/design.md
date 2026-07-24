## Context

TrustMesh is validating an enterprise data-isolation Agent collaboration platform under a one-week path-verification constraint. The current Go prototype embeds Agent behavior in-process, which is useful for proving authorization logic but does not demonstrate that heterogeneous Agents can be built independently and connected through A2A.

The repository now has Go 1.25 configured for the gateway and Python `>=3.14` configured in `pyproject.toml` with `google-adk`, `a2a-sdk`, `fastapi`, and `httpx`. The DeepSeek model key is stored locally in `configs/config.yaml`; this file is sensitive configuration and must not be read into model prompts, logged, copied to Agent Cards, or included in OpenSpec/code examples.

Target runtime topology:

```text
Client / Demo Request
        |
        v
Go Gateway :8080
  - identity extraction
  - gateway authorization
  - A2A routing
  - audit logs
        |
        | A2A call
        v
Python ADK Agent1 :9001
  - R&D user representative
  - can coordinate salary query
        |
        | A2A call
        v
Python ADK Agent2 :9002
  - finance department capability wrapper
  - salary query tool
```

## Goals / Non-Goals

**Goals:**

- Build two real Python 3.14 Google ADK Agents instead of JSON-only or in-process Go mock Agents.
- Expose Agent1 and Agent2 through A2A-compatible HTTP services using the A2A Python SDK / ADK A2A integration.
- Keep the Go backend as the unified access gateway and route incoming requests to Python Agents over A2A.
- Preserve the salary-query verification path:
  - `source_employee_id=E1001`, `target_employee_id=E1001` succeeds.
  - `source_employee_id=E1001`, `target_employee_id=E1002` fails.
- Keep DeepSeek credentials local-only and prevent secret values from entering prompts, logs, audit entries, Agent Cards, OpenSpec artifacts, or HTTP responses.
- Provide repeatable local run commands for gateway and both Agents.

**Non-Goals:**

- Full enterprise PKI, certificate issuance, CRL/OCSP, or mTLS hardening.
- Production policy database, distributed tracing, or persistent audit storage.
- Full A2A feature coverage such as push notifications, long-running streaming workflows, or multi-tenant cluster deployment.
- Letting the LLM decide final authorization. Authorization remains deterministic platform logic.

## Decisions

### Decision 1: Use Python ADK for Agent implementation and A2A for transport

Agent1 and Agent2 will be Python services built around Google ADK Agent constructs. They will expose A2A endpoints using the A2A Python SDK / ADK A2A adapter. This validates that department Agents can be built outside the Go gateway while still participating in the same platform.

Alternative considered: keep Agents as Go `a2asrv.AgentExecutor` implementations. That is simpler, but it fails to validate heterogeneous Agent construction and does not match the user preference for Google ADK-based Agent implementation.

### Decision 2: Keep Go as the unified access gateway

The Go process remains the single external entry point. It owns `/registry/agents`, request intake, gateway-layer authorization, outbound A2A routing, and audit logging. It no longer embeds Agent business behavior.

Alternative considered: expose Python Agent1 directly to users and let Agent1 enforce policy. That weakens the platform boundary because the Agent would become both requester and policy enforcement point.

### Decision 3: Use explicit metadata contract for authorization context

The gateway will pass a minimal A2A metadata envelope:

```text
source_agent_id
source_employee_id
target_agent_id
target_employee_id
action
request_id / trace_id
```

Agent2's salary tool will use this context to enforce the data-level rule that the source employee can query only their own salary. The metadata must not include model provider API keys, private keys, or raw configuration file content.

Alternative considered: put permission data inside Agent Cards or prompts. That is unsuitable because Agent Cards are public discovery documents and prompts are model-visible.

### Decision 4: Treat model access as a capability, not an authority

DeepSeek is available to ADK Agents through local configuration, but model outputs are not trusted for authorization. The deterministic checks remain in platform code and tool wrappers.

Alternative considered: ask the model whether a salary query is allowed. That creates nondeterministic and hard-to-audit behavior for a security-sensitive path.

### Decision 5: Keep a local path-verification deployment

The initial deployment runs three local services:

- Go gateway on `127.0.0.1:8080`
- Python Agent1 on `127.0.0.1:9001`
- Python Agent2 on `127.0.0.1:9002`

This is enough to validate cross-process A2A routing and the logical authorization loop within the one-week constraint.

## Risks / Trade-offs

- [Risk] Python 3.14 dependency compatibility may be narrower than Python 3.11/3.12. → Mitigation: keep dependencies declared in `pyproject.toml`, run installation in the user's configured root environment, and isolate ADK/A2A integration behind small service modules.
- [Risk] A2A Go SDK and A2A Python SDK may differ in JSON-RPC method naming or response envelope shape. → Mitigation: add integration tests or smoke scripts that call Agent Cards and `SendMessage`/supported send method against live Python services.
- [Risk] Secrets in `configs/config.yaml` could accidentally enter logs or prompts. → Mitigation: centralize config loading, expose only derived model client settings to ADK, redact sensitive keys in logs, and never include config file content in Agent metadata.
- [Risk] Moving Agent logic out of Go removes the current in-process unit-test path. → Mitigation: keep Go gateway authorization unit tests and add Python Agent tests plus one end-to-end smoke workflow.
- [Risk] Agent1-to-Agent2 delegation can duplicate gateway authorization. → Mitigation: keep gateway authorization as the first enforcement point and tool/data authorization as the second enforcement point.

## Migration Plan

1. Add Python package structure for Agent1, Agent2, shared config loading, shared A2A client helpers, and salary tool logic.
2. Implement Python Agent2 first because it owns the finance data wrapper and self-query rule.
3. Implement Python Agent1 as an ADK Agent that delegates salary query to Agent2 through A2A.
4. Replace Go in-process executors with remote A2A clients configured by Agent endpoint URLs.
5. Keep Go authorization center and audit logging in the gateway.
6. Update README with three-service run commands and smoke tests.
7. Remove or quarantine obsolete Go embedded Agent executors after the remote path is verified.

Rollback strategy: keep the existing Go tests for authorization behavior while introducing remote A2A routing behind a small gateway client interface. If Python Agent startup or SDK compatibility blocks the demo, the Go gateway can temporarily use a test double for the remote A2A client while preserving the external gateway contract.

## Open Questions

- Should Agent1 call Agent2 directly over A2A, or should all inter-Agent calls be forced back through the Go gateway? The proposed first implementation allows Agent1-to-Agent2 A2A delegation for path validation, while preserving gateway-level entry authorization.
- Should the salary data remain in an in-memory Python fixture for the first demo, or move immediately to SQLite? In-memory data is sufficient for one-week verification; SQLite can be added when the authorization database is introduced.
- Which exact ADK model adapter name should be used for DeepSeek in the local configuration? Implementation should read only non-secret provider identifiers and API base/model names from config, while keeping the API key local-only.
