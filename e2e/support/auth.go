package support

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	cip "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
)

type AuthManager struct {
	cfg     *Config
	client  *cip.Client
	token   string
	userID  string
	mu      sync.RWMutex
}

func NewAuthManager(cfg *Config) *AuthManager {
	return &AuthManager{cfg: cfg}
}

func (a *AuthManager) Authenticate() error {
	if a.client == nil {
		awsCfg, err := config.LoadDefaultConfig(context.Background(),
			config.WithRegion(a.cfg.AWSRegion),
		)
		if err != nil {
			return fmt.Errorf("failed to load AWS config: %w", err)
		}
		a.client = cip.NewFromConfig(awsCfg)
	}

	input := &cip.InitiateAuthInput{
		AuthFlow: "USER_PASSWORD_AUTH",
		ClientId: aws.String(a.cfg.CognitoClientID),
		AuthParameters: map[string]string{
			"USERNAME": a.cfg.CognitoUsername,
			"PASSWORD": a.cfg.CognitoPassword,
		},
	}

	output, err := a.client.InitiateAuth(context.Background(), input)
	if err != nil {
		return fmt.Errorf("cognito InitiateAuth failed: %w", err)
	}

	if output.AuthenticationResult == nil || output.AuthenticationResult.AccessToken == nil {
		return fmt.Errorf("cognito response missing AccessToken")
	}

	token := *output.AuthenticationResult.AccessToken
	userID, err := extractSubFromJWT(token)
	if err != nil {
		return fmt.Errorf("failed to extract sub from token: %w", err)
	}

	a.mu.Lock()
	a.token = token
	a.userID = userID
	a.mu.Unlock()

	return nil
}

func extractSubFromJWT(tokenString string) (string, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid JWT format")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("failed to decode JWT payload: %w", err)
	}

	var claims struct {
		Sub string `json:"sub"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", fmt.Errorf("failed to parse JWT claims: %w", err)
	}
	if claims.Sub == "" {
		return "", fmt.Errorf("JWT missing sub claim")
	}
	return claims.Sub, nil
}

func (a *AuthManager) Token() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.token
}

func (a *AuthManager) UserID() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.userID
}

func (a *AuthManager) RefreshIfNeeded() error {
	a.mu.RLock()
	hasToken := a.token != ""
	a.mu.RUnlock()

	if !hasToken {
		return a.Authenticate()
	}

	return a.Authenticate()
}
