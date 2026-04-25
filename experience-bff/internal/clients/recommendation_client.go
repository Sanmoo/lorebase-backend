package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
)

// RecommendationClient provides access to the Recommendation service
type RecommendationClient struct {
	lambdaClient *sharedaws.LambdaClient
	baseURL      string
}

// Recommendation represents a series recommendation
type Recommendation struct {
	SeriesID      string `json:"seriesId"`
	RecommendedAt string `json:"recommendedAt"`
	Reason        string `json:"reason,omitempty"`
}

// NextRecommendationRequest represents a request for the next recommendation
type NextRecommendationRequest struct {
	UserID string `json:"userId"`
}

// NewRecommendationClient creates a new RecommendationClient
func NewRecommendationClient(lambdaClient *sharedaws.LambdaClient, baseURL string) *RecommendationClient {
	return &RecommendationClient{
		lambdaClient: lambdaClient,
		baseURL:      baseURL,
	}
}

// GetNextRecommendation gets the next series recommendation for a user
func (c *RecommendationClient) GetNextRecommendation(ctx context.Context, userID string, authToken string) (*Recommendation, error) {
	// Build URL with query parameters
	u, err := url.Parse(c.baseURL + "/recommendation/next")
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	q := u.Query()
	q.Set("userId", userID)
	u.RawQuery = q.Encode()

	headers := map[string]string{}
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	// Make the request using LambdaClient (handles IAM auth)
	responseBody, err := c.lambdaClient.Invoke(ctx, u.String(), http.MethodGet, nil, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to call recommendation service: %w", err)
	}

	// Parse response
	var recommendation Recommendation
	if err := json.Unmarshal(responseBody, &recommendation); err != nil {
		return nil, fmt.Errorf("failed to parse recommendation response: %w", err)
	}

	return &recommendation, nil
}

// GetRecommendations gets multiple recommendations for a user
func (c *RecommendationClient) GetRecommendations(ctx context.Context, userID string, count int, authToken string) ([]Recommendation, error) {
	// The recommendation service currently only supports one at a time
	// In the future, this could be extended to support batch recommendations
	recommendation, err := c.GetNextRecommendation(ctx, userID, authToken)
	if err != nil {
		return nil, err
	}

	return []Recommendation{*recommendation}, nil
}

// GetRecommendationWithDetails gets a recommendation along with series details
func (c *RecommendationClient) GetRecommendationWithDetails(ctx context.Context, userID string, seriesCatalogClient *SeriesCatalogClient, authToken string) (*Recommendation, *Series, error) {
	// Get the recommendation
	recommendation, err := c.GetNextRecommendation(ctx, userID, authToken)
	if err != nil {
		return nil, nil, err
	}

	// Get the series details
	series, err := seriesCatalogClient.Get(ctx, recommendation.SeriesID)
	if err != nil {
		// Return recommendation even if series details fail
		return recommendation, nil, nil
	}

	return recommendation, series, nil
}
