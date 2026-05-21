package aws

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	domainerrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSha256Hex_NilData(t *testing.T) {
	result := sha256Hex(nil)
	assert.Equal(t, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", result)
}

func TestSha256Hex_WithData(t *testing.T) {
	result := sha256Hex([]byte("hello"))
	assert.Len(t, result, 64)
}

func TestLambdaClient_Invoke_NoSigV4_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/test-path", r.URL.Path)
		assert.Equal(t, "bar", r.URL.Query().Get("foo"))
		assert.Equal(t, "Bearer token123", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer ts.Close()

	client := NewLambdaClientWithHTTP(ts.Client(), false)

	reqBody, _ := json.Marshal(map[string]string{"key": "val"})
	body, err := client.Invoke(t.Context(), ts.URL, "GET", "/test-path",
		map[string]string{"foo": "bar"}, reqBody,
		map[string]string{"Authorization": "Bearer token123"})
	require.NoError(t, err)
	var result map[string]string
	require.NoError(t, json.Unmarshal(body, &result))
	assert.Equal(t, "ok", result["status"])
}

func TestLambdaClient_Invoke_WithBody(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"created": "yes"})
	}))
	defer ts.Close()

	client := NewLambdaClientWithHTTP(ts.Client(), false)
	reqBody, _ := json.Marshal(map[string]string{"key": "test"})

	body, err := client.Invoke(t.Context(), ts.URL, "POST", "/create", nil, reqBody, nil)
	require.NoError(t, err)
	assert.Contains(t, string(body), "created")
}

func TestLambdaClient_Invoke_ErrorResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	client := NewLambdaClientWithHTTP(ts.Client(), false)
	_, err := client.Invoke(t.Context(), ts.URL, "GET", "/missing", nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestLambdaClient_Invoke_TimeoutReturnsGatewayTimeoutDomainError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(25 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	client := NewLambdaClientWithHTTP(&http.Client{Timeout: 5 * time.Millisecond}, false)
	_, err := client.Invoke(t.Context(), ts.URL, "GET", "/slow", nil, nil, nil)
	requireGatewayTimeoutDomainError(t, err)
}

func TestLambdaClient_Invoke_ReadTimeoutReturnsGatewayTimeoutDomainError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":`))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		time.Sleep(25 * time.Millisecond)
		_, _ = w.Write([]byte(`"ok"}`))
	}))
	defer ts.Close()

	client := NewLambdaClientWithHTTP(&http.Client{Timeout: 5 * time.Millisecond}, false)
	_, err := client.Invoke(t.Context(), ts.URL, "GET", "/slow-body", nil, nil, nil)
	requireGatewayTimeoutDomainError(t, err)
}

func requireGatewayTimeoutDomainError(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)

	var domainErr *domainerrors.DomainError
	require.ErrorAs(t, err, &domainErr)
	assert.Equal(t, "GATEWAY_TIMEOUT", domainErr.Code)
	assert.Equal(t, http.StatusGatewayTimeout, domainErr.StatusCode)
	assert.Equal(t, "upstream request timed out", domainErr.Message)
}

func TestLambdaClient_Invoke_InvalidURL(t *testing.T) {
	client := NewLambdaClientWithHTTP(&http.Client{}, false)
	_, err := client.Invoke(t.Context(), "://invalid-url", "GET", "/", nil, nil, nil)
	require.Error(t, err)
}

func TestNewLambdaClient(t *testing.T) {
	t.Setenv("AWS_EXECUTION_ENV", "")
	client, err := NewLambdaClient(aws.Config{Region: "us-east-1", Credentials: aws.AnonymousCredentials{}})
	require.NoError(t, err)
	assert.False(t, client.useSigV4)
}

func TestNewLambdaClient_LambdaMode(t *testing.T) {
	t.Setenv("AWS_EXECUTION_ENV", "AWS_Lambda_java8")
	client, err := NewLambdaClient(aws.Config{Region: "us-east-1", Credentials: aws.AnonymousCredentials{}})
	require.NoError(t, err)
	assert.True(t, client.useSigV4)
}

func TestNewLambdaClient_LambdaFunctionNameFallback(t *testing.T) {
	t.Setenv("AWS_EXECUTION_ENV", "")
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "experience-bff-api")
	client, err := NewLambdaClient(aws.Config{Region: "us-east-1", Credentials: aws.AnonymousCredentials{}})
	require.NoError(t, err)
	assert.True(t, client.useSigV4)
}

func TestNewLambdaClient_SamLocalMode(t *testing.T) {
	t.Setenv("AWS_EXECUTION_ENV", "")
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "ExperienceBffApi")
	t.Setenv("AWS_SAM_LOCAL", "true")
	client, err := NewLambdaClient(aws.Config{Region: "us-east-1", Credentials: aws.AnonymousCredentials{}})
	require.NoError(t, err)
	assert.False(t, client.useSigV4)
}

func TestNewLambdaClientWithHTTP(t *testing.T) {
	client := NewLambdaClientWithHTTP(&http.Client{}, false)
	assert.NotNil(t, client)
	assert.False(t, client.useSigV4)
}

func TestLambdaClient_Invoke_SigV4_SignsRequest(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(t, r.Header.Get("Authorization"), "AWS4-HMAC-SHA256")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "signed"})
	}))
	defer ts.Close()

	client := NewLambdaClientWithHTTP(ts.Client(), true)
	client.signer = v4.NewSigner()
	client.creds = aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
		return aws.Credentials{
			AccessKeyID:     "TESTACCESSKEYID",
			SecretAccessKey: "test-secret-access-key",
		}, nil
	})
	client.region = "us-east-1"

	body, err := client.Invoke(t.Context(), ts.URL, "GET", "/signed", nil, nil, nil)
	require.NoError(t, err)
	assert.Contains(t, string(body), "signed")
}

func TestLambdaClient_Invoke_SigV4_CredentialError(t *testing.T) {
	client := NewLambdaClientWithHTTP(&http.Client{}, true)
	client.signer = v4.NewSigner()
	client.creds = aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
		return aws.Credentials{}, fmt.Errorf("no creds available")
	})
	client.region = "us-east-1"

	_, err := client.Invoke(t.Context(), "http://localhost:1234", "GET", "/test", nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to retrieve credentials for SigV4")
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type errorRT struct{}

func (errorRT) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("network error")
}

type readErrBody struct{}

func (readErrBody) Read([]byte) (int, error) { return 0, errors.New("body read error") }
func (readErrBody) Close() error             { return nil }

func TestLambdaClient_Invoke_ReadError(t *testing.T) {
	client := NewLambdaClientWithHTTP(&http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(readErrBody{}),
				Header:     make(http.Header),
			}, nil
		}),
	}, false)

	_, err := client.Invoke(t.Context(), "http://localhost:1234", "GET", "/test", nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read response")
}

func TestLambdaClient_Invoke_HTTPError(t *testing.T) {
	client := NewLambdaClientWithHTTP(&http.Client{Transport: errorRT{}}, false)

	_, err := client.Invoke(t.Context(), "http://localhost:1234", "GET", "/test", nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to send request")
}

func TestLambdaClient_Invoke_RequestCreationError(t *testing.T) {
	client := NewLambdaClientWithHTTP(&http.Client{}, false)

	_, err := client.Invoke(t.Context(), "http://localhost:1234", "\x00invalid", "/test", nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create request")
}

func TestLambdaClient_Invoke_SigV4_PreservesBearerToken(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(t, r.Header.Get("Authorization"), "AWS4-HMAC-SHA256")
		assert.Equal(t, "Bearer jwt-test-token", r.Header.Get("X-Forwarded-Authorization"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "signed"})
	}))
	defer ts.Close()

	client := NewLambdaClientWithHTTP(ts.Client(), true)
	client.signer = v4.NewSigner()
	client.creds = aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
		return aws.Credentials{
			AccessKeyID:     "TESTACCESSKEYID",
			SecretAccessKey: "test-secret-access-key",
		}, nil
	})
	client.region = "us-east-1"

	body, err := client.Invoke(t.Context(), ts.URL, "GET", "/signed", nil, nil,
		map[string]string{"Authorization": "Bearer jwt-test-token"})
	require.NoError(t, err)
	assert.Contains(t, string(body), "signed")
}
