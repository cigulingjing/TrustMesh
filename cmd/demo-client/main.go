package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2aclient"

	"trustmesh/src/trustmesh/authorization"
	"trustmesh/src/trustmesh/identity"
	"trustmesh/src/trustmesh/models"
)

func main() {
	baseURL := flag.String("base-url", "http://127.0.0.1:8080", "TrustMesh server base URL")
	mode := flag.String("mode", "salary", "client mode: salary or enroll-agent")
	targetEmployeeID := flag.String("target-employee-id", "E1001", "target employee id")
	agentCert := flag.String("agent-cert", "", "Agent certificate PEM path to attach as request identity")
	agentID := flag.String("agent-id", "", "AgentID for identity enrollment")
	agentName := flag.String("agent-name", "", "Agent display name for identity enrollment")
	department := flag.String("department", "", "Agent department for identity enrollment")
	employeeID := flag.String("employee-id", "", "bound employee id for identity enrollment")
	keyOut := flag.String("key-out", "", "path for writing the enrollment private key PEM")
	certOut := flag.String("cert-out", "", "path for writing the enrollment certificate PEM")
	credentialOut := flag.String("credential-out", "", "path for writing an issued authorization credential")
	update := flag.Bool("update", false, "allow updating existing Agent identity during enrollment")
	force := flag.Bool("force", false, "allow overwriting existing Agent key/certificate during enrollment")
	flag.Parse()

	ctx := context.Background()
	switch *mode {
	case "enroll-agent":
		if err := runEnrollment(ctx, enrollmentConfig{
			BaseURL:    *baseURL,
			AgentID:    *agentID,
			AgentName:  *agentName,
			Department: *department,
			EmployeeID: *employeeID,
			KeyOut:     *keyOut,
			CertOut:    *certOut,
			Update:     *update,
			Force:      *force,
		}); err != nil {
			log.Fatal(err)
		}
		return
	case "issue-credential":
		if err := runCredentialIssue(ctx, credentialIssueConfig{
			BaseURL:          *baseURL,
			AgentCertPath:    *agentCert,
			TargetEmployeeID: *targetEmployeeID,
			CredentialOut:    *credentialOut,
		}); err != nil {
			log.Fatal(err)
		}
		return
	case "salary":
	default:
		log.Fatalf("unsupported mode: %s", *mode)
	}

	if *agentCert != "" {
		certPEM, err := os.ReadFile(*agentCert)
		if err != nil {
			log.Fatal(err)
		}
		ctx = a2aclient.AttachServiceParams(ctx, a2aclient.ServiceParams{
			identity.AgentCertificateHeader: []string{base64.StdEncoding.EncodeToString(certPEM)},
		})
	}

	card := &a2a.AgentCard{
		Name: "Agent1 研发部门智能体",
		SupportedInterfaces: []*a2a.AgentInterface{
			a2a.NewAgentInterface(*baseURL+"/agents/"+models.AgentResearch, a2a.TransportProtocolJSONRPC),
		},
	}
	client, err := a2aclient.NewFromCard(ctx, card)
	if err != nil {
		log.Fatal(err)
	}

	msg := a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("查询我的工资"))
	result, err := client.SendMessage(ctx, &a2a.SendMessageRequest{
		Message: msg,
		Metadata: map[string]any{
			"source_agent_id":    "agent1",
			"target_agent_id":    "agent2",
			"source_employee_id": "E1001",
			"target_employee_id": *targetEmployeeID,
			"action":             "query_salary",
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	body, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(body))
}

type enrollmentConfig struct {
	BaseURL    string
	AgentID    string
	AgentName  string
	Department string
	EmployeeID string
	KeyOut     string
	CertOut    string
	Update     bool
	Force      bool
}

type credentialIssueConfig struct {
	BaseURL          string
	AgentCertPath    string
	TargetEmployeeID string
	CredentialOut    string
}

// runEnrollment 调用身份中心 A2A RPC，并把返回的私钥和证书保存到指定路径。
func runEnrollment(ctx context.Context, cfg enrollmentConfig) error {
	if strings.TrimSpace(cfg.AgentID) == "" || strings.TrimSpace(cfg.AgentName) == "" || strings.TrimSpace(cfg.Department) == "" {
		return fmt.Errorf("enroll-agent requires --agent-id, --agent-name, and --department")
	}
	card := &a2a.AgentCard{
		Name: "TrustMesh 身份认证中心",
		SupportedInterfaces: []*a2a.AgentInterface{
			a2a.NewAgentInterface(cfg.BaseURL+"/agents/"+models.AgentIdentityCenter, a2a.TransportProtocolJSONRPC),
		},
	}
	client, err := a2aclient.NewFromCard(ctx, card)
	if err != nil {
		return err
	}

	result, err := client.SendMessage(ctx, &a2a.SendMessageRequest{
		Message: a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("申请 Agent 入网证书")),
		Metadata: map[string]any{
			identity.MetadataIdentityOperation: identity.OperationEnrollAgent,
			"agent_id":                         cfg.AgentID,
			"agent_name":                       cfg.AgentName,
			"department":                       cfg.Department,
			"employee_id":                      cfg.EmployeeID,
			"update":                           cfg.Update,
			"force":                            cfg.Force,
		},
	})
	if err != nil {
		return err
	}
	task, ok := result.(*a2a.Task)
	if !ok {
		return fmt.Errorf("expected enrollment task result, got %T", result)
	}
	if task.Status.State != a2a.TaskStateCompleted {
		return fmt.Errorf("identity enrollment failed: %s", statusText(task))
	}

	meta := map[string]any{}
	if task.Status.Message != nil {
		meta = task.Status.Message.Metadata
	}
	privateKeyPEM := metadataString(meta, identity.MetadataPrivateKeyPEM)
	certificatePEM := metadataString(meta, identity.MetadataCertificatePEM)
	if privateKeyPEM == "" || certificatePEM == "" {
		return fmt.Errorf("identity enrollment response missing key or certificate material")
	}
	if cfg.KeyOut != "" {
		if err := writeEnrollmentFile(cfg.KeyOut, []byte(privateKeyPEM), 0o600); err != nil {
			return err
		}
	}
	if cfg.CertOut != "" {
		if err := writeEnrollmentFile(cfg.CertOut, []byte(certificatePEM), 0o644); err != nil {
			return err
		}
	}

	output := map[string]any{
		"status":               "IDENTITY_ENROLL_COMPLETED",
		"agent_id":             cfg.AgentID,
		"private_key_received": true,
		"certificate_received": true,
		"private_key_path":     cfg.KeyOut,
		"certificate_path":     cfg.CertOut,
		"certificate":          meta["certificate"],
	}
	body, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(body))
	return nil
}

// writeEnrollmentFile 保存入网 RPC 返回的本地密钥或证书材料。
func writeEnrollmentFile(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, perm)
}

// runCredentialIssue 调用授权中心 A2A RPC，并可把返回凭证保存到指定路径。
func runCredentialIssue(ctx context.Context, cfg credentialIssueConfig) error {
	if strings.TrimSpace(cfg.AgentCertPath) == "" {
		return fmt.Errorf("issue-credential requires --agent-cert")
	}
	certPEM, err := os.ReadFile(cfg.AgentCertPath)
	if err != nil {
		return err
	}
	ctx = a2aclient.AttachServiceParams(ctx, a2aclient.ServiceParams{
		identity.AgentCertificateHeader: []string{base64.StdEncoding.EncodeToString(certPEM)},
	})

	card := &a2a.AgentCard{
		Name: "TrustMesh 授权中心",
		SupportedInterfaces: []*a2a.AgentInterface{
			a2a.NewAgentInterface(cfg.BaseURL+"/agents/"+models.AgentAuthorizationCenter, a2a.TransportProtocolJSONRPC),
		},
	}
	client, err := a2aclient.NewFromCard(ctx, card)
	if err != nil {
		return err
	}
	result, err := client.SendMessage(ctx, &a2a.SendMessageRequest{
		Message: a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("申请授权凭证")),
		Metadata: map[string]any{
			authorization.MetadataAuthorizationOperation: authorization.OperationIssueCredential,
			"subject_agent_id":                           models.AgentResearch,
			"target_agent_id":                            models.AgentFinance,
			"target_tool":                                models.ToolSalaryQuery,
			"action":                                     models.ActionQuerySalary,
			"target_employee_id":                         cfg.TargetEmployeeID,
		},
	})
	if err != nil {
		return err
	}
	task, ok := result.(*a2a.Task)
	if !ok {
		return fmt.Errorf("expected authorization task result, got %T", result)
	}
	if task.Status.State != a2a.TaskStateCompleted {
		return fmt.Errorf("authorization credential issue failed: %s", statusText(task))
	}
	meta := map[string]any{}
	if task.Status.Message != nil {
		meta = task.Status.Message.Metadata
	}
	credential := metadataString(meta, authorization.MetadataAuthorizationCredential)
	if credential == "" {
		return fmt.Errorf("authorization response missing credential")
	}
	if cfg.CredentialOut != "" {
		if err := writeEnrollmentFile(cfg.CredentialOut, []byte(credential), 0o600); err != nil {
			return err
		}
	}
	output := map[string]any{
		"status":              "AUTHORIZATION_CREDENTIAL_ISSUED",
		"credential_received": true,
		"credential_path":     cfg.CredentialOut,
		"credential":          meta["credential"],
	}
	body, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(body))
	return nil
}

// statusText 提取 A2A task 当前状态消息文本。
func statusText(task *a2a.Task) string {
	if task == nil || task.Status.Message == nil {
		return ""
	}
	for _, part := range task.Status.Message.Parts {
		if text := part.Text(); text != "" {
			return text
		}
	}
	return ""
}

// metadataString 将 A2A metadata 字段转成字符串。
func metadataString(meta map[string]any, key string) string {
	if meta == nil {
		return ""
	}
	value, ok := meta[key]
	if !ok || value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}
