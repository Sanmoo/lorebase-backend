package middleware

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/golang-jwt/jwt/v5"
)

var (
	// jwksCache caches the JWKS keys for Cognito
	jwksCache     *JWKS
	jwksCacheMu   sync.RWMutex
	jwksCacheTime time.Time
	jwksCacheTTL  = 24 * time.Hour
)

// JWKS represents the JSON Web Key Set from Cognito
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// JWK represents a single JSON Web Key
type JWK struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// CognitoClaims represents the claims in a Cognito JWT token
type CognitoClaims struct {
	Sub      string   `json:"sub"`
	Email    string   `json:"email"`
	TokenUse string   `json:"token_use"`
	ClientID string   `json:"client_id"`
	Aud      []string `json:"aud"`
	jwt.RegisteredClaims
}

// ExtractUserId extracts the user ID from the request
// It first tries to validate the JWT token from the Authorization header
// Falls back to x-user-id header for local development
func ExtractUserId(request events.APIGatewayProxyRequest) (string, error) {
	// Check for local development header (case-insensitive)
	userId := request.Headers["x-user-id"]
	if userId == "" {
		userId = request.Headers["X-User-Id"]
	}
	if userId != "" {
		return userId, nil
	}

	// Try to extract from Authorization header
	authHeader := request.Headers["authorization"]
	if authHeader == "" {
		authHeader = request.Headers["Authorization"]
	}

	if authHeader == "" {
		return "", errors.New("missing authorization header")
	}

	// Remove "Bearer " prefix if present
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	tokenString = strings.TrimPrefix(tokenString, "bearer ")

	// Validate the JWT token
	claims, err := validateToken(tokenString)
	if err != nil {
		return "", fmt.Errorf("invalid token: %w", err)
	}

	return claims.Sub, nil
}

// validateToken validates a JWT token from Cognito
func validateToken(tokenString string) (*CognitoClaims, error) {
	userPoolID := os.Getenv("COGNITO_USER_POOL_ID")
	clientID := os.Getenv("COGNITO_CLIENT_ID")
	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}

	if userPoolID == "" {
		return nil, errors.New("COGNITO_USER_POOL_ID not configured")
	}

	// Parse the token to get the kid (key ID)
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, &CognitoClaims{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	kid, ok := token.Header["kid"].(string)
	if !ok {
		return nil, errors.New("token missing kid header")
	}

	// Fetch JWKS from Cognito
	jwks, err := fetchJWKS(region, userPoolID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch JWKS: %w", err)
	}

	// Find the key with matching kid
	var jwk *JWK
	for i := range jwks.Keys {
		if jwks.Keys[i].Kid == kid {
			jwk = &jwks.Keys[i]
			break
		}
	}

	if jwk == nil {
		return nil, errors.New("key not found in JWKS")
	}

	// Convert JWK to RSA public key
	publicKey, err := jwkToRSAPublicKey(jwk)
	if err != nil {
		return nil, fmt.Errorf("failed to convert JWK to RSA public key: %w", err)
	}

	// Parse and validate the token
	claims := &CognitoClaims{}
	parsedToken, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Verify the algorithm is RSA
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}

	if !parsedToken.Valid {
		return nil, errors.New("token is invalid")
	}

	// Verify the token_use claim
	if claims.TokenUse != "id" && claims.TokenUse != "access" {
		return nil, errors.New("invalid token_use claim")
	}

	// Verify the client_id (audience) for ID tokens
	if clientID != "" && claims.TokenUse == "id" {
		// Check aud claim
		if len(claims.Aud) > 0 {
			found := false
			for _, aud := range claims.Aud {
				if aud == clientID {
					found = true
					break
				}
			}
			if !found {
				return nil, errors.New("invalid audience")
			}
		}
	}

	// Verify expiration
	if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, errors.New("token has expired")
	}

	return claims, nil
}

// fetchJWKS fetches the JSON Web Key Set from Cognito
func fetchJWKS(region, userPoolID string) (*JWKS, error) {
	// Check cache first
	jwksCacheMu.RLock()
	if jwksCache != nil && time.Since(jwksCacheTime) < jwksCacheTTL {
		jwksCacheMu.RUnlock()
		return jwksCache, nil
	}
	jwksCacheMu.RUnlock()

	// Fetch from Cognito
	jwksURL := fmt.Sprintf("https://cognito-idp.%s.amazonaws.com/%s/.well-known/jwks.json", region, userPoolID)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(jwksURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch JWKS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var jwks JWKS
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return nil, fmt.Errorf("failed to decode JWKS: %w", err)
	}

	// Update cache
	jwksCacheMu.Lock()
	jwksCache = &jwks
	jwksCacheTime = time.Now()
	jwksCacheMu.Unlock()

	return &jwks, nil
}

// jwkToRSAPublicKey converts a JWK to an RSA public key
func jwkToRSAPublicKey(jwk *JWK) (*rsa.PublicKey, error) {
	// Decode the modulus (n) from base64url encoding
	nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, fmt.Errorf("failed to decode n: %w", err)
	}

	// Decode the exponent (e) from base64url encoding
	eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, fmt.Errorf("failed to decode e: %w", err)
	}

	// Convert n to big.Int
	n := new(big.Int).SetBytes(nBytes)

	// Convert e to int
	var e int
	if len(eBytes) < 4 {
		// Pad with leading zeros if needed
		pad := make([]byte, 4-len(eBytes))
		eBytes = append(pad, eBytes...)
	}
	e = int(binary.BigEndian.Uint32(eBytes))

	return &rsa.PublicKey{
		N: n,
		E: e,
	}, nil
}
