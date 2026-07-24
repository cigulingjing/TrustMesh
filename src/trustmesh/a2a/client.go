package a2aadapters

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2aclient"
)

// Client 定义网关调用远端 Agent 所需的最小 A2A client 能力。
type Client interface {
	SendMessage(ctx context.Context, agentURL string, req *a2a.SendMessageRequest) (a2a.SendMessageResult, error)
}

// RemoteClient 使用 A2A Go SDK 向远端 Agent 发送 JSON-RPC 请求。
type RemoteClient struct {
	httpClient *http.Client
}

// NewRemoteClient 创建带超时时间的远端 A2A client。
func NewRemoteClient(timeout time.Duration) *RemoteClient {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &RemoteClient{
		httpClient: &http.Client{Timeout: timeout},
	}
}

// SendMessage 通过 Agent Card 构造 SDK client 并发送非流式 A2A 消息。
func (c *RemoteClient) SendMessage(ctx context.Context, agentURL string, req *a2a.SendMessageRequest) (a2a.SendMessageResult, error) {
	agentURL = strings.TrimSpace(agentURL)
	if agentURL == "" {
		return nil, fmt.Errorf("remote agent URL is empty")
	}

	client, err := a2aclient.NewFromCard(
		ctx,
		remoteAgentCard(agentURL),
		a2aclient.WithJSONRPCTransport(c.httpClient),
	)
	if err != nil {
		return nil, err
	}
	return client.SendMessage(ctx, req)
}

// remoteAgentCard 创建仅包含 JSON-RPC 地址的最小远端 Agent Card。
func remoteAgentCard(agentURL string) *a2a.AgentCard {
	return &a2a.AgentCard{
		Name: "TrustMesh remote A2A Agent",
		SupportedInterfaces: []*a2a.AgentInterface{
			a2a.NewAgentInterface(agentURL, a2a.TransportProtocolJSONRPC),
		},
	}
}
