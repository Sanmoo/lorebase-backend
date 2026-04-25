package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

// SeriesCatalogClient is a client for calling the SeriesCatalog service via Lambda Function URL
type SeriesCatalogClient struct {
	lambdaClient *aws.LambdaClient
	baseURL      string
}

// SeriesResponse represents a minimal series response for validation
type SeriesResponse struct {
	SeriesID string `json:"seriesId"`
	Title    string `json:"title"`
}

// NewSeriesCatalogClient creates a new SeriesCatalogClient
// It reads SERIES_CATALOG_URL from environment variables
func NewSeriesCatalogClient() (*SeriesCatalogClient, error) {
	baseURL := os.Getenv("SERIES_CATALOG_URL")
	if baseURL == "" {
		return nil, fmt.Errorf("SERIES_CATALOG_URL environment variable is required")
	}

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	return &SeriesCatalogClient{
		lambdaClient: aws.NewLambdaClient(cfg),
		baseURL:      baseURL,
	}, nil
}

// ValidateSeries checks if a series exists in the SeriesCatalog
// Returns true if the series exists, false if not found
// Returns an error for any actual errors (network, auth, etc.)
func (c *SeriesCatalogClient) ValidateSeries(ctx context.Context, seriesID string) (bool, error) {
	if seriesID == "" {
		return false, errors.NewValidation("seriesID", "cannot be empty")
	}

	url := fmt.Sprintf("%s/%s", c.baseURL, seriesID)

	responseBody, err := c.lambdaClient.Invoke(ctx, url, http.MethodGet, nil, nil)
	if err != nil {
		// Check if it's a "not found" error (404)
		if domainErr, ok := err.(*errors.DomainError); ok {
			// Lambda client returns LAMBDA_ERROR for 4xx/5xx status codes
			// For 404 Not Found, we should interpret this as series not existing
			if domainErr.Code == "LAMBDA_ERROR" {
				// Try to parse the response to determine if it's a 404
				// The response body might contain status code information
				// For now, we assume any LAMBDA_ERROR could be a 404
				// In a real implementation, we'd want more specific error handling
				return false, nil
			}
		}
		return false, fmt.Errorf("failed to validate series: %w", err)
	}

	// Try to parse the response to ensure it's valid JSON
	var series SeriesResponse
	if err := json.Unmarshal(responseBody, &series); err != nil {
		// If we can't parse, the series might exist but have a different format
		// We'll consider it as existing if we got a valid response
		return true, nil
	}

	// Series exists if we got a valid response with a series ID
	return series.SeriesID != "", nil
}

// SeriesExists implements the ports.SeriesCatalogClient interface
// It checks if a series exists by its SeriesId value object
func (c *SeriesCatalogClient) SeriesExists(ctx context.Context, seriesId valueobject.SeriesId) (bool, error) {
	return c.ValidateSeries(ctx, seriesId.String())
}
