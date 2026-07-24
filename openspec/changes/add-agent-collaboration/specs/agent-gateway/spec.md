## ADDED Requirements

### Requirement: Go gateway is the unified external entry point
The system SHALL expose a Go gateway as the unified external entry point for client requests, registry discovery, A2A routing, authorization, and audit access.

#### Scenario: Gateway health endpoint
- **WHEN** a client requests the gateway health endpoint
- **THEN** the gateway returns a successful health response without contacting model providers or exposing secret configuration

#### Scenario: Gateway registry endpoint
- **WHEN** a client requests the Agent registry endpoint
- **THEN** the gateway returns registered Agent identities and Agent Card summaries for Agent1 and Agent2 without including API keys or private configuration values

### Requirement: Gateway performs gateway-layer authorization
The Go gateway SHALL perform deterministic gateway-layer authorization before routing a client request to a target Agent.

#### Scenario: Authorized Agent access
- **WHEN** Agent1 requests `query_salary` access to Agent2 and the authorization center contains an allow permission
- **THEN** the gateway routes the request to the configured Agent1 or Agent2 A2A endpoint

#### Scenario: Unauthorized Agent access
- **WHEN** an Agent request has no valid allow permission for the target Agent and action
- **THEN** the gateway rejects the request and records a deny audit entry

### Requirement: Gateway routes to remote A2A Agents
The Go gateway SHALL call Python Agent services over A2A instead of invoking embedded Go Agent executors for business behavior.

#### Scenario: Successful remote A2A call
- **WHEN** the gateway receives a valid salary query for `target_employee_id=E1001`
- **THEN** the gateway sends an A2A message to the configured Python Agent endpoint and returns the downstream success result to the client

#### Scenario: Downstream A2A denial
- **WHEN** the downstream Python Agent returns a denial for `target_employee_id=E1002`
- **THEN** the gateway returns a failed response to the client and preserves the denial reason

#### Scenario: Downstream Agent unavailable
- **WHEN** the configured Python Agent endpoint is unavailable or returns an invalid A2A response
- **THEN** the gateway returns a failed response and records an audit entry with a downstream failure reason

### Requirement: Gateway preserves data isolation
The Go gateway SHALL NOT access finance raw salary records directly and SHALL only return the authorized result produced by the finance Agent capability.

#### Scenario: Gateway handles successful salary summary
- **WHEN** Agent2 returns an authorized salary summary
- **THEN** the gateway relays the summary and does not add raw salary table records from gateway-side storage

#### Scenario: Gateway handles denied salary query
- **WHEN** Agent2 denies access to another employee's salary
- **THEN** the gateway returns the denial and does not attempt a fallback data lookup

### Requirement: Gateway audit logging is complete and secret-safe
The Go gateway SHALL record audit entries for allow, deny, and downstream failure outcomes and SHALL redact sensitive values.

#### Scenario: Allow audit entry
- **WHEN** a self salary query succeeds
- **THEN** the gateway records source Agent, target Agent, action, decision, reason, context ID, and task ID without recording model API keys or private configuration content

#### Scenario: Deny audit entry
- **WHEN** an unauthorized salary query is denied
- **THEN** the gateway records a deny audit entry with the denial reason and without recording raw salary data or secrets

### Requirement: Gateway configuration supports remote Agent endpoints
The Go gateway SHALL allow Agent1 and Agent2 A2A endpoint URLs to be configured without recompiling the gateway.

#### Scenario: Custom endpoint configuration
- **WHEN** the gateway is started with Agent endpoint configuration
- **THEN** it uses the configured URLs for outbound A2A calls and registry output

#### Scenario: Default local endpoint configuration
- **WHEN** no custom Agent endpoint configuration is supplied
- **THEN** the gateway uses local development defaults for Agent1 and Agent2
