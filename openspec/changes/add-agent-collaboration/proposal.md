## Why

The current prototype keeps Agent behavior inside the Go process, which proves the authorization logic but does not yet validate heterogeneous Agent construction and A2A cross-process collaboration. The next step is to build real Python ADK-based Agents and keep Go as the unified enterprise access gateway, so the project can demonstrate platform construction rather than a JSON/mock-only workflow.

## What Changes

- Add two Python 3.14 Google ADK Agents:
  - Agent1 represents the R&D user and initiates salary query collaboration.
  - Agent2 represents the finance department and encapsulates salary query capability.
- Expose both Python Agents as A2A-compatible services using the A2A Python SDK / ADK A2A integration.
- Refactor the Go backend into a unified access gateway that performs identity extraction, gateway-layer authorization, routing, and audit logging.
- Make the Go gateway call downstream Python Agents over A2A instead of invoking in-process Go executors.
- Keep the DeepSeek model key in local `configs/config.yaml` and ensure secrets are never copied into prompts, logs, audit records, Agent Cards, OpenSpec artifacts, or model-visible context.
- Preserve the salary-query verification scenario:
  - `E1001` querying `E1001` succeeds.
  - `E1001` querying `E1002` is denied.

## Capabilities

### New Capabilities

- `agent-collaboration`: Defines Agent collaboration behavior over A2A, including Agent Cards, request metadata contracts, salary query behavior, and secret-handling constraints.
- `agent-gateway`: Defines gateway behavior for unified access, A2A routing, gateway authorization, audit logging, and interaction with remote Agents.

### Modified Capabilities

- None.

## Impact

- Python dependencies: `google-adk`, `a2a-sdk`, `fastapi`, `httpx`, Python `>=3.14` as already configured in `pyproject.toml`.
- Go dependencies remain centered on `github.com/a2aproject/a2a-go/v2`, with gateway code changed to use remote A2A calls rather than embedded Agent executors.
- Runtime topology changes from one Go process to at least three services: Go gateway, Python Agent1, and Python Agent2.
- Configuration handling must explicitly avoid exposing `configs/config.yaml` secrets to model prompts, logs, source-controlled artifacts, or API responses.
