package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
)

// GameHandler handles game catalog requests
type GameHandler struct {
	client clients.GameCatalogGetter
	log    httputil.Logger
}

// NewGameHandler creates a new GameHandler
func NewGameHandler(client clients.GameCatalogGetter, log httputil.Logger) *GameHandler {
	return &GameHandler{client: client, log: log}
}

// HandleSearch handles GET /games?q=...&page=...&limit=... requests
func (h *GameHandler) HandleSearch(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	query := request.QueryStringParameters["q"]
	if query == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing 'q' query parameter"), nil
	}

	page := 1
	if pageStr := request.QueryStringParameters["page"]; pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	limit := 20
	if limitStr := request.QueryStringParameters["limit"]; limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	result, err := h.client.Search(ctx, query, page, limit, locale)
	if err != nil {
		return h.serviceError("search games failed", err), nil
	}

	body, _ := json.Marshal(result)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleGet handles GET /games/{id} requests
func (h *GameHandler) HandleGet(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	gameID := request.PathParameters["id"]
	if gameID == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing game ID"), nil
	}

	game, err := h.client.Get(ctx, gameID, locale)
	if err != nil {
		return h.serviceError("get game failed", err), nil
	}

	body, _ := json.Marshal(game)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func (h *GameHandler) internalError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.InternalErrorResponseV2(h.log, msg, err)
}

func (h *GameHandler) serviceError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.ServiceErrorResponseV2(h.log, msg, err)
}
