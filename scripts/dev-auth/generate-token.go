package main

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	userID := "test-user-123"
	if len(os.Args) > 1 {
		userID = os.Args[1]
	}

	privateKeyPath := "local-dev.pem"
	if len(os.Args) > 2 {
		privateKeyPath = os.Args[2]
	}

	keyData, err := os.ReadFile(privateKeyPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read private key: %v\n", err)
		os.Exit(1)
	}

	block, _ := pem.Decode(keyData)
	if block == nil {
		fmt.Fprintf(os.Stderr, "Failed to decode PEM block\n")
		os.Exit(1)
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS8
		key, err2 := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err2 != nil {
			fmt.Fprintf(os.Stderr, "Failed to parse private key: %v\n", err)
			os.Exit(1)
		}
		var ok bool
		privateKey, ok = key.(*rsa.PrivateKey)
		if !ok {
			fmt.Fprintf(os.Stderr, "Not an RSA private key\n")
			os.Exit(1)
		}
	}

	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub":       userID,
		"email":     fmt.Sprintf("%s@example.com", userID),
		"token_use": "id",
		"aud":       []string{"local-dev-client"},
		"iss":       "local-dev-issuer",
		"iat":       now.Unix(),
		"exp":       now.Add(24 * time.Hour).Unix(),
	})
	token.Header["kid"] = "local-dev-key-1"

	tokenString, err := token.SignedString(privateKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to sign token: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(tokenString)
}
