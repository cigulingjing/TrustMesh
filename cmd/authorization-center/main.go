package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"trustmesh/src/trustmesh/authorization"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "init-keys":
		err = runInitKeys(os.Args[2:])
	case "public-key":
		err = runPublicKey(os.Args[2:])
	default:
		usage()
		err = fmt.Errorf("unknown command: %s", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// runInitKeys 初始化授权中心本地签名密钥对，并只输出非敏感摘要。
func runInitKeys(args []string) error {
	fs := flag.NewFlagSet("init-keys", flag.ExitOnError)
	store := fs.String("store", authorization.DefaultCredentialStorePath, "authorization signing key store path")
	force := fs.Bool("force", false, "overwrite existing authorization signing keys")
	if err := fs.Parse(args); err != nil {
		return err
	}

	center := authorization.NewDemoAuthorizationCenterWithCredentialStore(
		authorization.CredentialStoreConfig{Root: *store},
	)
	info, err := center.InitSigningKey(authorization.InitSigningKeyOptions{Force: *force})
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, map[string]any{
		"status": "AUTHORIZATION_KEYS_INITIALIZED",
		"key":    info,
	})
}

// runPublicKey 输出授权中心公钥 PEM，或写入指定路径并输出非敏感摘要。
func runPublicKey(args []string) error {
	fs := flag.NewFlagSet("public-key", flag.ExitOnError)
	store := fs.String("store", authorization.DefaultCredentialStorePath, "authorization signing key store path")
	out := fs.String("out", "", "optional destination path for public key PEM")
	if err := fs.Parse(args); err != nil {
		return err
	}

	center := authorization.NewDemoAuthorizationCenterWithCredentialStore(
		authorization.CredentialStoreConfig{Root: *store},
	)
	publicKeyPEM, info, err := center.PublicSigningKeyPEM()
	if err != nil {
		return err
	}
	if *out == "" {
		_, err = os.Stdout.Write(publicKeyPEM)
		return err
	}
	if err := writeFile(*out, publicKeyPEM, 0o644); err != nil {
		return err
	}
	return writeJSON(os.Stdout, map[string]any{
		"status":          "AUTHORIZATION_PUBLIC_KEY_EXPORTED",
		"public_key_path": *out,
		"key":             info,
	})
}

// writeJSON 输出不含私钥材料的结构化结果。
func writeJSON(file *os.File, value any) error {
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

// writeFile 保存公钥材料并确保父目录存在。
func writeFile(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, perm)
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: authorization-center <command> [flags]

commands:
  init-keys   initialize local authorization signing keys
  public-key  print or export authorization public key PEM`)
}
