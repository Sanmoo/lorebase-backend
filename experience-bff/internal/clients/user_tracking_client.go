package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
)

// MediaInfo represents media metadata used for enrichment
type MediaInfo struct {
	TmdbID       int      `json:"tmdbId"`
	Title        string   `json:"title"`
	Overview     string   `json:"overview,omitempty"`
	PosterPath   string   `json:"posterPath,omitempty"`
	BackdropPath string   `json:"backdropPath,omitempty"`
	Runtime      int      `json:"runtime,omitempty"`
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
	TrackingID    string         `json:"trackingId"`
	UserID        string         `json:"userId"`
	SeriesID      string         `json:"seriesId"`
	Status        string         `json:"status"`
	SeriesRating  *int           `json:"seriesRating,omitempty"`
	SeriesReview  string         `json:"seriesReview,omitempty"`
	SeasonRatings []SeasonRating `json:"seasonRatings,omitempty"`
	Media         *MediaInfo     `json:"media,omitempty"`
	AddedAt       string         `json:"addedAt"`
	LastUpdated   string         `json:"lastUpdated"`
}

// SeasonRating represents a rating for a specific season
type SeasonRating struct {
	SeasonNumber int    `json:"seasonNumber"`
	Rating       int    `json:"rating"`
	RatedAt      string `json:"ratedAt"`
}

// ListTrackingResponse represents the response from listing tracking entries
// It mirrors the user-tracking service body field for field: a cursor page omits
// totalCount (the service does not compute it there) and only the last page omits
// nextCursor, so an absent nextCursor is the authoritative end of list.
type ListTrackingResponse struct {
	Items      []TrackedMedia `json:"items"`
	TotalCount *int           `json:"totalCount,omitempty"`
	NextCursor string         `json:"nextCursor,omitempty"`
	Page       int            `json:"page"`
	PageSize   int            `json:"pageSize"`
}

// NewUserTrackingClient creates a new UserTrackingClient
func NewUserTrackingClient(lambdaClient *sharedaws.LambdaClient, serviceURL string) *UserTrackingClient {
	return &UserTrackingClient{
		lambdaClient: lambdaClient,
		serviceURL:   serviceURL,
	}
}

// ListTrackingOptions controls optional enrichment and ordering of private lists.
type ListTrackingOptions struct {
	IncludeMedia bool
	SortBy       string
	// Cursor resumes a previous page. It is opaque to the BFF: it is passed
	// through untouched and only the service can interpret it.
	Cursor string
}

// ListTracking retrieves all tracking entries for a user
func (c *UserTrackingClient) ListTracking(ctx context.Context, userID string, status string, mediaType string, page, pageSize int, authToken string, locale string, options ...ListTrackingOptions) (*ListTrackingResponse, error) {
	queryParams := map[string]string{}
	if status != "" {
		queryParams["status"] = status
	}
	if mediaType != "" {
		queryParams["mediaType"] = mediaType
	}
	if page > 0 {
		queryParams["page"] = strconv.Itoa(page)
	}
	if pageSize > 0 {
		queryParams["pageSize"] = strconv.Itoa(pageSize)
	}
	if len(options) > 0 {
		if options[0].IncludeMedia {
			queryParams["includeMedia"] = "true"
		}
		if options[0].SortBy != "" {
			queryParams["sortBy"] = options[0].SortBy
		}
		if options[0].Cursor != "" {
			queryParams["cursor"] = options[0].Cursor
		}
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

// GetTracking retrieves a specific tracking entry by user, media ID, and media type.
func (c *UserTrackingClient) GetTracking(ctx context.Context, userID, mediaID, mediaType string, authToken string, locale string) (*TrackedMedia, error) {
	hdrs := buildLocaleHeaders(locale)
	if hdrs == nil {
		hdrs = map[string]string{}
	}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	queryParams := map[string]string{}
	if mediaType != "" {
		queryParams["mediaType"] = mediaType
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/tracking/"+mediaID, queryParams, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to get tracking: %w", err)
	}

	var tracking TrackedMedia
	if err := json.Unmarshal(responseBody, &tracking); err != nil {
		return nil, fmt.Errorf("failed to parse tracking response: %w", err)
	}

	return &tracking, nil
}

// StartTracking starts tracking a media item for a user.
// selectedPlatform, hoursPlayed, rating and review are optional; the game
// fields (selectedPlatform, hoursPlayed) are only meaningful for game tracking.
func (c *UserTrackingClient) StartTracking(ctx context.Context, userID, mediaID, mediaType, status string, selectedPlatform *string, hoursPlayed *float64, rating *int, review *string, authToken string, locale string) (*TrackedMedia, error) {
	reqBody := StartTrackingRequest{
		MediaId:          mediaID,
		MediaType:        mediaType,
		Status:           status,
		SelectedPlatform: selectedPlatform,
		HoursPlayed:      hoursPlayed,
		Rating:           rating,
		Review:           review,
	}
	// Mirror modern names into legacy aliases for non-game media so legacy
	// consumers of the downstream service keep working (same as HandleUpdate).
	if !strings.EqualFold(mediaType, "game") {
		reqBody.SeriesRating = rating
		reqBody.SeriesReview = review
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

	var tracking TrackedMedia
	if err := json.Unmarshal(responseBody, &tracking); err != nil {
		return nil, fmt.Errorf("failed to parse tracking response: %w", err)
	}

	return &tracking, nil
}

// UpdateProgress updates the progress of a tracked media item.
// When req.MediaType is set it is propagated as a query parameter (same
// pattern as GetTracking/DeleteTracking) so the downstream service can
// locate the record without relying solely on the request body.
func (c *UserTrackingClient) UpdateProgress(ctx context.Context, userID, mediaID string, req UpdateProgressRequest, authToken string, locale string) (*TrackedMedia, error) {
	body, _ := json.Marshal(req)

	hdrs := buildLocaleHeaders(locale)
	if hdrs == nil {
		hdrs = map[string]string{}
	}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	queryParams := map[string]string{}
	if req.MediaType != nil {
		queryParams["mediaType"] = *req.MediaType
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodPut, "/tracking/"+mediaID, queryParams, body, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to update progress: %w", err)
	}

	var tracking TrackedMedia
	if err := json.Unmarshal(responseBody, &tracking); err != nil {
		return nil, fmt.Errorf("failed to parse tracking response: %w", err)
	}

	return &tracking, nil
}

// DeleteTracking removes a tracking entry. mediaType is required so the
// service can locate the correct record under the media-type-aware key.
func (c *UserTrackingClient) DeleteTracking(ctx context.Context, userID, mediaID, mediaType, authToken string, locale string) error {
	hdrs := buildLocaleHeaders(locale)
	if hdrs == nil {
		hdrs = map[string]string{}
	}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	queryParams := map[string]string{}
	if mediaType != "" {
		queryParams["mediaType"] = mediaType
	}

	_, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodDelete, "/tracking/"+mediaID, queryParams, nil, hdrs)
	if err != nil {
		return fmt.Errorf("failed to delete tracking: %w", err)
	}

	return nil
}

// GetWantToWatchList retrieves the list of media IDs the user wants to watch
func (c *UserTrackingClient) GetWantToWatchList(ctx context.Context, userID string, authToken string, locale string) ([]string, error) {
	response, err := c.ListTracking(ctx, userID, "WANT_TO_WATCH", "", 1, 100, authToken, locale)
	if err != nil {
		return nil, err
	}

	mediaIDs := make([]string, 0, len(response.Items))
	for _, item := range response.Items {
		mediaIDs = append(mediaIDs, item.MediaId)
	}

	return mediaIDs, nil
}

// RateSeries rates a series. Uses the legacy `seriesRating` alias for
// backwards compatibility with the user-tracking service.
func (c *UserTrackingClient) RateSeries(ctx context.Context, userID, mediaID string, rating int, authToken string, locale string) (*TrackedMedia, error) {
	req := UpdateProgressRequest{
		SeriesRating: &rating,
	}
	return c.UpdateProgress(ctx, userID, mediaID, req, authToken, locale)
}

// RateSeason rates a specific season of a series
func (c *UserTrackingClient) RateSeason(ctx context.Context, userID, mediaID string, seasonNumber, rating int, authToken string, locale string) (*TrackedMedia, error) {
	existing, err := c.GetTracking(ctx, userID, mediaID, "series", authToken, locale)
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
	return c.UpdateProgress(ctx, userID, mediaID, req, authToken, locale)
}
