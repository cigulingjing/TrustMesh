package identity

import (
	"testing"
	"time"
)

// newTestCenter 创建隔离临时目录中的身份中心，避免触碰真实本地证书。
func newTestCenter(t *testing.T) *Center {
	t.Helper()
	center := NewCenter(StoreConfig{Root: t.TempDir()})
	center.now = func() time.Time {
		return time.Date(2026, 7, 24, 10, 0, 0, 0, time.UTC)
	}
	return center
}

// mustInitCA 初始化测试 CA，失败时直接终止测试。
func mustInitCA(t *testing.T, center *Center) CAInfo {
	t.Helper()
	info, err := center.InitCA(InitCAOptions{})
	if err != nil {
		t.Fatalf("InitCA() error = %v", err)
	}
	return info
}

// mustRegisterAgent 注册 active 测试 Agent。
func mustRegisterAgent(t *testing.T, center *Center, agentID string) AgentRecord {
	t.Helper()
	record, err := center.RegisterAgent(AgentRecord{
		AgentID:    agentID,
		AgentName:  "测试 Agent " + agentID,
		Department: "研发部",
		EmployeeID: "E1001",
		Status:     AgentStatusActive,
	}, RegisterAgentOptions{})
	if err != nil {
		t.Fatalf("RegisterAgent() error = %v", err)
	}
	return record
}

// mustIssueAgent 为测试 Agent 签发证书。
func mustIssueAgent(t *testing.T, center *Center, agentID string, options IssueOptions) CertificateSummary {
	t.Helper()
	summary, err := center.IssueAgent(agentID, options)
	if err != nil {
		t.Fatalf("IssueAgent() error = %v", err)
	}
	return summary
}
