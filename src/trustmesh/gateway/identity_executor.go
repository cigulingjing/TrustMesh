package gateway

import (
	"context"
	"errors"
	"iter"
	"strconv"
	"strings"
	"time"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv"

	"trustmesh/src/trustmesh/identity"
)

const (
	identityEnrollmentAllowed = "agent_enrollment_issued"
	identityOperationUnknown  = "unsupported_identity_operation"
	identityMetadataRequired  = "identity_metadata_required"
)

type IdentityExecutor struct {
	center *identity.Center
}

// NewIdentityExecutor 创建身份中心 A2A executor，用于处理 Agent 入网 RPC。
func NewIdentityExecutor(center *identity.Center) *IdentityExecutor {
	return &IdentityExecutor{center: center}
}

// Execute 处理 identity-center A2A SendMessage，并返回 Agent 入网密钥和证书材料。
func (e *IdentityExecutor) Execute(_ context.Context, execCtx *a2asrv.ExecutorContext) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		if !yieldSubmittedAndWorking(yield, execCtx) {
			return
		}

		metadata := mergedMetadata(execCtx)
		operation := stringMeta(metadata, identity.MetadataIdentityOperation)
		if operation == "" {
			operation = identity.OperationEnrollAgent
		}
		if operation != identity.OperationEnrollAgent {
			yieldStatus(yield, execCtx, a2a.TaskStateFailed, "身份中心拒绝请求："+identityOperationUnknown, map[string]any{
				"decision": "deny",
				"reason":   identityOperationUnknown,
			})
			return
		}

		record, options, err := enrollmentRequestFromMetadata(metadata)
		if err != nil {
			yieldStatus(yield, execCtx, a2a.TaskStateFailed, "身份中心拒绝请求："+identityMetadataRequired, map[string]any{
				"decision": "deny",
				"reason":   identityMetadataRequired,
			})
			return
		}
		// 请求身份中心签发证书
		bundle, err := e.center.EnrollAgent(record, options)
		if err != nil {
			yieldStatus(yield, execCtx, a2a.TaskStateFailed, "身份中心签发失败："+err.Error(), map[string]any{
				"decision": "deny",
				"reason":   err.Error(),
			})
			return
		}

		yieldStatus(yield, execCtx, a2a.TaskStateCompleted, "身份中心已完成 Agent 入网签发。", map[string]any{
			"decision":                      "allow",
			"reason":                        identityEnrollmentAllowed,
			"agent":                         agentRecordMetadata(bundle.Agent),
			"certificate":                   certificateSummaryMetadata(bundle.Certificate),
			"agent_id":                      bundle.Agent.AgentID,
			identity.MetadataPrivateKeyPEM:  bundle.PrivateKeyPEM,
			identity.MetadataCertificatePEM: bundle.CertificatePEM,
		})
	}
}

// Cancel 将身份中心当前 A2A 任务标记为取消。
func (e *IdentityExecutor) Cancel(_ context.Context, execCtx *a2asrv.ExecutorContext) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		yield(a2a.NewStatusUpdateEvent(execCtx, a2a.TaskStateCanceled, nil), nil)
	}
}

// enrollmentRequestFromMetadata 从 A2A metadata 中构造 Agent 入网申请。
func enrollmentRequestFromMetadata(metadata map[string]any) (identity.AgentRecord, identity.EnrollmentOptions, error) {
	record := identity.AgentRecord{
		AgentID:    strings.TrimSpace(stringMeta(metadata, "agent_id")),
		AgentName:  strings.TrimSpace(stringMeta(metadata, "agent_name")),
		Department: strings.TrimSpace(stringMeta(metadata, "department")),
		EmployeeID: strings.TrimSpace(stringMeta(metadata, "employee_id")),
		Status:     strings.TrimSpace(stringMeta(metadata, "status")),
	}
	if record.AgentID == "" || record.AgentName == "" || record.Department == "" {
		return identity.AgentRecord{}, identity.EnrollmentOptions{}, errors.New(identityMetadataRequired)
	}
	return record, identity.EnrollmentOptions{
		Update: boolMeta(metadata, "update"),
		Force:  boolMeta(metadata, "force"),
	}, nil
}

// boolMeta 将 metadata 中的布尔或字符串布尔值解析为 bool。
func boolMeta(metadata map[string]any, key string) bool {
	if metadata == nil {
		return false
	}
	value, ok := metadata[key]
	if !ok || value == nil {
		return false
	}
	switch v := value.(type) {
	case bool:
		return v
	case string:
		parsed, _ := strconv.ParseBool(strings.TrimSpace(v))
		return parsed
	default:
		parsed, _ := strconv.ParseBool(strings.TrimSpace(stringMeta(metadata, key)))
		return parsed
	}
}

// agentRecordMetadata 将 Agent 身份记录转为 A2A metadata 支持的基础类型。
func agentRecordMetadata(record identity.AgentRecord) map[string]any {
	return map[string]any{
		"agent_id":    record.AgentID,
		"agent_name":  record.AgentName,
		"department":  record.Department,
		"employee_id": record.EmployeeID,
		"status":      record.Status,
	}
}

// certificateSummaryMetadata 将证书摘要转为 A2A metadata 支持的基础类型。
func certificateSummaryMetadata(summary identity.CertificateSummary) map[string]any {
	return map[string]any{
		"agent_id":           summary.AgentID,
		"agent_name":         summary.AgentName,
		"department":         summary.Department,
		"employee_id":        summary.EmployeeID,
		"serial_number":      summary.SerialNumber,
		"fingerprint_sha256": summary.FingerprintSHA256,
		"not_before":         summary.NotBefore.Format(time.RFC3339),
		"not_after":          summary.NotAfter.Format(time.RFC3339),
		"status":             summary.Status,
		"certificate_path":   summary.CertificatePath,
	}
}
