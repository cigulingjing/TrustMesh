## 1. PKI Module Setup

- [ ] 1.1 Add an internal identity/PKI module with CA, Agent identity, certificate issuance, certificate summary, and verification result types.
- [ ] 1.2 Add local PKI storage configuration with default path `certs/development` and ensure generated private key paths are ignored by version control.
- [ ] 1.3 Define certificate constants, AgentID extension OID, default validity periods, and standard failure reason strings.
- [ ] 1.4 Add unit-test helpers that create isolated temporary PKI stores without touching real local credentials.

## 2. Local CA Implementation

- [ ] 2.1 Implement CA initialization using Go standard library X.509 and ECDSA P-256.
- [ ] 2.2 Write CA private key, CA certificate, and CA metadata to local storage with secret-safe file permissions where supported.
- [ ] 2.3 Prevent accidental CA overwrite unless an explicit force option is provided.
- [ ] 2.4 Add tests for successful CA initialization, duplicate initialization rejection, and secret-safe output.

## 3. Agent Registration And Certificate Issuance

- [ ] 3.1 Implement Agent identity registration keyed by AgentID with name, department, employee binding, and status fields.
- [ ] 3.2 Reject duplicate AgentID registration unless an explicit update path is used.
- [ ] 3.3 Implement Agent key pair generation and X.509 certificate issuance for active registered Agents.
- [ ] 3.4 Bind AgentID into the certificate using a parseable certificate field or custom extension.
- [ ] 3.5 Store Agent private key, public certificate, identity record, and issuance record without returning private key material.
- [ ] 3.6 Add tests proving issued certificates bind AgentID and do not include business authorization policy.

## 4. Certificate Verification And Status

- [ ] 4.1 Implement certificate parsing and summary generation with serial number, fingerprint, validity period, AgentID, and status.
- [ ] 4.2 Implement certificate verification for CA trust, validity window, expected AgentID, and active issuance status.
- [ ] 4.3 Implement certificate revocation or disabling in the local issuance registry.
- [ ] 4.4 Add tests for valid certificate, wrong AgentID, expired certificate, untrusted certificate, and revoked certificate cases.

## 5. CLI And Local Smoke Flow

- [ ] 5.1 Add a Go CLI entrypoint for identity-center operations.
- [ ] 5.2 Implement `init-ca`, `issue-agent`, `verify-agent`, and `show-agent` commands or equivalent subcommands.
- [ ] 5.3 Add scripts for initializing demo CA and issuing demo certificates for Agent1 and Agent2.
- [ ] 5.4 Add a minimal certificate verification smoke script that succeeds without starting Python Agents.
- [ ] 5.5 Ensure CLI output never prints PEM private key blocks or raw private key bytes.

## 6. Gateway Integration

- [ ] 6.1 Add gateway configuration for enabling or disabling certificate authentication and configuring the PKI store path.
- [ ] 6.2 Add a request certificate extraction path using HTTP header first, with A2A metadata fallback only if needed for local demo compatibility.
- [ ] 6.3 Authenticate certificate identity before authorization-center permission checks when certificate authentication is enabled.
- [ ] 6.4 Reject missing, invalid, mismatched, expired, untrusted, or revoked certificates before remote A2A routing.
- [ ] 6.5 Record authentication failure audit entries without storing certificate private keys or full sensitive PEM material.
- [ ] 6.6 Update demo client to optionally attach an Agent certificate to gateway requests.
- [ ] 6.7 Add Go gateway tests for certificate-authenticated success, certificate failure before authorization, and authorization still required after certificate success.

## 7. Documentation And Validation

- [ ] 7.1 Update README with identity-center commands, local PKI storage layout, and certificate-authenticated smoke flow.
- [ ] 7.2 Update `docs/architecture/system-analysis.md` with Agent入网、证书签发、证书认证、授权中心判定的流程说明和 mermaid 图。
- [ ] 7.3 Document that certificates carry identity only and permissions remain in the authorization center.
- [ ] 7.4 Verify generated PKI private keys are ignored by git and are not present in Agent Cards, audit logs, OpenSpec artifacts, or HTTP responses.
- [ ] 7.5 Run `go test ./...`, Python tests, OpenSpec validation, and the new identity-center smoke script.

## 8. Optional HTTP Admin Surface

- [ ] 8.1 Add local-only HTTP endpoints for Agent registration, certificate issuance, certificate summary, and certificate verification if time remains.
- [ ] 8.2 Add tests ensuring HTTP admin responses redact private key material.
- [ ] 8.3 Document that the HTTP admin surface is local-demo only until protected by proper operator authentication.
