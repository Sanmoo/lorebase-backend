package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
)

// SeriesCatalogClient provides access to the Series Catalog service
type SeriesCatalogClient struct {
	lambdaClient *sharedaws.LambdaClient
	baseURL      string
}

// Series represents a series in the catalog
type Series struct {
	SeriesID    string   `json:"seriesId"`
	TmdbID      int      `json:"tmdbId"`
	Title       string   `json:"title"`
	Overview    string   `json:"overview"`
	PosterPath  string   `json:"posterPath,omitempty"`
	BackdropPath string  `json:"backdropPath,omitempty"`
	FirstAirDate string  `json:"firstAirDate,omitempty"`
	Genres      []string `json:"genres,omitempty"`
	Networks    []string `json:"networks,omitempty"`
	SeasonCount int      `json:"seasonCount"`
	Status      string   `json:"status,omitempty"`
	CreatedAt   string   `json:"createdAt"`
}

// SearchResult represents a search result from TMDB
type SearchResult struct {
	TmdbID       int      `json:"tmdbId"`
	Title        string   `json:"title"`
	Overview     string   `json:"overview"`
	PosterPath   string   `json:"posterPath,omitempty"`
	FirstAirDate string   `json:"firstAirDate,omitempty"`
	Genres       []string `json:"genres,omitempty"`
	Networks     []string `json:"networks,omitempty"`
}

// SearchResponse represents the response from a search query
type SearchResponse struct {
	Items []SearchResult `json:"items"`
	Query string         `json:"query"`
	Count int            `json:"count"`
}

// CreateSeriesRequest represents a request to create a series
type CreateSeriesRequest struct {
	TmdbID int `json:"tmdbId"`
}

// NewSeriesCatalogClient creates a new SeriesCatalogClient
func NewSeriesCatalogClient(lambdaClient *sharedaws.LambdaClient, baseURL string) *SeriesCatalogClient {
	return &SeriesCatalogClient{
		lambdaClient: lambdaClient,
		baseURL:      baseURL,
	}
}

// Search searches for series in the catalog using TMDB
func (c *SeriesCatalogClient) Search(ctx context.Context, query string, limit int) (*SearchResponse, error) {
	// Build URL with query parameters
	u, err := url.Parse(c.baseURL + "/search")
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	q := u.Query()
	q.Set("q", query)
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	u.RawQuery = q.Encode()

	// Make the request using LambdaClient (handles IAM auth)
	responseBody, err := c.lambdaClient.Invoke(ctx, u.String(), http.MethodGet, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to call series catalog service: %w", err)
	}

	// Parse response
	var response SearchResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse series catalog response: %w", err)
	}

	return &response, nil
}

// Get retrieves a series by its ID
func (c *SeriesCatalogClient) Get(ctx context.Context, seriesID string) (*Series, error) {
	url := fmt.Sprintf("%s/%s", c.baseURL, seriesID)

	responseBody, err := c.lambdaClient.Invoke(ctx, url, http.MethodGet, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get series: %w", err)
	}

	// Parse response
	var series Series
	if err := json.Unmarshal(responseBody, &series); err != nil {
		return nil, fmt.Errorf("failed to parse series response: %w", err)
	}

	return &series, nil
}

// Create creates a new series from TMDB
func (c *SeriesCatalogClient) Create(ctx context.Context, tmdbID int) (*Series, error) {
	url := c.baseURL

	reqBody := CreateSeriesRequest{TmdbID: tmdbID}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, url, http.MethodPost, body, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create series: %w", err)
	}

	// Parse response
	var series Series
	if err := json.Unmarshal(responseBody, &series); err != nil {
		return nil, fmt.Errorf("failed to parse series response: %w", err)
	}

	return &series, nil
}

// ValidateSeries checks if a series exists in the catalog
func (c *SeriesCatalogClient) ValidateSeries(ctx context.Context, seriesID string) (bool, error) {
	_, err := c.Get(ctx, seriesID)
	if err != nil {
		// If we get an error, the series likely doesn't exist
		return false, nil
	}
	return true, nil
}
