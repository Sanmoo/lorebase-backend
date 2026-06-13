package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
)

// GameCatalogClient provides access to the Game Catalog service
type GameCatalogClient struct {
	lambdaClient *sharedaws.LambdaClient
	serviceURL   string
}

// NewGameCatalogClient creates a new GameCatalogClient
func NewGameCatalogClient(lambdaClient *sharedaws.LambdaClient, serviceURL string) *GameCatalogClient {
	return &GameCatalogClient{
		lambdaClient: lambdaClient,
		serviceURL:   serviceURL,
	}
}

// gameSearchResponse is the raw shape returned by the game-catalog /search
// endpoint. It mirrors the game-catalog SearchResponse DTO.
type gameSearchResponse struct {
	Items []Game `json:"items"`
	Query string `json:"query"`
	Count int    `json:"count"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

// Search searches for games in the catalog.
func (c *GameCatalogClient) Search(ctx context.Context, query string, page, limit int, locale string) (*SearchResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	queryParams := map[string]string{
		"q":     query,
		"page":  strconv.Itoa(page),
		"limit": strconv.Itoa(limit),
	}
	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/search", queryParams, nil, buildLocaleHeaders(locale))
	if err != nil {
		return nil, fmt.Errorf("failed to call game catalog service: %w", err)
	}

	var rawResponse gameSearchResponse
	if err := json.Unmarshal(responseBody, &rawResponse); err != nil {
		return nil, fmt.Errorf("failed to parse game catalog response: %w", err)
	}

	response := &SearchResponse{
		Items: make([]SearchResult, 0, len(rawResponse.Items)),
		Query: rawResponse.Query,
		Count: rawResponse.Count,
		Page:  rawResponse.Page,
		Limit: rawResponse.Limit,
	}
	for _, item := range rawResponse.Items {
		response.Items = append(response.Items, SearchResult{
			Title:        item.Title,
			Overview:     item.Summary,
			FirstAirDate: item.ReleaseDate,
		})
	}

	return response, nil
}

// Get retrieves a single game by its ID.
func (c *GameCatalogClient) Get(ctx context.Context, gameID string, locale string) (*Game, error) {
	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/"+gameID, nil, nil, buildLocaleHeaders(locale))
	if err != nil {
		return nil, fmt.Errorf("failed to get game: %w", err)
	}

	var game Game
	if err := json.Unmarshal(responseBody, &game); err != nil {
		return nil, fmt.Errorf("failed to parse game response: %w", err)
	}

	return &game, nil
}
