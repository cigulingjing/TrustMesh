## 1. Authorization Credential Model And Key Store

- [x] 1.1 Add authorization credential constants, metadata key names, failure reason strings, default credential lifetime, and authorization key store configuration.
- [x] 1.2 Define Go types for authorization signing key metadata, credential payload, data scope, issue request, issue result, verification result, and audit summary.
- [x] 1.3 Implement local authorization signing key storage with private key, public key, and metadata paths using secret-safe file permissions.
- [x] 1.4 Add `.gitignore` coverage for generated authorization private keys and local authorization key material.
- [x] 1.5 Add isolated unit-test helpers for authorization key stores without touching real local credentials.

## 2. Signing Key Initialization And Public Key Access

- [x] 2.1 Implement authorization signing key initialization using ECDSA P-256 and SHA-256 compatible key material.
- [x] 2.2 Refuse accidental authorization key overwrite unless explicit force option is provided.
- [x] 2.3 Implement public key PEM export and non-sensitive key summary generation.
- [x] 2.4 Add Go unit tests for key initialization, duplicate rejection, public key export, and private key redaction.

## 3. Credential Signing And Verification

- [x] 3.1 Implement `tm-authz-v1.<payload>.<signature>` compact credential encoding using base64url payload bytes and signature bytes.
- [x] 3.2 Implement credential signing with authorization center private key and short default expiry.
- [x] 3.3 Implement credential parsing and signature verification with authorization center public key.
- [x] 3.4 Implement claim validation for issuer, expiry, subject AgentID, target AgentID, allowed tools, allowed actions, and data scopes.
- [x] 3.5 Add Go unit tests for valid credential, malformed credential, forged signature, expired credential, subject mismatch, target mismatch, tool/action mismatch, and data scope mismatch.
- [x] 3.6 Ensure signed credentials do not contain private keys, salary amounts, raw finance records, API keys, passwords, or model-visible secrets.

## 4. Authorization-Center RPC

- [x] 4.1 Add an authorization-center AgentID, Agent Card, and A2A JSON-RPC route under `/agents/authorization-center`.
- [x] 4.2 Implement authorization-center executor that accepts credential issue requests from A2A metadata.
- [x] 4.3 Authenticate credential issue requests with trusted Agent certificate context before evaluating policy.
- [x] 4.4 Evaluate existing authorization policy for requested subject Agent, target Agent, tool, action, and data scope before signing.
- [x] 4.5 Return signed credential and non-sensitive credential summary on allow; return deny reason without credential on failure.
- [x] 4.6 Add Go gateway tests for successful credential issue, unauthenticated request rejection, unauthorized request rejection, and secret-safe responses.

## 5. Gateway And Agent Integration

- [x] 5.1 Add Go Gateway configuration for authorization key store path, authorization-center public key path, and credential requirement mode.
- [x] 5.2 Add demo-client support for requesting an authorization credential from `/agents/authorization-center` for local smoke testing.
- [x] 5.3 Update Python dependencies or local helper code so target Agents can verify ECDSA P-256 authorization credentials.
- [x] 5.4 Add Python common authorization credential verifier that loads the authorization center public key and validates token claims.
- [x] 5.5 Update Python Agent1 to request an authorization credential before calling Agent2 and attach it as `authorization_credential` metadata.
- [x] 5.6 Update Python Agent2 to verify `authorization_credential` before executing `salary_query` when credential verification is enabled.
- [x] 5.7 Preserve a compatibility switch that allows the old deterministic metadata path when authorization credential verification is disabled.

## 6. E2E Tests And Documentation

- [x] 6.1 Add scripts for initializing local authorization signing keys and exporting the public key for Agents.
- [x] 6.2 Add e2e smoke test for Agent1 requesting a credential, attaching it to Agent2, and completing the allowed self-salary query.
- [x] 6.3 Add e2e smoke tests for missing credential, forged credential, expired credential, tool/action mismatch, and data scope mismatch denial paths.
- [x] 6.4 Update `tests/test_trustmesh_flow.sh` to include authorization credential checks behind an explicit environment variable.
- [x] 6.5 Update README with authorization credential initialization, request, verification, and smoke-test commands.
- [x] 6.6 Update `docs/architecture/system-analysis.md` with authorization credential request and verification flow diagrams.
- [x] 6.7 Run `go test ./...`, Python unit tests, authorization credential e2e smoke, existing certificate A2A smoke, and `openspec validate --changes add-agent-authorization-credentials`.
