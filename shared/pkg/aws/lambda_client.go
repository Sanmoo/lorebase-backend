package aws

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

type LambdaClient struct {
	httpClient  *http.Client
	creds       aws.CredentialsProvider
	signer      *v4.Signer
	region      string
	useSigV4    bool
}

func NewLambdaClient(cfg aws.Config) (*LambdaClient, error) {
	useSigV4 := strings.HasPrefix(os.Getenv("AWS_EXECUTION_ENV"), "AWS_Lambda_")
	var signer *v4.Signer
	if useSigV4 {
		signer = v4.NewSigner()
	}
	return &LambdaClient{
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		creds:    cfg.Credentials,
		signer:   signer,
		region:   cfg.Region,
		useSigV4: useSigV4,
	}, nil
}

func (c *LambdaClient) Invoke(ctx context.Context, serviceURL string, method string, path string, queryParams map[string]string, body []byte, headers map[string]string) ([]byte, error) {
	parsedURL, err := url.Parse(strings.TrimRight(serviceURL, "/") + path)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	if len(queryParams) > 0 {
		q := parsedURL.Query()
		for k, v := range queryParams {
			q.Set(k, v)
		}
		parsedURL.RawQuery = q.Encode()
	}

	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, parsedURL.String(), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	if c.useSigV4 && c.signer != nil {
		creds, err := c.creds.Retrieve(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve credentials for SigV4: %w", err)
		}
		if err := c.signer.SignHTTP(ctx, creds, req, sha256Hex(body), "lambda", c.region, time.Now()); err != nil {
			return nil, fmt.Errorf("failed to sign request: %w", err)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, &errors.DomainError{
			Code:       "LAMBDA_ERROR",
			Message:    string(responseBody),
			StatusCode: resp.StatusCode,
		}
	}

	return responseBody, nil
}

// NewLambdaClientWithHTTP creates a LambdaClient with a custom HTTP client,
// primarily for use in tests.
func NewLambdaClientWithHTTP(httpClient *http.Client, useSigV4 bool) *LambdaClient {
	return &LambdaClient{
		httpClient: httpClient,
		creds:      aws.AnonymousCredentials{},
		useSigV4:   useSigV4,
	}
}

func sha256Hex(data []byte) string {
	if data == nil {
		data = []byte{}
	}
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}


