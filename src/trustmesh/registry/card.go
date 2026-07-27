package registry

import (
	"github.com/a2aproject/a2a-go/v2/a2a"

	"trustmesh/src/trustmesh/models"
)

const textPlain = "text/plain"

// NewResearchAgentCard 创建研发部门 Agent 的 Agent Card。
func NewResearchAgentCard(baseURL string) *a2a.AgentCard {
	return &a2a.AgentCard{
		Name:               "Agent1 研发部门智能体",
		Description:        "代表研发人员发起跨部门协作请求，并通过 A2A 调用财务 Agent。",
		Version:            "0.1.0",
		DefaultInputModes:  []string{textPlain},
		DefaultOutputModes: []string{textPlain},
		Capabilities:       a2a.AgentCapabilities{Streaming: false, ExtendedAgentCard: false},
		SupportedInterfaces: []*a2a.AgentInterface{
			a2a.NewAgentInterface(baseURL+"/agents/agent1", a2a.TransportProtocolJSONRPC),
		},
		Skills: []a2a.AgentSkill{
			{
				ID:          "query_own_salary",
				Name:        "查询本人工资",
				Description: "通过财务部门 Agent2 查询研发人员本人工资情况。",
				InputModes:  []string{textPlain},
				OutputModes: []string{textPlain},
				Tags:        []string{"rd", "finance-collaboration", "a2a"},
				Examples:    []string{"查询我的工资"},
			},
		},
	}
}

// NewFinanceAgentCard 创建财务部门 Agent 的 Agent Card。
func NewFinanceAgentCard(baseURL string) *a2a.AgentCard {
	return &a2a.AgentCard{
		Name:               "Agent2 财务部门智能体",
		Description:        "封装财务部门工资查询能力，原始工资数据不离开财务域。",
		Version:            "0.1.0",
		DefaultInputModes:  []string{textPlain},
		DefaultOutputModes: []string{textPlain},
		Capabilities:       a2a.AgentCapabilities{Streaming: false, ExtendedAgentCard: false},
		SupportedInterfaces: []*a2a.AgentInterface{
			a2a.NewAgentInterface(baseURL+"/agents/agent2", a2a.TransportProtocolJSONRPC),
		},
		Skills: []a2a.AgentSkill{
			{
				ID:          models.ToolSalaryQuery,
				Name:        "工资查询",
				Description: "根据授权上下文查询员工本人工资汇总。",
				InputModes:  []string{textPlain},
				OutputModes: []string{textPlain},
				Tags:        []string{"finance", "salary", "data-isolation"},
				Examples:    []string{"查询我的工资", "查询 E1001 的工资"},
			},
		},
	}
}

// NewIdentityCenterAgentCard 创建身份认证中心的 A2A 入网接口 Agent Card。
func NewIdentityCenterAgentCard(baseURL string) *a2a.AgentCard {
	return &a2a.AgentCard{
		Name:               "TrustMesh 身份认证中心",
		Description:        "为加入平台的 Agent 注册身份、生成密钥对并签发本地证书。",
		Version:            "0.1.0",
		DefaultInputModes:  []string{textPlain},
		DefaultOutputModes: []string{textPlain},
		Capabilities:       a2a.AgentCapabilities{Streaming: false, ExtendedAgentCard: false},
		SupportedInterfaces: []*a2a.AgentInterface{
			a2a.NewAgentInterface(baseURL+"/agents/"+models.AgentIdentityCenter, a2a.TransportProtocolJSONRPC),
		},
		Skills: []a2a.AgentSkill{
			{
				ID:          models.ToolAgentEnrollment,
				Name:        "Agent 入网签发",
				Description: "接收 Agent 入网申请，返回新生成的私钥和 CA 签名证书。",
				InputModes:  []string{textPlain},
				OutputModes: []string{textPlain},
				Tags:        []string{"identity", "pki", "agent-enrollment"},
				Examples:    []string{"申请 Agent 入网证书"},
			},
		},
	}
}

// NewAuthorizationCenterAgentCard 创建授权中心的 A2A 凭证签发接口 Agent Card。
func NewAuthorizationCenterAgentCard(baseURL string) *a2a.AgentCard {
	return &a2a.AgentCard{
		Name:               "TrustMesh 授权中心",
		Description:        "为已认证 Agent 签发可验证的工具和数据访问授权凭证。",
		Version:            "0.1.0",
		DefaultInputModes:  []string{textPlain},
		DefaultOutputModes: []string{textPlain},
		Capabilities:       a2a.AgentCapabilities{Streaming: false, ExtendedAgentCard: false},
		SupportedInterfaces: []*a2a.AgentInterface{
			a2a.NewAgentInterface(baseURL+"/agents/"+models.AgentAuthorizationCenter, a2a.TransportProtocolJSONRPC),
		},
		Skills: []a2a.AgentSkill{
			{
				ID:          models.ToolAuthorizationCredentialIssue,
				Name:        "授权凭证签发",
				Description: "根据 Agent 身份、目标工具和数据范围签发短期授权凭证。",
				InputModes:  []string{textPlain},
				OutputModes: []string{textPlain},
				Tags:        []string{"authorization", "credential", "policy"},
				Examples:    []string{"申请访问财务 Agent 工资查询工具的授权凭证"},
			},
		},
	}
}
