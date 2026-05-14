package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
)

type MovieCatalogClient struct {
	lambdaClient *sharedaws.LambdaClient
	serviceURL   string
}

func NewMovieCatalogClient(lambdaClient *sharedaws.LambdaClient, serviceURL string) *MovieCatalogClient {
	return &MovieCatalogClient{lambdaClient: lambdaClient, serviceURL: serviceURL}
}

type movieSearchResult struct {
	TmdbID      json.Number `json:"tmdbId"`
	Title       string      `json:"title"`
	Overview    string      `json:"overview,omitempty"`
	PosterPath  string      `json:"posterPath,omitempty"`
	ReleaseDate string      `json:"releaseDate,omitempty"`
	VoteAverage float64     `json:"voteAverage,omitempty"`
	VoteCount   int         `json:"voteCount,omitempty"`
	Popularity  float64     `json:"popularity,omitempty"`
}

type movieSearchResponse struct {
	Items []movieSearchResult `json:"items"`
	Query string              `json:"query"`
	Count int                 `json:"count"`
}

func (c *MovieCatalogClient) Search(ctx context.Context, query string, limit int, locale string) (*SearchResponse, error) {
	queryParams := map[string]string{
		"q": query,
	}
	if limit > 0 {
		queryParams["limit"] = strconv.Itoa(limit)
	}
	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/search", queryParams, nil, buildLocaleHeaders(locale))
	if err != nil {
		return nil, fmt.Errorf("failed to call movie catalog service: %w", err)
	}

	var rawResponse movieSearchResponse
	if err := json.Unmarshal(responseBody, &rawResponse); err != nil {
		return nil, fmt.Errorf("failed to parse movie catalog response: %w", err)
	}

	response := &SearchResponse{
		Items: make([]SearchResult, len(rawResponse.Items)),
		Query: rawResponse.Query,
		Count: rawResponse.Count,
	}
	for i, item := range rawResponse.Items {
		tid, _ := strconv.Atoi(string(item.TmdbID))
		response.Items[i] = SearchResult{
			TmdbID:       tid,
			Title:        item.Title,
			Overview:     item.Overview,
			PosterPath:   item.PosterPath,
			FirstAirDate: item.ReleaseDate,
			VoteAverage:  item.VoteAverage,
			VoteCount:    item.VoteCount,
			Popularity:   item.Popularity,
		}
	}

	return response, nil
}

func (c *MovieCatalogClient) Get(ctx context.Context, movieID string, locale string) (*Movie, error) {
	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/"+movieID, nil, nil, buildLocaleHeaders(locale))
	if err != nil {
		return nil, fmt.Errorf("failed to get movie: %w", err)
	}

	var movie Movie
	if err := json.Unmarshal(responseBody, &movie); err != nil {
		return nil, fmt.Errorf("failed to parse movie response: %w", err)
	}

	return &movie, nil
}
