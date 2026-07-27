package authorization

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

// TestSigningKeyInitializationWritesSecretSafeMaterial 验证授权中心签名密钥初始化和摘要输出。
func TestSigningKeyInitializationWritesSecretSafeMaterial(t *testing.T) {
	store := newTestCredentialStore(t)

	info, err := store.InitSigningKey(InitSigningKeyOptions{})
	if err != nil {
		t.Fatalf("InitSigningKey() error = %v", err)
	}
	if info.KeyID == "" || info.FingerprintSHA256 == "" || info.Algorithm != CredentialAlgorithm {
		t.Fatalf("unexpected key info: %#v", info)
	}
	for _, path := range []string{store.privateKeyPath(), store.publicKeyPath(), store.metadataPath()} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected key file %s: %v", path, err)
		}
	}
	keyInfo, err := os.Stat(store.privateKeyPath())
	if err != nil {
		t.Fatal(err)
	}
	if keyInfo.Mode().Perm()&0o077 != 0 {
		t.Fatalf("private key permissions too broad: %o", keyInfo.Mode().Perm())
	}
	body, err := json.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "PRIVATE KEY") {
		t.Fatalf("key info exposes private key material: %s", body)
	}
	if _, err := store.InitSigningKey(InitSigningKeyOptions{}); !errors.Is(err, ErrAuthorizationKeyAlreadyExists) {
		t.Fatalf("duplicate InitSigningKey() error = %v, want %v", err, ErrAuthorizationKeyAlreadyExists)
	}
}

// TestPublicKeyPEMExportsOnlyPublicMaterial 验证公钥导出不包含私钥。
func TestPublicKeyPEMExportsOnlyPublicMaterial(t *testing.T) {
	store := newTestCredentialStore(t)
	mustInitSigningKey(t, store)

	publicPEM, info, err := store.PublicKeyPEM()
	if err != nil {
		t.Fatalf("PublicKeyPEM() error = %v", err)
	}
	if !strings.Contains(string(publicPEM), "BEGIN PUBLIC KEY") {
		t.Fatalf("public key PEM missing public block")
	}
	if strings.Contains(string(publicPEM), "PRIVATE KEY") {
		t.Fatalf("public key PEM exposed private key: %s", publicPEM)
	}
	if info.KeyID == "" {
		t.Fatalf("missing public key info: %#v", info)
	}
}

// TestCredentialSigningAndVerificationCases 覆盖凭证签发和常见拒绝路径。
func TestCredentialSigningAndVerificationCases(t *testing.T) {
	center := newTestAuthorizationCenter(t)
	request := validIssueRequest()

	issued, reason, err := center.IssueAuthorizationCredential(request)
	if err != nil || reason != ReasonAuthorizationCredentialIssue {
		t.Fatalf("IssueAuthorizationCredential() = reason %s error %v", reason, err)
	}
	if !strings.HasPrefix(issued.Credential, CredentialVersion+".") {
		t.Fatalf("unexpected credential format: %s", issued.Credential)
	}
	if issued.Summary.SubjectAgentID != "agent1" || issued.Summary.TargetAgentID != "agent2" {
		t.Fatalf("unexpected credential summary: %#v", issued.Summary)
	}
	assertCredentialSecretSafe(t, issued.Credential)

	valid := center.VerifyAuthorizationCredential(VerifyCredentialRequest{
		Credential:             issued.Credential,
		ExpectedSubjectAgentID: "agent1",
		ExpectedTargetAgentID:  "agent2",
		RequiredTool:           "salary_query",
		RequiredAction:         "query_salary",
		RequiredResource:       SalaryDataResource,
		RequiredEmployeeID:     "E1001",
	})
	if !valid.Valid || valid.Reason != ReasonAuthorizationAllowed {
		t.Fatalf("valid verification failed: %#v", valid)
	}

	malformed := center.VerifyAuthorizationCredential(VerifyCredentialRequest{Credential: "bad-token"})
	if malformed.Valid || malformed.Reason != ReasonAuthorizationMalformed {
		t.Fatalf("malformed verification = %#v", malformed)
	}

	forgedToken := issued.Credential[:len(issued.Credential)-2] + "xx"
	forged := center.VerifyAuthorizationCredential(VerifyCredentialRequest{Credential: forgedToken})
	if forged.Valid || forged.Reason != ReasonAuthorizationForged {
		t.Fatalf("forged verification = %#v", forged)
	}

	expiredRequest := request
	expiredRequest.Now = time.Now().Add(-10 * time.Minute)
	expiredRequest.Lifetime = time.Minute
	expiredIssued, _, err := center.IssueAuthorizationCredential(expiredRequest)
	if err != nil {
		t.Fatal(err)
	}
	expired := center.VerifyAuthorizationCredential(VerifyCredentialRequest{Credential: expiredIssued.Credential})
	if expired.Valid || expired.Reason != ReasonAuthorizationExpired {
		t.Fatalf("expired verification = %#v", expired)
	}

	cases := []struct {
		name   string
		req    VerifyCredentialRequest
		reason string
	}{
		{
			name:   "subject mismatch",
			req:    VerifyCredentialRequest{Credential: issued.Credential, ExpectedSubjectAgentID: "agent2"},
			reason: ReasonAuthorizationSubjectMismatch,
		},
		{
			name:   "target mismatch",
			req:    VerifyCredentialRequest{Credential: issued.Credential, ExpectedTargetAgentID: "agent3"},
			reason: ReasonAuthorizationTargetMismatch,
		},
		{
			name:   "tool mismatch",
			req:    VerifyCredentialRequest{Credential: issued.Credential, RequiredTool: "other_tool"},
			reason: ReasonAuthorizationToolDenied,
		},
		{
			name:   "action mismatch",
			req:    VerifyCredentialRequest{Credential: issued.Credential, RequiredAction: "other_action"},
			reason: ReasonAuthorizationActionDenied,
		},
		{
			name: "data scope mismatch",
			req: VerifyCredentialRequest{
				Credential:         issued.Credential,
				RequiredResource:   SalaryDataResource,
				RequiredEmployeeID: "E1002",
			},
			reason: ReasonAuthorizationDataDenied,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := center.VerifyAuthorizationCredential(tc.req)
			if result.Valid || result.Reason != tc.reason {
				t.Fatalf("verification = %#v, want %s", result, tc.reason)
			}
		})
	}
}

// TestCredentialIssuePolicyDeniesUnauthorizedScope 验证签发前会检查权限和数据范围。
func TestCredentialIssuePolicyDeniesUnauthorizedScope(t *testing.T) {
	center := newTestAuthorizationCenter(t)

	otherScope := validIssueRequest()
	otherScope.DataScopes = []DataScope{{Resource: SalaryDataResource, EmployeeIDs: []string{"E1002"}}}
	if _, reason, err := center.IssueAuthorizationCredential(otherScope); !errors.Is(err, ErrAuthorizationCredentialDenied) || reason != ReasonAuthorizationDataDenied {
		t.Fatalf("other employee issue = reason %s error %v", reason, err)
	}

	center.ReplacePermissions(nil)
	if _, reason, err := center.IssueAuthorizationCredential(validIssueRequest()); !errors.Is(err, ErrAuthorizationCredentialDenied) || reason != "agent_access_denied" {
		t.Fatalf("policy denied issue = reason %s error %v", reason, err)
	}
}

func newTestCredentialStore(t *testing.T) *CredentialStore {
	t.Helper()
	return NewCredentialStore(CredentialStoreConfig{Root: t.TempDir()})
}

func newTestAuthorizationCenter(t *testing.T) *AuthorizationCenter {
	t.Helper()
	center := NewDemoAuthorizationCenterWithCredentialStore(CredentialStoreConfig{Root: t.TempDir()})
	if _, err := center.InitSigningKey(InitSigningKeyOptions{}); err != nil {
		t.Fatalf("InitSigningKey() error = %v", err)
	}
	return center
}

func mustInitSigningKey(t *testing.T, store *CredentialStore) SigningKeyInfo {
	t.Helper()
	info, err := store.InitSigningKey(InitSigningKeyOptions{})
	if err != nil {
		t.Fatalf("InitSigningKey() error = %v", err)
	}
	return info
}

func validIssueRequest() IssueCredentialRequest {
	return IssueCredentialRequest{
		SubjectAgentID: "agent1",
		TargetAgentID:  "agent2",
		TargetTool:     "salary_query",
		Action:         "query_salary",
		DataScopes: []DataScope{
			{Resource: SalaryDataResource, EmployeeIDs: []string{"E1001"}},
		},
	}
}

func assertCredentialSecretSafe(t *testing.T, credential string) {
	t.Helper()
	for _, forbidden := range []string{"PRIVATE KEY", "BEGIN EC PRIVATE KEY", "api_key", "password", "base_salary", "performance_bonus", "35000"} {
		if strings.Contains(credential, forbidden) {
			t.Fatalf("credential exposed forbidden material %q: %s", forbidden, credential)
		}
	}
}
