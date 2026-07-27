package authorization

import (
	"fmt"
	"sync"
	"time"

	"trustmesh/src/trustmesh/models"
)

// Permission 描述一个 Agent 对目标 Agent 能力的访问许可。
type Permission struct {
	SubjectAgentID string    `json:"subject_agent_id"`
	TargetAgentID  string    `json:"target_agent_id"`
	TargetTool     string    `json:"target_tool"`
	Action         string    `json:"action"`
	Effect         string    `json:"effect"`
	ExpiresAt      time.Time `json:"expires_at,omitempty"` // 许可有效期，如果为0代表永久有效
}

// AuditEntry 描述网关授权或认证路径产生的一条审计记录。
type AuditEntry struct {
	AuditID       string `json:"audit_id"`
	SourceAgentID string `json:"source_agent_id"`
	TargetAgentID string `json:"target_agent_id"`
	TargetTool    string `json:"target_tool,omitempty"`
	Action        string `json:"action"`
	Decision      string `json:"decision"`
	Reason        string `json:"reason"`
	ContextID     string `json:"context_id"`
	TaskID        string `json:"task_id"`
}

// AuthorizationCenter 保存演示环境中的 Agent 身份、权限和审计记录。
type AuthorizationCenter struct {
	mu              sync.RWMutex
	agents          map[string]models.AgentIdentity
	permissions     []Permission
	auditLogs       []AuditEntry
	nextAuditID     int
	credentialStore *CredentialStore
}

// NewDemoAuthorizationCenter 创建工资查询场景使用的演示授权中心。
func NewDemoAuthorizationCenter() *AuthorizationCenter {
	return NewDemoAuthorizationCenterWithCredentialStore(CredentialStoreConfig{})
}

// NewDemoAuthorizationCenterWithCredentialStore 创建带指定凭证密钥存储的演示授权中心。
func NewDemoAuthorizationCenterWithCredentialStore(config CredentialStoreConfig) *AuthorizationCenter {
	return &AuthorizationCenter{
		agents: map[string]models.AgentIdentity{
			"agent1": {
				AgentID:    "agent1",
				AgentName:  "研发部门 Agent1",
				Department: "研发部",
				EmployeeID: "E1001",
				Status:     "active",
			},
			"agent2": {
				AgentID:    "agent2",
				AgentName:  "财务部门 Agent2",
				Department: "财务部",
				Status:     "active",
			},
		},
		permissions: []Permission{
			{
				SubjectAgentID: "agent1",
				TargetAgentID:  "agent2",
				TargetTool:     "salary_query",
				Action:         models.ActionQuerySalary,
				Effect:         "allow",
			},
		},
		credentialStore: NewCredentialStore(config),
	}
}

// Agent 根据 AgentID 返回已注册 Agent 身份。
func (c *AuthorizationCenter) Agent(agentID string) (models.AgentIdentity, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	agent, ok := c.agents[agentID]
	return agent, ok
}

// Agents 返回当前授权中心维护的 Agent 身份列表。
func (c *AuthorizationCenter) Agents() []models.AgentIdentity {
	c.mu.RLock()
	defer c.mu.RUnlock()

	agents := make([]models.AgentIdentity, 0, len(c.agents))
	for _, agent := range c.agents {
		agents = append(agents, agent)
	}
	return agents
}

// AuditLogs 返回审计日志快照，避免调用方直接修改内部切片。
func (c *AuthorizationCenter) AuditLogs() []AuditEntry {
	c.mu.RLock()
	defer c.mu.RUnlock()

	logs := make([]AuditEntry, len(c.auditLogs))
	copy(logs, c.auditLogs)
	return logs
}

// AuthorizeAgentAccess 判断源 Agent 是否允许访问目标 Agent 的指定 action。
func (c *AuthorizationCenter) AuthorizeAgentAccess(sourceAgentID, targetAgentID, action string) (bool, string) {
	return c.AuthorizeAgentToolAccess(sourceAgentID, targetAgentID, "", action)
}

// AuthorizeAgentToolAccess 判断源 Agent 是否允许访问目标 Agent 的指定工具和 action。
func (c *AuthorizationCenter) AuthorizeAgentToolAccess(sourceAgentID, targetAgentID, targetTool, action string) (bool, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.agentActiveLocked(sourceAgentID) {
		return false, "source_agent_inactive_or_unknown"
	}
	if !c.agentActiveLocked(targetAgentID) {
		return false, "target_agent_inactive_or_unknown"
	}

	now := time.Now()
	for _, permission := range c.permissions {
		if permission.SubjectAgentID == sourceAgentID &&
			permission.TargetAgentID == targetAgentID &&
			(targetTool == "" || permission.TargetTool == targetTool) &&
			permission.Action == action &&
			permission.Effect == "allow" &&
			(permission.ExpiresAt.IsZero() || now.Before(permission.ExpiresAt)) {
			return true, "agent_access_allowed"
		}
	}
	return false, "agent_access_denied"
}

// AuthorizeSalaryQuery 执行工资查询场景的 Agent 访问和本人数据规则。
func (c *AuthorizationCenter) AuthorizeSalaryQuery(sourceAgentID, sourceEmployeeID, targetEmployeeID string) (bool, string) {
	allowed, reason := c.AuthorizeAgentAccess(sourceAgentID, models.AgentFinance, models.ActionQuerySalary)
	if !allowed {
		return false, reason
	}
	if sourceEmployeeID == "" {
		return false, "source_employee_id_required"
	}
	if sourceEmployeeID != targetEmployeeID {
		return false, "salary_query_limited_to_self"
	}
	return true, "salary_query_allowed"
}

// RecordAudit 追加一条审计记录并分配本地递增 ID。
func (c *AuthorizationCenter) RecordAudit(entry AuditEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.nextAuditID++
	entry.AuditID = fmt.Sprintf("audit-%04d", c.nextAuditID)
	c.auditLogs = append(c.auditLogs, entry)
}

// ReplacePermissions 用指定权限集合替换当前演示权限表。
func (c *AuthorizationCenter) ReplacePermissions(permissions []Permission) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.permissions = append([]Permission(nil), permissions...)
}

func (c *AuthorizationCenter) agentActiveLocked(agentID string) bool {
	agent, ok := c.agents[agentID]
	return ok && agent.Status == "active"
}
