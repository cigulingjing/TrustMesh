package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"strconv"
	"strings"
	"time"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv"

	"trustmesh/src/trustmesh/authorization"
	"trustmesh/src/trustmesh/identity"
	"trustmesh/src/trustmesh/models"
)

const authorizationMetadataRequired = "authorization_metadata_required"

type AuthorizationExecutor struct {
	authz    *authorization.AuthorizationCenter
	identity interface {
		VerifyCertificatePEM([]byte, string) identity.VerificationResult
	}
}

// NewAuthorizationExecutor 创建授权中心 A2A executor，用于处理 Agent 授权凭证申请。
func NewAuthorizationExecutor(authz *authorization.AuthorizationCenter, identityCenter *identity.Center) *AuthorizationExecutor {
	return &AuthorizationExecutor{authz: authz, identity: identityCenter}
}

// Execute 处理 authorization-center A2A SendMessage，并返回签名授权凭证。
func (e *AuthorizationExecutor) Execute(_ context.Context, execCtx *a2asrv.ExecutorContext) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		if !yieldSubmittedAndWorking(yield, execCtx) {
			return
		}

		metadata := mergedMetadata(execCtx)
		operation := stringMeta(metadata, authorization.MetadataAuthorizationOperation)
		if operation == "" {
			operation = authorization.OperationIssueCredential
		}
		if operation != authorization.OperationIssueCredential {
			yieldStatus(yield, execCtx, a2a.TaskStateFailed, "授权中心拒绝请求：unsupported_authorization_operation", map[string]any{
				"decision": "deny",
				"reason":   "unsupported_authorization_operation",
			})
			return
		}

		request, err := issueCredentialRequestFromMetadata(metadata)
		if err != nil {
			yieldStatus(yield, execCtx, a2a.TaskStateFailed, "授权中心拒绝请求："+authorizationMetadataRequired, map[string]any{
				"decision": "deny",
				"reason":   authorizationMetadataRequired,
			})
			return
		}
		if !e.authenticateRequestAgent(yield, execCtx, metadata, request.SubjectAgentID) {
			return
		}

		result, reason, err := e.authz.IssueAuthorizationCredential(request)
		if err != nil {
			yieldStatus(yield, execCtx, a2a.TaskStateFailed, "授权中心拒绝请求："+reason, map[string]any{
				"decision": "deny",
				"reason":   reason,
			})
			return
		}
		yieldStatus(yield, execCtx, a2a.TaskStateCompleted, "授权中心已签发授权凭证。", map[string]any{
			"decision": "allow",
			"reason":   reason,
			authorization.MetadataAuthorizationCredential: result.Credential,
			"credential": credentialSummaryMetadata(result.Summary),
		})
	}
}

// Cancel 将授权中心当前 A2A 任务标记为取消。
func (e *AuthorizationExecutor) Cancel(_ context.Context, execCtx *a2asrv.ExecutorContext) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		yield(a2a.NewStatusUpdateEvent(execCtx, a2a.TaskStateCanceled, nil), nil)
	}
}

func (e *AuthorizationExecutor) authenticateRequestAgent(
	yield func(a2a.Event, error) bool,
	execCtx *a2asrv.ExecutorContext,
	metadata map[string]any,
	expectedAgentID string,
) bool {
	if e.identity == nil {
		yieldStatus(yield, execCtx, a2a.TaskStateFailed, "授权中心拒绝请求："+identity.ReasonCANotInitialized, map[string]any{
			"decision": "deny",
			"reason":   identity.ReasonCANotInitialized,
		})
		return false
	}
	result := e.identity.VerifyCertificatePEM(certificatePEM(execCtx, metadata), expectedAgentID)
	if !result.Valid {
		yieldStatus(yield, execCtx, a2a.TaskStateFailed, "授权中心拒绝请求："+authorization.ReasonAuthorizationUnauthenticated, map[string]any{
			"decision": "deny",
			"reason":   authorization.ReasonAuthorizationUnauthenticated,
		})
		return false
	}
	return true
}

// issueCredentialRequestFromMetadata 从 A2A metadata 中构造授权凭证签发请求。
func issueCredentialRequestFromMetadata(metadata map[string]any) (authorization.IssueCredentialRequest, error) {
	request := authorization.IssueCredentialRequest{
		SubjectAgentID: strings.TrimSpace(stringMeta(metadata, "subject_agent_id")),
		TargetAgentID:  strings.TrimSpace(stringMeta(metadata, "target_agent_id")),
		TargetTool:     strings.TrimSpace(stringMeta(metadata, "target_tool")),
		Action:         strings.TrimSpace(stringMeta(metadata, "action")),
		DataScopes:     dataScopesFromMetadata(metadata),
		Lifetime:       lifetimeFromMetadata(metadata),
	}
	if request.SubjectAgentID == "" {
		request.SubjectAgentID = strings.TrimSpace(stringMeta(metadata, "source_agent_id"))
	}
	if request.TargetAgentID == "" {
		request.TargetAgentID = models.AgentFinance
	}
	if request.TargetTool == "" {
		request.TargetTool = models.ToolSalaryQuery
	}
	if request.Action == "" {
		request.Action = models.ActionQuerySalary
	}
	if request.SubjectAgentID == "" || request.TargetAgentID == "" || request.TargetTool == "" || request.Action == "" || len(request.DataScopes) == 0 {
		return authorization.IssueCredentialRequest{}, errors.New(authorizationMetadataRequired)
	}
	return request, nil
}

func dataScopesFromMetadata(metadata map[string]any) []authorization.DataScope {
	if raw := stringMeta(metadata, "data_scopes"); raw != "" {
		var scopes []authorization.DataScope
		if err := json.Unmarshal([]byte(raw), &scopes); err == nil && len(scopes) > 0 {
			return scopes
		}
	}
	if value, ok := metadata["data_scopes"].([]authorization.DataScope); ok {
		return value
	}
	resource := strings.TrimSpace(stringMeta(metadata, "resource"))
	if resource == "" {
		resource = authorization.SalaryDataResource
	}
	employeeID := strings.TrimSpace(stringMeta(metadata, "target_employee_id"))
	if employeeID == "" {
		employeeID = strings.TrimSpace(stringMeta(metadata, "employee_id"))
	}
	if employeeID == "" {
		return nil
	}
	return []authorization.DataScope{{Resource: resource, EmployeeIDs: []string{employeeID}}}
}

func lifetimeFromMetadata(metadata map[string]any) time.Duration {
	value := strings.TrimSpace(stringMeta(metadata, "lifetime_seconds"))
	if value == "" {
		return 0
	}
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

func credentialSummaryMetadata(summary authorization.CredentialSummary) map[string]any {
	scopes := make([]any, 0, len(summary.DataScopes))
	for _, scope := range summary.DataScopes {
		scopes = append(scopes, map[string]any{
			"resource":     scope.Resource,
			"employee_ids": stringSliceMetadata(scope.EmployeeIDs),
		})
	}
	return map[string]any{
		"jti":                 summary.JTI,
		"issuer":              summary.Issuer,
		"subject_agent_id":    summary.SubjectAgentID,
		"target_agent_id":     summary.TargetAgentID,
		"allowed_tools":       stringSliceMetadata(summary.AllowedTools),
		"allowed_actions":     stringSliceMetadata(summary.AllowedActions),
		"data_scopes":         scopes,
		"issued_at":           summary.IssuedAt.Format(time.RFC3339),
		"expires_at":          summary.ExpiresAt.Format(time.RFC3339),
		"signature_algorithm": summary.SignatureAlgorithm,
	}
}

func stringSliceMetadata(values []string) []any {
	out := make([]any, 0, len(values))
	for _, value := range values {
		out = append(out, value)
	}
	return out
}
