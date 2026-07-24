package gateway

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2aclient"

	gatewayconfig "trustmesh/src/trustmesh/config"
	"trustmesh/src/trustmesh/identity"
	"trustmesh/src/trustmesh/models"
)

// TestIdentityCenterA2AEnrollmentEndpointReturnsUsableKeyAndCertificate 验证 Agent 可通过 A2A 入网 RPC 取得密钥和证书。
func TestIdentityCenterA2AEnrollmentEndpointReturnsUsableKeyAndCertificate(t *testing.T) {
	service := newIdentityRPCService(t)
	server := httptest.NewServer(service.Router())
	defer server.Close()

	ctx := context.Background()
	client, err := a2aclient.NewFromCard(ctx, &a2a.AgentCard{
		Name: "TrustMesh 身份认证中心",
		SupportedInterfaces: []*a2a.AgentInterface{
			a2a.NewAgentInterface(server.URL+"/agents/"+models.AgentIdentityCenter, a2a.TransportProtocolJSONRPC),
		},
	}, a2aclient.WithJSONRPCTransport(server.Client()))
	if err != nil {
		t.Fatal(err)
	}

	result, err := client.SendMessage(ctx, &a2a.SendMessageRequest{
		Message: a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("申请 Agent 入网证书")),
		Metadata: map[string]any{
			identity.MetadataIdentityOperation: identity.OperationEnrollAgent,
			"agent_id":                         "agent9",
			"agent_name":                       "测试 Agent9",
			"department":                       "测试部",
			"employee_id":                      "E9009",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, ok := result.(*a2a.Task)
	if !ok {
		t.Fatalf("expected task result, got %T", result)
	}
	if task.Status.State != a2a.TaskStateCompleted {
		t.Fatalf("expected completed enrollment task, got %s: %s", task.Status.State, statusText(task))
	}

	meta := task.Status.Message.Metadata
	privateKeyPEM := stringMeta(meta, identity.MetadataPrivateKeyPEM)
	certificatePEM := stringMeta(meta, identity.MetadataCertificatePEM)
	if !strings.Contains(privateKeyPEM, "BEGIN EC PRIVATE KEY") {
		t.Fatalf("enrollment RPC did not return private key PEM")
	}
	if !strings.Contains(certificatePEM, "BEGIN CERTIFICATE") {
		t.Fatalf("enrollment RPC did not return certificate PEM")
	}

	verification := service.IdentityCenter.VerifyCertificatePEM([]byte(certificatePEM), "agent9")
	if !verification.Valid || verification.AuthenticatedAgent != "agent9" {
		t.Fatalf("enrollment certificate verification failed: %#v", verification)
	}
}

// TestIdentityCenterA2AEnrollmentRejectsMissingMetadata 验证缺少身份字段时不会签发密钥材料。
func TestIdentityCenterA2AEnrollmentRejectsMissingMetadata(t *testing.T) {
	service := newIdentityRPCService(t)

	result, err := service.IdentityHandler.SendMessage(context.Background(), &a2a.SendMessageRequest{
		Message:  a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("申请 Agent 入网证书")),
		Metadata: map[string]any{"agent_id": "agent9"},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, ok := result.(*a2a.Task)
	if !ok {
		t.Fatalf("expected task result, got %T", result)
	}
	if task.Status.State != a2a.TaskStateFailed {
		t.Fatalf("expected failed task, got %s", task.Status.State)
	}
	meta := task.Status.Message.Metadata
	if stringMeta(meta, identity.MetadataPrivateKeyPEM) != "" || stringMeta(meta, identity.MetadataCertificatePEM) != "" {
		t.Fatalf("failed enrollment exposed key material: %#v", meta)
	}
	if got := stringMeta(meta, "reason"); got != identityMetadataRequired {
		t.Fatalf("unexpected failure reason: %s", got)
	}
}

// newIdentityRPCService 创建已初始化 CA 的身份中心 RPC 测试服务。
func newIdentityRPCService(t *testing.T) *Service {
	t.Helper()
	config := gatewayconfig.DefaultGatewayConfig("http://127.0.0.1:8080")
	config.PKIStorePath = t.TempDir()
	service := NewServiceWithClient(config, &fakeRemoteClient{})
	if _, err := service.IdentityCenter.InitCA(identity.InitCAOptions{}); err != nil {
		t.Fatalf("InitCA() error = %v", err)
	}
	return service
}
