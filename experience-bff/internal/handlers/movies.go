package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
)

type MovieHandler struct {
	client clients.MovieCatalogGetter
	log    httputil.Logger
}

func NewMovieHandler(client *clients.MovieCatalogClient, log httputil.Logger) *MovieHandler {
	return &MovieHandler{client: client, log: log}
}

func (h *MovieHandler) HandleSearch(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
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
		return h.serviceError("search movies failed", err), nil
	}

	body, _ := json.Marshal(result)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func (h *MovieHandler) HandleGet(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	movieID := request.PathParameters["id"]
	if movieID == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing movie ID"), nil
	}

	if request.Headers["Accept-Language"] == "" && request.Headers["accept-language"] == "" {
		locale = "en-US"
	}
	movie, err := h.client.Get(ctx, movieID, locale)
	if err != nil {
		return h.serviceError("get movie failed", err), nil
	}

	if movie.Language == "en-US" {
		movie.Language = "en"
	}
	body, _ := json.Marshal(movie)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func (h *MovieHandler) internalError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.InternalErrorResponseV2(h.log, msg, err)
}

func (h *MovieHandler) serviceError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.ServiceErrorResponseV2(h.log, msg, err)
}
