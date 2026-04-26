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

// SeriesCatalogClient is a client for calling the SeriesCatalog service
type SeriesCatalogClient struct {
	lambdaClient *aws.LambdaClient
	functionName string
	localURL     string
}

// SeriesResponse represents a minimal series response for validation
type SeriesResponse struct {
	SeriesID string `json:"seriesId"`
	Title    string `json:"title"`
}

// NewSeriesCatalogClient creates a new SeriesCatalogClient
// It reads SERIES_CATALOG_FUNCTION_NAME and SERIES_CATALOG_LOCAL_URL from environment variables
func NewSeriesCatalogClient() (*SeriesCatalogClient, error) {
	functionName := os.Getenv("SERIES_CATALOG_FUNCTION_NAME")
	localURL := os.Getenv("SERIES_CATALOG_LOCAL_URL")
	if localURL == "" {
		localURL = os.Getenv("SERIES_CATALOG_URL")
	}
	if functionName == "" && localURL == "" {
		return nil, fmt.Errorf("SERIES_CATALOG_FUNCTION_NAME or SERIES_CATALOG_LOCAL_URL environment variable is required")
	}

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	lambdaClient, err := aws.NewLambdaClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create lambda client: %w", err)
	}

	return &SeriesCatalogClient{
		lambdaClient: lambdaClient,
		functionName: functionName,
		localURL:     localURL,
	}, nil
}

// ValidateSeries checks if a series exists in the SeriesCatalog
// Returns true if the series exists, false if not found
// Returns an error for any actual errors (network, auth, etc.)
func (c *SeriesCatalogClient) ValidateSeries(ctx context.Context, seriesID string) (bool, error) {
	if seriesID == "" {
		return false, errors.NewValidation("seriesID", "cannot be empty")
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.functionName, c.localURL, http.MethodGet, "/"+seriesID, nil, nil, nil)
	if err != nil {
		if domainErr, ok := err.(*errors.DomainError); ok {
			if domainErr.Code == "LAMBDA_ERROR" {
				return false, nil
			}
		}
		return false, fmt.Errorf("failed to validate series: %w", err)
	}

	var series SeriesResponse
	if err := json.Unmarshal(responseBody, &series); err != nil {
		return true, nil
	}

	return series.SeriesID != "", nil
}

// SeriesExists implements the ports.SeriesCatalogClient interface
// It checks if a series exists by its SeriesId value object
func (c *SeriesCatalogClient) SeriesExists(ctx context.Context, seriesId valueobject.SeriesId) (bool, error) {
	return c.ValidateSeries(ctx, seriesId.String())
}
