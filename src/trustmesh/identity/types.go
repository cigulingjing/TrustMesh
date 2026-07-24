package identity

import (
	"crypto/x509/pkix"
	"encoding/asn1"
	"time"
)

const (
	// DefaultStorePath 是本地路径验证使用的默认 PKI 文件目录。
	DefaultStorePath = "certs/development"

	// AgentCertificateHeader 是网关优先读取的 Agent 证书 HTTP header。
	AgentCertificateHeader = "X-TrustMesh-Agent-Certificate"

	// MetadataAgentCertificatePEM 是本地 demo 兼容使用的 A2A metadata 证书字段。
	MetadataAgentCertificatePEM = "agent_certificate_pem"

	// MetadataAgentCertificate 是兼容短字段名的 A2A metadata 证书字段。
	MetadataAgentCertificate = "agent_certificate"

	// OperationEnrollAgent 标识 Agent 入网注册和证书签发 RPC 操作。
	OperationEnrollAgent = "enroll_agent"

	// MetadataIdentityOperation 是身份中心 A2A 请求中的操作字段。
	MetadataIdentityOperation = "operation"

	// MetadataPrivateKeyPEM 是入网 RPC 响应中返回的 Agent 私钥字段。
	MetadataPrivateKeyPEM = "private_key_pem"

	// MetadataCertificatePEM 是入网 RPC 响应中返回的 Agent 证书字段。
	MetadataCertificatePEM = "certificate_pem"

	AgentStatusActive         = "active"
	CertificateStatusActive   = "active"
	CertificateStatusRevoked  = "revoked"
	CertificateStatusDisabled = "disabled"

	ReasonCertificateRequired        = "agent_certificate_required"
	ReasonCertificateInvalid         = "agent_certificate_invalid"
	ReasonCertificateExpired         = "agent_certificate_expired"
	ReasonCertificateUntrusted       = "agent_certificate_untrusted"
	ReasonCertificateSubjectMismatch = "agent_certificate_subject_mismatch"
	ReasonCertificateRevoked         = "agent_certificate_revoked"
	ReasonCertificateUnknown         = "agent_certificate_unknown"
	ReasonCertificateAllowed         = "agent_certificate_allowed"
	ReasonCANotInitialized           = "ca_not_initialized"
	ReasonAgentInactiveOrUnknown     = "agent_inactive_or_unknown"
)

const (
	DefaultCAValidityDays          = 365
	DefaultAgentCertificateDays    = 30
	defaultCertificateBackdateMins = 1
)

var (
	// AgentIDExtensionOID 标识 TrustMesh Agent 身份扩展。
	AgentIDExtensionOID = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 57264, 1, 1}

	trustMeshOrganization = []string{"TrustMesh"}
	caSubject             = pkix.Name{
		CommonName:   "TrustMesh Local Demo CA",
		Organization: trustMeshOrganization,
	}
)

// StoreConfig 描述本地 PKI 文件存储位置。
type StoreConfig struct {
	Root string
}

// DefaultStoreConfig 返回默认本地 PKI 存储配置。
func DefaultStoreConfig() StoreConfig {
	return StoreConfig{Root: DefaultStorePath}
}

// Normalized 补全空的 PKI 存储配置。
func (c StoreConfig) Normalized() StoreConfig {
	if c.Root == "" {
		c.Root = DefaultStorePath
	}
	return c
}

// AgentRecord 是身份中心保存的 Agent 身份记录，不包含业务权限。
type AgentRecord struct {
	AgentID    string `json:"agent_id"`
	AgentName  string `json:"agent_name"`
	Department string `json:"department"`
	EmployeeID string `json:"employee_id,omitempty"`
	Status     string `json:"status"`
}

// CAInfo 是 CA 初始化和展示时返回的非敏感摘要。
type CAInfo struct {
	Subject           string    `json:"subject"`
	SerialNumber      string    `json:"serial_number"`
	FingerprintSHA256 string    `json:"fingerprint_sha256"`
	NotBefore         time.Time `json:"not_before"`
	NotAfter          time.Time `json:"not_after"`
	CertificatePath   string    `json:"certificate_path"`
	MetadataPath      string    `json:"metadata_path"`
}

// IssuanceRecord 记录一次 Agent 证书签发结果，不包含私钥材料。
type IssuanceRecord struct {
	AgentID           string    `json:"agent_id"`
	SerialNumber      string    `json:"serial_number"`
	FingerprintSHA256 string    `json:"fingerprint_sha256"`
	NotBefore         time.Time `json:"not_before"`
	NotAfter          time.Time `json:"not_after"`
	Status            string    `json:"status"`
	CertificatePath   string    `json:"certificate_path"`
	IssuedAt          time.Time `json:"issued_at"`
}

// CertificateSummary 是证书查看和验证时返回的安全摘要。
type CertificateSummary struct {
	AgentID           string    `json:"agent_id"`
	AgentName         string    `json:"agent_name,omitempty"`
	Department        string    `json:"department,omitempty"`
	EmployeeID        string    `json:"employee_id,omitempty"`
	SerialNumber      string    `json:"serial_number"`
	FingerprintSHA256 string    `json:"fingerprint_sha256"`
	NotBefore         time.Time `json:"not_before"`
	NotAfter          time.Time `json:"not_after"`
	Status            string    `json:"status"`
	CertificatePath   string    `json:"certificate_path,omitempty"`
}

// VerificationResult 描述证书认证结果。
type VerificationResult struct {
	Valid              bool                `json:"valid"`
	Reason             string              `json:"reason"`
	AuthenticatedAgent string              `json:"authenticated_agent,omitempty"`
	Summary            *CertificateSummary `json:"summary,omitempty"`
}

// InitCAOptions 控制本地 CA 初始化行为。
type InitCAOptions struct {
	Force bool
	Now   time.Time
}

// RegisterAgentOptions 控制 Agent 注册行为。
type RegisterAgentOptions struct {
	Update bool
}

// IssueOptions 控制 Agent 证书签发行为。
type IssueOptions struct {
	Force     bool
	NotBefore time.Time
	ValidFor  time.Duration
}

// EnrollmentOptions 控制 Agent 通过 RPC 入网时的注册和签发行为。
type EnrollmentOptions struct {
	Update    bool
	Force     bool
	NotBefore time.Time
	ValidFor  time.Duration
}

// EnrollmentBundle 是 Agent 入网 RPC 返回给调用方的密钥和证书材料。
type EnrollmentBundle struct {
	Agent          AgentRecord        `json:"agent"`
	Certificate    CertificateSummary `json:"certificate"`
	PrivateKeyPEM  string             `json:"private_key_pem"`
	CertificatePEM string             `json:"certificate_pem"`
}

type agentCertificateClaims struct {
	AgentID    string `json:"agent_id"`
	AgentName  string `json:"agent_name,omitempty"`
	Department string `json:"department,omitempty"`
	EmployeeID string `json:"employee_id,omitempty"`
}
