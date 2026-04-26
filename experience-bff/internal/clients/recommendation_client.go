package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
)

// RecommendationClient provides access to the Recommendation service
type RecommendationClient struct {
	lambdaClient *sharedaws.LambdaClient
	functionName string
	localURL     string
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
func NewRecommendationClient(lambdaClient *sharedaws.LambdaClient, functionName string, localURL string) *RecommendationClient {
	return &RecommendationClient{
		lambdaClient: lambdaClient,
		functionName: functionName,
		localURL:     localURL,
	}
}

// GetNextRecommendation gets the next series recommendation for a user
func (c *RecommendationClient) GetNextRecommendation(ctx context.Context, userID string, authToken string) (*Recommendation, error) {
	queryParams := map[string]string{
		"userId": userID,
	}

	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.functionName, c.localURL, http.MethodGet, "/recommendation/next", queryParams, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to call recommendation service: %w", err)
	}

	var recommendation Recommendation
	if err := json.Unmarshal(responseBody, &recommendation); err != nil {
		return nil, fmt.Errorf("failed to parse recommendation response: %w", err)
	}

	return &recommendation, nil
}

// GetRecommendations gets multiple recommendations for a user
func (c *RecommendationClient) GetRecommendations(ctx context.Context, userID string, count int, authToken string) ([]Recommendation, error) {
	recommendation, err := c.GetNextRecommendation(ctx, userID, authToken)
	if err != nil {
		return nil, err
	}

	return []Recommendation{*recommendation}, nil
}

// GetRecommendationWithDetails gets a recommendation along with series details
func (c *RecommendationClient) GetRecommendationWithDetails(ctx context.Context, userID string, seriesCatalogClient *SeriesCatalogClient, authToken string) (*Recommendation, *Series, error) {
	recommendation, err := c.GetNextRecommendation(ctx, userID, authToken)
	if err != nil {
		return nil, nil, err
	}

	series, err := seriesCatalogClient.Get(ctx, recommendation.SeriesID)
	if err != nil {
		return recommendation, nil, nil
	}

	return recommendation, series, nil
}
