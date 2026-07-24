package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	gatewayconfig "trustmesh/src/trustmesh/config"
	"trustmesh/src/trustmesh/identity"
)

func TestIdentityAdminEndpointsReturnSecretSafeSummaries(t *testing.T) {
	service := newIdentityAdminTestService(t)
	router := service.Router()

	initResp := doIdentityAdminRequest(t, router, http.MethodPost, "/identity/ca/init", `{}`)
	assertHTTPStatus(t, initResp, http.StatusOK)
	assertNoPrivateKeyMaterial(t, initResp.Body.String())

	registerResp := doIdentityAdminRequest(t, router, http.MethodPost, "/identity/agents", `{
		"agent_id": "agent9",
		"agent_name": "测试 Agent9",
		"department": "测试部",
		"employee_id": "E9009",
		"status": "`+identity.AgentStatusActive+`"
	}`)
	assertHTTPStatus(t, registerResp, http.StatusOK)
	assertNoPrivateKeyMaterial(t, registerResp.Body.String())

	issueResp := doIdentityAdminRequest(t, router, http.MethodPost, "/identity/agents/agent9/certificate", "")
	assertHTTPStatus(t, issueResp, http.StatusOK)
	assertNoPrivateKeyMaterial(t, issueResp.Body.String())
	if !strings.Contains(issueResp.Body.String(), `"fingerprint_sha256"`) {
		t.Fatalf("certificate summary missing fingerprint: %s", issueResp.Body.String())
	}

	showResp := doIdentityAdminRequest(t, router, http.MethodGet, "/identity/agents/agent9/certificate", "")
	assertHTTPStatus(t, showResp, http.StatusOK)
	assertNoPrivateKeyMaterial(t, showResp.Body.String())

	summary, err := service.IdentityCenter.ShowAgentCertificate("agent9")
	if err != nil {
		t.Fatal(err)
	}
	certPEM, err := os.ReadFile(summary.CertificatePath)
	if err != nil {
		t.Fatal(err)
	}
	verifyBody, err := json.Marshal(map[string]string{
		"agent_id":        "agent9",
		"certificate_pem": string(certPEM),
	})
	if err != nil {
		t.Fatal(err)
	}
	verifyResp := doIdentityAdminRequest(t, router, http.MethodPost, "/identity/verify", string(verifyBody))
	assertHTTPStatus(t, verifyResp, http.StatusOK)
	assertNoPrivateKeyMaterial(t, verifyResp.Body.String())
	if !strings.Contains(verifyResp.Body.String(), `"valid": true`) {
		t.Fatalf("expected valid verification response: %s", verifyResp.Body.String())
	}
}

func TestIdentityAdminEndpointsAreLocalOnly(t *testing.T) {
	service := newIdentityAdminTestService(t)
	router := service.Router()

	req := httptest.NewRequest(http.MethodPost, "/identity/agents", bytes.NewBufferString(`{}`))
	req.RemoteAddr = "203.0.113.10:53000"
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected forbidden for remote admin call, got %d: %s", recorder.Code, recorder.Body.String())
	}
}

func newIdentityAdminTestService(t *testing.T) *Service {
	t.Helper()
	config := gatewayconfig.DefaultGatewayConfig("http://127.0.0.1:8080")
	config.PKIStorePath = t.TempDir()
	return NewServiceWithClient(config, &fakeRemoteClient{})
}

func doIdentityAdminRequest(t *testing.T, handler http.Handler, method string, path string, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.RemoteAddr = "127.0.0.1:53000"
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

func assertHTTPStatus(t *testing.T, recorder *httptest.ResponseRecorder, expected int) {
	t.Helper()
	if recorder.Code != expected {
		t.Fatalf("unexpected HTTP status %d, want %d: %s", recorder.Code, expected, recorder.Body.String())
	}
}

func assertNoPrivateKeyMaterial(t *testing.T, text string) {
	t.Helper()
	for _, forbidden := range []string{"PRIVATE KEY", "BEGIN EC PRIVATE KEY", "BEGIN PRIVATE KEY"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("response exposed private key material: %s", text)
		}
	}
}
