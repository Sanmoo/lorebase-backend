package aws

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

type LambdaClient struct {
	signer *v4.Signer
	creds  aws.CredentialsProvider
	region string
	client *http.Client
}

func NewLambdaClient(cfg aws.Config) *LambdaClient {
	return &LambdaClient{
		signer: v4.NewSigner(),
		creds:  cfg.Credentials,
		region: cfg.Region,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *LambdaClient) Invoke(ctx context.Context, url string, method string, body []byte, headers map[string]string) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	// Compute SHA256 hash of the body (or empty string if no body)
	var payloadHash string
	if body != nil {
		hash := sha256.Sum256(body)
		payloadHash = hex.EncodeToString(hash[:])
	} else {
		// SHA256 of empty string
		payloadHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	}

	// Sign request with AWS credentials
	creds, err := c.creds.Retrieve(ctx)
	if err != nil {
		return nil, err
	}

	err = c.signer.SignHTTP(ctx, creds, req, payloadHash, "lambda", c.region, time.Now())
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, &errors.DomainError{
			Code:    "LAMBDA_ERROR",
			Message: string(responseBody),
		}
	}

	return responseBody, nil
}
