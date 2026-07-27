package authorization

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// IssueCredential 签发一个短期授权凭证，不执行业务策略判断。
func (s *CredentialStore) IssueCredential(request IssueCredentialRequest) (IssueCredentialResult, error) {
	key, err := s.loadPrivateKey()
	if err != nil {
		return IssueCredentialResult{}, err
	}
	now := request.Now
	if now.IsZero() {
		now = s.now()
	}
	now = now.UTC()
	lifetime := request.Lifetime
	if lifetime <= 0 || lifetime > DefaultCredentialLifetime {
		lifetime = DefaultCredentialLifetime
	}
	jti, err := randomCredentialID()
	if err != nil {
		return IssueCredentialResult{}, err
	}
	payload := CredentialPayload{
		Version:            CredentialVersion,
		Issuer:             CredentialIssuer,
		SubjectAgentID:     strings.TrimSpace(request.SubjectAgentID),
		TargetAgentID:      strings.TrimSpace(request.TargetAgentID),
		AllowedTools:       []string{strings.TrimSpace(request.TargetTool)},
		AllowedActions:     []string{strings.TrimSpace(request.Action)},
		DataScopes:         normalizeDataScopes(request.DataScopes),
		IssuedAt:           now,
		ExpiresAt:          now.Add(lifetime).UTC(),
		JTI:                jti,
		SignatureAlgorithm: CredentialAlgorithm,
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return IssueCredentialResult{}, err
	}
	signature, err := signPayload(key, payloadBytes)
	if err != nil {
		return IssueCredentialResult{}, err
	}
	credential := strings.Join([]string{
		CredentialVersion,
		base64.RawURLEncoding.EncodeToString(payloadBytes),
		base64.RawURLEncoding.EncodeToString(signature),
	}, ".")
	return IssueCredentialResult{
		Credential: credential,
		Summary:    summaryFromPayload(payload),
	}, nil
}

// VerifyCredential 验证授权凭证签名、有效期、目标工具和数据范围。
func (s *CredentialStore) VerifyCredential(request VerifyCredentialRequest) CredentialVerificationResult {
	if strings.TrimSpace(request.Credential) == "" {
		return invalidCredentialResult(ReasonAuthorizationRequired, nil)
	}
	publicKey, err := s.loadPublicKey()
	if err != nil {
		return invalidCredentialResult(ReasonAuthorizationKeyMissing, nil)
	}
	payload, payloadBytes, signature, err := parseCredential(request.Credential)
	if err != nil {
		return invalidCredentialResult(ReasonAuthorizationMalformed, nil)
	}
	summary := summaryFromPayload(payload)
	if !verifyPayload(publicKey, payloadBytes, signature) {
		return invalidCredentialResult(ReasonAuthorizationForged, &summary)
	}
	now := request.Now
	if now.IsZero() {
		now = s.now()
	}
	now = now.UTC()
	if payload.Version != CredentialVersion || payload.Issuer != CredentialIssuer {
		return invalidCredentialResult(ReasonAuthorizationIssuerMismatch, &summary)
	}
	if now.After(payload.ExpiresAt) {
		return invalidCredentialResult(ReasonAuthorizationExpired, &summary)
	}
	if request.ExpectedSubjectAgentID != "" && payload.SubjectAgentID != request.ExpectedSubjectAgentID {
		return invalidCredentialResult(ReasonAuthorizationSubjectMismatch, &summary)
	}
	if request.ExpectedTargetAgentID != "" && payload.TargetAgentID != request.ExpectedTargetAgentID {
		return invalidCredentialResult(ReasonAuthorizationTargetMismatch, &summary)
	}
	if request.RequiredTool != "" && !contains(payload.AllowedTools, request.RequiredTool) {
		return invalidCredentialResult(ReasonAuthorizationToolDenied, &summary)
	}
	if request.RequiredAction != "" && !contains(payload.AllowedActions, request.RequiredAction) {
		return invalidCredentialResult(ReasonAuthorizationActionDenied, &summary)
	}
	if request.RequiredResource != "" || request.RequiredEmployeeID != "" {
		if !scopeAllows(payload.DataScopes, request.RequiredResource, request.RequiredEmployeeID) {
			return invalidCredentialResult(ReasonAuthorizationDataDenied, &summary)
		}
	}
	return CredentialVerificationResult{Valid: true, Reason: ReasonAuthorizationAllowed, Summary: &summary}
}

// IssueAuthorizationCredential 根据授权中心权限和数据范围策略签发凭证。
func (c *AuthorizationCenter) IssueAuthorizationCredential(request IssueCredentialRequest) (IssueCredentialResult, string, error) {
	request.SubjectAgentID = strings.TrimSpace(request.SubjectAgentID)
	request.TargetAgentID = strings.TrimSpace(request.TargetAgentID)
	request.TargetTool = strings.TrimSpace(request.TargetTool)
	request.Action = strings.TrimSpace(request.Action)

	allowed, reason := c.AuthorizeAgentToolAccess(request.SubjectAgentID, request.TargetAgentID, request.TargetTool, request.Action)
	if !allowed {
		return IssueCredentialResult{}, reason, ErrAuthorizationCredentialDenied
	}
	if ok, reason := c.authorizeDataScopes(request.SubjectAgentID, request.DataScopes); !ok {
		return IssueCredentialResult{}, reason, ErrAuthorizationCredentialDenied
	}
	result, err := c.credentialStore.IssueCredential(request)
	if err != nil {
		return IssueCredentialResult{}, err.Error(), err
	}
	c.recordCredentialAudit(result.Summary, "allow", ReasonAuthorizationCredentialIssue)
	return result, ReasonAuthorizationCredentialIssue, nil
}

// VerifyAuthorizationCredential 使用授权中心公钥验证授权凭证。
func (c *AuthorizationCenter) VerifyAuthorizationCredential(request VerifyCredentialRequest) CredentialVerificationResult {
	result := c.credentialStore.VerifyCredential(request)
	if result.Summary != nil {
		decision := "deny"
		if result.Valid {
			decision = "allow"
		}
		c.recordCredentialAudit(*result.Summary, decision, result.Reason)
	}
	return result
}

// PublicSigningKeyPEM 返回授权中心验签公钥 PEM 和非敏感摘要。
func (c *AuthorizationCenter) PublicSigningKeyPEM() ([]byte, SigningKeyInfo, error) {
	return c.credentialStore.PublicKeyPEM()
}

// InitSigningKey 初始化授权中心本地签名密钥。
func (c *AuthorizationCenter) InitSigningKey(options InitSigningKeyOptions) (SigningKeyInfo, error) {
	return c.credentialStore.InitSigningKey(options)
}

// SigningKeyInfo 返回授权中心签名公钥摘要。
func (c *AuthorizationCenter) SigningKeyInfo() (SigningKeyInfo, error) {
	return c.credentialStore.SigningKeyInfo()
}

func signPayload(key *ecdsa.PrivateKey, payload []byte) ([]byte, error) {
	digest := sha256.Sum256(payload)
	return ecdsa.SignASN1(rand.Reader, key, digest[:])
}

func verifyPayload(key *ecdsa.PublicKey, payload []byte, signature []byte) bool {
	digest := sha256.Sum256(payload)
	return ecdsa.VerifyASN1(key, digest[:], signature)
}

func parseCredential(credential string) (CredentialPayload, []byte, []byte, error) {
	parts := strings.Split(credential, ".")
	if len(parts) != 3 || parts[0] != CredentialVersion {
		return CredentialPayload{}, nil, nil, errors.New(ReasonAuthorizationMalformed)
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return CredentialPayload{}, nil, nil, err
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return CredentialPayload{}, nil, nil, err
	}
	var payload CredentialPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return CredentialPayload{}, nil, nil, err
	}
	return payload, payloadBytes, signature, nil
}

func normalizeDataScopes(scopes []DataScope) []DataScope {
	normalized := make([]DataScope, 0, len(scopes))
	for _, scope := range scopes {
		resource := strings.TrimSpace(scope.Resource)
		if resource == "" {
			resource = SalaryDataResource
		}
		employeeIDs := make([]string, 0, len(scope.EmployeeIDs))
		for _, employeeID := range scope.EmployeeIDs {
			if value := strings.TrimSpace(employeeID); value != "" {
				employeeIDs = append(employeeIDs, value)
			}
		}
		normalized = append(normalized, DataScope{Resource: resource, EmployeeIDs: employeeIDs})
	}
	return normalized
}

func summaryFromPayload(payload CredentialPayload) CredentialSummary {
	return CredentialSummary{
		JTI:                payload.JTI,
		Issuer:             payload.Issuer,
		SubjectAgentID:     payload.SubjectAgentID,
		TargetAgentID:      payload.TargetAgentID,
		AllowedTools:       append([]string(nil), payload.AllowedTools...),
		AllowedActions:     append([]string(nil), payload.AllowedActions...),
		DataScopes:         append([]DataScope(nil), payload.DataScopes...),
		IssuedAt:           payload.IssuedAt,
		ExpiresAt:          payload.ExpiresAt,
		SignatureAlgorithm: payload.SignatureAlgorithm,
	}
}

func invalidCredentialResult(reason string, summary *CredentialSummary) CredentialVerificationResult {
	return CredentialVerificationResult{Valid: false, Reason: reason, Summary: summary}
}

func randomCredentialID() (string, error) {
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	return "authz-" + hex.EncodeToString(data[:]), nil
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func scopeAllows(scopes []DataScope, resource string, employeeID string) bool {
	for _, scope := range scopes {
		if resource != "" && scope.Resource != resource {
			continue
		}
		if employeeID == "" {
			return true
		}
		for _, allowedEmployeeID := range scope.EmployeeIDs {
			if allowedEmployeeID == employeeID {
				return true
			}
		}
	}
	return false
}

func (c *AuthorizationCenter) authorizeDataScopes(subjectAgentID string, scopes []DataScope) (bool, string) {
	if len(scopes) == 0 {
		return false, ReasonAuthorizationDataRequired
	}
	c.mu.RLock()
	agent, ok := c.agents[subjectAgentID]
	c.mu.RUnlock()
	if !ok || agent.EmployeeID == "" {
		return false, ReasonAuthorizationDataDenied
	}
	for _, scope := range normalizeDataScopes(scopes) {
		if scope.Resource != SalaryDataResource || len(scope.EmployeeIDs) == 0 {
			return false, ReasonAuthorizationDataDenied
		}
		for _, employeeID := range scope.EmployeeIDs {
			if employeeID != agent.EmployeeID {
				return false, ReasonAuthorizationDataDenied
			}
		}
	}
	return true, ReasonAuthorizationAllowed
}

func (c *AuthorizationCenter) recordCredentialAudit(summary CredentialSummary, decision string, reason string) {
	c.RecordAudit(AuditEntry{
		SourceAgentID: summary.SubjectAgentID,
		TargetAgentID: summary.TargetAgentID,
		TargetTool:    strings.Join(summary.AllowedTools, ","),
		Action:        strings.Join(summary.AllowedActions, ","),
		Decision:      decision,
		Reason:        fmt.Sprintf("%s:%s", reason, summary.JTI),
	})
}
