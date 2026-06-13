package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

type GameCatalogClient struct {
	lambdaClient *sharedaws.LambdaClient
	serviceURL   string
}

func NewGameCatalogClient(lambdaClient *sharedaws.LambdaClient, serviceURL string) ports.CatalogClient {
	return &GameCatalogClient{lambdaClient: lambdaClient, serviceURL: serviceURL}
}

func (c *GameCatalogClient) MediaExists(ctx context.Context, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (bool, error) {
	if mediaType != valueobject.MediaTypeGame {
		return false, nil
	}

	body, err := c.lambdaClient.Invoke(ctx, c.serviceURL, "GET", "/validate", map[string]string{"mediaId": mediaId.String()}, nil, nil)
	if err != nil {
		if domainErr, ok := err.(*errors.DomainError); ok && domainErr.Code == "LAMBDA_ERROR" {
			return false, nil
		}
		return false, fmt.Errorf("validate game exists: %w", err)
	}

	var resp interface{}
	if err := json.Unmarshal(body, &resp); err != nil {
		return false, nil
	}
	return resp != nil, nil
}

type gameCatalogDTO struct {
	GameID      int      `json:"gameId"`
	Title       string   `json:"title"`
	CoverURL    string   `json:"coverUrl"`
	Genres      []string `json:"genres"`
	Overview    string   `json:"overview"`
	Description string   `json:"description"`
	ReleaseDate string   `json:"releaseDate"`
}

func (c *GameCatalogClient) GetMediaByIDs(ctx context.Context, ids []valueobject.MediaId, mediaType valueobject.MediaType, locale string) (map[string]ports.CatalogDTO, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if mediaType != valueobject.MediaTypeGame {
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
	body, err := c.lambdaClient.Invoke(ctx, c.serviceURL, "GET", "/games", map[string]string{"ids": strings.Join(idStrs, ",")}, nil, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to get games by IDs: %w", err)
	}

	var batchResp struct {
		Games []gameCatalogDTO `json:"games"`
	}
	if err := json.Unmarshal(body, &batchResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal batch games response: %w", err)
	}

	result := make(map[string]ports.CatalogDTO, len(batchResp.Games))
	for _, g := range batchResp.Games {
		overview := g.Overview
		if overview == "" {
			overview = g.Description
		}
		id := strconv.Itoa(g.GameID)
		result[id] = ports.CatalogDTO{TmdbID: g.GameID, Title: g.Title, PosterPath: g.CoverURL, Genres: g.Genres, Overview: overview, ReleaseDate: g.ReleaseDate}
	}
	return result, nil
}
