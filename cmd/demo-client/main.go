package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2aclient"
)

func main() {
	baseURL := flag.String("base-url", "http://127.0.0.1:8080", "TrustMesh server base URL")
	targetEmployeeID := flag.String("target-employee-id", "E1001", "target employee id")
	flag.Parse()

	card := &a2a.AgentCard{
		Name: "Agent1 研发部门智能体",
		SupportedInterfaces: []*a2a.AgentInterface{
			a2a.NewAgentInterface(*baseURL+"/agents/agent1", a2a.TransportProtocolJSONRPC),
		},
	}
	client, err := a2aclient.NewFromCard(context.Background(), card)
	if err != nil {
		log.Fatal(err)
	}

	msg := a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("查询我的工资"))
	result, err := client.SendMessage(context.Background(), &a2a.SendMessageRequest{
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
