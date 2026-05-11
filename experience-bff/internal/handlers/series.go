package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
)

// SeriesHandler handles series-related requests
type SeriesHandler struct {
	client clients.SeriesCatalogGetter
	log    httputil.Logger
}

// NewSeriesHandler creates a new SeriesHandler
func NewSeriesHandler(client *clients.SeriesCatalogClient, log httputil.Logger) *SeriesHandler {
	return &SeriesHandler{client: client, log: log}
}

// HandleSearch handles GET /series?q={query} requests
func (h *SeriesHandler) HandleSearch(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	query := request.QueryStringParameters["q"]
	if query == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing 'q' query parameter"), nil
	}

	limit := 10
	if limitStr := request.QueryStringParameters["limit"]; limitStr != "" {
		if l, err := json.Number(limitStr).Int64(); err == nil && l > 0 {
			limit = int(l)
		}
	}

	result, err := h.client.Search(ctx, query, limit, locale)
	if err != nil {
		return h.serviceError("search series failed", err), nil
	}

	body, _ := json.Marshal(result)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleGet handles GET /series/{id} requests
func (h *SeriesHandler) HandleGet(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	seriesID := request.PathParameters["id"]
	if seriesID == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing series ID"), nil
	}

	series, err := h.client.Get(ctx, seriesID, locale)
	if err != nil {
		return h.serviceError("get series failed", err), nil
	}

	body, _ := json.Marshal(series)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func (h *SeriesHandler) internalError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.InternalErrorResponseV2(h.log, msg, err)
}

func (h *SeriesHandler) serviceError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.ServiceErrorResponseV2(h.log, msg, err)
}
