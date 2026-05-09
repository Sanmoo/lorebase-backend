package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
)

// RecommendationHandler handles recommendation-related requests
type RecommendationHandler struct {
	client              clients.RecommendationGetter
	seriesCatalogClient clients.SeriesCatalogGetter
	log                 httputil.Logger
}

// RecommendationResponse represents a recommendation with series details
type RecommendationResponse struct {
	SeriesID      string          `json:"seriesId"`
	RecommendedAt string          `json:"recommendedAt"`
	Reason        string          `json:"reason,omitempty"`
	Series        *clients.Series `json:"series,omitempty"`
}

// NewRecommendationHandler creates a new RecommendationHandler
func NewRecommendationHandler(client *clients.RecommendationClient, seriesCatalogClient *clients.SeriesCatalogClient, log httputil.Logger) *RecommendationHandler {
	return &RecommendationHandler{
		client:              client,
		seriesCatalogClient: seriesCatalogClient,
		log:                 log,
	}
}

// Handle handles GET /recommendation/next requests
func (h *RecommendationHandler) Handle(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		userID = request.RequestContext.Authorizer.JWT.Claims["sub"]
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if userID == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	recommendation, err := h.client.GetNextRecommendation(ctx, userID, authToken, locale)
	if err != nil {
		return h.serviceError("get recommendation failed", err), nil
	}

	response := RecommendationResponse{
		SeriesID:      recommendation.SeriesID,
		RecommendedAt: recommendation.RecommendedAt,
		Reason:        recommendation.Reason,
	}

	series, err := h.seriesCatalogClient.Get(ctx, recommendation.SeriesID, locale)
	if err == nil {
		response.Series = series
	}

	body, _ := json.Marshal(response)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func (h *RecommendationHandler) internalError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.InternalErrorResponseV2(h.log, msg, err)
}

func (h *RecommendationHandler) serviceError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.ServiceErrorResponseV2(h.log, msg, err)
}
