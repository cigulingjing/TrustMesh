package gateway

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv"

	a2aadapters "trustmesh/src/trustmesh/a2a"
	"trustmesh/src/trustmesh/authorization"
	"trustmesh/src/trustmesh/config"
	"trustmesh/src/trustmesh/identity"
	"trustmesh/src/trustmesh/models"
	"trustmesh/src/trustmesh/registry"
)

type Service struct {
	Config               config.GatewayConfig
	Authz                *authorization.AuthorizationCenter
	IdentityCenter       *identity.Center
	IdentityCard         *a2a.AgentCard
	AuthorizationCard    *a2a.AgentCard
	ResearchCard         *a2a.AgentCard
	FinanceCard          *a2a.AgentCard
	IdentityHandler      a2asrv.RequestHandler
	AuthorizationHandler a2asrv.RequestHandler
	ResearchHandler      a2asrv.RequestHandler
	FinanceHandler       a2asrv.RequestHandler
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

// NewServiceWithClient 创建可注入远端 A2A client 的 Go Gateway 服务。
func NewServiceWithClient(config config.GatewayConfig, remote a2aadapters.Client) *Service {
	config = config.Normalized()
	if remote == nil {
		remote = a2aadapters.NewRemoteClient(config.HTTPTimeout)
	}
	authz := authorization.NewDemoAuthorizationCenterWithCredentialStore(authorization.CredentialStoreConfig{Root: config.AuthorizationStorePath})
	identityCenter := identity.NewCenter(identity.StoreConfig{Root: config.PKIStorePath})
	identityHandler := a2asrv.NewHandler(NewIdentityExecutor(identityCenter))
	authorizationHandler := a2asrv.NewHandler(NewAuthorizationExecutor(authz, identityCenter))
	researchHandler := a2asrv.NewHandler(NewGatewayExecutor(authz, remote, GatewayRoute{
		PublicAgentID:            models.AgentResearch,
		RemoteAgentID:            models.AgentResearch,
		RemoteURL:                config.Agent1URL,
		DefaultSourceAgentID:     models.AgentResearch,
		TargetAgentID:            models.AgentFinance,
		TargetTool:               models.ToolSalaryQuery,
		Action:                   models.ActionQuerySalary,
		RequireCertificateAuth:   config.RequireCertificateAuth,
		CertificateAuthenticator: identityCenter,
	}))
	financeHandler := a2asrv.NewHandler(NewGatewayExecutor(authz, remote, GatewayRoute{
		PublicAgentID:            models.AgentFinance,
		RemoteAgentID:            models.AgentFinance,
		RemoteURL:                config.Agent2URL,
		DefaultSourceAgentID:     models.AgentResearch,
		TargetAgentID:            models.AgentFinance,
		TargetTool:               models.ToolSalaryQuery,
		Action:                   models.ActionQuerySalary,
		AllowSourceOverride:      true,
		RequireCertificateAuth:   config.RequireCertificateAuth,
		CertificateAuthenticator: identityCenter,
	}))

	return &Service{
		Config:               config,
		Authz:                authz,
		IdentityCenter:       identityCenter,
		IdentityCard:         registry.NewIdentityCenterAgentCard(config.BaseURL),
		AuthorizationCard:    registry.NewAuthorizationCenterAgentCard(config.BaseURL),
		ResearchCard:         registry.NewResearchAgentCard(config.BaseURL),
		FinanceCard:          registry.NewFinanceAgentCard(config.BaseURL),
		IdentityHandler:      identityHandler,
		AuthorizationHandler: authorizationHandler,
		ResearchHandler:      researchHandler,
		FinanceHandler:       financeHandler,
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
				{
					"agent_id":        models.AgentIdentityCenter,
					"identity":        map[string]string{"agent_id": models.AgentIdentityCenter, "department": "平台身份域"},
					"card":            s.IdentityCard,
					"gateway_a2a_url": s.Config.GatewayAgentURL(models.AgentIdentityCenter),
				},
				{
					"agent_id":        models.AgentAuthorizationCenter,
					"identity":        map[string]string{"agent_id": models.AgentAuthorizationCenter, "department": "平台授权域"},
					"card":            s.AuthorizationCard,
					"gateway_a2a_url": s.Config.GatewayAgentURL(models.AgentAuthorizationCenter),
				},
			},
		})
	})
	mux.HandleFunc("GET /audit/logs", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"audit_logs": s.Authz.AuditLogs()})
	})

	s.registerIdentityAdminRoutes(mux)
	s.registerAuthorizationRoutes(mux)

	// URL绑定处理方法，类似router实现
	mux.Handle("/agents/agent1/.well-known/agent-card.json", a2asrv.NewStaticAgentCardHandler(s.ResearchCard))
	mux.Handle("/agents/agent2/.well-known/agent-card.json", a2asrv.NewStaticAgentCardHandler(s.FinanceCard))
	mux.Handle("/agents/identity-center/.well-known/agent-card.json", a2asrv.NewStaticAgentCardHandler(s.IdentityCard))
	mux.Handle("/agents/authorization-center/.well-known/agent-card.json", a2asrv.NewStaticAgentCardHandler(s.AuthorizationCard))
	mux.Handle("/agents/identity-center", a2asrv.NewJSONRPCHandler(s.IdentityHandler))
	mux.Handle("/agents/authorization-center", a2asrv.NewJSONRPCHandler(s.AuthorizationHandler))
	mux.Handle("/agents/agent1", a2asrv.NewJSONRPCHandler(s.ResearchHandler))
	mux.Handle("/agents/agent2", a2asrv.NewJSONRPCHandler(s.FinanceHandler))

	return mux
}

func (s *Service) registerIdentityAdminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /identity/ca/init", localOnly(s.handleIdentityInitCA))
	mux.HandleFunc("POST /identity/agents", localOnly(s.handleIdentityRegisterAgent))
	mux.HandleFunc("POST /identity/agents/{agent_id}/certificate", localOnly(s.handleIdentityIssueAgentCertificate))
	mux.HandleFunc("GET /identity/agents/{agent_id}/certificate", localOnly(s.handleIdentityShowAgentCertificate))
	mux.HandleFunc("POST /identity/verify", localOnly(s.handleIdentityVerify))
}

func (s *Service) registerAuthorizationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /authorization/keys/init", localOnly(s.handleAuthorizationInitSigningKey))
	mux.HandleFunc("GET /authorization/public-key", s.handleAuthorizationPublicKey)
}

func (s *Service) handleIdentityInitCA(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Force bool `json:"force"`
	}
	if !decodeOptionalJSON(w, r, &body) {
		return
	}
	force := body.Force || boolQuery(r, "force")
	info, err := s.IdentityCenter.InitCA(identity.InitCAOptions{Force: force})
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, info)
}

func (s *Service) handleIdentityRegisterAgent(w http.ResponseWriter, r *http.Request) {
	var body identity.AgentRecord
	if !decodeRequiredJSON(w, r, &body) {
		return
	}
	record, err := s.IdentityCenter.RegisterAgent(body, identity.RegisterAgentOptions{Update: boolQuery(r, "update")})
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, record)
}

func (s *Service) handleIdentityIssueAgentCertificate(w http.ResponseWriter, r *http.Request) {
	agentID := r.PathValue("agent_id")
	summary, err := s.IdentityCenter.IssueAgent(agentID, identity.IssueOptions{Force: boolQuery(r, "force")})
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, summary)
}

func (s *Service) handleIdentityShowAgentCertificate(w http.ResponseWriter, r *http.Request) {
	summary, err := s.IdentityCenter.ShowAgentCertificate(r.PathValue("agent_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, summary)
}

func (s *Service) handleIdentityVerify(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AgentID         string `json:"agent_id"`
		CertificatePEM  string `json:"certificate_pem"`
		Certificate     string `json:"certificate"`
		CertificatePath string `json:"certificate_path"`
	}
	if !decodeRequiredJSON(w, r, &body) {
		return
	}
	certPEM := []byte(body.CertificatePEM)
	if len(certPEM) == 0 {
		certPEM = identity.CertificatePEMFromCarrier(body.Certificate)
	}
	var result identity.VerificationResult
	if len(certPEM) > 0 {
		result = s.IdentityCenter.VerifyCertificatePEM(certPEM, body.AgentID)
	} else {
		result = s.IdentityCenter.VerifyAgentCertificateFile(body.AgentID, body.CertificatePath)
	}
	writeJSON(w, result)
}

func (s *Service) handleAuthorizationInitSigningKey(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Force bool `json:"force"`
	}
	if !decodeOptionalJSON(w, r, &body) {
		return
	}
	force := body.Force || boolQuery(r, "force")
	info, err := s.Authz.InitSigningKey(authorization.InitSigningKeyOptions{Force: force})
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, info)
}

func (s *Service) handleAuthorizationPublicKey(w http.ResponseWriter, _ *http.Request) {
	publicPEM, info, err := s.Authz.PublicSigningKeyPEM()
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, map[string]any{
		"public_key_pem": string(publicPEM),
		"key":            info,
	})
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

func writeError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(map[string]string{"error": err.Error()})
}

func decodeRequiredJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return false
	}
	return true
}

func decodeOptionalJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err)
		return false
	}
	return true
}

func boolQuery(r *http.Request, key string) bool {
	value := r.URL.Query().Get(key)
	parsed, _ := strconv.ParseBool(value)
	return parsed
}

func localOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isLocalRequest(r) {
			writeError(w, http.StatusForbidden, errors.New("identity admin endpoint is local-demo only"))
			return
		}
		next(w, r)
	}
}

func isLocalRequest(r *http.Request) bool {
	if r.RemoteAddr == "" {
		return true
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip == nil || ip.IsLoopback()
}
