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

// BookHandler handles book catalog requests
type BookHandler struct {
	client clients.BookCatalogGetter
	log    httputil.Logger
}

// NewBookHandler creates a new BookHandler
func NewBookHandler(client clients.BookCatalogGetter, log httputil.Logger) *BookHandler {
	return &BookHandler{client: client, log: log}
}

// HandleSearch handles GET /books?q=...&page=...&limit=... requests
func (h *BookHandler) HandleSearch(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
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
		return h.serviceError("search books failed", err), nil
	}

	body, _ := json.Marshal(result)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleGet handles GET /books/{id} requests
func (h *BookHandler) HandleGet(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	bookID := request.PathParameters["id"]
	if bookID == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing book ID"), nil
	}

	book, err := h.client.Get(ctx, bookID, locale)
	if err != nil {
		return h.serviceError("get book failed", err), nil
	}

	body, _ := json.Marshal(book)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func (h *BookHandler) internalError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.InternalErrorResponseV2(h.log, msg, err)
}

func (h *BookHandler) serviceError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.ServiceErrorResponseV2(h.log, msg, err)
}
