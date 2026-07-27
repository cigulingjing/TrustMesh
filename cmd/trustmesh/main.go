package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	gatewayconfig "trustmesh/src/trustmesh/config"
	"trustmesh/src/trustmesh/gateway"
)

func main() {
	host := flag.String("host", "127.0.0.1", "server host")
	port := flag.Int("port", gatewayconfig.DefaultGatewayHTTPPort, "server port")
	agent1URL := flag.String("agent1-url", gatewayconfig.DefaultAgent1URL, "Python Agent1 A2A JSON-RPC endpoint")
	agent2URL := flag.String("agent2-url", gatewayconfig.DefaultAgent2URL, "Python Agent2 A2A JSON-RPC endpoint")
	pkiStore := flag.String("pki-store", gatewayconfig.DefaultPKIStorePath, "local PKI store path")
	authorizationStore := flag.String("authorization-store", gatewayconfig.DefaultAuthorizationStorePath, "local authorization signing key store path")
	authorizationPublicKey := flag.String("authorization-public-key", "", "authorization center public key path for target Agents")
	requireAgentCert := flag.Bool("require-agent-cert", false, "require Agent certificate authentication before authorization")
	requireAuthorizationCredential := flag.Bool("require-authorization-credential", false, "require signed authorization credential at target Agent")
	flag.Parse()

	addr := fmt.Sprintf("%s:%d", *host, *port)
	baseURL := "http://" + addr
	config := gatewayconfig.DefaultGatewayConfig(baseURL)
	config.Agent1URL = *agent1URL
	config.Agent2URL = *agent2URL
	config.PKIStorePath = *pkiStore
	config.AuthorizationStorePath = *authorizationStore
	config.AuthorizationPublicKeyPath = *authorizationPublicKey
	config.RequireCertificateAuth = *requireAgentCert
	config.RequireAuthorizationCredential = *requireAuthorizationCredential
	service := gateway.NewServiceWithConfig(config)

	server := &http.Server{
		Addr:              addr,
		Handler:           service.Router(),
		ReadHeaderTimeout: 3 * time.Second,
	}

	log.Printf("TrustMesh A2A demo server listening on %s", baseURL)
	log.Println("Registry: /registry/agents")
	log.Println("Agent1 card: /agents/agent1/.well-known/agent-card.json")
	log.Println("Agent2 card: /agents/agent2/.well-known/agent-card.json")
	log.Println("Identity center card: /agents/identity-center/.well-known/agent-card.json")
	log.Println("Authorization center card: /agents/authorization-center/.well-known/agent-card.json")
	log.Println("JSON-RPC endpoint: /agents/{agent_id}")
	log.Printf("Remote Agent1: %s", config.Agent1URL)
	log.Printf("Remote Agent2: %s", config.Agent2URL)
	log.Printf("Agent certificate authentication required: %t", config.RequireCertificateAuth)
	log.Printf("Authorization credential required at target Agent: %t", config.RequireAuthorizationCredential)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
