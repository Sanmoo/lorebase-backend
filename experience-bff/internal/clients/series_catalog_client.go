package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
)

// SeriesCatalogClient provides access to the Series Catalog service
type SeriesCatalogClient struct {
	lambdaClient *sharedaws.LambdaClient
	serviceURL   string
}

// EpisodeAirInfo represents information about an episode that aired or will air
type EpisodeAirInfo struct {
	AirDate       string `json:"airDate,omitempty"`
	EpisodeNumber int    `json:"episodeNumber,omitempty"`
	SeasonNumber  int    `json:"seasonNumber,omitempty"`
	Name          string `json:"name,omitempty"`
	Overview      string `json:"overview,omitempty"`
}

// Series represents a series in the catalog
type Series struct {
	SeriesID         string          `json:"seriesId"`
	TmdbID           int             `json:"tmdbId"`
	Title            string          `json:"title"`
	Overview         string          `json:"overview"`
	PosterPath       string          `json:"posterPath,omitempty"`
	BackdropPath     string          `json:"backdropPath,omitempty"`
	FirstAirDate     string          `json:"firstAirDate,omitempty"`
	Genres           []string        `json:"genres,omitempty"`
	Networks         []string        `json:"networks,omitempty"`
	SeasonCount      int             `json:"seasonCount"`
	Status           string          `json:"status,omitempty"`
	CreatedAt        string          `json:"createdAt"`
	VoteAverage      float64         `json:"voteAverage,omitempty"`
	VoteCount        int             `json:"voteCount,omitempty"`
	Popularity       float64         `json:"popularity,omitempty"`
	OriginCountry    []string        `json:"originCountry,omitempty"`
	EpisodeRunTime   []int           `json:"episodeRunTime,omitempty"`
	NumberOfEpisodes int             `json:"numberOfEpisodes,omitempty"`
	CreatedBy        []string        `json:"createdBy,omitempty"`
	Type             string          `json:"type,omitempty"`
	LastEpisodeToAir *EpisodeAirInfo `json:"lastEpisodeToAir,omitempty"`
	NextEpisodeToAir *EpisodeAirInfo `json:"nextEpisodeToAir,omitempty"`
}

// SearchResult represents a search result from TMDB
type SearchResult struct {
	TmdbID        int      `json:"tmdbId"`
	Title         string   `json:"title"`
	Overview      string   `json:"overview"`
	PosterPath    string   `json:"posterPath,omitempty"`
	FirstAirDate  string   `json:"firstAirDate,omitempty"`
	Genres        []string `json:"genres,omitempty"`
	Networks      []string `json:"networks,omitempty"`
	SeasonCount   int      `json:"seasonCount"`
	VoteAverage   float64  `json:"voteAverage,omitempty"`
	VoteCount     int      `json:"voteCount,omitempty"`
	Popularity    float64  `json:"popularity,omitempty"`
	OriginCountry []string `json:"originCountry,omitempty"`
}

// SearchResponse represents the response from a search query
type SearchResponse struct {
	Items []SearchResult `json:"items"`
	Query string         `json:"query"`
	Count int            `json:"count"`
	Page  int            `json:"page,omitempty"`
	Limit int            `json:"limit,omitempty"`
}

// NewSeriesCatalogClient creates a new SeriesCatalogClient
func NewSeriesCatalogClient(lambdaClient *sharedaws.LambdaClient, serviceURL string) *SeriesCatalogClient {
	return &SeriesCatalogClient{
		lambdaClient: lambdaClient,
		serviceURL:   serviceURL,
	}
}

func buildLocaleHeaders(locale string) map[string]string {
	if locale == "" {
		return nil
	}
	return map[string]string{"Accept-Language": locale}
}

// Search searches for series in the catalog using TMDB
func (c *SeriesCatalogClient) Search(ctx context.Context, query string, limit int, locale string) (*SearchResponse, error) {
	queryParams := map[string]string{
		"q": query,
	}
	if limit > 0 {
		queryParams["limit"] = strconv.Itoa(limit)
	}
	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/search", queryParams, nil, buildLocaleHeaders(locale))
	if err != nil {
		return nil, fmt.Errorf("failed to call series catalog service: %w", err)
	}

	var response SearchResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse series catalog response: %w", err)
	}

	return &response, nil
}

// Get retrieves a series by its ID
func (c *SeriesCatalogClient) Get(ctx context.Context, seriesID string, locale string) (*Series, error) {
	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/"+seriesID, nil, nil, buildLocaleHeaders(locale))
	if err != nil {
		return nil, fmt.Errorf("failed to get series: %w", err)
	}

	var series Series
	if err := json.Unmarshal(responseBody, &series); err != nil {
		return nil, fmt.Errorf("failed to parse series response: %w", err)
	}

	return &series, nil
}

// ValidateSeries checks if a series exists in the catalog
func (c *SeriesCatalogClient) ValidateSeries(ctx context.Context, seriesID string, locale string) (bool, error) {
	_, err := c.Get(ctx, seriesID, locale)
	if err != nil {
		return false, nil
	}
	return true, nil
}
