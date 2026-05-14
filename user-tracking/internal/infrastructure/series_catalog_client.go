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

type SeriesCatalogClient struct {
	lambdaClient *aws.LambdaClient
	serviceURL   string
}

func NewSeriesCatalogClient(lambdaClient *aws.LambdaClient, serviceURL string) ports.CatalogClient {
	return &SeriesCatalogClient{lambdaClient: lambdaClient, serviceURL: serviceURL}
}

func (c *SeriesCatalogClient) MediaExists(ctx context.Context, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (bool, error) {
	if mediaType != valueobject.MediaTypeSeries {
		return false, nil
	}

	body, err := c.lambdaClient.Invoke(ctx, c.serviceURL, "GET", fmt.Sprintf("/%s", mediaId.String()), nil, nil, nil)
	if err != nil {
		if domainErr, ok := err.(*errors.DomainError); ok && domainErr.Code == "LAMBDA_ERROR" {
			return false, nil
		}
		return false, fmt.Errorf("validate series exists: %w", err)
	}

	var resp interface{}
	if err := json.Unmarshal(body, &resp); err != nil {
		return false, nil
	}
	return resp != nil, nil
}

func (c *SeriesCatalogClient) GetMediaByIDs(ctx context.Context, ids []valueobject.MediaId, mediaType valueobject.MediaType, locale string) (map[string]ports.CatalogDTO, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if mediaType != valueobject.MediaTypeSeries {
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
		return nil, fmt.Errorf("failed to get series by IDs: %w", err)
	}

	var batchResp struct {
		Series []ports.CatalogDTO `json:"series"`
	}
	if err := json.Unmarshal(body, &batchResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal batch series response: %w", err)
	}

	result := make(map[string]ports.CatalogDTO, len(batchResp.Series))
	for _, s := range batchResp.Series {
		result[strconv.Itoa(s.TmdbID)] = s
	}
	return result, nil
}
