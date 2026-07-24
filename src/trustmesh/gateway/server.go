package gateway

import (
	"encoding/json"
	"net/http"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv"

	a2aadapters "trustmesh/src/trustmesh/a2a"
	"trustmesh/src/trustmesh/authorization"
	"trustmesh/src/trustmesh/config"
	"trustmesh/src/trustmesh/models"
	"trustmesh/src/trustmesh/registry"
)

type Service struct {
	Config          config.GatewayConfig
	Authz           *authorization.AuthorizationCenter
	ResearchCard    *a2a.AgentCard
	FinanceCard     *a2a.AgentCard
	ResearchHandler a2asrv.RequestHandler
	FinanceHandler  a2asrv.RequestHandler
}

// NewService 使用默认本地配置创建 Go Gateway 服务。
func NewService(baseURL string) *Service {
	return NewServiceWithConfig(config.DefaultGatewayConfig(baseURL))
}

// NewServiceWithConfig 使用指定配置创建 Go Gateway 服务。
func NewServiceWithConfig(gatewayConfig config.GatewayConfig) *Service {
	gatewayConfig = gatewayConfig.Normalized()
	return NewServiceWithClient(gatewayConfig, a2aadapters.NewRemoteClient(gatewayConfig.HTTPTimeout))
}

// NewServiceWithClient 创建可注入远端 A2A client 的 Go Gateway 服务，便于测试。
func NewServiceWithClient(config config.GatewayConfig, remote a2aadapters.Client) *Service {
	config = config.Normalized()
	if remote == nil {
		remote = a2aadapters.NewRemoteClient(config.HTTPTimeout)
	}
	authz := authorization.NewDemoAuthorizationCenter()
	researchHandler := a2asrv.NewHandler(NewGatewayExecutor(authz, remote, GatewayRoute{
		PublicAgentID:        models.AgentResearch,
		RemoteAgentID:        models.AgentResearch,
		RemoteURL:            config.Agent1URL,
		DefaultSourceAgentID: models.AgentResearch,
		TargetAgentID:        models.AgentFinance,
		TargetTool:           models.ToolSalaryQuery,
		Action:               models.ActionQuerySalary,
	}))
	financeHandler := a2asrv.NewHandler(NewGatewayExecutor(authz, remote, GatewayRoute{
		PublicAgentID:        models.AgentFinance,
		RemoteAgentID:        models.AgentFinance,
		RemoteURL:            config.Agent2URL,
		DefaultSourceAgentID: models.AgentResearch,
		TargetAgentID:        models.AgentFinance,
		TargetTool:           models.ToolSalaryQuery,
		Action:               models.ActionQuerySalary,
		AllowSourceOverride:  true,
	}))

	return &Service{
		Config:          config,
		Authz:           authz,
		ResearchCard:    registry.NewResearchAgentCard(config.BaseURL),
		FinanceCard:     registry.NewFinanceAgentCard(config.BaseURL),
		ResearchHandler: researchHandler,
		FinanceHandler:  financeHandler,
	}
}

// Router 构造网关 HTTP 路由，包括健康检查、注册表、审计和 A2A 入口。
func (s *Service) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /registry/agents", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{
			"agents": []map[string]any{
				{
					"agent_id":        models.AgentResearch,
					"identity":        mustAgent(s.Authz, models.AgentResearch),
					"card":            s.ResearchCard,
					"gateway_a2a_url": s.Config.GatewayAgentURL(models.AgentResearch),
					"remote_a2a_url":  s.Config.RemoteAgentURL(models.AgentResearch),
				},
				{
					"agent_id":        models.AgentFinance,
					"identity":        mustAgent(s.Authz, models.AgentFinance),
					"card":            s.FinanceCard,
					"gateway_a2a_url": s.Config.GatewayAgentURL(models.AgentFinance),
					"remote_a2a_url":  s.Config.RemoteAgentURL(models.AgentFinance),
				},
			},
		})
	})
	mux.HandleFunc("GET /audit/logs", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"audit_logs": s.Authz.AuditLogs()})
	})

	mux.Handle("/agents/agent1/.well-known/agent-card.json", a2asrv.NewStaticAgentCardHandler(s.ResearchCard))
	mux.Handle("/agents/agent2/.well-known/agent-card.json", a2asrv.NewStaticAgentCardHandler(s.FinanceCard))
	mux.Handle("/agents/agent1", a2asrv.NewJSONRPCHandler(s.ResearchHandler))
	mux.Handle("/agents/agent2", a2asrv.NewJSONRPCHandler(s.FinanceHandler))

	return mux
}

func mustAgent(authz *authorization.AuthorizationCenter, agentID string) models.AgentIdentity {
	agent, _ := authz.Agent(agentID)
	return agent
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(payload)
}
