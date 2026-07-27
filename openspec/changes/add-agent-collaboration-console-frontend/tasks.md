## 1. Frontend Project Setup

- [x] 1.1 Create `frontend/` Vite React TypeScript project structure with package scripts.
- [x] 1.2 Add Ant Design, React Flow, Tailwind CSS, TypeScript, Vite, and lint/build dependencies.
- [x] 1.3 Configure TypeScript, Vite, Tailwind CSS, PostCSS, and root HTML entry.
- [x] 1.4 Add frontend directory documentation or README notes for local startup.

## 2. Data Models And API Layer

- [x] 2.1 Define TypeScript view models for Agent, CertificateSummary, Capability, TopologyNode, TraceStep, Trace, and AuditEntry.
- [x] 2.2 Implement TrustMesh API client for `/registry/agents`, Agent Card endpoints, `/audit/logs`, and `/authorization/public-key`.
- [x] 2.3 Implement response normalization that maps current Go Gateway responses into frontend view models.
- [x] 2.4 Implement sensitive-field redaction for private keys, API keys, PEM private key material, raw credentials, passwords, secrets, and tokens.
- [x] 2.5 Add Mock data matching the current Research Agent, Finance Agent, Identity Center, Authorization Center, salary query, certificate, authorization credential, and trace scenarios.
- [x] 2.6 Implement data loading hooks that use backend data when available and Mock fallback when unavailable.

## 3. Layout And Shared Components

- [x] 3.1 Implement app shell with sidebar/top navigation for Agent Management, Agent Network Topology, and Request Trace Detail.
- [x] 3.2 Implement status badges, domain labels, capability tags, certificate summary panels, and trace decision indicators.
- [x] 3.3 Implement loading, error, and Mock fallback state indicators suitable for Demo presentation.
- [x] 3.4 Ensure responsive layout prevents text overlap on desktop and mobile widths.

## 4. Agent Management View

- [x] 4.1 Implement Agent list showing name, AgentID, domain, status, and created time or fallback lifecycle timestamp.
- [x] 4.2 Implement Agent detail panel showing identity fields, department, capability list, and A2A endpoint summary.
- [x] 4.3 Implement certificate/identity summary panel showing subject, issuer, organization, validity, fingerprint/status, and capability scope summary.
- [x] 4.4 Ensure Identity Center and Authorization Center are represented as platform Agents or service nodes without exposing private material.

## 5. Agent Network Topology View

- [x] 5.1 Implement React Flow topology with Research Agent, Finance Agent, A2A Gateway, Identity Center, and Authorization Center nodes.
- [x] 5.2 Implement node styling for Agent, Gateway, Identity, and Authorization node types.
- [x] 5.3 Implement edge labels showing A2A Request, Verify Certificate, Issue Credential, Permission Check, and Tool Call.
- [x] 5.4 Implement selectable topology nodes with side details for responsibilities, domain, status, and relevant backend endpoint.
- [x] 5.5 Implement a simple collaboration flow highlight control for the current salary query path.

## 6. Request Trace Detail View

- [x] 6.1 Implement trace selector for allowed self-salary query and denied other-employee query.
- [x] 6.2 Implement timeline showing request, gateway route, identity check, authorization credential issue, Agent2 verification, tool execution, and audit result.
- [x] 6.3 Map available `/audit/logs` entries into trace summaries when backend audit data exists.
- [x] 6.4 Display final decision, reason, latency/fallback latency, and result summary without exposing raw credential or sensitive fields.
- [x] 6.5 Ensure denied traces clearly show whether denial occurred at credential verification, policy, or data-level rule.

## 7. Documentation And Verification

- [x] 7.1 Update root README with frontend directory purpose, install/start/build commands, and Demo flow.
- [x] 7.2 Add frontend build verification command and ensure `npm run build` succeeds.
- [x] 7.3 Run existing Go tests and Python unit tests to verify frontend addition did not affect backend behavior.
- [x] 7.4 Run `openspec validate --changes add-agent-collaboration-console-frontend`.
- [x] 7.5 Capture or inspect desktop and mobile layout states before marking implementation complete.
