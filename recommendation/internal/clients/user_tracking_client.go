package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
)

// UserTrackingClient provides access to the User Tracking service
type UserTrackingClient struct {
	lambdaClient *sharedaws.LambdaClient
	functionName string
	localURL     string
}

// TrackingEntry represents a user tracking entry
type TrackingEntry struct {
	UserId    string `json:"userId"`
	SeriesId  string `json:"seriesId"`
	Status    string `json:"status"`
	UpdatedAt string `json:"updatedAt"`
}

// NewUserTrackingClient creates a new UserTrackingClient
func NewUserTrackingClient(lambdaClient *sharedaws.LambdaClient, functionName string, localURL string) *UserTrackingClient {
	return &UserTrackingClient{
		lambdaClient: lambdaClient,
		functionName: functionName,
		localURL:     localURL,
	}
}

// GetWantToWatchList retrieves the list of series IDs the user wants to watch
func (c *UserTrackingClient) GetWantToWatchList(ctx context.Context, userId string, authToken string) ([]string, error) {
	headers := map[string]string{}
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	queryParams := map[string]string{
		"status": "WANT_TO_WATCH",
		"userId": userId,
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.functionName, c.localURL, http.MethodGet, "/tracking", queryParams, nil, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to call user tracking service: %w", err)
	}

	var entries []TrackingEntry
	if err := json.Unmarshal(responseBody, &entries); err != nil {
		return nil, fmt.Errorf("failed to parse user tracking response: %w", err)
	}

	seriesIds := make([]string, 0, len(entries))
	for _, entry := range entries {
		seriesIds = append(seriesIds, entry.SeriesId)
	}

	return seriesIds, nil
}
