## 1. PKI Module Setup

- [x] 1.1 Add an internal identity/PKI module with CA, Agent identity, certificate issuance, certificate summary, and verification result types.
- [x] 1.2 Add local PKI storage configuration with default path `certs/development` and ensure generated private key paths are ignored by version control.
- [x] 1.3 Define certificate constants, AgentID extension OID, default validity periods, and standard failure reason strings.
- [x] 1.4 Add unit-test helpers that create isolated temporary PKI stores without touching real local credentials.

## 2. Local CA Implementation

- [x] 2.1 Implement CA initialization using Go standard library X.509 and ECDSA P-256.
- [x] 2.2 Write CA private key, CA certificate, and CA metadata to local storage with secret-safe file permissions where supported.
- [x] 2.3 Prevent accidental CA overwrite unless an explicit force option is provided.
- [x] 2.4 Add tests for successful CA initialization, duplicate initialization rejection, and secret-safe output.

## 3. Agent Registration And Certificate Issuance

- [x] 3.1 Implement Agent identity registration keyed by AgentID with name, department, employee binding, and status fields.
- [x] 3.2 Reject duplicate AgentID registration unless an explicit update path is used.
- [x] 3.3 Implement Agent key pair generation and X.509 certificate issuance for active registered Agents.
- [x] 3.4 Bind AgentID into the certificate using a parseable certificate field or custom extension.
- [x] 3.5 Store Agent private key, public certificate, identity record, and issuance record; return private key material only through the explicit Agent enrollment RPC.
- [x] 3.6 Add tests proving issued certificates bind AgentID and do not include business authorization policy.

## 4. Certificate Verification And Status

- [x] 4.1 Implement certificate parsing and summary generation with serial number, fingerprint, validity period, AgentID, and status.
- [x] 4.2 Implement certificate verification for CA trust, validity window, expected AgentID, and active issuance status.
- [x] 4.3 Implement certificate revocation or disabling in the local issuance registry.
- [x] 4.4 Add tests for valid certificate, wrong AgentID, expired certificate, untrusted certificate, and revoked certificate cases.

## 5. CLI And Local Smoke Flow

- [x] 5.1 Add a Go CLI entrypoint for identity-center operations.
- [x] 5.2 Implement `init-ca`, `issue-agent`, `verify-agent`, and `show-agent` commands or equivalent subcommands.
- [x] 5.3 Add scripts for initializing demo CA and issuing demo certificates for Agent1 and Agent2.
- [x] 5.4 Add a minimal certificate verification smoke script that succeeds without starting Python Agents.
- [x] 5.5 Ensure CLI output never prints PEM private key blocks or raw private key bytes.

## 6. Gateway Integration

- [x] 6.1 Add gateway configuration for enabling or disabling certificate authentication and configuring the PKI store path.
- [x] 6.2 Add a request certificate extraction path using HTTP header first, with A2A metadata fallback only if needed for local demo compatibility.
- [x] 6.3 Authenticate certificate identity before authorization-center permission checks when certificate authentication is enabled.
- [x] 6.4 Reject missing, invalid, mismatched, expired, untrusted, or revoked certificates before remote A2A routing.
- [x] 6.5 Record authentication failure audit entries without storing certificate private keys or full sensitive PEM material.
- [x] 6.6 Update demo client to optionally attach an Agent certificate to gateway requests.
- [x] 6.7 Add Go gateway tests for certificate-authenticated success, certificate failure before authorization, and authorization still required after certificate success.

## 7. Documentation And Validation

- [x] 7.1 Update README with identity-center commands, local PKI storage layout, and certificate-authenticated smoke flow.
- [x] 7.2 Update `docs/architecture/system-analysis.md` with Agent入网、证书签发、证书认证、授权中心判定的流程说明和 mermaid 图。
- [x] 7.3 Document that certificates carry identity only and permissions remain in the authorization center.
- [x] 7.4 Verify generated PKI private keys are ignored by git and are not present in Agent Cards, audit logs, OpenSpec artifacts, or ordinary management HTTP responses.
- [x] 7.5 Run `go test ./...`, Python tests, OpenSpec validation, and the new identity-center smoke script.

## 8. Optional HTTP Admin Surface

- [x] 8.1 Add local-only HTTP endpoints for Agent registration, certificate issuance, certificate summary, and certificate verification if time remains.
- [x] 8.2 Add tests ensuring HTTP admin responses redact private key material.
- [x] 8.3 Document that the HTTP admin surface is local-demo only until protected by proper operator authentication.

## 9. Agent Enrollment RPC

- [x] 9.1 Update identity design/specs to make Agent入网 a callable A2A JSON-RPC flow that returns the Agent private key and signed certificate to the requesting Agent.
- [x] 9.2 Add an identity-center enrollment API in the Go identity module that registers the Agent, issues a certificate, and returns the key/certificate bundle.
- [x] 9.3 Expose identity-center as a gateway-hosted A2A JSON-RPC Agent with an Agent Card and `/agents/identity-center` endpoint.
- [x] 9.4 Update demo-client and e2e smoke tests so an Agent can call the enrollment RPC and persist the returned key/certificate.
- [x] 9.5 Update README and system-analysis docs with the Agent入网 RPC flow and its local-demo security boundary.
