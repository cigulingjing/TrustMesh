package models

// AgentIdentity 描述平台中注册的 Agent 身份信息。
type AgentIdentity struct {
	AgentID     string `json:"agent_id"`
	AgentName   string `json:"agent_name"`
	Department  string `json:"department"`
	EmployeeID  string `json:"employee_id,omitempty"`
	Status      string `json:"status"`
	Certificate string `json:"certificate,omitempty"`
}
