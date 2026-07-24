package identity

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const (
	caDirName             = "ca"
	agentsDirName         = "agents"
	caKeyFileName         = "ca.key.pem"
	caCertificateFileName = "ca.cert.pem"
	caMetadataFileName    = "ca.json"
	agentKeyFileName      = "agent.key.pem"
	agentCertFileName     = "agent.cert.pem"
	agentIdentityFileName = "identity.json"
	issuedCertsFileName   = "issued-certs.json"
)

var (
	ErrCAAlreadyExists          = errors.New("ca already exists")
	ErrCANotInitialized         = errors.New("ca not initialized")
	ErrAgentAlreadyExists       = errors.New("agent already exists")
	ErrAgentNotFound            = errors.New("agent not found")
	ErrAgentInactive            = errors.New("agent is not active")
	ErrAgentCertificateExists   = errors.New("agent certificate already exists")
	ErrInvalidAgentID           = errors.New("invalid agent id")
	ErrCertificateRecordMissing = errors.New("certificate issuance record missing")
)

// Center 提供本地身份中心的 CA、Agent 注册、证书签发和验证能力。
type Center struct {
	config StoreConfig
	now    func() time.Time
}

// NewCenter 创建本地文件存储的身份中心实例。
func NewCenter(config StoreConfig) *Center {
	return &Center{
		config: config.Normalized(),
		now:    timeNow,
	}
}

// Root 返回身份中心使用的本地存储根目录。
func (c *Center) Root() string {
	return c.config.Normalized().Root
}

func (c *Center) caDir() string {
	return filepath.Join(c.Root(), caDirName)
}

func (c *Center) caKeyPath() string {
	return filepath.Join(c.caDir(), caKeyFileName)
}

func (c *Center) caCertPath() string {
	return filepath.Join(c.caDir(), caCertificateFileName)
}

func (c *Center) caMetadataPath() string {
	return filepath.Join(c.caDir(), caMetadataFileName)
}

func (c *Center) agentDir(agentID string) string {
	return filepath.Join(c.Root(), agentsDirName, agentID)
}

func (c *Center) agentKeyPath(agentID string) string {
	return filepath.Join(c.agentDir(agentID), agentKeyFileName)
}

func (c *Center) agentCertPath(agentID string) string {
	return filepath.Join(c.agentDir(agentID), agentCertFileName)
}

func (c *Center) agentIdentityPath(agentID string) string {
	return filepath.Join(c.agentDir(agentID), agentIdentityFileName)
}

func (c *Center) issuedCertsPath() string {
	return filepath.Join(c.Root(), issuedCertsFileName)
}

func ensureDir(path string, perm os.FileMode) error {
	return os.MkdirAll(path, perm)
}

func writeFile(path string, data []byte, perm os.FileMode) error {
	if err := ensureDir(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, perm)
}

func writeJSON(path string, value any, perm os.FileMode) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeFile(path, data, perm)
}

func readJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func validateAgentID(agentID string) error {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" || agentID == "." || agentID == ".." {
		return ErrInvalidAgentID
	}
	for _, r := range agentID {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			continue
		}
		return fmt.Errorf("%w: %q", ErrInvalidAgentID, agentID)
	}
	return nil
}

func defaultStatus(status string) string {
	if strings.TrimSpace(status) == "" {
		return AgentStatusActive
	}
	return status
}

func timeNow() time.Time {
	return time.Now().UTC()
}
