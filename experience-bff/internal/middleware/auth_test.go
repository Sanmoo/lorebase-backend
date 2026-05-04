package middleware

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/golang-jwt/jwt/v5"
	"github.com/lorebase/lorebase-backend/shared/pkg/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestExtractAuth_MissingHeader(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{Headers: map[string]string{}}
	_, _, err := ExtractAuth(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "missing authorization header")
}

func TestExtractAuth_BearerPrefix(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{"Authorization": "Bearer some-token"},
	}
	userID, tokenString, err := ExtractAuth(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid token")
	assert.Empty(t, tokenString)
	assert.Empty(t, userID)
}

func TestExtractAuth_LowercaseHeader(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{"authorization": "Bearer token123"},
	}
	_, tokenString, err := ExtractAuth(request)
	assert.Error(t, err)
	assert.Empty(t, tokenString)
}

func TestExtractAuth_LowercaseBearer(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{"Authorization": "bearer my-token"},
	}
	_, tokenString, err := ExtractAuth(request)
	assert.Error(t, err)
	assert.Empty(t, tokenString)
}

func TestExtractAuth_EmptyToken(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{"Authorization": "Bearer "},
	}
	_, tokenString, err := ExtractAuth(request)
	assert.Error(t, err)
	assert.Empty(t, tokenString)
}

func TestExtractAuth_Success(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	n := base64.RawURLEncoding.EncodeToString(privateKey.PublicKey.N.Bytes())
	eBytes := big.NewInt(int64(privateKey.PublicKey.E)).Bytes()
	e := base64.RawURLEncoding.EncodeToString(eBytes)
	jwk := auth.JWK{N: n, E: e, Kty: "RSA", Alg: "RS256", Use: "sig", Kid: "test-key"}
	jwks := auth.JWKS{Keys: []auth.JWK{jwk}}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(jwks)
	}))
	defer ts.Close()

	origTransport := http.DefaultTransport
	http.DefaultTransport = roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if strings.Contains(req.URL.Host, "cognito-idp") {
			u, _ := url.Parse(ts.URL)
			req.URL.Scheme = u.Scheme
			req.URL.Host = u.Host
		}
		return origTransport.RoundTrip(req)
	})
	defer func() { http.DefaultTransport = origTransport }()

	t.Setenv("COGNITO_USER_POOL_ID", "test-pool")
	t.Setenv("AWS_REGION", "us-east-1")

	now := time.Now()
	claims := auth.CognitoClaims{
		Sub:      "user-1",
		TokenUse: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	token.Header["kid"] = "test-key"
	tokenString, err := token.SignedString(privateKey)
	require.NoError(t, err)

	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{"Authorization": "Bearer " + tokenString},
	}
	userID, tok, err := ExtractAuth(request)
	require.NoError(t, err)
	assert.Equal(t, "user-1", userID)
	assert.Equal(t, tokenString, tok)
}
