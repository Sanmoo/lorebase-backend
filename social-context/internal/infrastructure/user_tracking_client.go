package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type UserTrackingClient struct {
	lambdaClient *sharedaws.LambdaClient
	serviceURL   string
}

func NewUserTrackingClient(lambdaClient *sharedaws.LambdaClient, serviceURL string) *UserTrackingClient {
	return &UserTrackingClient{lambdaClient: lambdaClient, serviceURL: serviceURL}
}

func (c *UserTrackingClient) GetSummary(ctx context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
	path := fmt.Sprintf("/internal/summary/%s", userId.String())
	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, path, nil, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get user summary: %w", err)
	}
	var response struct {
		Genres      map[string]int `json:"genres"`
		RecentMedia []struct {
			MediaId   string `json:"mediaId"`
			MediaType string `json:"mediaType"`
			Title     string `json:"title"`
			Rating    *int   `json:"rating"`
		} `json:"recentMedia"`
		TotalTracked int `json:"totalTracked"`
	}
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse summary: %w", err)
	}
	recentMedia := make([]ports.MediaSummary, len(response.RecentMedia))
	for i, m := range response.RecentMedia {
		recentMedia[i] = ports.MediaSummary{MediaId: m.MediaId, MediaType: m.MediaType, Title: m.Title, Rating: m.Rating}
	}
	return &ports.GenreSummary{
		Genres:      valueobject.GenreVector(response.Genres),
		RecentMedia: recentMedia,
		Total:       response.TotalTracked,
	}, nil
}

func (c *UserTrackingClient) ListPublicTracking(ctx context.Context, input ports.PublicTrackingListInput) (*ports.PublicTrackingListOutput, error) {
	query := map[string]string{"visibility": "public"}
	if input.Status != "" {
		query["status"] = input.Status
	}
	if input.MediaType != "" {
		query["mediaType"] = input.MediaType
	}
	if input.Limit > 0 {
		query["limit"] = strconv.Itoa(input.Limit)
	}
	if input.Cursor != "" {
		query["cursor"] = input.Cursor
	}
	headers := map[string]string{}
	if bearer, ok := ctx.Value(BearerTokenContextKey{}).(string); ok && bearer != "" {
		headers["Authorization"] = bearer
		headers["X-Forwarded-Authorization"] = bearer
	}
	path := fmt.Sprintf("/users/%s/tracking", input.UserId.String())
	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, path, query, nil, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to list public tracking: %w", err)
	}
	var response struct {
		Items      []ports.PublicTrackingItem `json:"items"`
		NextCursor string                     `json:"nextCursor"`
		HasMore    bool                       `json:"hasMore"`
	}
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse public tracking list: %w", err)
	}
	return &ports.PublicTrackingListOutput{Items: response.Items, NextCursor: response.NextCursor, HasMore: response.HasMore}, nil
}

type BearerTokenContextKey struct{}
