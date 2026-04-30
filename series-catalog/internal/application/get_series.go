package application

import (
	"context"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
)

type GetSeriesUseCase struct {
	repository ports.SeriesRepository
}

func NewGetSeriesUseCase(repo ports.SeriesRepository) *GetSeriesUseCase {
	return &GetSeriesUseCase{repository: repo}
}

func (uc *GetSeriesUseCase) Execute(ctx context.Context, id string) (*domain.Series, error) {
	seriesID := domain.NewSeriesId(id)
	return uc.repository.GetById(ctx, seriesID)
}
