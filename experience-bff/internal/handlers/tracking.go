package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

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
func (h *TrackingHandler) HandleList(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		userID = request.RequestContext.Authorizer.JWT.Claims["sub"]
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if userID == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	if sortBy, present := request.QueryStringParameters["sortBy"]; present && sortBy == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "sortBy must be rating when provided"), nil
	}

	status := request.QueryStringParameters["status"]
	mediaType := request.QueryStringParameters["mediaType"]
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

	includeMedia := request.QueryStringParameters["includeMedia"] == "true"
	result, err := h.client.ListTracking(ctx, userID, status, mediaType, page, pageSize, authToken, locale, clients.ListTrackingOptions{
		IncludeMedia: includeMedia,
		SortBy:       request.QueryStringParameters["sortBy"],
		Cursor:       request.QueryStringParameters["cursor"],
	})
	if err != nil {
		return h.serviceError("list tracking failed", err), nil
	}

	body, _ := json.Marshal(result)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleGet handles GET /tracking/{id}?mediaType={type} requests
func (h *TrackingHandler) HandleGet(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		userID = request.RequestContext.Authorizer.JWT.Claims["sub"]
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if userID == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	mediaID := request.PathParameters["id"]
	if mediaID == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing media ID"), nil
	}

	mediaType := request.QueryStringParameters["mediaType"]
	tracking, err := h.client.GetTracking(ctx, userID, mediaID, mediaType, authToken, locale)
	if err != nil {
		return h.serviceError("get tracking failed", err), nil
	}

	body, _ := json.Marshal(tracking)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// CreateTrackingRequest represents a request to create tracking
type CreateTrackingRequest struct {
	MediaId          string   `json:"mediaId"`
	MediaType        string   `json:"mediaType"`
	Status           string   `json:"status"`
	SelectedPlatform *string  `json:"selectedPlatform,omitempty"`
	HoursPlayed      *float64 `json:"hoursPlayed,omitempty"`
	Rating           *int     `json:"rating,omitempty"`
	Review           *string  `json:"review,omitempty"`
	SeriesRating     *int     `json:"seriesRating,omitempty"`
	SeriesReview     *string  `json:"seriesReview,omitempty"`
}

// HandleCreate handles POST /tracking requests
func (h *TrackingHandler) HandleCreate(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		userID = request.RequestContext.Authorizer.JWT.Claims["sub"]
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if userID == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	var req CreateTrackingRequest
	if err := json.Unmarshal([]byte(request.Body), &req); err != nil {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "Invalid request body"), nil
	}

	if req.MediaId == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing mediaId"), nil
	}
	if req.MediaType == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing mediaType"), nil
	}
	if req.Status == "" {
		switch {
		case strings.EqualFold(req.MediaType, "game"):
			req.Status = "WANT_TO_PLAY"
		case strings.EqualFold(req.MediaType, "book"):
			req.Status = "WANT_TO_READ"
		default:
			req.Status = "WANT_TO_WATCH"
		}
	}

	// Merge rating/review: prefer modern field names, fall back to legacy aliases.
	rating := req.Rating
	if rating == nil {
		rating = req.SeriesRating
	}
	review := req.Review
	if review == nil {
		review = req.SeriesReview
	}

	tracking, err := h.client.StartTracking(ctx, userID, req.MediaId, req.MediaType, req.Status, req.SelectedPlatform, req.HoursPlayed, rating, review, authToken, locale)
	if err != nil {
		return h.serviceError("start tracking failed", err), nil
	}

	body, _ := json.Marshal(tracking)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusCreated,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// UpdateTrackingRequest represents a partial update to tracking
type UpdateTrackingRequest struct {
	MediaType        *string                `json:"mediaType,omitempty"`
	Status           *string                `json:"status,omitempty"`
	Rating           *int                   `json:"rating,omitempty"`
	SeriesRating     *int                   `json:"seriesRating,omitempty"`
	Review           *string                `json:"review,omitempty"`
	SeriesReview     *string                `json:"seriesReview,omitempty"`
	SelectedPlatform *string                `json:"selectedPlatform,omitempty"`
	HoursPlayed      *float64               `json:"hoursPlayed,omitempty"`
	SeasonRatings    []clients.SeasonRating `json:"seasonRatings,omitempty"`
}

// HandleUpdate handles PUT /tracking/{id} requests
func (h *TrackingHandler) HandleUpdate(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		userID = request.RequestContext.Authorizer.JWT.Claims["sub"]
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if userID == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	mediaID := request.PathParameters["id"]
	if mediaID == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing media ID"), nil
	}

	var req UpdateTrackingRequest
	if err := json.Unmarshal([]byte(request.Body), &req); err != nil {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "Invalid request body"), nil
	}

	// Merge rating/review: prefer modern field names, fall back to legacy aliases.
	rating := req.Rating
	if rating == nil {
		rating = req.SeriesRating
	}
	review := req.Review
	if review == nil {
		review = req.SeriesReview
	}

	updateReq := clients.UpdateProgressRequest{
		MediaType:        req.MediaType,
		Status:           req.Status,
		Rating:           rating,
		Review:           review,
		SelectedPlatform: req.SelectedPlatform,
		HoursPlayed:      req.HoursPlayed,
		SeasonRatings:    req.SeasonRatings,
	}
	// For series and movies, mirror `rating`/`review` into the legacy
	// `seriesRating`/`seriesReview` aliases so existing clients keep working.
	if req.MediaType == nil || !strings.EqualFold(*req.MediaType, "game") {
		updateReq.SeriesRating = rating
		updateReq.SeriesReview = review
	}

	tracking, err := h.client.UpdateProgress(ctx, userID, mediaID, updateReq, authToken, locale)
	if err != nil {
		return h.serviceError("update tracking failed", err), nil
	}

	body, _ := json.Marshal(tracking)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleDelete handles DELETE /tracking/{id}?mediaType=... requests
func (h *TrackingHandler) HandleDelete(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		userID = request.RequestContext.Authorizer.JWT.Claims["sub"]
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if userID == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	mediaID := request.PathParameters["id"]
	if mediaID == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing media ID"), nil
	}

	mediaType := request.QueryStringParameters["mediaType"]
	if err := h.client.DeleteTracking(ctx, userID, mediaID, mediaType, authToken, locale); err != nil {
		return h.serviceError("delete tracking failed", err), nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusNoContent,
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func (h *TrackingHandler) internalError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.InternalErrorResponseV2(h.log, msg, err)
}

func (h *TrackingHandler) serviceError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.ServiceErrorResponseV2(h.log, msg, err)
}
