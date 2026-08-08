package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
)

// BookCatalogClient provides access to the Book Catalog service
type BookCatalogClient struct {
	lambdaClient *sharedaws.LambdaClient
	serviceURL   string
}

// NewBookCatalogClient creates a new BookCatalogClient
func NewBookCatalogClient(lambdaClient *sharedaws.LambdaClient, serviceURL string) *BookCatalogClient {
	return &BookCatalogClient{
		lambdaClient: lambdaClient,
		serviceURL:   serviceURL,
	}
}

// bookSearchResponse is the raw shape returned by the book-catalog /search
// endpoint. It mirrors the book-catalog SearchResponse DTO.
type bookSearchResponse struct {
	Items []Book `json:"items"`
	Query string `json:"query"`
	Count int    `json:"count"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

// Search searches for books in the catalog.
func (c *BookCatalogClient) Search(ctx context.Context, query string, page, limit int, locale string) (*BookSearchResponse, error) {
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
		return nil, fmt.Errorf("failed to call book catalog service: %w", err)
	}

	var rawResponse bookSearchResponse
	if err := json.Unmarshal(responseBody, &rawResponse); err != nil {
		return nil, fmt.Errorf("failed to parse book catalog response: %w", err)
	}

	return &BookSearchResponse{
		Items: rawResponse.Items,
		Query: rawResponse.Query,
		Count: rawResponse.Count,
		Page:  rawResponse.Page,
		Limit: rawResponse.Limit,
	}, nil
}

// Get retrieves a single book by its ID.
func (c *BookCatalogClient) Get(ctx context.Context, bookID string, locale string) (*Book, error) {
	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/"+bookID, nil, nil, buildLocaleHeaders(locale))
	if err != nil {
		return nil, fmt.Errorf("failed to get book: %w", err)
	}

	var book Book
	if err := json.Unmarshal(responseBody, &book); err != nil {
		return nil, fmt.Errorf("failed to parse book response: %w", err)
	}

	return &book, nil
}
