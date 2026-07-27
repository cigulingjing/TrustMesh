package authorization

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	signingPrivateKeyFileName = "authorization.key.pem"
	signingPublicKeyFileName  = "authorization.pub.pem"
	signingMetadataFileName   = "authorization-key.json"
)

var (
	ErrAuthorizationKeyAlreadyExists = errors.New("authorization key already exists")
	ErrAuthorizationKeyNotFound      = errors.New("authorization key not initialized")
	ErrAuthorizationCredentialDenied = errors.New("authorization credential denied")
)

type CredentialStore struct {
	config CredentialStoreConfig
	now    func() time.Time
}

// NewCredentialStore 创建本地文件存储的授权签名密钥仓库。
func NewCredentialStore(config CredentialStoreConfig) *CredentialStore {
	return &CredentialStore{
		config: config.Normalized(),
		now:    timeNow,
	}
}

// Root 返回授权签名密钥仓库根目录。
func (s *CredentialStore) Root() string {
	return s.config.Normalized().Root
}

// InitSigningKey 初始化授权中心本地签名密钥对，默认拒绝覆盖已有密钥。
func (s *CredentialStore) InitSigningKey(options InitSigningKeyOptions) (SigningKeyInfo, error) {
	now := options.Now
	if now.IsZero() {
		now = s.now()
	}
	now = now.UTC()

	if !options.Force && (fileExists(s.privateKeyPath()) || fileExists(s.publicKeyPath())) {
		return SigningKeyInfo{}, ErrAuthorizationKeyAlreadyExists
	}
	if err := ensureDir(s.Root(), 0o700); err != nil {
		return SigningKeyInfo{}, err
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return SigningKeyInfo{}, err
	}
	privatePEM, err := encodeECPrivateKey(key)
	if err != nil {
		return SigningKeyInfo{}, err
	}
	publicPEM, publicDER, err := encodeECPublicKey(&key.PublicKey)
	if err != nil {
		return SigningKeyInfo{}, err
	}
	if err := writeFile(s.privateKeyPath(), privatePEM, 0o600); err != nil {
		return SigningKeyInfo{}, err
	}
	if err := writeFile(s.publicKeyPath(), publicPEM, 0o644); err != nil {
		return SigningKeyInfo{}, err
	}

	fingerprint := fingerprintSHA256(publicDER)
	info := SigningKeyInfo{
		KeyID:             "authz-" + fingerprint[:16],
		Algorithm:         CredentialAlgorithm,
		FingerprintSHA256: fingerprint,
		PublicKeyPath:     s.publicKeyPath(),
		MetadataPath:      s.metadataPath(),
		CreatedAt:         now,
	}
	if err := writeJSON(s.metadataPath(), info, 0o644); err != nil {
		return SigningKeyInfo{}, err
	}
	return info, nil
}

// PublicKeyPEM 返回授权中心验签公钥 PEM 和非敏感摘要。
func (s *CredentialStore) PublicKeyPEM() ([]byte, SigningKeyInfo, error) {
	publicPEM, err := os.ReadFile(s.publicKeyPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, SigningKeyInfo{}, ErrAuthorizationKeyNotFound
		}
		return nil, SigningKeyInfo{}, err
	}
	info, err := s.SigningKeyInfo()
	if err != nil {
		return nil, SigningKeyInfo{}, err
	}
	return publicPEM, info, nil
}

// SigningKeyInfo 返回授权中心签名公钥摘要，不包含私钥。
func (s *CredentialStore) SigningKeyInfo() (SigningKeyInfo, error) {
	var info SigningKeyInfo
	if err := readJSON(s.metadataPath(), &info); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return SigningKeyInfo{}, ErrAuthorizationKeyNotFound
		}
		return SigningKeyInfo{}, err
	}
	return info, nil
}

func (s *CredentialStore) privateKeyPath() string {
	return filepath.Join(s.Root(), signingPrivateKeyFileName)
}

func (s *CredentialStore) publicKeyPath() string {
	return filepath.Join(s.Root(), signingPublicKeyFileName)
}

func (s *CredentialStore) metadataPath() string {
	return filepath.Join(s.Root(), signingMetadataFileName)
}

func (s *CredentialStore) loadPrivateKey() (*ecdsa.PrivateKey, error) {
	keyPEM, err := os.ReadFile(s.privateKeyPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrAuthorizationKeyNotFound
		}
		return nil, err
	}
	return parseECPrivateKey(keyPEM)
}

func (s *CredentialStore) loadPublicKey() (*ecdsa.PublicKey, error) {
	keyPEM, err := os.ReadFile(s.publicKeyPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrAuthorizationKeyNotFound
		}
		return nil, err
	}
	return parseECPublicKey(keyPEM)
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

func encodeECPrivateKey(key *ecdsa.PrivateKey) ([]byte, error) {
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), nil
}

func parseECPrivateKey(keyPEM []byte) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode(keyPEM)
	if block == nil || block.Type != "EC PRIVATE KEY" {
		return nil, fmt.Errorf("missing EC private key PEM")
	}
	return x509.ParseECPrivateKey(block.Bytes)
}

func encodeECPublicKey(key *ecdsa.PublicKey) ([]byte, []byte, error) {
	der, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		return nil, nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), der, nil
}

func parseECPublicKey(keyPEM []byte) (*ecdsa.PublicKey, error) {
	block, _ := pem.Decode(keyPEM)
	if block == nil || block.Type != "PUBLIC KEY" {
		return nil, fmt.Errorf("missing public key PEM")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("public key is not ECDSA")
	}
	return key, nil
}

func fingerprintSHA256(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func timeNow() time.Time {
	return time.Now().UTC()
}
