package identity

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"
)

// InitCA 初始化本地演示 CA，默认拒绝覆盖已有 CA 材料。
func (c *Center) InitCA(options InitCAOptions) (CAInfo, error) {
	now := options.Now
	if now.IsZero() {
		now = c.now()
	}
	now = now.UTC()

	if !options.Force && (fileExists(c.caKeyPath()) || fileExists(c.caCertPath())) {
		return CAInfo{}, ErrCAAlreadyExists
	}
	if err := ensureDir(c.caDir(), 0o700); err != nil {
		return CAInfo{}, err
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return CAInfo{}, err
	}
	serial, err := randomSerial()
	if err != nil {
		return CAInfo{}, err
	}
	template := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               caSubject,
		NotBefore:             now.Add(-defaultCertificateBackdateMins * time.Minute),
		NotAfter:              now.Add(DefaultCAValidityDays * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return CAInfo{}, err
	}
	keyPEM, err := encodeECPrivateKey(key)
	if err != nil {
		return CAInfo{}, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})

	if err := writeFile(c.caKeyPath(), keyPEM, 0o600); err != nil {
		return CAInfo{}, err
	}
	if err := writeFile(c.caCertPath(), certPEM, 0o644); err != nil {
		return CAInfo{}, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return CAInfo{}, err
	}
	info := caInfoFromCertificate(cert, c.caCertPath(), c.caMetadataPath())
	if err := writeJSON(c.caMetadataPath(), info, 0o644); err != nil {
		return CAInfo{}, err
	}
	return info, nil
}

// RegisterAgent 保存 Agent 身份记录，除非指定 Update，否则拒绝重复 AgentID。
func (c *Center) RegisterAgent(record AgentRecord, options RegisterAgentOptions) (AgentRecord, error) {
	record.AgentID = strings.TrimSpace(record.AgentID)
	if err := validateAgentID(record.AgentID); err != nil {
		return AgentRecord{}, err
	}
	record.Status = defaultStatus(record.Status)
	if fileExists(c.agentIdentityPath(record.AgentID)) && !options.Update {
		return AgentRecord{}, ErrAgentAlreadyExists
	}
	if err := ensureDir(c.agentDir(record.AgentID), 0o700); err != nil {
		return AgentRecord{}, err
	}
	if err := writeJSON(c.agentIdentityPath(record.AgentID), record, 0o644); err != nil {
		return AgentRecord{}, err
	}
	return record, nil
}

// Agent 读取已注册 Agent 身份记录。
func (c *Center) Agent(agentID string) (AgentRecord, error) {
	if err := validateAgentID(agentID); err != nil {
		return AgentRecord{}, err
	}
	var record AgentRecord
	if err := readJSON(c.agentIdentityPath(agentID), &record); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return AgentRecord{}, ErrAgentNotFound
		}
		return AgentRecord{}, err
	}
	return record, nil
}

// IssueAgent 为已注册且 active 的 Agent 生成本地密钥对并签发证书。
func (c *Center) IssueAgent(agentID string, options IssueOptions) (CertificateSummary, error) {
	record, err := c.Agent(agentID)
	if err != nil {
		return CertificateSummary{}, err
	}
	if record.Status != AgentStatusActive {
		return CertificateSummary{}, ErrAgentInactive
	}
	if !options.Force && (fileExists(c.agentKeyPath(agentID)) || fileExists(c.agentCertPath(agentID))) {
		return CertificateSummary{}, ErrAgentCertificateExists
	}

	caCert, caKey, err := c.loadCA()
	if err != nil {
		return CertificateSummary{}, err
	}

	now := c.now()
	notBefore := options.NotBefore
	if notBefore.IsZero() {
		notBefore = now.Add(-defaultCertificateBackdateMins * time.Minute)
	}
	notBefore = notBefore.UTC()
	validFor := options.ValidFor
	if validFor == 0 {
		validFor = DefaultAgentCertificateDays * 24 * time.Hour
	}
	notAfter := notBefore.Add(validFor).UTC()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return CertificateSummary{}, err
	}
	serial, err := randomSerial()
	if err != nil {
		return CertificateSummary{}, err
	}
	claims := agentCertificateClaims{
		AgentID:    record.AgentID,
		AgentName:  record.AgentName,
		Department: record.Department,
		EmployeeID: record.EmployeeID,
	}
	claimsDER, err := json.Marshal(claims)
	if err != nil {
		return CertificateSummary{}, err
	}
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:         record.AgentID,
			Organization:       trustMeshOrganization,
			OrganizationalUnit: []string{record.Department},
		},
		NotBefore:   notBefore,
		NotAfter:    notAfter,
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		ExtraExtensions: []pkix.Extension{
			{Id: AgentIDExtensionOID, Value: claimsDER},
		},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, caCert, &key.PublicKey, caKey)
	if err != nil {
		return CertificateSummary{}, err
	}
	keyPEM, err := encodeECPrivateKey(key)
	if err != nil {
		return CertificateSummary{}, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})

	if err := writeFile(c.agentKeyPath(agentID), keyPEM, 0o600); err != nil {
		return CertificateSummary{}, err
	}
	if err := writeFile(c.agentCertPath(agentID), certPEM, 0o644); err != nil {
		return CertificateSummary{}, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return CertificateSummary{}, err
	}
	recorded := IssuanceRecord{
		AgentID:           record.AgentID,
		SerialNumber:      serialString(cert.SerialNumber),
		FingerprintSHA256: fingerprintSHA256(cert.Raw),
		NotBefore:         cert.NotBefore,
		NotAfter:          cert.NotAfter,
		Status:            CertificateStatusActive,
		CertificatePath:   c.agentCertPath(agentID),
		IssuedAt:          now.UTC(),
	}
	if err := c.appendIssuance(recorded); err != nil {
		return CertificateSummary{}, err
	}
	return summaryFromCertificate(cert, claims, recorded.Status, recorded.CertificatePath), nil
}

// EnrollAgent 执行 Agent 入网注册、密钥生成、证书签发，并返回给调用 Agent 的材料。
func (c *Center) EnrollAgent(record AgentRecord, options EnrollmentOptions) (EnrollmentBundle, error) {
	registered, err := c.RegisterAgent(record, RegisterAgentOptions{Update: options.Update})
	if err != nil {
		return EnrollmentBundle{}, err
	}
	// 生成密钥对
	summary, err := c.IssueAgent(registered.AgentID, IssueOptions{
		Force:     options.Force,
		NotBefore: options.NotBefore,
		ValidFor:  options.ValidFor,
	})
	if err != nil {
		return EnrollmentBundle{}, err
	}
	privateKeyPEM, err := os.ReadFile(c.agentKeyPath(registered.AgentID))
	if err != nil {
		return EnrollmentBundle{}, err
	}
	certificatePEM, err := os.ReadFile(c.agentCertPath(registered.AgentID))
	if err != nil {
		return EnrollmentBundle{}, err
	}
	return EnrollmentBundle{
		Agent:          registered,
		Certificate:    summary,
		PrivateKeyPEM:  string(privateKeyPEM),
		CertificatePEM: string(certificatePEM),
	}, nil
}

// ShowAgentCertificate 返回 Agent 当前证书摘要，不包含私钥或 PEM 正文。
func (c *Center) ShowAgentCertificate(agentID string) (CertificateSummary, error) {
	certPEM, err := os.ReadFile(c.agentCertPath(agentID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return CertificateSummary{}, ErrAgentNotFound
		}
		return CertificateSummary{}, err
	}
	cert, claims, err := parseAgentCertificatePEM(certPEM)
	if err != nil {
		return CertificateSummary{}, err
	}
	status := CertificateStatusActive
	if record, ok := c.issuanceByFingerprint(fingerprintSHA256(cert.Raw)); ok {
		status = record.Status
	}
	return summaryFromCertificate(cert, claims, status, c.agentCertPath(agentID)), nil
}

// VerifyCertificatePEM 校验证书链、有效期、AgentID 绑定和签发状态。
func (c *Center) VerifyCertificatePEM(certPEM []byte, expectedAgentID string) VerificationResult {
	if len(strings.TrimSpace(string(certPEM))) == 0 {
		return invalidResult(ReasonCertificateRequired)
	}
	caCert, _, err := c.loadCA()
	if err != nil {
		return invalidResult(ReasonCANotInitialized)
	}
	cert, claims, err := parseAgentCertificatePEM(certPEM)
	if err != nil {
		return invalidResult(ReasonCertificateInvalid)
	}
	now := c.now()
	if now.Before(cert.NotBefore) || now.After(cert.NotAfter) {
		summary := summaryFromCertificate(cert, claims, c.statusForCertificate(cert), "")
		return VerificationResult{Valid: false, Reason: ReasonCertificateExpired, Summary: &summary}
	}
	roots := x509.NewCertPool()
	roots.AddCert(caCert)
	if _, err := cert.Verify(x509.VerifyOptions{
		Roots:       roots,
		CurrentTime: now,
		KeyUsages:   []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}); err != nil {
		summary := summaryFromCertificate(cert, claims, "", "")
		return VerificationResult{Valid: false, Reason: ReasonCertificateUntrusted, Summary: &summary}
	}
	agentID := claims.AgentID
	if agentID == "" {
		agentID = cert.Subject.CommonName
	}
	if expectedAgentID != "" && agentID != expectedAgentID {
		summary := summaryFromCertificate(cert, claims, c.statusForCertificate(cert), "")
		return VerificationResult{Valid: false, Reason: ReasonCertificateSubjectMismatch, Summary: &summary}
	}
	record, ok := c.issuanceByFingerprint(fingerprintSHA256(cert.Raw))
	if !ok {
		summary := summaryFromCertificate(cert, claims, "", "")
		return VerificationResult{Valid: false, Reason: ReasonCertificateUnknown, Summary: &summary}
	}
	if record.Status != CertificateStatusActive {
		summary := summaryFromCertificate(cert, claims, record.Status, record.CertificatePath)
		return VerificationResult{Valid: false, Reason: ReasonCertificateRevoked, Summary: &summary}
	}
	summary := summaryFromCertificate(cert, claims, record.Status, record.CertificatePath)
	return VerificationResult{
		Valid:              true,
		Reason:             ReasonCertificateAllowed,
		AuthenticatedAgent: agentID,
		Summary:            &summary,
	}
}

// VerifyAgentCertificateFile 读取证书文件并执行 AgentID 绑定校验。
func (c *Center) VerifyAgentCertificateFile(agentID string, certPath string) VerificationResult {
	if certPath == "" {
		certPath = c.agentCertPath(agentID)
	}
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return invalidResult(ReasonCertificateRequired)
	}
	return c.VerifyCertificatePEM(certPEM, agentID)
}

// RevokeAgentCertificate 将指定 Agent 最新证书标记为 revoked。
func (c *Center) RevokeAgentCertificate(agentID string) (CertificateSummary, error) {
	summary, err := c.ShowAgentCertificate(agentID)
	if err != nil {
		return CertificateSummary{}, err
	}
	if err := c.updateIssuanceStatus(summary.FingerprintSHA256, CertificateStatusRevoked); err != nil {
		return CertificateSummary{}, err
	}
	summary.Status = CertificateStatusRevoked
	return summary, nil
}

// CertificatePEMFromCarrier 解析 header 或 metadata 中承载的证书，支持 PEM 正文或 base64 PEM。
func CertificatePEMFromCarrier(value string) []byte {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if strings.Contains(value, "BEGIN CERTIFICATE") {
		return []byte(value)
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err == nil && strings.Contains(string(decoded), "BEGIN CERTIFICATE") {
		return decoded
	}
	return []byte(value)
}

func (c *Center) loadCA() (*x509.Certificate, *ecdsa.PrivateKey, error) {
	certPEM, err := os.ReadFile(c.caCertPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, ErrCANotInitialized
		}
		return nil, nil, err
	}
	keyPEM, err := os.ReadFile(c.caKeyPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, ErrCANotInitialized
		}
		return nil, nil, err
	}
	cert, err := parseCertificatePEM(certPEM)
	if err != nil {
		return nil, nil, err
	}
	key, err := parseECPrivateKey(keyPEM)
	if err != nil {
		return nil, nil, err
	}
	return cert, key, nil
}

func (c *Center) appendIssuance(record IssuanceRecord) error {
	records, err := c.readIssuances()
	if err != nil {
		return err
	}
	records = append(records, record)
	return writeJSON(c.issuedCertsPath(), records, 0o644)
}

func (c *Center) readIssuances() ([]IssuanceRecord, error) {
	var records []IssuanceRecord
	if err := readJSON(c.issuedCertsPath(), &records); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return records, nil
}

func (c *Center) issuanceByFingerprint(fingerprint string) (IssuanceRecord, bool) {
	records, err := c.readIssuances()
	if err != nil {
		return IssuanceRecord{}, false
	}
	for i := len(records) - 1; i >= 0; i-- {
		if records[i].FingerprintSHA256 == fingerprint {
			return records[i], true
		}
	}
	return IssuanceRecord{}, false
}

func (c *Center) statusForCertificate(cert *x509.Certificate) string {
	if record, ok := c.issuanceByFingerprint(fingerprintSHA256(cert.Raw)); ok {
		return record.Status
	}
	return ""
}

func (c *Center) updateIssuanceStatus(fingerprint string, status string) error {
	records, err := c.readIssuances()
	if err != nil {
		return err
	}
	for i := range records {
		if records[i].FingerprintSHA256 == fingerprint {
			records[i].Status = status
			return writeJSON(c.issuedCertsPath(), records, 0o644)
		}
	}
	return ErrCertificateRecordMissing
}

func parseAgentCertificatePEM(certPEM []byte) (*x509.Certificate, agentCertificateClaims, error) {
	cert, err := parseCertificatePEM(certPEM)
	if err != nil {
		return nil, agentCertificateClaims{}, err
	}
	claims := agentCertificateClaims{}
	for _, ext := range cert.Extensions {
		if ext.Id.Equal(AgentIDExtensionOID) {
			if err := json.Unmarshal(ext.Value, &claims); err != nil {
				return nil, agentCertificateClaims{}, err
			}
			break
		}
	}
	if claims.AgentID == "" {
		claims.AgentID = cert.Subject.CommonName
	}
	return cert, claims, nil
}

func parseCertificatePEM(certPEM []byte) (*x509.Certificate, error) {
	block, _ := pem.Decode(certPEM)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, fmt.Errorf("%w: missing certificate PEM", ErrCertificateRecordMissing)
	}
	return x509.ParseCertificate(block.Bytes)
}

func encodeECPrivateKey(key *ecdsa.PrivateKey) ([]byte, error) {
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), nil
}

func parseECPrivateKey(keyPEM []byte) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode(keyPEM)
	if block == nil || block.Type != "EC PRIVATE KEY" {
		return nil, fmt.Errorf("missing EC private key PEM")
	}
	return x509.ParseECPrivateKey(block.Bytes)
}

func caInfoFromCertificate(cert *x509.Certificate, certPath string, metadataPath string) CAInfo {
	return CAInfo{
		Subject:           cert.Subject.String(),
		SerialNumber:      serialString(cert.SerialNumber),
		FingerprintSHA256: fingerprintSHA256(cert.Raw),
		NotBefore:         cert.NotBefore,
		NotAfter:          cert.NotAfter,
		CertificatePath:   certPath,
		MetadataPath:      metadataPath,
	}
}

func summaryFromCertificate(cert *x509.Certificate, claims agentCertificateClaims, status string, certPath string) CertificateSummary {
	return CertificateSummary{
		AgentID:           claims.AgentID,
		AgentName:         claims.AgentName,
		Department:        claims.Department,
		EmployeeID:        claims.EmployeeID,
		SerialNumber:      serialString(cert.SerialNumber),
		FingerprintSHA256: fingerprintSHA256(cert.Raw),
		NotBefore:         cert.NotBefore,
		NotAfter:          cert.NotAfter,
		Status:            status,
		CertificatePath:   certPath,
	}
}

func invalidResult(reason string) VerificationResult {
	return VerificationResult{Valid: false, Reason: reason}
}

func randomSerial() (*big.Int, error) {
	limit := new(big.Int).Lsh(big.NewInt(1), 128)
	return rand.Int(rand.Reader, limit)
}

func serialString(serial *big.Int) string {
	if serial == nil {
		return ""
	}
	return strings.ToUpper(serial.Text(16))
}

func fingerprintSHA256(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
