package authorization

import "time"

const (
	// DefaultCredentialStorePath 是本地授权中心签名密钥的默认目录。
	DefaultCredentialStorePath = "certs/development/authorization"

	// CredentialVersion 是 TrustMesh 原型授权凭证的 compact token 版本前缀。
	CredentialVersion = "tm-authz-v1"

	// CredentialIssuer 是授权中心签发凭证时写入的 issuer。
	CredentialIssuer = "trustmesh-authorization-center"

	// CredentialAlgorithm 是授权凭证使用的签名算法标识。
	CredentialAlgorithm = "ES256"

	// MetadataAuthorizationCredential 是 A2A metadata 中携带授权凭证的稳定字段。
	MetadataAuthorizationCredential = "authorization_credential"

	// MetadataAuthorizationOperation 是 authorization-center A2A 请求中的操作字段。
	MetadataAuthorizationOperation = "operation"

	// OperationIssueCredential 标识授权凭证签发 RPC 操作。
	OperationIssueCredential = "issue_authorization_credential"

	// SalaryDataResource 是工资查询场景中的数据资源标识。
	SalaryDataResource = "employee_salary"

	ReasonAuthorizationKeyExists       = "authorization_key_already_exists"
	ReasonAuthorizationKeyMissing      = "authorization_key_not_initialized"
	ReasonAuthorizationCredentialIssue = "authorization_credential_issued"
	ReasonAuthorizationAllowed         = "authorization_credential_allowed"
	ReasonAuthorizationRequired        = "authorization_credential_required"
	ReasonAuthorizationMalformed       = "authorization_credential_malformed"
	ReasonAuthorizationForged          = "authorization_credential_forged"
	ReasonAuthorizationExpired         = "authorization_credential_expired"
	ReasonAuthorizationIssuerMismatch  = "authorization_credential_issuer_mismatch"
	ReasonAuthorizationSubjectMismatch = "authorization_credential_subject_mismatch"
	ReasonAuthorizationTargetMismatch  = "authorization_credential_target_mismatch"
	ReasonAuthorizationToolDenied      = "authorization_credential_tool_denied"
	ReasonAuthorizationActionDenied    = "authorization_credential_action_denied"
	ReasonAuthorizationDataDenied      = "authorization_credential_data_scope_denied"
	ReasonAuthorizationDataRequired    = "authorization_data_scope_required"
	ReasonAuthorizationUnauthenticated = "authorization_credential_unauthenticated"
	ReasonAuthorizationPolicyDenied    = "authorization_policy_denied"
)

const DefaultCredentialLifetime = 5 * time.Minute

// CredentialStoreConfig 描述本地授权签名密钥存储位置。
type CredentialStoreConfig struct {
	Root string
}

// Normalized 补全空的授权密钥存储配置。
func (c CredentialStoreConfig) Normalized() CredentialStoreConfig {
	if c.Root == "" {
		c.Root = DefaultCredentialStorePath
	}
	return c
}

// SigningKeyInfo 是授权签名密钥的非敏感摘要。
type SigningKeyInfo struct {
	KeyID             string    `json:"key_id"`
	Algorithm         string    `json:"algorithm"`
	FingerprintSHA256 string    `json:"fingerprint_sha256"`
	PublicKeyPath     string    `json:"public_key_path"`
	MetadataPath      string    `json:"metadata_path"`
	CreatedAt         time.Time `json:"created_at"`
}

// InitSigningKeyOptions 控制授权签名密钥初始化行为。
type InitSigningKeyOptions struct {
	Force bool
	Now   time.Time
}

// DataScope 描述授权凭证允许访问的数据资源范围。
type DataScope struct {
	Resource    string   `json:"resource"`
	EmployeeIDs []string `json:"employee_ids,omitempty"`
}

// CredentialPayload 是授权中心签名覆盖的授权凭证声明。
type CredentialPayload struct {
	Version            string      `json:"version"`
	Issuer             string      `json:"issuer"`
	SubjectAgentID     string      `json:"subject_agent_id"`
	TargetAgentID      string      `json:"target_agent_id"`
	AllowedTools       []string    `json:"allowed_tools"`
	AllowedActions     []string    `json:"allowed_actions"`
	DataScopes         []DataScope `json:"data_scopes"`
	IssuedAt           time.Time   `json:"issued_at"`
	ExpiresAt          time.Time   `json:"expires_at"`
	JTI                string      `json:"jti"`
	SignatureAlgorithm string      `json:"signature_algorithm"`
}

// IssueCredentialRequest 描述 Agent 申请授权凭证所需的上下文。
type IssueCredentialRequest struct {
	SubjectAgentID string        `json:"subject_agent_id"`
	TargetAgentID  string        `json:"target_agent_id"`
	TargetTool     string        `json:"target_tool"`
	Action         string        `json:"action"`
	DataScopes     []DataScope   `json:"data_scopes"`
	Lifetime       time.Duration `json:"lifetime,omitempty"`
	Now            time.Time     `json:"now,omitempty"`
}

// CredentialSummary 是凭证签发和验证时返回的非敏感摘要。
type CredentialSummary struct {
	JTI                string      `json:"jti"`
	Issuer             string      `json:"issuer"`
	SubjectAgentID     string      `json:"subject_agent_id"`
	TargetAgentID      string      `json:"target_agent_id"`
	AllowedTools       []string    `json:"allowed_tools"`
	AllowedActions     []string    `json:"allowed_actions"`
	DataScopes         []DataScope `json:"data_scopes"`
	IssuedAt           time.Time   `json:"issued_at"`
	ExpiresAt          time.Time   `json:"expires_at"`
	SignatureAlgorithm string      `json:"signature_algorithm"`
}

// IssueCredentialResult 是授权中心签发凭证后返回给调用方的结果。
type IssueCredentialResult struct {
	Credential string            `json:"credential"`
	Summary    CredentialSummary `json:"summary"`
}

// VerifyCredentialRequest 描述目标 Agent 验证凭证时的期望上下文。
type VerifyCredentialRequest struct {
	Credential             string
	ExpectedSubjectAgentID string
	ExpectedTargetAgentID  string
	RequiredTool           string
	RequiredAction         string
	RequiredResource       string
	RequiredEmployeeID     string
	Now                    time.Time
}

// CredentialVerificationResult 描述授权凭证验签和范围校验结果。
type CredentialVerificationResult struct {
	Valid   bool               `json:"valid"`
	Reason  string             `json:"reason"`
	Summary *CredentialSummary `json:"summary,omitempty"`
}

// CredentialAuditSummary 描述凭证签发或验证审计的非敏感字段。
type CredentialAuditSummary struct {
	JTI            string      `json:"jti,omitempty"`
	SubjectAgentID string      `json:"subject_agent_id,omitempty"`
	TargetAgentID  string      `json:"target_agent_id,omitempty"`
	TargetTool     string      `json:"target_tool,omitempty"`
	Action         string      `json:"action,omitempty"`
	DataScopes     []DataScope `json:"data_scopes,omitempty"`
	Decision       string      `json:"decision"`
	Reason         string      `json:"reason"`
	Timestamp      time.Time   `json:"timestamp"`
}
