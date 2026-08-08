package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

type BookCatalogClient struct {
	lambdaClient *sharedaws.LambdaClient
	serviceURL   string
}

func NewBookCatalogClient(lambdaClient *sharedaws.LambdaClient, serviceURL string) ports.CatalogClient {
	return &BookCatalogClient{lambdaClient: lambdaClient, serviceURL: serviceURL}
}

func (c *BookCatalogClient) MediaExists(ctx context.Context, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (bool, error) {
	if mediaType != valueobject.MediaTypeBook {
		return false, nil
	}

	body, err := c.lambdaClient.Invoke(ctx, c.serviceURL, "GET", "/validate", map[string]string{"mediaId": mediaId.String()}, nil, nil)
	if err != nil {
		if domainErr, ok := err.(*errors.DomainError); ok && domainErr.Code == "LAMBDA_ERROR" {
			return false, nil
		}
		return false, fmt.Errorf("validate book exists: %w", err)
	}

	var resp struct {
		Exists bool `json:"exists"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return false, nil
	}
	return resp.Exists, nil
}

type bookCatalogDTO struct {
	BookId        string `json:"bookId"`
	Title         string `json:"title"`
	CoverUrl      string `json:"coverUrl"`
	PublishedDate string `json:"publishedDate"`
	Description   string `json:"description"`
	Genre         string `json:"genre"`
}

func (c *BookCatalogClient) GetMediaByIDs(ctx context.Context, ids []valueobject.MediaId, mediaType valueobject.MediaType, locale string) (map[string]ports.CatalogDTO, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if mediaType != valueobject.MediaTypeBook {
		return map[string]ports.CatalogDTO{}, nil
	}
	if len(ids) > 200 {
		return nil, errors.NewValidation("ids", "too many ids, max 200")
	}

	idStrs := make([]string, len(ids))
	for i, id := range ids {
		idStrs[i] = id.String()
	}
	headers := map[string]string{}
	if locale != "" {
		headers["Accept-Language"] = locale
	}
	body, err := c.lambdaClient.Invoke(ctx, c.serviceURL, "GET", "/books", map[string]string{"ids": strings.Join(idStrs, ",")}, nil, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to get books by IDs: %w", err)
	}

	var batchResp struct {
		Books []bookCatalogDTO `json:"books"`
	}
	if err := json.Unmarshal(body, &batchResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal batch books response: %w", err)
	}

	result := make(map[string]ports.CatalogDTO, len(batchResp.Books))
	for _, b := range batchResp.Books {
		var genres []string
		if b.Genre != "" {
			genres = []string{b.Genre}
		}
		result[b.BookId] = ports.CatalogDTO{MediaId: b.BookId, Title: b.Title, PosterPath: b.CoverUrl, Genres: genres, Overview: b.Description, ReleaseDate: b.PublishedDate}
	}
	return result, nil
}
