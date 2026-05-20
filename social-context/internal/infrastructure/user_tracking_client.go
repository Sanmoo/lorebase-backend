package infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type UserTrackingClient struct {
	lambdaClient *sharedaws.LambdaClient
	serviceURL   string
}

func NewUserTrackingClient(lambdaClient *sharedaws.LambdaClient, serviceURL string) ports.UserTrackingSummaryClient {
	return &UserTrackingClient{lambdaClient: lambdaClient, serviceURL: serviceURL}
}

func (c *UserTrackingClient) ListPublicTracking(ctx context.Context, input ports.PublicTrackingListInput) (*ports.PublicTrackingListOutput, error) {
	return nil, errors.New("list public tracking is not implemented")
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
