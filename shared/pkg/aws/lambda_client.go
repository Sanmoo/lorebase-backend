package aws

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

type LambdaClient struct {
	lambdaClient *lambda.Client
	region       string
	httpClient   *http.Client
}

// NewLambdaClient creates a LambdaClient. In AWS Lambda environment (detected via
// AWS_LAMBDA_FUNCTION_NAME env var), it uses direct lambda.Invoke SDK calls.
// In local/dev mode, it makes plain HTTP calls without SigV4 signing.
func NewLambdaClient(cfg aws.Config) (*LambdaClient, error) {
	var lambdaClient *lambda.Client
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		if cfg.Region == "" {
			return nil, fmt.Errorf("AWS region is required when running in Lambda")
		}
		lambdaClient = lambda.NewFromConfig(cfg)
	}
	return &LambdaClient{
		lambdaClient: lambdaClient,
		region:       cfg.Region,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}, nil
}

// Invoke calls a Lambda function. In AWS, it uses direct SDK invocation with the
// given functionName. In local dev, it makes a plain HTTP request to localURL.
// The request is marshaled as an APIGatewayProxyRequest, and the response body
// is extracted from the resulting APIGatewayProxyResponse.
func (c *LambdaClient) Invoke(ctx context.Context, functionName string, localURL string, method string, path string, queryParams map[string]string, body []byte, headers map[string]string) ([]byte, error) {
	if c.lambdaClient != nil {
		return c.invokeAWS(ctx, functionName, method, path, queryParams, body, headers)
	}
	return c.invokeLocal(ctx, localURL, method, path, queryParams, body, headers)
}

// invokeAWS calls the Lambda function directly via the SDK.
func (c *LambdaClient) invokeAWS(ctx context.Context, functionName string, method string, path string, queryParams map[string]string, body []byte, headers map[string]string) ([]byte, error) {
	if body == nil {
		body = []byte{}
	}

	request := events.APIGatewayProxyRequest{
		HTTPMethod:            method,
		Path:                  path,
		QueryStringParameters: queryParams,
		Body:                  string(body),
		Headers:               headers,
	}

	payload, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	result, err := c.lambdaClient.Invoke(ctx, &lambda.InvokeInput{
		FunctionName:   aws.String(functionName),
		InvocationType: "RequestResponse",
		Payload:        payload,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to invoke lambda: %w", err)
	}

	if result.FunctionError != nil {
		return nil, &errors.DomainError{
			Code:    "LAMBDA_ERROR",
			Message: string(result.Payload),
		}
	}

	var response events.APIGatewayProxyResponse
	if err := json.Unmarshal(result.Payload, &response); err != nil {
		return nil, fmt.Errorf("failed to parse lambda response: %w", err)
	}

	if response.StatusCode >= 400 {
		return nil, &errors.DomainError{
			Code:    "LAMBDA_ERROR",
			Message: response.Body,
		}
	}

	return []byte(response.Body), nil
}

// invokeLocal makes a plain HTTP request (no SigV4) for local SAM development.
func (c *LambdaClient) invokeLocal(ctx context.Context, localURL string, method string, path string, queryParams map[string]string, body []byte, headers map[string]string) ([]byte, error) {
	parsedURL, err := url.Parse(strings.TrimRight(localURL, "/") + path)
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
			Code:    "LAMBDA_ERROR",
			Message: string(responseBody),
		}
	}

	return responseBody, nil
}
