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
	"github.com/lorebase/lorebase-backend/recommendation/locales"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/i18n"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
)

type RecommendationHandler struct {
	useCase application.RecommendationExecutor
	log     *logger.Logger
	bundle  *i18n.Bundle
}

func NewRecommendationHandler(userTrackingClient *clients.UserTrackingClient, log *logger.Logger) *RecommendationHandler {
	bundle, err := i18n.New(locales.FS, "*.json")
	if err != nil {
		log.Error("failed to load i18n bundle", err, nil)
		bundle = nil
	}
	return &RecommendationHandler{
		useCase: application.NewRecommendationUseCase(
			userTrackingClient,
			rand.New(rand.NewSource(time.Now().UnixNano())),
		),
		log:    log,
		bundle: bundle,
	}
}

type RecommendationResponse struct {
	SeriesId      string `json:"seriesId"`
	RecommendedAt string `json:"recommendedAt"`
	Reason        string `json:"reason,omitempty"`
}

func (h *RecommendationHandler) HandleNextRecommendation(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	userId := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		userId = request.RequestContext.Authorizer.JWT.Claims["userId"]
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if userId == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "userId is required"), nil
	}

	output, err := h.useCase.Execute(ctx, application.NextRecommendationInput{
		UserId:    userId,
		AuthToken: authToken,
	})
	if err != nil {
		h.log.Error("Failed to get recommendation", err, map[string]interface{}{"userId": userId})
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get recommendations"), nil
	}

	if output == nil {
		return httputil.ErrorResponseV2(http.StatusNotFound, "NO_RECOMMENDATIONS", "No series found in your 'Want to Watch' list"), nil
	}

	locale := resolveLocale(request.Headers)

	reason := output.Reason
	if h.bundle != nil && reason != "" {
		reason = h.bundle.T(locale, reason)
	}

	response := RecommendationResponse{
		SeriesId:      output.SeriesId,
		RecommendedAt: time.Now().UTC().Format(time.RFC3339),
		Reason:        reason,
	}

	body, _ := json.Marshal(response)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
	}, nil
}

func resolveLocale(headers map[string]string) string {
	if headers == nil {
		return "pt-BR"
	}
	locale := headers["accept-language"]
	if locale == "" {
		locale = headers["Accept-Language"]
	}
	if locale == "" {
		return "pt-BR"
	}
	return i18n.ParseAcceptLanguage(locale, "pt-BR", "pt-BR", "en-US", "es")
}
