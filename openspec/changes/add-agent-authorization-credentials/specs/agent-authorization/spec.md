## ADDED Requirements

### Requirement: Authorization center initializes signing keys
The system SHALL provide authorization center signing keys for issuing verifiable Agent authorization credentials.

#### Scenario: Initialize authorization signing key when none exists
- **WHEN** the operator initializes the authorization center in an empty local authorization key store
- **THEN** the system creates an authorization private key, an authorization public key, and key metadata in local storage

#### Scenario: Refuse accidental authorization key overwrite
- **WHEN** the operator initializes authorization signing keys and key material already exists
- **THEN** the system refuses to overwrite existing key material unless an explicit force option is supplied

#### Scenario: Authorization private key is not exposed
- **WHEN** authorization signing key initialization completes
- **THEN** command output, Agent Cards, audit entries, A2A metadata, HTTP responses, and model-visible prompts exclude authorization private key content

### Requirement: Authorization center publishes verification public key
The system SHALL expose the authorization center public key so target Agents can verify authorization credentials.

#### Scenario: Target Agent loads public key
- **WHEN** a target Agent starts with authorization credential verification enabled
- **THEN** the Agent can load the authorization center public key from configured local path or platform endpoint

#### Scenario: Public key response excludes private key
- **WHEN** a caller requests the authorization center public key
- **THEN** the system returns only public key material and non-sensitive key metadata

### Requirement: Authorization center issues signed credentials
The system SHALL issue signed authorization credentials to authenticated Agents according to authorization policy.

#### Scenario: Agent requests credential through authorization-center RPC
- **WHEN** an authenticated Agent sends an A2A JSON-RPC request to the authorization-center endpoint with subject AgentID, target AgentID, target tool, action, and requested data scope
- **THEN** the authorization center evaluates the Agent permission policy and returns a signed authorization credential if the request is allowed

#### Scenario: Reject credential request from unauthenticated Agent
- **WHEN** an Agent requests an authorization credential without trusted identity context such as a verified Agent certificate
- **THEN** the authorization center rejects the request before signing any credential

#### Scenario: Reject credential request outside policy
- **WHEN** an authenticated Agent requests a credential for a target Agent, tool, action, or data scope not allowed by policy
- **THEN** the authorization center refuses to sign the credential and returns a deny reason

### Requirement: Authorization credential contains bounded claims
The system SHALL encode authorization credentials with bounded claims needed by target Agents to enforce tool and data access.

#### Scenario: Credential includes required authorization claims
- **WHEN** the authorization center signs a credential
- **THEN** the credential contains version, issuer, subject AgentID, target AgentID, allowed tools, allowed actions, data scopes, issued time, expiry time, credential ID, signature algorithm, and signature

#### Scenario: Credential excludes private keys and business data
- **WHEN** the authorization center signs a credential
- **THEN** the credential does not contain authorization private keys, Agent private keys, API keys, passwords, salary amounts, or raw finance records

#### Scenario: Credential lifetime is short
- **WHEN** the authorization center signs a credential without an explicit shorter lifetime
- **THEN** the credential expires within the configured short-lived authorization window

### Requirement: Agent carries credential during A2A tool calls
The system SHALL allow the calling Agent to attach an authorization credential to downstream A2A requests.

#### Scenario: Agent obtains credential before downstream call
- **WHEN** Agent1 needs to call Agent2 salary query capability
- **THEN** Agent1 requests an authorization credential from the authorization center before sending the A2A request to Agent2

#### Scenario: Agent attaches credential to downstream metadata
- **WHEN** Agent1 sends the authorized A2A request to Agent2
- **THEN** the request metadata contains the authorization credential under a stable metadata key equivalent to `authorization_credential`

### Requirement: Target Agent verifies credential before tool execution
The target Agent SHALL verify authorization credentials before executing protected tools.

#### Scenario: Valid credential allows tool execution
- **WHEN** Agent2 receives a salary query request with a signed credential whose signature, issuer, expiry, subject AgentID, target AgentID, tool, action, and data scope all match the request
- **THEN** Agent2 proceeds to execute the salary query tool

#### Scenario: Missing credential is rejected
- **WHEN** Agent2 receives a salary query request without an authorization credential while credential verification is enabled
- **THEN** Agent2 rejects the request before executing the salary query tool

#### Scenario: Forged credential is rejected
- **WHEN** Agent2 receives an authorization credential whose signature cannot be verified with the authorization center public key
- **THEN** Agent2 rejects the request before executing the salary query tool

#### Scenario: Expired credential is rejected
- **WHEN** Agent2 receives an authorization credential whose expiry time is before the current time
- **THEN** Agent2 rejects the request before executing the salary query tool

#### Scenario: Target Agent mismatch is rejected
- **WHEN** Agent2 receives a credential whose target AgentID is not Agent2
- **THEN** Agent2 rejects the request before executing the salary query tool

#### Scenario: Tool or action mismatch is rejected
- **WHEN** Agent2 receives a credential that does not allow `salary_query` or `query_salary`
- **THEN** Agent2 rejects the request before executing the salary query tool

#### Scenario: Data scope mismatch is rejected
- **WHEN** Agent2 receives a salary query request for a target employee ID not included in the credential data scope
- **THEN** Agent2 rejects the request before executing the salary query tool

### Requirement: Authorization credential events are audited
The system SHALL record authorization credential issuance and verification outcomes without exposing sensitive key material.

#### Scenario: Credential issuance audit is recorded
- **WHEN** the authorization center signs or denies a credential request
- **THEN** the system records subject AgentID, target AgentID, target tool, action, data scope summary, credential ID if present, decision, reason, and timestamp

#### Scenario: Credential verification audit is recorded
- **WHEN** a target Agent accepts or rejects a credential before tool execution
- **THEN** the system records credential ID if present, subject AgentID if parseable, target AgentID, target tool, action, decision, and reason without recording private key material
