package middleware

import (
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/shared/pkg/auth"
)

// ExtractAuth extracts the user ID from the Authorization header
// by validating the JWT token. Local dev mode is auto-detected.
// Returns (userId, rawTokenString, error).
func ExtractAuth(request events.APIGatewayV2HTTPRequest) (string, string, error) {
	authHeader := request.Headers["authorization"]
	if authHeader == "" {
		authHeader = request.Headers["Authorization"]
	}

	if authHeader == "" {
		return "", "", errors.New("missing authorization header")
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	tokenString = strings.TrimPrefix(tokenString, "bearer ")

	claims, err := auth.ValidateToken(tokenString)
	if err != nil {
		return "", "", fmt.Errorf("invalid token: %w", err)
	}

	return claims.Sub, tokenString, nil
}
