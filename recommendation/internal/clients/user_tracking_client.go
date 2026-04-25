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
	baseURL      string
}

// TrackingEntry represents a user tracking entry
type TrackingEntry struct {
	UserId    string `json:"userId"`
	SeriesId  string `json:"seriesId"`
	Status    string `json:"status"`
	UpdatedAt string `json:"updatedAt"`
}

// NewUserTrackingClient creates a new UserTrackingClient
func NewUserTrackingClient(lambdaClient *sharedaws.LambdaClient, baseURL string) *UserTrackingClient {
	return &UserTrackingClient{
		lambdaClient: lambdaClient,
		baseURL:      baseURL,
	}
}

// GetWantToWatchList retrieves the list of series IDs the user wants to watch
func (c *UserTrackingClient) GetWantToWatchList(ctx context.Context, userId string, authToken string) ([]string, error) {
	// Build URL with query parameters
	url := fmt.Sprintf("%s/tracking?status=WANT_TO_WATCH&userId=%s", c.baseURL, userId)

	// Forward auth token to user-tracking service
	headers := map[string]string{}
	if authToken != "" {
		headers["Authorization"] = "Bearer " + authToken
	}

	// Make the request using LambdaClient (handles IAM auth)
	responseBody, err := c.lambdaClient.Invoke(ctx, url, http.MethodGet, nil, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to call user tracking service: %w", err)
	}

	// Parse response
	var entries []TrackingEntry
	if err := json.Unmarshal(responseBody, &entries); err != nil {
		return nil, fmt.Errorf("failed to parse user tracking response: %w", err)
	}

	// Extract series IDs
	seriesIds := make([]string, 0, len(entries))
	for _, entry := range entries {
		seriesIds = append(seriesIds, entry.SeriesId)
	}

	return seriesIds, nil
}
