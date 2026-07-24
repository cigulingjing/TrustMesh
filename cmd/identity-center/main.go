package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	"trustmesh/src/trustmesh/identity"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "init-ca":
		err = runInitCA(os.Args[2:])
	case "issue-agent":
		err = runIssueAgent(os.Args[2:])
	case "verify-agent":
		err = runVerifyAgent(os.Args[2:])
	case "show-agent":
		err = runShowAgent(os.Args[2:])
	case "revoke-agent":
		err = runRevokeAgent(os.Args[2:])
	default:
		usage()
		err = fmt.Errorf("unknown command: %s", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// runInitCA 初始化本地演示 CA。
func runInitCA(args []string) error {
	fs := flag.NewFlagSet("init-ca", flag.ExitOnError)
	store := fs.String("store", identity.DefaultStorePath, "PKI store path")
	force := fs.Bool("force", false, "overwrite existing CA material")
	if err := fs.Parse(args); err != nil {
		return err
	}

	center := identity.NewCenter(identity.StoreConfig{Root: *store})
	info, err := center.InitCA(identity.InitCAOptions{Force: *force})
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, info)
}

// runIssueAgent 注册 Agent 身份并签发本地密钥对和证书。
func runIssueAgent(args []string) error {
	fs := flag.NewFlagSet("issue-agent", flag.ExitOnError)
	store := fs.String("store", identity.DefaultStorePath, "PKI store path")
	agentID := fs.String("agent-id", "", "AgentID")
	agentName := fs.String("agent-name", "", "Agent display name")
	department := fs.String("department", "", "Agent department")
	employeeID := fs.String("employee-id", "", "bound employee id")
	status := fs.String("status", identity.AgentStatusActive, "Agent status")
	update := fs.Bool("update", false, "update an existing Agent identity")
	force := fs.Bool("force", false, "overwrite existing Agent key and certificate")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *agentID == "" || *agentName == "" || *department == "" {
		return errors.New("issue-agent requires --agent-id, --agent-name, and --department")
	}

	center := identity.NewCenter(identity.StoreConfig{Root: *store})
	record, err := center.RegisterAgent(identity.AgentRecord{
		AgentID:    *agentID,
		AgentName:  *agentName,
		Department: *department,
		EmployeeID: *employeeID,
		Status:     *status,
	}, identity.RegisterAgentOptions{Update: *update})
	if err != nil {
		return err
	}
	summary, err := center.IssueAgent(record.AgentID, identity.IssueOptions{Force: *force})
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, map[string]any{
		"agent":       record,
		"certificate": summary,
	})
}

// runVerifyAgent 校验指定 Agent 证书文件。
func runVerifyAgent(args []string) error {
	fs := flag.NewFlagSet("verify-agent", flag.ExitOnError)
	store := fs.String("store", identity.DefaultStorePath, "PKI store path")
	agentID := fs.String("agent-id", "", "expected AgentID")
	certPath := fs.String("cert", "", "certificate PEM path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *agentID == "" {
		return errors.New("verify-agent requires --agent-id")
	}

	center := identity.NewCenter(identity.StoreConfig{Root: *store})
	result := center.VerifyAgentCertificateFile(*agentID, *certPath)
	if err := writeJSON(os.Stdout, result); err != nil {
		return err
	}
	if !result.Valid {
		return fmt.Errorf("certificate verification failed: %s", result.Reason)
	}
	return nil
}

// runShowAgent 输出 Agent 身份和当前证书摘要。
func runShowAgent(args []string) error {
	fs := flag.NewFlagSet("show-agent", flag.ExitOnError)
	store := fs.String("store", identity.DefaultStorePath, "PKI store path")
	agentID := fs.String("agent-id", "", "AgentID")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *agentID == "" {
		return errors.New("show-agent requires --agent-id")
	}

	center := identity.NewCenter(identity.StoreConfig{Root: *store})
	record, err := center.Agent(*agentID)
	if err != nil {
		return err
	}
	summary, err := center.ShowAgentCertificate(*agentID)
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, map[string]any{
		"agent":       record,
		"certificate": summary,
	})
}

// runRevokeAgent 将 Agent 当前证书标记为 revoked。
func runRevokeAgent(args []string) error {
	fs := flag.NewFlagSet("revoke-agent", flag.ExitOnError)
	store := fs.String("store", identity.DefaultStorePath, "PKI store path")
	agentID := fs.String("agent-id", "", "AgentID")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *agentID == "" {
		return errors.New("revoke-agent requires --agent-id")
	}

	center := identity.NewCenter(identity.StoreConfig{Root: *store})
	summary, err := center.RevokeAgentCertificate(*agentID)
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, summary)
}

// writeJSON 输出不含私钥材料的结构化结果。
func writeJSON(file *os.File, value any) error {
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: identity-center <command> [flags]

commands:
  init-ca       initialize local demo CA
  issue-agent   register an Agent and issue its key pair/certificate
  verify-agent  verify an Agent certificate
  show-agent    show Agent identity and certificate summary
  revoke-agent  mark the current Agent certificate as revoked`)
}
