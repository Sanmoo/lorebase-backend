package handlers

import (
	"context"
	"encoding/json"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/recommendation/internal/application"
	"github.com/lorebase/lorebase-backend/recommendation/internal/clients"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/i18n"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
)

type RecommendationHandler struct {
	useCase application.RecommendationExecutor
	log     *logger.Logger
	bundle  *i18n.Bundle
}

func NewRecommendationHandler(userTrackingClient *clients.UserTrackingClient, log *logger.Logger, bundle *i18n.Bundle) *RecommendationHandler {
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
	// MediaId is the canonical identifier (works for any media type).
	MediaId string `json:"mediaId"`
	// MediaType identifies which catalog the MediaId refers to
	// (e.g. "SERIES", "GAME"). Empty for the legacy series-only path.
	MediaType string `json:"mediaType,omitempty"`
	// SeriesId is kept as an alias for backward compatibility with existing
	// series clients. It is only populated for series recommendations.
	SeriesId      string `json:"seriesId,omitempty"`
	RecommendedAt string `json:"recommendedAt"`
	Reason        string `json:"reason,omitempty"`
}

const (
	mediaTypeParam = "mediaType"
	gameMediaType  = "game"
	seriesResponse = "SERIES"
	gameResponse   = "GAME"
)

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

	mediaTypeParam := request.QueryStringParameters[mediaTypeParam]

	output, err := h.useCase.Execute(ctx, application.NextRecommendationInput{
		UserId:    userId,
		AuthToken: authToken,
		MediaType: mediaTypeParam,
	})
	if err != nil {
		h.log.Error("Failed to get recommendation", err, map[string]interface{}{"userId": userId})
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get recommendations"), nil
	}

	if output == nil {
		message := emptyListMessage(mediaTypeParam)
		return httputil.ErrorResponseV2(http.StatusNotFound, "NO_RECOMMENDATIONS", message), nil
	}

	locale := resolveLocale(request.Headers)

	reason := output.Reason
	if h.bundle != nil && reason != "" {
		reason = h.bundle.T(locale, reason)
	}

	response := RecommendationResponse{
		MediaId:       output.MediaId,
		MediaType:     output.MediaType,
		RecommendedAt: time.Now().UTC().Format(time.RFC3339),
		Reason:        reason,
	}
	if strings.EqualFold(strings.TrimSpace(output.MediaType), seriesResponse) {
		response.SeriesId = output.MediaId
	}

	body, _ := json.Marshal(response)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
	}, nil
}

func emptyListMessage(mediaTypeParam string) string {
	if strings.EqualFold(strings.TrimSpace(mediaTypeParam), gameMediaType) {
		return "No items found in your 'Want to Play' list"
	}
	return "No items found in your 'Want to Watch' list"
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
