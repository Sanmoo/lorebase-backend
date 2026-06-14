package application

import (
	"context"
	"math/rand"
	"strings"

	"github.com/lorebase/lorebase-backend/recommendation/internal/clients"
)

const (
	seriesStatus = "WANT_TO_WATCH"
	gameStatus   = "WANT_TO_PLAY"
	gameMedia    = "GAME"
	seriesMedia  = "SERIES"
	reasonKey    = "reason.from_watchlist"
)

type RecommendationUseCase struct {
	userTrackingClient clients.UserTrackingGetter
	randGen            *rand.Rand
}

func NewRecommendationUseCase(client clients.UserTrackingGetter, randGen *rand.Rand) *RecommendationUseCase {
	return &RecommendationUseCase{
		userTrackingClient: client,
		randGen:            randGen,
	}
}

type RecommendationExecutor interface {
	Execute(ctx context.Context, input NextRecommendationInput) (*NextRecommendationOutput, error)
}

type NextRecommendationInput struct {
	UserId    string
	AuthToken string
	// MediaType selects the watchlist the recommendation is drawn from. The
	// empty value (default) keeps the legacy "any media" behavior; "game"
	// (case-insensitive) routes the lookup to WANT_TO_PLAY entries.
	MediaType string
}

type NextRecommendationOutput struct {
	MediaId   string
	MediaType string
	Reason    string
}

func (uc *RecommendationUseCase) Execute(ctx context.Context, input NextRecommendationInput) (*NextRecommendationOutput, error) {
	mediaType, status, resolvedType := resolveMediaSelection(input.MediaType)

	mediaIds, err := uc.userTrackingClient.GetListByStatus(ctx, input.UserId, mediaType, status, input.AuthToken)
	if err != nil {
		return nil, err
	}

	if len(mediaIds) == 0 {
		return nil, nil
	}

	selectedIndex := uc.randGen.Intn(len(mediaIds))

	return &NextRecommendationOutput{
		MediaId:   mediaIds[selectedIndex],
		MediaType: resolvedType,
		Reason:    reasonKey,
	}, nil
}

// resolveMediaSelection translates the caller-supplied MediaType hint into the
// (downstream mediaType, downstream status, response mediaType) tuple. An
// unknown value is treated as the legacy "any media" path.
func resolveMediaSelection(rawMediaType string) (string, string, string) {
	if strings.EqualFold(strings.TrimSpace(rawMediaType), "game") {
		return gameMedia, gameStatus, gameMedia
	}
	return "", seriesStatus, seriesMedia
}
