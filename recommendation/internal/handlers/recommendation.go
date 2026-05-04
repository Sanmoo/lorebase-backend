package handlers

import (
	"context"
	"encoding/json"
	"math/rand"
	"net/http"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/recommendation/internal/application"
	"github.com/lorebase/lorebase-backend/recommendation/internal/clients"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
)

type RecommendationHandler struct {
	useCase application.RecommendationExecutor
	log     *logger.Logger
}

func NewRecommendationHandler(userTrackingClient *clients.UserTrackingClient, log *logger.Logger) *RecommendationHandler {
	return &RecommendationHandler{
		useCase: application.NewRecommendationUseCase(
			userTrackingClient,
			rand.New(rand.NewSource(time.Now().UnixNano())),
		),
		log: log,
	}
}

type RecommendationResponse struct {
	SeriesId      string `json:"seriesId"`
	RecommendedAt string `json:"recommendedAt"`
}

func (h *RecommendationHandler) HandleNextRecommendation(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userId := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil {
		if uid, ok := request.RequestContext.Authorizer["userId"].(string); ok {
			userId = uid
		}
		if tok, ok := request.RequestContext.Authorizer["authToken"].(string); ok {
			authToken = tok
		}
	}
	if userId == "" {
		return httputil.ErrorResponse(http.StatusBadRequest, "VALIDATION_ERROR", "userId is required"), nil
	}

	output, err := h.useCase.Execute(ctx, application.NextRecommendationInput{
		UserId:    userId,
		AuthToken: authToken,
	})
	if err != nil {
		h.log.Error("Failed to get recommendation", err, map[string]interface{}{"userId": userId})
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get recommendations"), nil
	}

	if output == nil {
		return httputil.ErrorResponse(http.StatusNotFound, "NO_RECOMMENDATIONS", "No series found in your 'Want to Watch' list"), nil
	}

	response := RecommendationResponse{
		SeriesId:      output.SeriesId,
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
