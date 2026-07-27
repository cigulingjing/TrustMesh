package gateway

import (
	"context"
	"encoding/base64"
	"os"
	"strings"
	"testing"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv"

	"trustmesh/src/trustmesh/authorization"
	gatewayconfig "trustmesh/src/trustmesh/config"
	"trustmesh/src/trustmesh/identity"
	"trustmesh/src/trustmesh/models"
)

// TestAuthorizationCenterA2AIssuesCredential 验证已认证 Agent 可通过 A2A RPC 申请授权凭证。
func TestAuthorizationCenterA2AIssuesCredential(t *testing.T) {
	service, certPEM := newAuthorizationRPCTestService(t)
	task := issueAuthorizationCredential(t, service, certPEM, map[string]any{
		"subject_agent_id":   models.AgentResearch,
		"target_agent_id":    models.AgentFinance,
		"target_tool":        models.ToolSalaryQuery,
		"action":             models.ActionQuerySalary,
		"target_employee_id": "E1001",
	})

	if task.Status.State != a2a.TaskStateCompleted {
		t.Fatalf("expected completed task, got %s: %s", task.Status.State, statusText(task))
	}
	meta := task.Status.Message.Metadata
	credential := stringMeta(meta, authorization.MetadataAuthorizationCredential)
	if !strings.HasPrefix(credential, authorization.CredentialVersion+".") {
		t.Fatalf("missing authorization credential: %#v", meta)
	}
	if strings.Contains(credential, "PRIVATE KEY") {
		t.Fatalf("credential exposed private key material")
	}
	verification := service.Authz.VerifyAuthorizationCredential(authorization.VerifyCredentialRequest{
		Credential:             credential,
		ExpectedSubjectAgentID: models.AgentResearch,
		ExpectedTargetAgentID:  models.AgentFinance,
		RequiredTool:           models.ToolSalaryQuery,
		RequiredAction:         models.ActionQuerySalary,
		RequiredResource:       authorization.SalaryDataResource,
		RequiredEmployeeID:     "E1001",
	})
	if !verification.Valid {
		t.Fatalf("issued credential does not verify: %#v", verification)
	}
}

// TestAuthorizationCenterA2ARejectsMissingCertificate 验证无证书申请不会签发凭证。
func TestAuthorizationCenterA2ARejectsMissingCertificate(t *testing.T) {
	service, _ := newAuthorizationRPCTestService(t)
	task := issueAuthorizationCredentialWithContext(t, context.Background(), service, map[string]any{
		"subject_agent_id":   models.AgentResearch,
		"target_agent_id":    models.AgentFinance,
		"target_tool":        models.ToolSalaryQuery,
		"action":             models.ActionQuerySalary,
		"target_employee_id": "E1001",
	})

	if task.Status.State != a2a.TaskStateFailed {
		t.Fatalf("expected failed task, got %s", task.Status.State)
	}
	meta := task.Status.Message.Metadata
	if got := stringMeta(meta, "reason"); got != authorization.ReasonAuthorizationUnauthenticated {
		t.Fatalf("unexpected reason: %s", got)
	}
	if stringMeta(meta, authorization.MetadataAuthorizationCredential) != "" {
		t.Fatalf("failed request returned credential: %#v", meta)
	}
}

// TestAuthorizationCenterA2ARejectsUnauthorizedDataScope 验证数据范围越权不会签发凭证。
func TestAuthorizationCenterA2ARejectsUnauthorizedDataScope(t *testing.T) {
	service, certPEM := newAuthorizationRPCTestService(t)
	task := issueAuthorizationCredential(t, service, certPEM, map[string]any{
		"subject_agent_id":   models.AgentResearch,
		"target_agent_id":    models.AgentFinance,
		"target_tool":        models.ToolSalaryQuery,
		"action":             models.ActionQuerySalary,
		"target_employee_id": "E1002",
	})

	if task.Status.State != a2a.TaskStateFailed {
		t.Fatalf("expected failed task, got %s", task.Status.State)
	}
	meta := task.Status.Message.Metadata
	if got := stringMeta(meta, "reason"); got != authorization.ReasonAuthorizationDataDenied {
		t.Fatalf("unexpected reason: %s", got)
	}
	if stringMeta(meta, authorization.MetadataAuthorizationCredential) != "" {
		t.Fatalf("failed request returned credential: %#v", meta)
	}
}

func newAuthorizationRPCTestService(t *testing.T) (*Service, []byte) {
	t.Helper()
	config := gatewayconfig.DefaultGatewayConfig("http://127.0.0.1:8080")
	config.PKIStorePath = t.TempDir()
	config.AuthorizationStorePath = t.TempDir()
	service := NewServiceWithClient(config, &fakeRemoteClient{})
	if _, err := service.IdentityCenter.InitCA(identity.InitCAOptions{}); err != nil {
		t.Fatalf("InitCA() error = %v", err)
	}
	if _, err := service.IdentityCenter.RegisterAgent(identity.AgentRecord{
		AgentID:    models.AgentResearch,
		AgentName:  "研发部门 Agent1",
		Department: "研发部",
		EmployeeID: "E1001",
		Status:     identity.AgentStatusActive,
	}, identity.RegisterAgentOptions{}); err != nil {
		t.Fatalf("RegisterAgent(agent1) error = %v", err)
	}
	if _, err := service.IdentityCenter.RegisterAgent(identity.AgentRecord{
		AgentID:    models.AgentFinance,
		AgentName:  "财务部门 Agent2",
		Department: "财务部",
		Status:     identity.AgentStatusActive,
	}, identity.RegisterAgentOptions{}); err != nil {
		t.Fatalf("RegisterAgent(agent2) error = %v", err)
	}
	summary, err := service.IdentityCenter.IssueAgent(models.AgentResearch, identity.IssueOptions{})
	if err != nil {
		t.Fatalf("IssueAgent(agent1) error = %v", err)
	}
	certPEM, err := os.ReadFile(summary.CertificatePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Authz.InitSigningKey(authorization.InitSigningKeyOptions{}); err != nil {
		t.Fatalf("InitSigningKey() error = %v", err)
	}
	return service, certPEM
}

func issueAuthorizationCredential(t *testing.T, service *Service, certPEM []byte, metadata map[string]any) *a2a.Task {
	t.Helper()
	ctx, _ := a2asrv.NewCallContext(context.Background(), a2asrv.NewServiceParams(map[string][]string{
		identity.AgentCertificateHeader: {base64.StdEncoding.EncodeToString(certPEM)},
	}))
	return issueAuthorizationCredentialWithContext(t, ctx, service, metadata)
}

func issueAuthorizationCredentialWithContext(t *testing.T, ctx context.Context, service *Service, metadata map[string]any) *a2a.Task {
	t.Helper()
	metadata[authorization.MetadataAuthorizationOperation] = authorization.OperationIssueCredential
	result, err := service.AuthorizationHandler.SendMessage(ctx, &a2a.SendMessageRequest{
		Message:  a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("申请授权凭证")),
		Metadata: metadata,
	})
	if err != nil {
		t.Fatal(err)
	}
	task, ok := result.(*a2a.Task)
	if !ok {
		t.Fatalf("expected task result, got %T", result)
	}
	return task
}
