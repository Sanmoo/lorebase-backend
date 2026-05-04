package handlers

import (
	"context"

	"github.com/lorebase/lorebase-backend/recommendation/internal/application"
	"github.com/stretchr/testify/mock"
)

type MockRecommendationUseCase struct {
	mock.Mock
}

func (m *MockRecommendationUseCase) Execute(ctx context.Context, input application.NextRecommendationInput) (*application.NextRecommendationOutput, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*application.NextRecommendationOutput), args.Error(1)
}
