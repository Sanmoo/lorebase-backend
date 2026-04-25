package auth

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
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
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
	Sub      string `json:"sub"`
	Email    string `json:"email"`
	TokenUse string `json:"token_use"`
	ClientID string `json:"client_id"`
	jwt.RegisteredClaims
}

// IsLocalDev returns true when running in local dev mode
func IsLocalDev() bool {
	poolID := os.Getenv("COGNITO_USER_POOL_ID")
	return poolID == "" || poolID == "local-dev-pool"
}

// ValidateToken validates a JWT token from Cognito or local dev key
func ValidateToken(tokenString string) (*CognitoClaims, error) {
	userPoolID := os.Getenv("COGNITO_USER_POOL_ID")
	clientID := os.Getenv("COGNITO_CLIENT_ID")
	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}

	if IsLocalDev() {
		return validateWithLocalKey(tokenString)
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

	publicKey, err := jwkToRSAPublicKey(jwk)
	if err != nil {
		return nil, fmt.Errorf("failed to convert JWK to RSA public key: %w", err)
	}

	return parseAndValidate(tokenString, publicKey, clientID)
}

func validateWithLocalKey(tokenString string) (*CognitoClaims, error) {
	publicKey, err := loadLocalPublicKey()
	if err != nil {
		return nil, fmt.Errorf("local dev key not available: %w", err)
	}
	return parseAndValidate(tokenString, publicKey, "")
}

func parseAndValidate(tokenString string, publicKey *rsa.PublicKey, clientID string) (*CognitoClaims, error) {
	claims := &CognitoClaims{}
	parsedToken, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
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

	if claims.TokenUse != "id" && claims.TokenUse != "access" {
		return nil, errors.New("invalid token_use claim")
	}

	if clientID != "" && claims.TokenUse == "id" {
		if len(claims.RegisteredClaims.Audience) > 0 {
			found := false
			for _, aud := range claims.RegisteredClaims.Audience {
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

	return claims, nil
}

func fetchJWKS(region, userPoolID string) (*JWKS, error) {
	jwksCacheMu.RLock()
	if jwksCache != nil && time.Since(jwksCacheTime) < jwksCacheTTL {
		jwksCacheMu.RUnlock()
		return jwksCache, nil
	}
	jwksCacheMu.RUnlock()

	jwksCacheMu.Lock()
	defer jwksCacheMu.Unlock()

	// Double-check after acquiring write lock
	if jwksCache != nil && time.Since(jwksCacheTime) < jwksCacheTTL {
		return jwksCache, nil
	}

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

	jwksCache = &jwks
	jwksCacheTime = time.Now()

	return &jwks, nil
}

func jwkToRSAPublicKey(jwk *JWK) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, fmt.Errorf("failed to decode n: %w", err)
	}

	eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, fmt.Errorf("failed to decode e: %w", err)
	}

	n := new(big.Int).SetBytes(nBytes)

	var e int
	if len(eBytes) < 4 {
		pad := make([]byte, 4-len(eBytes))
		eBytes = append(pad, eBytes...)
	}
	e = int(binary.BigEndian.Uint32(eBytes))

	return &rsa.PublicKey{
		N: n,
		E: e,
	}, nil
}
