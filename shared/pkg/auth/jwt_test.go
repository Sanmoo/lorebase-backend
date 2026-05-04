package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func generateTestRSAKey() *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return key
}

func createTestJWK(pubKey *rsa.PublicKey) JWK {
	n := base64.RawURLEncoding.EncodeToString(pubKey.N.Bytes())
	eBytes := big.NewInt(int64(pubKey.E)).Bytes()
	e := base64.RawURLEncoding.EncodeToString(eBytes)
	return JWK{N: n, E: e, Kty: "RSA", Alg: "RS256", Use: "sig", Kid: "test-key"}
}

func TestJWKToRSAPublicKey_Success(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	pubKey := &privateKey.PublicKey

	n := base64.RawURLEncoding.EncodeToString(pubKey.N.Bytes())
	eBytes := big.NewInt(int64(pubKey.E)).Bytes()
	e := base64.RawURLEncoding.EncodeToString(eBytes)

	jwk := &JWK{N: n, E: e}
	result, err := jwkToRSAPublicKey(jwk)
	require.NoError(t, err)
	assert.Equal(t, pubKey.N, result.N)
	assert.Equal(t, pubKey.E, result.E)
}

func TestJWKToRSAPublicKey_InvalidN(t *testing.T) {
	jwk := &JWK{N: "!!!invalid-base64!!!", E: "AQAB"}
	_, err := jwkToRSAPublicKey(jwk)
	assert.ErrorContains(t, err, "failed to decode n")
}

func TestJWKToRSAPublicKey_InvalidE(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	n := base64.RawURLEncoding.EncodeToString(privateKey.PublicKey.N.Bytes())
	jwk := &JWK{N: n, E: "!!!invalid-base64!!!"}
	_, err = jwkToRSAPublicKey(jwk)
	assert.ErrorContains(t, err, "failed to decode e")
}

func TestCognitoClaims_Struct(t *testing.T) {
	claims := CognitoClaims{
		Sub:      "user-123",
		Email:    "test@example.com",
		TokenUse: "id",
		ClientID: "client-456",
	}
	assert.Equal(t, "user-123", claims.Sub)
	assert.Equal(t, "test@example.com", claims.Email)
	assert.Equal(t, "id", claims.TokenUse)
	assert.Equal(t, "client-456", claims.ClientID)
}

func TestJWKS_EmptyConstructor(t *testing.T) {
	jwks := &JWKS{}
	assert.Empty(t, jwks.Keys)
}

func TestValidateToken_MissingUserPoolID(t *testing.T) {
	os.Unsetenv("COGNITO_USER_POOL_ID")
	os.Unsetenv("COGNITO_CLIENT_ID")
	os.Unsetenv("AWS_REGION")

	_, err := ValidateToken("some-token")
	assert.ErrorContains(t, err, "COGNITO_USER_POOL_ID not configured")
}

func TestValidateToken_InvalidFormat(t *testing.T) {
	os.Setenv("COGNITO_USER_POOL_ID", "test-pool")
	defer os.Unsetenv("COGNITO_USER_POOL_ID")
	os.Unsetenv("COGNITO_CLIENT_ID")
	os.Unsetenv("AWS_REGION")

	_, err := ValidateToken("not-a-valid-jwt")
	assert.ErrorContains(t, err, "failed to parse token")
}

func TestParseAndValidate_Success(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	now := time.Now()
	claims := CognitoClaims{
		Sub:      "user-123",
		TokenUse: "id",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			Audience:  jwt.ClaimStrings{"test-client"},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	tokenString, err := token.SignedString(privateKey)
	require.NoError(t, err)

	result, err := parseAndValidate(tokenString, &privateKey.PublicKey, "test-client")
	require.NoError(t, err)
	assert.Equal(t, "user-123", result.Sub)
	assert.Equal(t, "id", result.TokenUse)
}

func TestParseAndValidate_ExpiredToken(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	claims := CognitoClaims{
		TokenUse: "id",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	tokenString, err := token.SignedString(privateKey)
	require.NoError(t, err)

	_, err = parseAndValidate(tokenString, &privateKey.PublicKey, "")
	assert.ErrorContains(t, err, "failed to validate token")
}

func TestParseAndValidate_InvalidTokenUse(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	claims := CognitoClaims{
		TokenUse: "invalid",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	tokenString, err := token.SignedString(privateKey)
	require.NoError(t, err)

	_, err = parseAndValidate(tokenString, &privateKey.PublicKey, "")
	assert.ErrorContains(t, err, "invalid token_use claim")
}

func TestParseAndValidate_MatchingClientID(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	claims := CognitoClaims{
		Sub:      "user-123",
		TokenUse: "id",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Audience:  jwt.ClaimStrings{"my-client", "other-client"},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	tokenString, err := token.SignedString(privateKey)
	require.NoError(t, err)

	result, err := parseAndValidate(tokenString, &privateKey.PublicKey, "my-client")
	require.NoError(t, err)
	assert.Equal(t, "user-123", result.Sub)
}

func TestParseAndValidate_AudienceMismatch(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	claims := CognitoClaims{
		TokenUse: "id",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Audience:  jwt.ClaimStrings{"wrong-client"},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	tokenString, err := token.SignedString(privateKey)
	require.NoError(t, err)

	_, err = parseAndValidate(tokenString, &privateKey.PublicKey, "my-client")
	assert.ErrorContains(t, err, "invalid audience")
}

func TestParseAndValidate_NonMatchingClientID(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	claims := CognitoClaims{
		TokenUse: "id",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Audience:  jwt.ClaimStrings{"some-other-client"},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	tokenString, err := token.SignedString(privateKey)
	require.NoError(t, err)

	_, err = parseAndValidate(tokenString, &privateKey.PublicKey, "my-client")
	assert.ErrorContains(t, err, "invalid audience")
}

func TestParseAndValidate_WrongKey(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	wrongKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	claims := CognitoClaims{
		TokenUse: "id",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	tokenString, err := token.SignedString(privateKey)
	require.NoError(t, err)

	_, err = parseAndValidate(tokenString, &wrongKey.PublicKey, "")
	assert.ErrorContains(t, err, "failed to validate token")
}

func TestParseAndValidate_AccessToken(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	claims := CognitoClaims{
		TokenUse: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	tokenString, err := token.SignedString(privateKey)
	require.NoError(t, err)

	result, err := parseAndValidate(tokenString, &privateKey.PublicKey, "")
	require.NoError(t, err)
	assert.Equal(t, "access", result.TokenUse)
}

func TestJWKS_CacheReset(t *testing.T) {
	jwksCacheMu.Lock()
	jwksCache = nil
	jwksCacheTime = time.Time{}
	jwksCacheMu.Unlock()

	jwksCacheMu.RLock()
	assert.Nil(t, jwksCache)
	assert.True(t, jwksCacheTime.IsZero())
	jwksCacheMu.RUnlock()
}

func TestValidateToken_WithConfiguredPool(t *testing.T) {
	t.Setenv("COGNITO_USER_POOL_ID", "us-east-1_nonexistent")
	t.Setenv("AWS_REGION", "us-east-1")

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	claims := CognitoClaims{
		Sub:      "user-1",
		TokenUse: "id",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	token.Header["kid"] = "key-1"
	tokenString, err := token.SignedString(privateKey)
	require.NoError(t, err)

	_, err = ValidateToken(tokenString)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to fetch JWKS")
}

type redirectTransport struct {
	targetURL string
}

func (rt *redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	u, _ := url.Parse(rt.targetURL)
	req.URL.Scheme = u.Scheme
	req.URL.Host = u.Host
	return http.DefaultTransport.RoundTrip(req)
}

type errorTransport struct{}

func (t *errorTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return nil, fmt.Errorf("connection refused")
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFetchJWKSWithClient_DoubleCheckHit(t *testing.T) {
	jwksCacheMu.Lock()
	jwksCache = &JWKS{Keys: []JWK{{Kid: "old"}}}
	jwksCacheTime = time.Now().Add(-48 * time.Hour)
	jwksCacheMu.Unlock()

	key := generateTestRSAKey()
	jwk := createTestJWK(&key.PublicKey)
	jwk.Kid = "double-check"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(JWKS{Keys: []JWK{jwk}})
	}))
	defer ts.Close()

	var once sync.Once
	slowTransport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		once.Do(func() {
			time.Sleep(200 * time.Millisecond)
		})
		u, _ := url.Parse(ts.URL)
		req.URL.Scheme = u.Scheme
		req.URL.Host = u.Host
		return http.DefaultTransport.RoundTrip(req)
	})

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		client := &http.Client{Transport: slowTransport}
		jwks, err := fetchJWKSWithClient("us-east-1", "test-pool", client)
		require.NoError(t, err)
		assert.NotNil(t, jwks)
	}()

	time.Sleep(50 * time.Millisecond)

	go func() {
		defer wg.Done()
		client := &http.Client{Transport: &redirectTransport{targetURL: ts.URL}}
		jwks, err := fetchJWKSWithClient("us-east-1", "test-pool", client)
		require.NoError(t, err)
		assert.NotNil(t, jwks)
	}()

	wg.Wait()
}

func TestFetchJWKSWithClient_NetworkFetch(t *testing.T) {
	key := generateTestRSAKey()
	jwk := createTestJWK(&key.PublicKey)
	jwk.Kid = "net-fetch-key"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		jwks := JWKS{Keys: []JWK{jwk}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(jwks)
	}))
	defer ts.Close()

	jwksCacheMu.Lock()
	jwksCache = nil
	jwksCacheTime = time.Time{}
	jwksCacheMu.Unlock()

	_, _ = url.Parse(ts.URL)
	client := &http.Client{
		Transport: &redirectTransport{targetURL: ts.URL},
	}

	jwks, err := fetchJWKSWithClient("us-east-1", "test-pool", client)
	require.NoError(t, err)
	assert.Len(t, jwks.Keys, 1)
	assert.Equal(t, "net-fetch-key", jwks.Keys[0].Kid)
	assert.NotNil(t, jwksCache)
}

func TestParseAndValidate_NonRSA(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &CognitoClaims{Sub: "user-1", TokenUse: "id"})
	token.Header["kid"] = "key-1"
	tokenString, err := token.SignedString([]byte("secret"))
	require.NoError(t, err)

	key := generateTestRSAKey()
	_, err = parseAndValidate(tokenString, &key.PublicKey, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected signing method")
}

func TestParseAndValidate_AccessTokenSkipsAudienceCheck(t *testing.T) {
	key := generateTestRSAKey()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &CognitoClaims{
		Sub:      "user-1",
		TokenUse: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		},
	})
	token.Header["kid"] = "key-1"
	tokenString, err := token.SignedString(key)
	require.NoError(t, err)

	claims, err := parseAndValidate(tokenString, &key.PublicKey, "")
	require.NoError(t, err)
	assert.Equal(t, "access", claims.TokenUse)
}

func TestValidateToken_RegionDefault(t *testing.T) {
	t.Setenv("COGNITO_USER_POOL_ID", "us-east-1_testpool")
	os.Unsetenv("AWS_REGION")

	key := generateTestRSAKey()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &CognitoClaims{Sub: "user-1", TokenUse: "id"})
	token.Header["kid"] = "key-1"
	tokenString, _ := token.SignedString(key)

	_, err := ValidateToken(tokenString)
	assert.Error(t, err)
}

func TestFetchJWKS_CacheHit(t *testing.T) {
	jwksCacheMu.Lock()
	jwksCache = &JWKS{Keys: []JWK{{Kid: "cached-kid"}}}
	jwksCacheTime = time.Now()
	jwksCacheMu.Unlock()

	jwks, err := fetchJWKS("us-east-1", "any-pool")
	require.NoError(t, err)
	assert.Len(t, jwks.Keys, 1)
	assert.Equal(t, "cached-kid", jwks.Keys[0].Kid)
}

func TestFetchJWKSWithClient_Non200(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	jwksCacheMu.Lock()
	jwksCache = nil
	jwksCacheTime = time.Time{}
	jwksCacheMu.Unlock()

	client := &http.Client{
		Transport: &redirectTransport{targetURL: ts.URL},
	}

	_, err := fetchJWKSWithClient("us-east-1", "test-pool", client)
	assert.ErrorContains(t, err, "unexpected status code")
}

func TestValidateToken_MissingKidHeader(t *testing.T) {
	key := generateTestRSAKey()
	jwk := createTestJWK(&key.PublicKey)
	jwk.Kid = "key-foo"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(JWKS{Keys: []JWK{jwk}})
	}))
	defer ts.Close()

	jwksCacheMu.Lock()
	jwksCache = nil
	jwksCacheTime = time.Time{}
	jwksCacheMu.Unlock()

	client := &http.Client{Transport: &redirectTransport{targetURL: ts.URL}}
	_, err := fetchJWKSWithClient("us-east-1", "test-pool", client)
	require.NoError(t, err)

	t.Setenv("COGNITO_USER_POOL_ID", "test-pool")
	t.Setenv("AWS_REGION", "us-east-1")

	claims := CognitoClaims{Sub: "user-1", TokenUse: "id"}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	tokenString, err := token.SignedString(key)
	require.NoError(t, err)

	_, err = ValidateToken(tokenString)
	assert.ErrorContains(t, err, "token missing kid header")
}

func TestValidateToken_Success(t *testing.T) {
	key := generateTestRSAKey()
	jwk := createTestJWK(&key.PublicKey)
	jwk.Kid = "test-key"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(JWKS{Keys: []JWK{jwk}})
	}))
	defer ts.Close()

	jwksCacheMu.Lock()
	jwksCache = nil
	jwksCacheTime = time.Time{}
	jwksCacheMu.Unlock()

	client := &http.Client{Transport: &redirectTransport{targetURL: ts.URL}}
	_, err := fetchJWKSWithClient("us-east-1", "test-pool", client)
	require.NoError(t, err)

	t.Setenv("COGNITO_USER_POOL_ID", "test-pool")
	t.Setenv("AWS_REGION", "us-east-1")

	claims := CognitoClaims{
		Sub:      "user-1",
		TokenUse: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	token.Header["kid"] = "test-key"
	tokenString, err := token.SignedString(key)
	require.NoError(t, err)

	result, err := ValidateToken(tokenString)
	require.NoError(t, err)
	assert.Equal(t, "user-1", result.Sub)
	assert.Equal(t, "access", result.TokenUse)
}

func TestFetchJWKSWithClient_HTTPError(t *testing.T) {
	jwksCacheMu.Lock()
	jwksCache = nil
	jwksCacheTime = time.Time{}
	jwksCacheMu.Unlock()

	client := &http.Client{Transport: &errorTransport{}}
	_, err := fetchJWKSWithClient("us-east-1", "test-pool", client)
	assert.ErrorContains(t, err, "failed to fetch JWKS")
}

func TestFetchJWKSWithClient_JSONDecodeError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json}`))
	}))
	defer ts.Close()

	jwksCacheMu.Lock()
	jwksCache = nil
	jwksCacheTime = time.Time{}
	jwksCacheMu.Unlock()

	client := &http.Client{Transport: &redirectTransport{targetURL: ts.URL}}
	_, err := fetchJWKSWithClient("us-east-1", "test-pool", client)
	assert.ErrorContains(t, err, "failed to decode JWKS")
}

func TestValidateToken_JWKToPublicKeyError(t *testing.T) {
	key := generateTestRSAKey()
	jwk := createTestJWK(&key.PublicKey)
	jwk.Kid = "test-key"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(JWKS{Keys: []JWK{jwk}})
	}))
	defer ts.Close()

	jwksCacheMu.Lock()
	jwksCache = nil
	jwksCacheTime = time.Time{}
	jwksCacheMu.Unlock()

	client := &http.Client{Transport: &redirectTransport{targetURL: ts.URL}}
	_, err := fetchJWKSWithClient("us-east-1", "test-pool", client)
	require.NoError(t, err)

	jwksCacheMu.Lock()
	jwksCache.Keys[0].N = "!!!invalid-n!!!"
	jwksCacheMu.Unlock()

	t.Setenv("COGNITO_USER_POOL_ID", "test-pool")
	t.Setenv("AWS_REGION", "us-east-1")

	claims := CognitoClaims{
		Sub:      "user-1",
		TokenUse: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
	token.Header["kid"] = "test-key"
	tokenString, err := token.SignedString(key)
	require.NoError(t, err)

	_, err = ValidateToken(tokenString)
	assert.ErrorContains(t, err, "failed to convert JWK to RSA public key")
}

func TestValidateToken_KeyNotFoundInJWKS(t *testing.T) {
	key := generateTestRSAKey()
	jwk := createTestJWK(&key.PublicKey)
	jwk.Kid = "key-foo"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		jwks := JWKS{Keys: []JWK{jwk}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(jwks)
	}))
	defer ts.Close()

	jwksCacheMu.Lock()
	jwksCache = nil
	jwksCacheTime = time.Time{}
	jwksCacheMu.Unlock()

	client := &http.Client{
		Transport: &redirectTransport{targetURL: ts.URL},
	}

	_, err := fetchJWKSWithClient("us-east-1", "test-pool", client)
	require.NoError(t, err)

	t.Setenv("COGNITO_USER_POOL_ID", "test-pool")
	t.Setenv("AWS_REGION", "us-east-1")

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, &CognitoClaims{Sub: "user-1", TokenUse: "id"})
	token.Header["kid"] = "key-other"
	tokenString, err := token.SignedString(key)
	require.NoError(t, err)

	_, err = ValidateToken(tokenString)
	assert.ErrorContains(t, err, "key not found")
}
