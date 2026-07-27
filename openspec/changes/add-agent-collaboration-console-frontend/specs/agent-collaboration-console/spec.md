## ADDED Requirements

### Requirement: Console Navigation

The system SHALL provide a frontend console with three primary views: Agent Management, Agent Network Topology, and Request Trace Detail.

#### Scenario: User opens the console

- **WHEN** the user opens the frontend console
- **THEN** the system displays navigation entries for Agent Management, Agent Network Topology, and Request Trace Detail

#### Scenario: User switches views

- **WHEN** the user selects a navigation entry
- **THEN** the system displays the corresponding view without requiring a full page reload

### Requirement: Agent Management View

The system SHALL display Agent identity lifecycle information, including Agent name, AgentID, department domain, status, capabilities, and certificate summary.

#### Scenario: Registered Agents are available

- **WHEN** the frontend receives Agent registry data from Go Gateway
- **THEN** the Agent Management view displays Research Agent, Finance Agent, Identity Center, and Authorization Center entries with normalized identity fields

#### Scenario: User selects an Agent

- **WHEN** the user selects an Agent in the Agent Management view
- **THEN** the system displays Agent information, capability list, and certificate or identity summary for that Agent

#### Scenario: Gateway registry unavailable

- **WHEN** the frontend cannot read Agent registry data from Go Gateway
- **THEN** the Agent Management view displays Mock Agent data that matches the TrustMesh demo scenario

### Requirement: Network Topology View

The system SHALL visualize the Agent collaboration network with Agent nodes, A2A Gateway node, Identity Center node, and Authorization Center node.

#### Scenario: Topology is rendered

- **WHEN** the user opens Agent Network Topology
- **THEN** the system displays Research Agent, Finance Agent, A2A Gateway, Identity Center, and Authorization Center as connected topology nodes

#### Scenario: User inspects a topology node

- **WHEN** the user selects a topology node
- **THEN** the system displays the node role, domain, status, and relevant responsibilities

#### Scenario: Collaboration flow is highlighted

- **WHEN** the user activates the collaboration flow display
- **THEN** the system visually highlights the request path through Gateway, Identity Center, Authorization Center, and target Agent

### Requirement: Request Trace Detail View

The system SHALL display a trace-oriented view of one Agent collaboration request, including identity verification, permission check, authorization credential status, Agent execution, audit result, and final decision.

#### Scenario: Allowed salary query trace

- **WHEN** the user selects the allowed self-salary query trace
- **THEN** the system displays a completed trace for `agent1` querying employee `E1001` through `agent2`

#### Scenario: Denied salary query trace

- **WHEN** the user selects the denied other-employee query trace
- **THEN** the system displays a failed trace with reason `salary_query_limited_to_self` or authorization credential denial reason

#### Scenario: Audit logs are available

- **WHEN** the frontend receives audit logs from Go Gateway
- **THEN** the Request Trace Detail view maps audit entries into trace steps and displays decision, reason, source Agent, target Agent, target tool, and action

#### Scenario: Audit logs unavailable

- **WHEN** audit logs cannot be loaded
- **THEN** the Request Trace Detail view displays Mock trace steps that explain the TrustMesh collaboration flow

### Requirement: Backend Data Integration

The system SHALL integrate with existing Go Gateway HTTP endpoints without requiring new backend behavior.

#### Scenario: Registry endpoint succeeds

- **WHEN** `/registry/agents` returns Agent data
- **THEN** the frontend normalizes the response into the Agent view model

#### Scenario: Agent Card endpoint succeeds

- **WHEN** an Agent Card endpoint returns skill data
- **THEN** the frontend uses the card skills as Agent capabilities when available

#### Scenario: Public authorization key endpoint succeeds

- **WHEN** `/authorization/public-key` returns public key metadata
- **THEN** the frontend displays only non-sensitive key summary information

### Requirement: Sensitive Data Protection

The system SHALL NOT display private keys, API keys, raw passwords, full PEM private key material, full authorization credentials, or `configs/config.yaml` content.

#### Scenario: API response contains sensitive fields

- **WHEN** the frontend receives a field name containing private key, API key, password, secret, token, or credential material
- **THEN** the frontend omits or redacts that field before rendering

#### Scenario: Credential status is displayed

- **WHEN** the frontend displays authorization credential information
- **THEN** the system shows only status, issuer, allowed scope summary, expiry, and decision metadata, not the raw signed credential

### Requirement: Demo Presentation Quality

The system SHALL provide a clean visual presentation suitable for a project demonstration rather than a full enterprise administration backend.

#### Scenario: Console is viewed on desktop

- **WHEN** the console is opened on a desktop viewport
- **THEN** the layout presents dense but readable sections for Agent status, topology, trace steps, and audit outcome

#### Scenario: Console is viewed on mobile width

- **WHEN** the console is opened on a narrow viewport
- **THEN** text and controls remain readable without overlapping or clipping
