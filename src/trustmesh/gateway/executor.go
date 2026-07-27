package gateway

import (
	"context"
	"fmt"
	"iter"
	"strings"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv"

	a2aadapters "trustmesh/src/trustmesh/a2a"
	"trustmesh/src/trustmesh/authorization"
	"trustmesh/src/trustmesh/identity"
	"trustmesh/src/trustmesh/models"
)

type GatewayRoute struct {
	PublicAgentID            string
	RemoteAgentID            string
	RemoteURL                string
	DefaultSourceAgentID     string
	TargetAgentID            string
	TargetTool               string
	Action                   string
	AllowSourceOverride      bool
	RequireCertificateAuth   bool
	CertificateAuthenticator interface {
		VerifyCertificatePEM([]byte, string) identity.VerificationResult
	}
}

type GatewayExecutor struct {
	authz  *authorization.AuthorizationCenter
	remote a2aadapters.Client
	route  GatewayRoute
}

// NewGatewayExecutor 创建负责网关授权和远端 A2A 路由的 executor。
func NewGatewayExecutor(authz *authorization.AuthorizationCenter, remote a2aadapters.Client, route GatewayRoute) *GatewayExecutor {
	if route.RemoteAgentID == "" {
		route.RemoteAgentID = route.PublicAgentID
	}
	if route.DefaultSourceAgentID == "" {
		route.DefaultSourceAgentID = models.AgentResearch
	}
	if route.TargetAgentID == "" {
		route.TargetAgentID = models.AgentFinance
	}
	if route.TargetTool == "" {
		route.TargetTool = models.ToolSalaryQuery
	}
	if route.Action == "" {
		route.Action = models.ActionQuerySalary
	}
	return &GatewayExecutor{authz: authz, remote: remote, route: route}
}

// Execute 在远端 A2A 调用前执行网关授权，并把下游结果映射为网关任务状态。
func (e *GatewayExecutor) Execute(ctx context.Context, execCtx *a2asrv.ExecutorContext) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		if !yieldSubmittedAndWorking(yield, execCtx) {
			return
		}

		request := e.gatewayRequest(execCtx)
		if !e.authenticateCertificateIfRequired(yield, execCtx, request) {
			return
		}
		allowed, reason := e.authz.AuthorizeAgentAccess(request.SourceAgentID, request.TargetAgentID, request.Action)
		if !allowed {
			e.recordAudit(execCtx, request, "deny", reason)
			yieldStatus(yield, execCtx, a2a.TaskStateFailed, "网关拒绝请求："+reason, map[string]any{
				"decision": "deny",
				"reason":   reason,
			})
			return
		}

		result, err := e.remote.SendMessage(ctx, e.route.RemoteURL, outboundRequest(execCtx, request))
		if err != nil {
			reason := "downstream_a2a_error"
			e.recordAudit(execCtx, request, "error", reason)
			yieldStatus(yield, execCtx, a2a.TaskStateFailed, "网关调用下游 A2A Agent 失败："+reason, map[string]any{
				"decision":            "error",
				"reason":              reason,
				"downstream_agent_id": e.route.RemoteAgentID,
			})
			return
		}

		outcome := downstreamOutcome(result)
		metadata := map[string]any{
			"decision":            outcome.Decision,
			"reason":              outcome.Reason,
			"downstream_agent_id": e.route.RemoteAgentID,
			"downstream_task_id":  outcome.TaskID,
		}
		if outcome.Valid && outcome.State == a2a.TaskStateCompleted {
			e.recordAudit(execCtx, request, "allow", outcome.Reason)
			yieldStatus(yield, execCtx, a2a.TaskStateCompleted, "网关已完成 A2A 路由。下游返回："+outcome.Text, metadata)
			return
		}

		decision := outcome.Decision
		if decision == "" || decision == "allow" {
			decision = "deny"
		}
		reason = outcome.Reason
		if reason == "" {
			reason = "downstream_agent_failed"
		}
		if !outcome.Valid {
			decision = "error"
			reason = "downstream_invalid_a2a_response"
		}
		metadata["decision"] = decision
		metadata["reason"] = reason
		e.recordAudit(execCtx, request, decision, reason)
		yieldStatus(yield, execCtx, a2a.TaskStateFailed, "网关收到下游失败响应："+outcome.Text, metadata)
	}
}

// Cancel 将当前网关任务标记为取消。
func (e *GatewayExecutor) Cancel(_ context.Context, execCtx *a2asrv.ExecutorContext) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		yield(a2a.NewStatusUpdateEvent(execCtx, a2a.TaskStateCanceled, nil), nil)
	}
}

type gatewayRequest struct {
	SourceAgentID    string
	TargetAgentID    string
	SourceEmployeeID string
	TargetEmployeeID string
	Action           string
	Metadata         map[string]any
	CertificatePEM   []byte
}

func (e *GatewayExecutor) gatewayRequest(execCtx *a2asrv.ExecutorContext) gatewayRequest {
	rawMetadata := mergedMetadata(execCtx)
	incoming := safeMetadata(rawMetadata)
	sourceAgentID := e.route.DefaultSourceAgentID
	if e.route.AllowSourceOverride {
		if value := stringMeta(incoming, "source_agent_id"); value != "" {
			sourceAgentID = value
		}
	}

	action := e.route.Action
	if value := stringMeta(incoming, "action"); value != "" {
		action = value
	}

	sourceEmployeeID := stringMeta(incoming, "source_employee_id")
	if sourceEmployeeID == "" {
		if agent, ok := e.authz.Agent(sourceAgentID); ok {
			sourceEmployeeID = agent.EmployeeID
		}
	}
	targetEmployeeID := stringMeta(incoming, "target_employee_id")
	if targetEmployeeID == "" {
		targetEmployeeID = sourceEmployeeID
	}

	metadata := safeMetadata(incoming)
	metadata["source_agent_id"] = sourceAgentID
	metadata["target_agent_id"] = e.route.TargetAgentID
	metadata["source_employee_id"] = sourceEmployeeID
	metadata["target_employee_id"] = targetEmployeeID
	metadata["action"] = action

	return gatewayRequest{
		SourceAgentID:    sourceAgentID,
		TargetAgentID:    e.route.TargetAgentID,
		SourceEmployeeID: sourceEmployeeID,
		TargetEmployeeID: targetEmployeeID,
		Action:           action,
		Metadata:         metadata,
		CertificatePEM:   certificatePEM(execCtx, rawMetadata),
	}
}

func (e *GatewayExecutor) authenticateCertificateIfRequired(
	yield func(a2a.Event, error) bool,
	execCtx *a2asrv.ExecutorContext,
	request gatewayRequest,
) bool {
	if !e.route.RequireCertificateAuth {
		return true
	}
	if e.route.CertificateAuthenticator == nil {
		e.recordAudit(execCtx, request, "deny", identity.ReasonCANotInitialized)
		yieldStatus(yield, execCtx, a2a.TaskStateFailed, "网关拒绝请求："+identity.ReasonCANotInitialized, map[string]any{
			"decision": "deny",
			"reason":   identity.ReasonCANotInitialized,
		})
		return false
	}
	result := e.route.CertificateAuthenticator.VerifyCertificatePEM(request.CertificatePEM, request.SourceAgentID)
	if !result.Valid {
		e.recordAudit(execCtx, request, "deny", result.Reason)
		yieldStatus(yield, execCtx, a2a.TaskStateFailed, "网关拒绝请求："+result.Reason, map[string]any{
			"decision": "deny",
			"reason":   result.Reason,
		})
		return false
	}
	return true
}

func outboundRequest(execCtx *a2asrv.ExecutorContext, request gatewayRequest) *a2a.SendMessageRequest {
	msg := a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart(firstText(execCtx.Message)))
	msg.ContextID = execCtx.ContextID
	msg.Metadata = safeMetadata(request.Metadata)
	return &a2a.SendMessageRequest{
		Message:  msg,
		Metadata: safeMetadata(request.Metadata),
	}
}

func (e *GatewayExecutor) recordAudit(execCtx *a2asrv.ExecutorContext, request gatewayRequest, decision, reason string) {
	e.authz.RecordAudit(authorization.AuditEntry{
		SourceAgentID: request.SourceAgentID,
		TargetAgentID: request.TargetAgentID,
		TargetTool:    e.route.TargetTool,
		Action:        request.Action,
		Decision:      decision,
		Reason:        reason,
		ContextID:     execCtx.ContextID,
		TaskID:        string(execCtx.TaskID),
	})
}

type downstreamResult struct {
	Valid    bool
	TaskID   string
	State    a2a.TaskState
	Decision string
	Reason   string
	Text     string
}

func downstreamOutcome(result a2a.SendMessageResult) downstreamResult {
	switch value := result.(type) {
	case *a2a.Task:
		text := statusText(value)
		meta := map[string]any{}
		if value.Status.Message != nil {
			meta = value.Status.Message.Metadata
		}
		decision := stringMeta(meta, "decision")
		reason := reasonFromMetadataOrText(meta, text)
		if decision == "" {
			if value.Status.State == a2a.TaskStateCompleted {
				decision = "allow"
			} else {
				decision = "deny"
			}
		}
		if reason == "" && value.Status.State == a2a.TaskStateCompleted {
			reason = "salary_query_allowed"
		}
		return downstreamResult{
			Valid:    true,
			TaskID:   string(value.ID),
			State:    value.Status.State,
			Decision: decision,
			Reason:   reason,
			Text:     text,
		}
	case *a2a.Message:
		text := firstText(value)
		return downstreamResult{
			Valid:    true,
			State:    a2a.TaskStateCompleted,
			Decision: "allow",
			Reason:   "downstream_message_completed",
			Text:     text,
		}
	default:
		return downstreamResult{Valid: false}
	}
}

func reasonFromMetadataOrText(meta map[string]any, text string) string {
	if reason := stringMeta(meta, "reason"); reason != "" {
		return reason
	}
	for _, known := range []string{
		"salary_query_limited_to_self",
		"metadata_required",
		"salary_record_not_found",
		"agent_access_denied",
	} {
		if strings.Contains(text, known) {
			return known
		}
	}
	return ""
}

func yieldSubmittedAndWorking(yield func(a2a.Event, error) bool, execCtx *a2asrv.ExecutorContext) bool {
	if execCtx.StoredTask == nil {
		if !yield(a2a.NewSubmittedTask(execCtx, execCtx.Message), nil) {
			return false
		}
	}
	workingMsg := a2a.NewMessageForTask(a2a.MessageRoleAgent, execCtx, a2a.NewTextPart("Processing request..."))
	return yield(a2a.NewStatusUpdateEvent(execCtx, a2a.TaskStateWorking, workingMsg), nil)
}

func yieldStatus(
	yield func(a2a.Event, error) bool,
	execCtx *a2asrv.ExecutorContext,
	state a2a.TaskState,
	text string,
	metadata map[string]any,
) {
	msg := a2a.NewMessageForTask(a2a.MessageRoleAgent, execCtx, a2a.NewTextPart(text))
	for k, v := range metadata {
		msg.SetMeta(k, v)
	}
	event := a2a.NewStatusUpdateEvent(execCtx, state, msg)
	for k, v := range metadata {
		event.SetMeta(k, v)
	}
	yield(event, nil)
}

func mergedMetadata(execCtx *a2asrv.ExecutorContext) map[string]any {
	meta := make(map[string]any)
	if execCtx.Message != nil {
		for k, v := range execCtx.Message.Metadata {
			meta[k] = v
		}
	}
	for k, v := range execCtx.Metadata {
		meta[k] = v
	}
	return meta
}

func certificatePEM(execCtx *a2asrv.ExecutorContext, metadata map[string]any) []byte {
	if execCtx != nil && execCtx.ServiceParams != nil {
		if values, ok := execCtx.ServiceParams.Get(identity.AgentCertificateHeader); ok {
			for _, value := range values {
				if pem := identity.CertificatePEMFromCarrier(value); len(pem) > 0 {
					return pem
				}
			}
		}
	}
	for _, key := range []string{identity.MetadataAgentCertificatePEM, identity.MetadataAgentCertificate} {
		if value := stringMeta(metadata, key); value != "" {
			if pem := identity.CertificatePEMFromCarrier(value); len(pem) > 0 {
				return pem
			}
		}
	}
	return nil
}

func firstText(message *a2a.Message) string {
	if message == nil {
		return ""
	}
	for _, part := range message.Parts {
		if text := part.Text(); text != "" {
			return text
		}
	}
	return ""
}

func statusText(task *a2a.Task) string {
	if task == nil || task.Status.Message == nil {
		return ""
	}
	return firstText(task.Status.Message)
}

func stringMeta(meta map[string]any, key string) string {
	if meta == nil {
		return ""
	}
	value, ok := meta[key]
	if !ok || value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}

func safeMetadata(meta map[string]any) map[string]any {
	out := make(map[string]any)
	for k, v := range meta {
		if isSensitiveMetadataKey(k) {
			continue
		}
		out[k] = v
	}
	return out
}

func isSensitiveMetadataKey(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(key, "-", "_"))
	if normalized == authorization.MetadataAuthorizationCredential {
		return false
	}
	for _, fragment := range []string{
		"api_key",
		"apikey",
		"private_key",
		"secret",
		"token",
		"password",
		"credential",
		"certificate",
		"cert_pem",
		"pem",
	} {
		if strings.Contains(normalized, fragment) {
			return true
		}
	}
	return false
}
