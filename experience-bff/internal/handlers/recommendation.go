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
	SeriesID      string         `json:"seriesId"`
	RecommendedAt string         `json:"recommendedAt"`
	Reason        string         `json:"reason,omitempty"`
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
func (h *RecommendationHandler) Handle(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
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

	recommendation, err := h.client.GetNextRecommendation(ctx, userID, authToken)
	if err != nil {
		return h.serviceError("get recommendation failed", err), nil
	}

	response := RecommendationResponse{
		SeriesID:      recommendation.SeriesID,
		RecommendedAt: recommendation.RecommendedAt,
		Reason:        recommendation.Reason,
	}

	series, err := h.seriesCatalogClient.Get(ctx, recommendation.SeriesID)
	if err == nil {
		response.Series = series
	}

	body, err := json.Marshal(response)
	if err != nil {
		return h.internalError("marshal recommendation failed", err), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func (h *RecommendationHandler) internalError(msg string, err error) events.APIGatewayProxyResponse {
	return httputil.InternalErrorResponse(h.log, msg, err)
}

func (h *RecommendationHandler) serviceError(msg string, err error) events.APIGatewayProxyResponse {
	return httputil.ServiceErrorResponse(h.log, msg, err)
}
