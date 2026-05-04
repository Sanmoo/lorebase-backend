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

// TrackingHandler handles tracking-related requests
type TrackingHandler struct {
	client clients.UserTrackingOperator
	log    httputil.Logger
}

// NewTrackingHandler creates a new TrackingHandler
func NewTrackingHandler(client *clients.UserTrackingClient, log httputil.Logger) *TrackingHandler {
	return &TrackingHandler{client: client, log: log}
}

// HandleList handles GET /tracking?status={status} requests
func (h *TrackingHandler) HandleList(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil {
		if uid, ok := request.RequestContext.Authorizer["userId"].(string); ok {
			userID = uid
		}
		if tok, ok := request.RequestContext.Authorizer["authToken"].(string); ok {
			authToken = tok
		}
	}
	if userID == "" {
		return httputil.ErrorResponse(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	status := request.QueryStringParameters["status"]
	page := 1
	pageSize := 10

	if pageStr := request.QueryStringParameters["page"]; pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if pageSizeStr := request.QueryStringParameters["pageSize"]; pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 {
			pageSize = ps
		}
	}

	result, err := h.client.ListTracking(ctx, userID, status, page, pageSize, authToken)
	if err != nil {
		return h.serviceError("list tracking failed", err), nil
	}

	body, err := json.Marshal(result)
	if err != nil {
		return h.internalError("marshal tracking list failed", err), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// CreateTrackingRequest represents a request to create tracking
type CreateTrackingRequest struct {
	SeriesID string `json:"seriesId"`
	Status   string `json:"status"`
}

// HandleCreate handles POST /tracking requests
func (h *TrackingHandler) HandleCreate(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil {
		if uid, ok := request.RequestContext.Authorizer["userId"].(string); ok {
			userID = uid
		}
		if tok, ok := request.RequestContext.Authorizer["authToken"].(string); ok {
			authToken = tok
		}
	}
	if userID == "" {
		return httputil.ErrorResponse(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	var req CreateTrackingRequest
	if err := json.Unmarshal([]byte(request.Body), &req); err != nil {
		return httputil.ErrorResponse(http.StatusBadRequest, "BAD_REQUEST", "Invalid request body"), nil
	}

	if req.SeriesID == "" {
		return httputil.ErrorResponse(http.StatusBadRequest, "BAD_REQUEST", "missing seriesId"), nil
	}
	if req.Status == "" {
		req.Status = "WANT_TO_WATCH"
	}

	tracking, err := h.client.StartTracking(ctx, userID, req.SeriesID, req.Status, authToken)
	if err != nil {
		return h.serviceError("start tracking failed", err), nil
	}

	body, err := json.Marshal(tracking)
	if err != nil {
		return h.internalError("marshal tracking failed", err), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusCreated,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// UpdateTrackingRequest represents a partial update to tracking
type UpdateTrackingRequest struct {
	Status        *string                 `json:"status,omitempty"`
	SeriesRating  *int                    `json:"seriesRating,omitempty"`
	SeriesReview  *string                 `json:"seriesReview,omitempty"`
	SeasonRatings []clients.SeasonRating  `json:"seasonRatings,omitempty"`
}

// HandleUpdate handles PUT /tracking/{id} requests
func (h *TrackingHandler) HandleUpdate(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil {
		if uid, ok := request.RequestContext.Authorizer["userId"].(string); ok {
			userID = uid
		}
		if tok, ok := request.RequestContext.Authorizer["authToken"].(string); ok {
			authToken = tok
		}
	}
	if userID == "" {
		return httputil.ErrorResponse(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	seriesID := request.PathParameters["id"]
	if seriesID == "" {
		return httputil.ErrorResponse(http.StatusBadRequest, "BAD_REQUEST", "missing series ID"), nil
	}

	var req UpdateTrackingRequest
	if err := json.Unmarshal([]byte(request.Body), &req); err != nil {
		return httputil.ErrorResponse(http.StatusBadRequest, "BAD_REQUEST", "Invalid request body"), nil
	}

	updateReq := clients.UpdateProgressRequest{
		Status:        req.Status,
		SeriesRating:  req.SeriesRating,
		SeriesReview:  req.SeriesReview,
		SeasonRatings: req.SeasonRatings,
	}

	tracking, err := h.client.UpdateProgress(ctx, userID, seriesID, updateReq, authToken)
	if err != nil {
		return h.serviceError("update tracking failed", err), nil
	}

	body, err := json.Marshal(tracking)
	if err != nil {
		return h.internalError("marshal updated tracking failed", err), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleDelete handles DELETE /tracking/{id} requests
func (h *TrackingHandler) HandleDelete(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil {
		if uid, ok := request.RequestContext.Authorizer["userId"].(string); ok {
			userID = uid
		}
		if tok, ok := request.RequestContext.Authorizer["authToken"].(string); ok {
			authToken = tok
		}
	}
	if userID == "" {
		return httputil.ErrorResponse(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	seriesID := request.PathParameters["id"]
	if seriesID == "" {
		return httputil.ErrorResponse(http.StatusBadRequest, "BAD_REQUEST", "missing series ID"), nil
	}

	if err := h.client.DeleteTracking(ctx, userID, seriesID, authToken); err != nil {
		return h.serviceError("delete tracking failed", err), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusNoContent,
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func (h *TrackingHandler) internalError(msg string, err error) events.APIGatewayProxyResponse {
	return httputil.InternalErrorResponse(h.log, msg, err)
}

func (h *TrackingHandler) serviceError(msg string, err error) events.APIGatewayProxyResponse {
	return httputil.ServiceErrorResponse(h.log, msg, err)
}
