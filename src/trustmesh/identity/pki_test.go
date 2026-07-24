package identity

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestInitCAWritesLocalMaterialAndRejectsDuplicate(t *testing.T) {
	center := newTestCenter(t)

	info := mustInitCA(t, center)

	if info.SerialNumber == "" || info.FingerprintSHA256 == "" {
		t.Fatalf("CA summary missing serial or fingerprint: %#v", info)
	}
	for _, path := range []string{center.caKeyPath(), center.caCertPath(), center.caMetadataPath()} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected CA file %s: %v", path, err)
		}
	}
	keyInfo, err := os.Stat(center.caKeyPath())
	if err != nil {
		t.Fatal(err)
	}
	if keyInfo.Mode().Perm()&0o077 != 0 {
		t.Fatalf("CA key permissions too broad: %o", keyInfo.Mode().Perm())
	}
	body, err := json.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "PRIVATE KEY") {
		t.Fatalf("CA summary exposes private key material: %s", body)
	}
	if _, err := center.InitCA(InitCAOptions{}); !errors.Is(err, ErrCAAlreadyExists) {
		t.Fatalf("duplicate InitCA() error = %v, want %v", err, ErrCAAlreadyExists)
	}
}

func TestRegisterAgentRejectsDuplicateUnlessUpdate(t *testing.T) {
	center := newTestCenter(t)
	mustInitCA(t, center)
	mustRegisterAgent(t, center, "agent1")

	_, err := center.RegisterAgent(AgentRecord{
		AgentID:    "agent1",
		AgentName:  "duplicate",
		Department: "研发部",
	}, RegisterAgentOptions{})
	if !errors.Is(err, ErrAgentAlreadyExists) {
		t.Fatalf("duplicate RegisterAgent() error = %v, want %v", err, ErrAgentAlreadyExists)
	}

	updated, err := center.RegisterAgent(AgentRecord{
		AgentID:    "agent1",
		AgentName:  "updated",
		Department: "研发平台部",
		Status:     AgentStatusActive,
	}, RegisterAgentOptions{Update: true})
	if err != nil {
		t.Fatalf("RegisterAgent(update) error = %v", err)
	}
	if updated.AgentName != "updated" || updated.Department != "研发平台部" {
		t.Fatalf("unexpected updated record: %#v", updated)
	}
}

func TestIssueAgentBindsAgentIDAndExcludesAuthorizationPolicy(t *testing.T) {
	center := newTestCenter(t)
	mustInitCA(t, center)
	mustRegisterAgent(t, center, "agent1")

	summary := mustIssueAgent(t, center, "agent1", IssueOptions{})

	if summary.AgentID != "agent1" || summary.SerialNumber == "" {
		t.Fatalf("unexpected certificate summary: %#v", summary)
	}
	certPEM, err := os.ReadFile(center.agentCertPath("agent1"))
	if err != nil {
		t.Fatal(err)
	}
	cert, claims, err := parseAgentCertificatePEM(certPEM)
	if err != nil {
		t.Fatal(err)
	}
	if claims.AgentID != "agent1" || cert.Subject.CommonName != "agent1" {
		t.Fatalf("certificate does not bind agent1: subject=%s claims=%#v", cert.Subject, claims)
	}
	certText := string(certPEM)
	for _, forbidden := range []string{"query_salary", "salary_query", "target_agent_id", "policy"} {
		if strings.Contains(certText, forbidden) {
			t.Fatalf("certificate should not contain authorization policy %q", forbidden)
		}
	}
	keyPEM, err := os.ReadFile(center.agentKeyPath("agent1"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(summary.FingerprintSHA256, string(keyPEM)) {
		t.Fatal("summary should not include private key bytes")
	}
}

func TestEnrollAgentReturnsKeyAndCertificateForAgentJoin(t *testing.T) {
	center := newTestCenter(t)
	mustInitCA(t, center)

	bundle, err := center.EnrollAgent(AgentRecord{
		AgentID:    "agent9",
		AgentName:  "测试 Agent9",
		Department: "测试部",
		EmployeeID: "E9009",
		Status:     AgentStatusActive,
	}, EnrollmentOptions{})
	if err != nil {
		t.Fatalf("EnrollAgent() error = %v", err)
	}

	if !strings.Contains(bundle.PrivateKeyPEM, "BEGIN EC PRIVATE KEY") {
		t.Fatalf("enrollment bundle missing private key PEM")
	}
	if !strings.Contains(bundle.CertificatePEM, "BEGIN CERTIFICATE") {
		t.Fatalf("enrollment bundle missing certificate PEM")
	}
	if bundle.Agent.AgentID != "agent9" || bundle.Certificate.AgentID != "agent9" {
		t.Fatalf("enrollment bundle does not bind agent9: %#v", bundle)
	}
	result := center.VerifyCertificatePEM([]byte(bundle.CertificatePEM), "agent9")
	if !result.Valid {
		t.Fatalf("returned enrollment certificate does not verify: %#v", result)
	}
}

func TestVerifyCertificateCases(t *testing.T) {
	center := newTestCenter(t)
	mustInitCA(t, center)
	mustRegisterAgent(t, center, "agent1")
	mustIssueAgent(t, center, "agent1", IssueOptions{})
	certPEM, err := os.ReadFile(center.agentCertPath("agent1"))
	if err != nil {
		t.Fatal(err)
	}

	valid := center.VerifyCertificatePEM(certPEM, "agent1")
	if !valid.Valid || valid.AuthenticatedAgent != "agent1" || valid.Reason != ReasonCertificateAllowed {
		t.Fatalf("valid verification failed: %#v", valid)
	}

	wrongAgent := center.VerifyCertificatePEM(certPEM, "agent2")
	if wrongAgent.Valid || wrongAgent.Reason != ReasonCertificateSubjectMismatch {
		t.Fatalf("wrong AgentID verification = %#v", wrongAgent)
	}

	mustIssueAgent(t, center, "agent1", IssueOptions{
		Force:     true,
		NotBefore: center.now().Add(-48 * time.Hour),
		ValidFor:  24 * time.Hour,
	})
	expiredPEM, err := os.ReadFile(center.agentCertPath("agent1"))
	if err != nil {
		t.Fatal(err)
	}
	expired := center.VerifyCertificatePEM(expiredPEM, "agent1")
	if expired.Valid || expired.Reason != ReasonCertificateExpired {
		t.Fatalf("expired verification = %#v", expired)
	}

	other := newTestCenter(t)
	mustInitCA(t, other)
	mustRegisterAgent(t, other, "agent1")
	mustIssueAgent(t, other, "agent1", IssueOptions{})
	untrustedPEM, err := os.ReadFile(other.agentCertPath("agent1"))
	if err != nil {
		t.Fatal(err)
	}
	untrusted := center.VerifyCertificatePEM(untrustedPEM, "agent1")
	if untrusted.Valid || untrusted.Reason != ReasonCertificateUntrusted {
		t.Fatalf("untrusted verification = %#v", untrusted)
	}
}

func TestRevokedCertificateIsRejected(t *testing.T) {
	center := newTestCenter(t)
	mustInitCA(t, center)
	mustRegisterAgent(t, center, "agent1")
	mustIssueAgent(t, center, "agent1", IssueOptions{})

	revoked, err := center.RevokeAgentCertificate("agent1")
	if err != nil {
		t.Fatalf("RevokeAgentCertificate() error = %v", err)
	}
	if revoked.Status != CertificateStatusRevoked {
		t.Fatalf("unexpected revoked summary: %#v", revoked)
	}
	certPEM, err := os.ReadFile(center.agentCertPath("agent1"))
	if err != nil {
		t.Fatal(err)
	}
	result := center.VerifyCertificatePEM(certPEM, "agent1")
	if result.Valid || result.Reason != ReasonCertificateRevoked {
		t.Fatalf("revoked verification = %#v", result)
	}
}

func TestCertificatePEMFromCarrierSupportsBase64(t *testing.T) {
	const pemText = "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
	carried := CertificatePEMFromCarrier(base64ForTest(pemText))

	if string(carried) != pemText {
		t.Fatalf("unexpected carrier decode: %q", carried)
	}
}

func base64ForTest(value string) string {
	return strings.TrimRight(base64.StdEncoding.EncodeToString([]byte(value)), "\n")
}
