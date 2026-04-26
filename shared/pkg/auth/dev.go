package auth

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

func loadLocalPublicKey() (*rsa.PublicKey, error) {
	path := os.Getenv("LOCAL_JWT_PUBLIC_KEY_PATH")
	if path == "" {
		// Default relative to repo root when running via SAM
		path = "../../scripts/dev-auth/local-dev.pub"
		if _, err := os.Stat(path); os.IsNotExist(err) {
			path = "../scripts/dev-auth/local-dev.pub"
		}
		if _, err := os.Stat(path); os.IsNotExist(err) {
			path = "scripts/dev-auth/local-dev.pub"
		}
		if _, err := os.Stat(path); os.IsNotExist(err) {
			path = "local-dev.pub"
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read local JWT public key from %s: %w", path, err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block from %s", path)
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA public key")
	}

	return rsaPub, nil
}
