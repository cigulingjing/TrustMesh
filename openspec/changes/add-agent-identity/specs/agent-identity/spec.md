## ADDED Requirements

### Requirement: Identity center initializes a local CA
The system SHALL provide an identity center capability that initializes a local certificate authority for path-verification use.

#### Scenario: Initialize CA when no CA exists
- **WHEN** the operator runs the CA initialization command with an empty PKI storage directory
- **THEN** the system creates a CA private key, a CA certificate, and CA metadata in local storage

#### Scenario: Refuse accidental CA overwrite
- **WHEN** the operator runs the CA initialization command and CA material already exists
- **THEN** the system refuses to overwrite the existing CA unless an explicit force option is supplied

#### Scenario: CA private key is not exposed
- **WHEN** CA initialization completes
- **THEN** command output, logs, Agent Cards, audit entries, and HTTP responses exclude the CA private key content

### Requirement: Identity center registers Agent identity
The system SHALL register Agent identity records before issuing certificates.

#### Scenario: Register a new Agent identity
- **WHEN** the operator registers an Agent with AgentID, Agent name, department, optional employee binding, and status
- **THEN** the system stores an Agent identity record keyed by AgentID

#### Scenario: Reject duplicate AgentID registration
- **WHEN** the operator registers an AgentID that already exists
- **THEN** the system rejects the registration unless an explicit update operation is used

#### Scenario: Registered identity contains no permissions
- **WHEN** an Agent identity record is stored
- **THEN** the record contains identity and status fields but does not contain business permissions such as salary query access

### Requirement: Identity center issues Agent key pair and certificate
The system SHALL issue an Agent key pair and an X.509 certificate signed by the local CA for a registered Agent.

#### Scenario: Issue certificate for registered Agent
- **WHEN** the operator requests certificate issuance for a registered active Agent
- **THEN** the system generates an Agent private key, an Agent public certificate signed by the local CA, and an issuance record

#### Scenario: Certificate binds AgentID
- **WHEN** the system issues an Agent certificate
- **THEN** the certificate contains a verifiable AgentID binding that can be parsed during gateway authentication

#### Scenario: Certificate excludes authorization policy
- **WHEN** the system issues an Agent certificate
- **THEN** the certificate does not contain target Agent permissions, target tool permissions, salary data permissions, or policy decisions

#### Scenario: Agent private key is returned only by enrollment RPC
- **WHEN** an Agent joins the platform through the identity-center enrollment RPC
- **THEN** the system returns the newly generated Agent private key and signed certificate to the requesting Agent
- **AND** ordinary management endpoints, Agent Cards, audit logs, and model-visible prompts do not expose private key material

### Requirement: Agent enrolls through identity-center RPC
The system SHALL expose an A2A JSON-RPC enrollment interface so a joining Agent can request identity material from the identity center.

#### Scenario: Agent requests enrollment through A2A
- **WHEN** a joining Agent sends an A2A `SendMessage` request to the identity-center endpoint with AgentID, Agent name, department, optional employee binding, and enrollment operation metadata
- **THEN** the identity center registers the Agent identity, generates an Agent key pair, signs an X.509 certificate with the local CA, stores the issuance record, and returns the Agent private key PEM plus certificate PEM in the A2A response

#### Scenario: Enrollment RPC requires identity fields
- **WHEN** the enrollment RPC request omits AgentID, Agent name, or department
- **THEN** the identity center rejects the request before issuing key material

#### Scenario: Enrollment certificate can authenticate later requests
- **WHEN** an Agent receives a key/certificate bundle from the enrollment RPC
- **THEN** the returned certificate verifies successfully for that AgentID and can be used by the gateway certificate-authenticated request path

### Requirement: Identity center verifies Agent certificates
The system SHALL verify Agent certificates before the gateway accepts a certificate-backed Agent identity.

#### Scenario: Verify valid certificate
- **WHEN** a certificate is signed by the local CA, is within its validity window, binds the expected AgentID, and has active issuance status
- **THEN** verification succeeds and returns the authenticated AgentID and certificate summary

#### Scenario: Reject wrong AgentID binding
- **WHEN** a certificate is validly signed but binds a different AgentID than the request claims
- **THEN** verification fails with a reason equivalent to `agent_certificate_subject_mismatch`

#### Scenario: Reject expired certificate
- **WHEN** a certificate is outside its validity window
- **THEN** verification fails with a reason equivalent to `agent_certificate_expired`

#### Scenario: Reject untrusted certificate
- **WHEN** a certificate is not signed by the configured local CA
- **THEN** verification fails with a reason equivalent to `agent_certificate_untrusted`

### Requirement: Identity center tracks certificate status
The system SHALL track issued certificate records and support disabling or revoking a certificate for path-verification use.

#### Scenario: Revoke issued certificate
- **WHEN** the operator revokes an issued Agent certificate by serial number or AgentID
- **THEN** the system marks the certificate record as revoked without deleting historical issuance metadata

#### Scenario: Reject revoked certificate
- **WHEN** the gateway verifies a certificate whose issuance record is revoked
- **THEN** verification fails with a reason equivalent to `agent_certificate_revoked`

#### Scenario: Show certificate summary
- **WHEN** the operator requests certificate information for an Agent
- **THEN** the system returns AgentID, certificate serial number, fingerprint, validity period, and status without returning private key content

### Requirement: Gateway authenticates Agent certificate before authorization
The Go gateway SHALL authenticate the Agent certificate before performing authorization-center permission checks when certificate authentication is enabled.

#### Scenario: Certificate authentication succeeds before authorization
- **WHEN** a request to the gateway includes an Agent certificate that verifies successfully and the certificate AgentID matches `source_agent_id`
- **THEN** the gateway proceeds to the existing authorization-center permission check

#### Scenario: Certificate authentication fails before authorization
- **WHEN** a request to the gateway lacks a required certificate or includes an invalid certificate while certificate authentication is enabled
- **THEN** the gateway rejects the request before remote A2A routing and records an authentication failure audit entry without recording certificate private key material

#### Scenario: Certificate identity remains separate from authorization
- **WHEN** certificate authentication succeeds for Agent1
- **THEN** the gateway still requires a separate authorization-center allow permission before Agent1 can access Agent2 capabilities

### Requirement: PKI local storage is secret-safe
The system SHALL keep generated private keys and sensitive PKI material out of repository-tracked outputs and model-visible contexts.

#### Scenario: PKI files are ignored by version control
- **WHEN** the identity center creates local PKI material under the default storage path
- **THEN** private key files and default PKI storage paths are ignored by version control

#### Scenario: Logs and responses redact sensitive material
- **WHEN** identity center commands, gateway endpoints, or tests display PKI results
- **THEN** they display only non-sensitive summaries and do not print PEM private key blocks, except the explicit Agent enrollment RPC response consumed by the joining Agent
