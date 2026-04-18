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
	client *clients.SeriesCatalogClient
}

// NewSeriesHandler creates a new SeriesHandler
func NewSeriesHandler(client *clients.SeriesCatalogClient) *SeriesHandler {
	return &SeriesHandler{client: client}
}

// HandleSearch handles GET /series?q={query} requests
func (h *SeriesHandler) HandleSearch(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	query := request.QueryStringParameters["q"]
	if query == "" {
		return httputil.ErrorResponse(http.StatusBadRequest, "BAD_REQUEST", "missing 'q' query parameter"), nil
	}

	limit := 10
	if limitStr := request.QueryStringParameters["limit"]; limitStr != "" {
		if l, err := json.Number(limitStr).Int64(); err == nil && l > 0 {
			limit = int(l)
		}
	}

	result, err := h.client.Search(ctx, query, limit)
	if err != nil {
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", err.Error()), nil
	}

	body, err := json.Marshal(result)
	if err != nil {
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", err.Error()), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleGet handles GET /series/{id} requests
func (h *SeriesHandler) HandleGet(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	seriesID := request.PathParameters["id"]
	if seriesID == "" {
		return httputil.ErrorResponse(http.StatusBadRequest, "BAD_REQUEST", "missing series ID"), nil
	}

	series, err := h.client.Get(ctx, seriesID)
	if err != nil {
		return httputil.ErrorResponse(http.StatusNotFound, "NOT_FOUND", err.Error()), nil
	}

	body, err := json.Marshal(series)
	if err != nil {
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", err.Error()), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}
