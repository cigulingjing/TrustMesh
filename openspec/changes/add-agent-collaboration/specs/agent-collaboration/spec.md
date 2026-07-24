## ADDED Requirements

### Requirement: Python ADK Agents expose A2A services
The system SHALL provide two Python 3.14 Google ADK-based Agents, Agent1 and Agent2, and each Agent SHALL expose an A2A-compatible service endpoint and Agent Card.

#### Scenario: Agent Cards are discoverable
- **WHEN** a client requests the Agent Card endpoint for Agent1 or Agent2
- **THEN** the service returns an Agent Card containing the Agent name, description, version, JSON-RPC interface URL, default text input/output modes, and declared skills

#### Scenario: Agent services accept A2A messages
- **WHEN** a valid A2A message is sent to Agent1 or Agent2
- **THEN** the target Agent processes the message and returns an A2A task or message result using the SDK-supported response shape

### Requirement: Agent1 represents the R&D requester
Agent1 SHALL represent the R&D requester and SHALL support a salary-query collaboration skill that can initiate an A2A request for a target employee salary query.

#### Scenario: Agent1 receives a self salary query request
- **WHEN** Agent1 receives an A2A request with `source_employee_id=E1001`, `target_employee_id=E1001`, and `action=query_salary`
- **THEN** Agent1 forwards the minimum required context for salary query collaboration without adding secrets or raw configuration values

#### Scenario: Agent1 receives a target employee query request
- **WHEN** Agent1 receives an A2A request with a target employee different from the source employee
- **THEN** Agent1 preserves the source and target employee identifiers in the downstream A2A metadata so the finance authorization rule can be enforced

### Requirement: Agent2 encapsulates finance salary capability
Agent2 SHALL encapsulate the finance salary query capability and SHALL prevent raw finance data from leaving the finance Agent except as an authorized result.

#### Scenario: Authorized self salary query
- **WHEN** Agent2 receives a salary query with `source_employee_id` equal to `target_employee_id`
- **THEN** Agent2 returns an authorized salary summary for that employee

#### Scenario: Unauthorized other-employee salary query
- **WHEN** Agent2 receives a salary query with `source_employee_id` different from `target_employee_id`
- **THEN** Agent2 rejects the request with a denial reason equivalent to `salary_query_limited_to_self`

### Requirement: A2A metadata contract is enforced
The Python Agents SHALL use an explicit A2A metadata contract for authorization context and SHALL NOT rely on prompt text parsing for security-sensitive identifiers.

#### Scenario: Required metadata is present
- **WHEN** a salary query request includes `source_agent_id`, `source_employee_id`, `target_agent_id`, `target_employee_id`, and `action`
- **THEN** the Agent uses those metadata fields as the authoritative authorization context

#### Scenario: Required metadata is missing
- **WHEN** a salary query request lacks required identity or target metadata
- **THEN** the Agent returns a failed or denied A2A result instead of inferring identities from natural language prompt text

### Requirement: Model secrets remain local-only
The Python Agents SHALL load DeepSeek model credentials from local configuration without exposing secret values to prompts, model-visible context, Agent Cards, logs, audit entries, or HTTP responses.

#### Scenario: Agent starts with configured model credentials
- **WHEN** the Python Agent service starts and reads local model configuration
- **THEN** it initializes the model client without printing or returning the API key value

#### Scenario: Agent sends model request
- **WHEN** an Agent invokes the DeepSeek-backed model
- **THEN** the prompt and request metadata exclude API keys, private keys, and raw `configs/config.yaml` content
