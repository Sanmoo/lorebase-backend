package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
)

// SeriesInfo represents series metadata used for enrichment
type SeriesInfo struct {
	TmdbID       int      `json:"tmdbId"`
	Title        string   `json:"title"`
	Overview     string   `json:"overview,omitempty"`
	PosterPath   string   `json:"posterPath,omitempty"`
	BackdropPath string   `json:"backdropPath,omitempty"`
	FirstAirDate string   `json:"firstAirDate,omitempty"`
	Genres       []string `json:"genres,omitempty"`
	Networks     []string `json:"networks,omitempty"`
	SeasonCount  int      `json:"seasonCount"`
	Status       string   `json:"status,omitempty"`
}

// UserTrackingClient provides access to the User Tracking service
type UserTrackingClient struct {
	lambdaClient *sharedaws.LambdaClient
	serviceURL   string
}

// TrackedSeries represents a user's tracking entry for a series
type TrackedSeries struct {
	TrackingID     string           `json:"trackingId"`
	UserID         string           `json:"userId"`
	SeriesID       string           `json:"seriesId"`
	Status         string           `json:"status"`
	SeriesRating   *int             `json:"seriesRating,omitempty"`
	SeriesReview   string           `json:"seriesReview,omitempty"`
	SeasonRatings  []SeasonRating   `json:"seasonRatings,omitempty"`
	Series         *SeriesInfo      `json:"series,omitempty"`
	AddedAt        string           `json:"addedAt"`
	LastUpdated    string           `json:"lastUpdated"`
}

// SeasonRating represents a rating for a specific season
type SeasonRating struct {
	SeasonNumber int    `json:"seasonNumber"`
	Rating       int    `json:"rating"`
	RatedAt      string `json:"ratedAt"`
}

// ListTrackingResponse represents the response from listing tracking entries
type ListTrackingResponse struct {
	Items      []TrackedSeries `json:"items"`
	TotalCount int             `json:"totalCount"`
	Page       int             `json:"page"`
	PageSize   int             `json:"pageSize"`
}

// StartTrackingRequest represents a request to start tracking a series
type StartTrackingRequest struct {
	SeriesID string `json:"seriesId"`
	Status   string `json:"status"`
}

// UpdateProgressRequest represents a request to update tracking progress
type UpdateProgressRequest struct {
	Status        *string         `json:"status,omitempty"`
	SeriesRating  *int            `json:"seriesRating,omitempty"`
	SeriesReview  *string         `json:"seriesReview,omitempty"`
	SeasonRatings []SeasonRating  `json:"seasonRatings,omitempty"`
}

// NewUserTrackingClient creates a new UserTrackingClient
func NewUserTrackingClient(lambdaClient *sharedaws.LambdaClient, serviceURL string) *UserTrackingClient {
	return &UserTrackingClient{
		lambdaClient: lambdaClient,
		serviceURL:   serviceURL,
	}
}

// ListTracking retrieves all tracking entries for a user
func (c *UserTrackingClient) ListTracking(ctx context.Context, userID string, status string, page, pageSize int, authToken string, locale string, includeSeries ...bool) (*ListTrackingResponse, error) {
	queryParams := map[string]string{}
	if status != "" {
		queryParams["status"] = status
	}
	if page > 0 {
		queryParams["page"] = strconv.Itoa(page)
	}
	if pageSize > 0 {
		queryParams["pageSize"] = strconv.Itoa(pageSize)
	}
	if len(includeSeries) > 0 && includeSeries[0] {
		queryParams["includeSeries"] = "true"
	}

	hdrs := buildLocaleHeaders(locale)
	if hdrs == nil {
		hdrs = map[string]string{}
	}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/tracking", queryParams, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to call user tracking service: %w", err)
	}

	var response ListTrackingResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse user tracking response: %w", err)
	}

	return &response, nil
}

// GetTracking retrieves a specific tracking entry by user and series ID
func (c *UserTrackingClient) GetTracking(ctx context.Context, userID, seriesID string, authToken string, locale string) (*TrackedSeries, error) {
	hdrs := buildLocaleHeaders(locale)
	if hdrs == nil {
		hdrs = map[string]string{}
	}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/tracking/"+seriesID, nil, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to get tracking: %w", err)
	}

	var tracking TrackedSeries
	if err := json.Unmarshal(responseBody, &tracking); err != nil {
		return nil, fmt.Errorf("failed to parse tracking response: %w", err)
	}

	return &tracking, nil
}

// StartTracking starts tracking a series for a user
func (c *UserTrackingClient) StartTracking(ctx context.Context, userID, seriesID, status string, authToken string, locale string) (*TrackedSeries, error) {
	reqBody := StartTrackingRequest{
		SeriesID: seriesID,
		Status:   status,
	}
	body, _ := json.Marshal(reqBody)

	hdrs := buildLocaleHeaders(locale)
	if hdrs == nil {
		hdrs = map[string]string{}
	}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodPost, "/tracking", nil, body, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to start tracking: %w", err)
	}

	var tracking TrackedSeries
	if err := json.Unmarshal(responseBody, &tracking); err != nil {
		return nil, fmt.Errorf("failed to parse tracking response: %w", err)
	}

	return &tracking, nil
}

// UpdateProgress updates the progress of a tracked series
func (c *UserTrackingClient) UpdateProgress(ctx context.Context, userID, seriesID string, req UpdateProgressRequest, authToken string, locale string) (*TrackedSeries, error) {
	body, _ := json.Marshal(req)

	hdrs := buildLocaleHeaders(locale)
	if hdrs == nil {
		hdrs = map[string]string{}
	}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodPut, "/tracking/"+seriesID, nil, body, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to update progress: %w", err)
	}

	var tracking TrackedSeries
	if err := json.Unmarshal(responseBody, &tracking); err != nil {
		return nil, fmt.Errorf("failed to parse tracking response: %w", err)
	}

	return &tracking, nil
}

// DeleteTracking removes a tracking entry
func (c *UserTrackingClient) DeleteTracking(ctx context.Context, userID, seriesID string, authToken string, locale string) error {
	hdrs := buildLocaleHeaders(locale)
	if hdrs == nil {
		hdrs = map[string]string{}
	}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	_, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodDelete, "/tracking/"+seriesID, nil, nil, hdrs)
	if err != nil {
		return fmt.Errorf("failed to delete tracking: %w", err)
	}

	return nil
}

// GetWantToWatchList retrieves the list of series IDs the user wants to watch
func (c *UserTrackingClient) GetWantToWatchList(ctx context.Context, userID string, authToken string, locale string) ([]string, error) {
	response, err := c.ListTracking(ctx, userID, "WANT_TO_WATCH", 1, 100, authToken, locale)
	if err != nil {
		return nil, err
	}

	seriesIDs := make([]string, 0, len(response.Items))
	for _, item := range response.Items {
		seriesIDs = append(seriesIDs, item.SeriesID)
	}

	return seriesIDs, nil
}

// RateSeries rates a series
func (c *UserTrackingClient) RateSeries(ctx context.Context, userID, seriesID string, rating int, authToken string, locale string) (*TrackedSeries, error) {
	req := UpdateProgressRequest{
		SeriesRating: &rating,
	}
	return c.UpdateProgress(ctx, userID, seriesID, req, authToken, locale)
}

// RateSeason rates a specific season of a series
func (c *UserTrackingClient) RateSeason(ctx context.Context, userID, seriesID string, seasonNumber, rating int, authToken string, locale string) (*TrackedSeries, error) {
	existing, err := c.GetTracking(ctx, userID, seriesID, authToken, locale)
	if err != nil {
		return nil, err
	}

	seasonRatings := make([]SeasonRating, 0)
	found := false
	for _, sr := range existing.SeasonRatings {
		if sr.SeasonNumber == seasonNumber {
			seasonRatings = append(seasonRatings, SeasonRating{
				SeasonNumber: seasonNumber,
				Rating:       rating,
			})
			found = true
		} else {
			seasonRatings = append(seasonRatings, sr)
		}
	}
	if !found {
		seasonRatings = append(seasonRatings, SeasonRating{
			SeasonNumber: seasonNumber,
			Rating:       rating,
		})
	}

	req := UpdateProgressRequest{
		SeasonRatings: seasonRatings,
	}
	return c.UpdateProgress(ctx, userID, seriesID, req, authToken, locale)
}
