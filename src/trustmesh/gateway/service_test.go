package gateway

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv"

	gatewayconfig "trustmesh/src/trustmesh/config"
	"trustmesh/src/trustmesh/identity"
	"trustmesh/src/trustmesh/models"
)

type remoteCall struct {
	AgentURL string
	Request  *a2a.SendMessageRequest
}

type fakeRemoteClient struct {
	result a2a.SendMessageResult
	err    error
	calls  []remoteCall
}

func (f *fakeRemoteClient) SendMessage(_ context.Context, agentURL string, req *a2a.SendMessageRequest) (a2a.SendMessageResult, error) {
	f.calls = append(f.calls, remoteCall{AgentURL: agentURL, Request: req})
	return f.result, f.err
}

func TestAgentCardExposesFinanceSkill(t *testing.T) {
	service := NewService("http://127.0.0.1:8080")

	if service.FinanceCard.Name != "Agent2 财务部门智能体" {
		t.Fatalf("unexpected card name: %s", service.FinanceCard.Name)
	}
	if len(service.FinanceCard.Skills) != 1 || service.FinanceCard.Skills[0].ID != "salary_query" {
		t.Fatalf("finance card missing salary_query skill: %#v", service.FinanceCard.Skills)
	}
	if service.FinanceCard.SupportedInterfaces[0].ProtocolBinding != a2a.TransportProtocolJSONRPC {
		t.Fatalf("unexpected transport: %s", service.FinanceCard.SupportedInterfaces[0].ProtocolBinding)
	}
}

func TestGatewayRoutesSalaryQueryToRemoteAgent(t *testing.T) {
	fake := &fakeRemoteClient{
		result: newDownstreamTask(a2a.TaskStateCompleted, "E1001 工资汇总：合计 35000 CNY。", map[string]any{
			"decision": "allow",
			"reason":   "salary_query_allowed",
		}),
	}
	service := newTestService(fake)

	task := sendSalaryQuery(t, service, "E1001", nil)

	if task.Status.State != a2a.TaskStateCompleted {
		t.Fatalf("expected completed task, got %s: %s", task.Status.State, statusText(task))
	}
	if got := stringMeta(task.Status.Message.Metadata, "decision"); got != "allow" {
		t.Fatalf("unexpected decision metadata: %s", got)
	}
	if len(fake.calls) != 1 {
		t.Fatalf("expected one remote call, got %d", len(fake.calls))
	}
	call := fake.calls[0]
	if call.AgentURL != service.Config.Agent1URL {
		t.Fatalf("unexpected remote URL: %s", call.AgentURL)
	}
	if got := stringMeta(call.Request.Metadata, "source_agent_id"); got != models.AgentResearch {
		t.Fatalf("unexpected source_agent_id: %s", got)
	}
	if got := stringMeta(call.Request.Metadata, "target_agent_id"); got != models.AgentFinance {
		t.Fatalf("unexpected target_agent_id: %s", got)
	}
	if got := stringMeta(call.Request.Metadata, "target_employee_id"); got != "E1001" {
		t.Fatalf("unexpected target employee: %s", got)
	}

	logs := service.Authz.AuditLogs()
	if len(logs) != 1 || logs[0].Decision != "allow" || logs[0].Reason != "salary_query_allowed" {
		t.Fatalf("expected allow audit log, got %#v", logs)
	}
}

func TestGatewayPropagatesDownstreamDenial(t *testing.T) {
	fake := &fakeRemoteClient{
		result: newDownstreamTask(a2a.TaskStateFailed, "工资查询被拒绝：salary_query_limited_to_self", map[string]any{
			"decision": "deny",
			"reason":   "salary_query_limited_to_self",
		}),
	}
	service := newTestService(fake)

	task := sendSalaryQuery(t, service, "E1002", nil)

	if task.Status.State != a2a.TaskStateFailed {
		t.Fatalf("expected failed task, got %s: %s", task.Status.State, statusText(task))
	}
	if got := statusText(task); !strings.Contains(got, "salary_query_limited_to_self") {
		t.Fatalf("expected self-query denial reason, got %q", got)
	}
	logs := service.Authz.AuditLogs()
	if len(logs) != 1 || logs[0].Decision != "deny" || logs[0].Reason != "salary_query_limited_to_self" {
		t.Fatalf("expected deny audit log, got %#v", logs)
	}
}

func TestGatewayRecordsDownstreamFailure(t *testing.T) {
	fake := &fakeRemoteClient{err: errors.New("connection refused")}
	service := newTestService(fake)

	task := sendSalaryQuery(t, service, "E1001", nil)

	if task.Status.State != a2a.TaskStateFailed {
		t.Fatalf("expected failed task, got %s: %s", task.Status.State, statusText(task))
	}
	if got := stringMeta(task.Status.Message.Metadata, "decision"); got != "error" {
		t.Fatalf("unexpected decision metadata: %s", got)
	}
	logs := service.Authz.AuditLogs()
	if len(logs) != 1 || logs[0].Decision != "error" || logs[0].Reason != "downstream_a2a_error" {
		t.Fatalf("expected downstream error audit log, got %#v", logs)
	}
	if len(fake.calls) != 1 {
		t.Fatalf("expected one attempted remote call, got %d", len(fake.calls))
	}
}

func TestGatewayAuthorizationDeniesBeforeRemoteRouting(t *testing.T) {
	fake := &fakeRemoteClient{
		result: newDownstreamTask(a2a.TaskStateCompleted, "should not be used", nil),
	}
	service := newTestService(fake)
	service.Authz.ReplacePermissions(nil)

	task := sendSalaryQuery(t, service, "E1001", nil)

	if task.Status.State != a2a.TaskStateFailed {
		t.Fatalf("expected failed task, got %s: %s", task.Status.State, statusText(task))
	}
	if len(fake.calls) != 0 {
		t.Fatalf("expected authorization denial before remote call, got %d calls", len(fake.calls))
	}
	logs := service.Authz.AuditLogs()
	if len(logs) != 1 || logs[0].Decision != "deny" || logs[0].Reason != "agent_access_denied" {
		t.Fatalf("expected authorization deny audit log, got %#v", logs)
	}
}

func TestGatewayDoesNotForwardSensitiveMetadata(t *testing.T) {
	fake := &fakeRemoteClient{
		result: newDownstreamTask(a2a.TaskStateCompleted, "ok", map[string]any{"decision": "allow"}),
	}
	service := newTestService(fake)

	_ = sendSalaryQuery(t, service, "E1001", map[string]any{
		"api_key":     "dummy-value",
		"private-key": "dummy-value",
	})

	if len(fake.calls) != 1 {
		t.Fatalf("expected one remote call, got %d", len(fake.calls))
	}
	call := fake.calls[0]
	for _, meta := range []map[string]any{call.Request.Metadata, call.Request.Message.Metadata} {
		if _, ok := meta["api_key"]; ok {
			t.Fatal("gateway forwarded api_key metadata")
		}
		if _, ok := meta["private-key"]; ok {
			t.Fatal("gateway forwarded private-key metadata")
		}
	}
}

func TestGatewayCertificateAuthenticationSucceedsBeforeAuthorization(t *testing.T) {
	fake := &fakeRemoteClient{
		result: newDownstreamTask(a2a.TaskStateCompleted, "ok", map[string]any{
			"decision": "allow",
			"reason":   "salary_query_allowed",
		}),
	}
	service, certPEM := newCertificateTestService(t, fake)

	task := sendSalaryQueryWithCertificate(t, service, "E1001", certPEM, nil)

	if task.Status.State != a2a.TaskStateCompleted {
		t.Fatalf("expected completed task, got %s: %s", task.Status.State, statusText(task))
	}
	if len(fake.calls) != 1 {
		t.Fatalf("expected one remote call, got %d", len(fake.calls))
	}
	if got := stringMeta(task.Status.Message.Metadata, "reason"); got != "salary_query_allowed" {
		t.Fatalf("unexpected reason: %s", got)
	}
}

func TestGatewayCertificateAuthenticationRejectsMissingCertificate(t *testing.T) {
	fake := &fakeRemoteClient{
		result: newDownstreamTask(a2a.TaskStateCompleted, "should not be used", nil),
	}
	service, _ := newCertificateTestService(t, fake)

	task := sendSalaryQueryWithContext(t, context.Background(), service, "E1001", nil)

	if task.Status.State != a2a.TaskStateFailed {
		t.Fatalf("expected failed task, got %s", task.Status.State)
	}
	if got := stringMeta(task.Status.Message.Metadata, "reason"); got != identity.ReasonCertificateRequired {
		t.Fatalf("unexpected reason: %s", got)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("expected no remote calls, got %d", len(fake.calls))
	}
	logs := service.Authz.AuditLogs()
	if len(logs) != 1 || logs[0].Reason != identity.ReasonCertificateRequired {
		t.Fatalf("expected certificate failure audit, got %#v", logs)
	}
}

func TestGatewayCertificateAuthenticationRejectsMismatchedCertificate(t *testing.T) {
	fake := &fakeRemoteClient{
		result: newDownstreamTask(a2a.TaskStateCompleted, "should not be used", nil),
	}
	service, _ := newCertificateTestService(t, fake)
	agent2Summary, err := service.IdentityCenter.IssueAgent(models.AgentFinance, identity.IssueOptions{})
	if err != nil {
		t.Fatalf("IssueAgent(agent2) error = %v", err)
	}
	certPEM, err := os.ReadFile(agent2Summary.CertificatePath)
	if err != nil {
		t.Fatal(err)
	}

	task := sendSalaryQueryWithCertificate(t, service, "E1001", certPEM, nil)

	if task.Status.State != a2a.TaskStateFailed {
		t.Fatalf("expected failed task, got %s", task.Status.State)
	}
	if got := stringMeta(task.Status.Message.Metadata, "reason"); got != identity.ReasonCertificateSubjectMismatch {
		t.Fatalf("unexpected reason: %s", got)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("expected no remote calls, got %d", len(fake.calls))
	}
}

func TestGatewayAuthorizationStillRequiredAfterCertificateSuccess(t *testing.T) {
	fake := &fakeRemoteClient{
		result: newDownstreamTask(a2a.TaskStateCompleted, "should not be used", nil),
	}
	service, certPEM := newCertificateTestService(t, fake)
	service.Authz.ReplacePermissions(nil)

	task := sendSalaryQueryWithCertificate(t, service, "E1001", certPEM, nil)

	if task.Status.State != a2a.TaskStateFailed {
		t.Fatalf("expected failed task, got %s", task.Status.State)
	}
	if got := stringMeta(task.Status.Message.Metadata, "reason"); got != "agent_access_denied" {
		t.Fatalf("unexpected reason: %s", got)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("expected authorization denial before remote call, got %d calls", len(fake.calls))
	}
}

func newTestService(fake *fakeRemoteClient) *Service {
	config := gatewayconfig.DefaultGatewayConfig("http://127.0.0.1:8080")
	config.Agent1URL = "http://127.0.0.1:19001"
	config.Agent2URL = "http://127.0.0.1:19002"
	return NewServiceWithClient(config, fake)
}

func newCertificateTestService(t *testing.T, fake *fakeRemoteClient) (*Service, []byte) {
	t.Helper()
	config := gatewayconfig.DefaultGatewayConfig("http://127.0.0.1:8080")
	config.Agent1URL = "http://127.0.0.1:19001"
	config.Agent2URL = "http://127.0.0.1:19002"
	config.PKIStorePath = t.TempDir()
	config.RequireCertificateAuth = true
	service := NewServiceWithClient(config, fake)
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
	return service, certPEM
}

func sendSalaryQuery(t *testing.T, service *Service, targetEmployeeID string, extraMetadata map[string]any) *a2a.Task {
	t.Helper()
	return sendSalaryQueryWithContext(t, context.Background(), service, targetEmployeeID, extraMetadata)
}

func sendSalaryQueryWithCertificate(t *testing.T, service *Service, targetEmployeeID string, certPEM []byte, extraMetadata map[string]any) *a2a.Task {
	t.Helper()
	ctx, _ := a2asrv.NewCallContext(context.Background(), a2asrv.NewServiceParams(map[string][]string{
		identity.AgentCertificateHeader: {base64.StdEncoding.EncodeToString(certPEM)},
	}))
	return sendSalaryQueryWithContext(t, ctx, service, targetEmployeeID, extraMetadata)
}

func sendSalaryQueryWithContext(t *testing.T, ctx context.Context, service *Service, targetEmployeeID string, extraMetadata map[string]any) *a2a.Task {
	t.Helper()

	metadata := map[string]any{
		"source_agent_id":    models.AgentResearch,
		"target_agent_id":    models.AgentFinance,
		"source_employee_id": "E1001",
		"target_employee_id": targetEmployeeID,
		"action":             models.ActionQuerySalary,
	}
	for k, v := range extraMetadata {
		metadata[k] = v
	}

	result, err := service.ResearchHandler.SendMessage(ctx, &a2a.SendMessageRequest{
		Message:  a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("查询我的工资")),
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

func newDownstreamTask(state a2a.TaskState, text string, metadata map[string]any) *a2a.Task {
	msg := a2a.NewMessage(a2a.MessageRoleAgent, a2a.NewTextPart(text))
	for k, v := range metadata {
		msg.SetMeta(k, v)
	}
	return &a2a.Task{
		ID:        "downstream-task-1",
		ContextID: "downstream-context-1",
		Status: a2a.TaskStatus{
			State:   state,
			Message: msg,
		},
	}
}
