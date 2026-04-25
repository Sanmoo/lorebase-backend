package handlers

import (
	"context"
	"encoding/json"
	"math/rand"
	"net/http"
	"time"

	"github.com/aws/aws-lambda-go/events"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
	"github.com/lorebase/lorebase-backend/recommendation/internal/clients"
)

// RecommendationResponse represents the response for a recommendation
type RecommendationResponse struct {
	SeriesId      string `json:"seriesId"`
	RecommendedAt string `json:"recommendedAt"`
}

// RecommendationHandler handles recommendation requests
type RecommendationHandler struct {
	userTrackingClient *clients.UserTrackingClient
	log                *logger.Logger
	randGen            *rand.Rand
}

// NewRecommendationHandler creates a new RecommendationHandler
func NewRecommendationHandler(userTrackingClient *clients.UserTrackingClient, log *logger.Logger) *RecommendationHandler {
	return &RecommendationHandler{
		userTrackingClient: userTrackingClient,
		log:                log,
		randGen:            rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// HandleNextRecommendation handles GET /recommendation/next
func (h *RecommendationHandler) HandleNextRecommendation(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// Get userId from authorizer context (set by main handler after JWT validation)
	userId := ""
	if request.RequestContext.Authorizer != nil {
		if uid, ok := request.RequestContext.Authorizer["userId"].(string); ok {
			userId = uid
		}
	}
	if userId == "" {
		return httputil.ErrorResponse(http.StatusBadRequest, "VALIDATION_ERROR", "userId is required"), nil
	}

	// Get auth token to forward to user-tracking
	authToken := ""
	if request.RequestContext.Authorizer != nil {
		if tok, ok := request.RequestContext.Authorizer["authToken"].(string); ok {
			authToken = tok
		}
	}

	h.log.Info("Getting next recommendation", map[string]interface{}{
		"userId": userId,
	})

	// Get the user's "Want to Watch" list
	seriesIds, err := h.userTrackingClient.GetWantToWatchList(ctx, userId, authToken)
	if err != nil {
		h.log.Error("Failed to get want to watch list", err, map[string]interface{}{
			"userId": userId,
		})
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get recommendations"), nil
	}

	// Check if the list is empty
	if len(seriesIds) == 0 {
		return httputil.ErrorResponse(http.StatusNotFound, "NO_RECOMMENDATIONS", "No series found in your 'Want to Watch' list"), nil
	}

	// Pick a random series from the list
	selectedIndex := h.randGen.Intn(len(seriesIds))
	selectedSeriesId := seriesIds[selectedIndex]

	h.log.Info("Selected recommendation", map[string]interface{}{
		"userId":   userId,
		"seriesId": selectedSeriesId,
		"total":    len(seriesIds),
	})

	// Build response
	response := RecommendationResponse{
		SeriesId:      selectedSeriesId,
		RecommendedAt: time.Now().UTC().Format(time.RFC3339),
	}

	body, err := json.Marshal(response)
	if err != nil {
		h.log.Error("Failed to encode response", err, nil)
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to encode response"), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
	}, nil
}
