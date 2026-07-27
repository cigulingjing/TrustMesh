package config

import (
	"time"

	"trustmesh/src/trustmesh/authorization"
	"trustmesh/src/trustmesh/models"
)

const (
	DefaultAgent1URL              = "http://127.0.0.1:9001"
	DefaultAgent2URL              = "http://127.0.0.1:9002"
	DefaultGatewayHTTPPort        = 8080
	DefaultPKIStorePath           = "certs/development"
	DefaultAuthorizationStorePath = authorization.DefaultCredentialStorePath
)

// GatewayConfig 保存 Go Gateway 的本地运行配置。
type GatewayConfig struct {
	BaseURL                        string
	Agent1URL                      string
	Agent2URL                      string
	HTTPTimeout                    time.Duration
	RequireCertificateAuth         bool
	PKIStorePath                   string
	AuthorizationStorePath         string
	AuthorizationPublicKeyPath     string
	RequireAuthorizationCredential bool
}

// DefaultGatewayConfig 返回本地路径验证使用的默认网关配置。
func DefaultGatewayConfig(baseURL string) GatewayConfig {
	return GatewayConfig{
		BaseURL:                baseURL,
		Agent1URL:              DefaultAgent1URL,
		Agent2URL:              DefaultAgent2URL,
		HTTPTimeout:            10 * time.Second,
		PKIStorePath:           DefaultPKIStorePath,
		AuthorizationStorePath: DefaultAuthorizationStorePath,
	}
}

// Normalized 补全缺省 Agent URL 和 HTTP 超时时间。
func (c GatewayConfig) Normalized() GatewayConfig {
	if c.Agent1URL == "" {
		c.Agent1URL = DefaultAgent1URL
	}
	if c.Agent2URL == "" {
		c.Agent2URL = DefaultAgent2URL
	}
	if c.HTTPTimeout <= 0 {
		c.HTTPTimeout = 10 * time.Second
	}
	if c.PKIStorePath == "" {
		c.PKIStorePath = DefaultPKIStorePath
	}
	if c.AuthorizationStorePath == "" {
		c.AuthorizationStorePath = DefaultAuthorizationStorePath
	}
	if c.AuthorizationPublicKeyPath == "" {
		c.AuthorizationPublicKeyPath = c.AuthorizationStorePath + "/authorization.pub.pem"
	}
	return c
}

// RemoteAgentURL 根据 AgentID 返回配置的远端 A2A 地址。
func (c GatewayConfig) RemoteAgentURL(agentID string) string {
	switch agentID {
	case models.AgentResearch:
		return c.Agent1URL
	case models.AgentFinance:
		return c.Agent2URL
	default:
		return ""
	}
}

// GatewayAgentURL 根据 AgentID 返回网关暴露的 A2A 地址。
func (c GatewayConfig) GatewayAgentURL(agentID string) string {
	return c.BaseURL + "/agents/" + agentID
}
