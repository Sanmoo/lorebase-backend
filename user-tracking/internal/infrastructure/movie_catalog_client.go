package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

type MovieCatalogClient struct {
	lambdaClient *aws.LambdaClient
	serviceURL   string
}

func NewMovieCatalogClient(lambdaClient *aws.LambdaClient, serviceURL string) ports.CatalogClient {
	return &MovieCatalogClient{lambdaClient: lambdaClient, serviceURL: serviceURL}
}

func (c *MovieCatalogClient) MediaExists(ctx context.Context, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (bool, error) {
	if mediaType != valueobject.MediaTypeMovie {
		return false, nil
	}

	queryParams := map[string]string{"mediaId": mediaId.String()}
	body, err := c.lambdaClient.Invoke(ctx, c.serviceURL, "GET", "/validate", queryParams, nil, nil)
	if err != nil {
		if domainErr, ok := err.(*errors.DomainError); ok && domainErr.Code == "LAMBDA_ERROR" {
			return false, nil
		}
		return false, fmt.Errorf("validate movie exists: %w", err)
	}

	var resp interface{}
	if err := json.Unmarshal(body, &resp); err != nil {
		return false, nil
	}
	return resp != nil, nil
}

func (c *MovieCatalogClient) GetMediaByIDs(ctx context.Context, ids []valueobject.MediaId, mediaType valueobject.MediaType, locale string) (map[string]ports.CatalogDTO, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if mediaType != valueobject.MediaTypeMovie {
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
	queryParams := map[string]string{"ids": strings.Join(idStrs, ",")}

	body, err := c.lambdaClient.Invoke(ctx, c.serviceURL, "GET", "/series", queryParams, nil, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to get movies by IDs: %w", err)
	}

	var batchResp struct {
		Movies []ports.CatalogDTO `json:"movies"`
	}
	if err := json.Unmarshal(body, &batchResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal batch movies response: %w", err)
	}

	result := make(map[string]ports.CatalogDTO, len(batchResp.Movies))
	for _, m := range batchResp.Movies {
		result[strconv.Itoa(m.TmdbID)] = m
	}
	return result, nil
}
