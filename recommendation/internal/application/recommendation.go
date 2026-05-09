package application

import (
	"context"
	"math/rand"

	"github.com/lorebase/lorebase-backend/recommendation/internal/clients"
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
}

type NextRecommendationOutput struct {
	SeriesId string
	Reason   string
}

func (uc *RecommendationUseCase) Execute(ctx context.Context, input NextRecommendationInput) (*NextRecommendationOutput, error) {
	seriesIds, err := uc.userTrackingClient.GetWantToWatchList(ctx, input.UserId, input.AuthToken)
	if err != nil {
		return nil, err
	}

	if len(seriesIds) == 0 {
		return nil, nil
	}

	selectedIndex := uc.randGen.Intn(len(seriesIds))

	return &NextRecommendationOutput{
		SeriesId: seriesIds[selectedIndex],
		Reason:   "reason.from_watchlist",
	}, nil
}
