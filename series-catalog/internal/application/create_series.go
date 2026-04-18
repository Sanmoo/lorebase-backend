package application

import (
	"context"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
)

type CreateSeriesUseCase struct {
	tmdbClient ports.TmdbClient
	repository ports.SeriesRepository
}

func NewCreateSeriesUseCase(tmdb ports.TmdbClient, repo ports.SeriesRepository) *CreateSeriesUseCase {
	return &CreateSeriesUseCase{
		tmdbClient: tmdb,
		repository: repo,
	}
}

func (uc *CreateSeriesUseCase) Execute(ctx context.Context, tmdbId int) (*domain.Series, error) {
	// Fetch from TMDB
	series, err := uc.tmdbClient.GetSeriesDetails(ctx, tmdbId)
	if err != nil {
		return nil, err
	}

	// Check if already exists
	existing, _ := uc.repository.GetById(ctx, series.SeriesId)
	if existing != nil {
		// Update instead of create
		existing.UpdateMetadata(series.Title, series.Description, series.Genre, series.TotalSeasons, series.PosterUrl)
		err = uc.repository.Save(ctx, existing)
		return existing, err
	}

	// Save to database
	err = uc.repository.Save(ctx, series)
	if err != nil {
		return nil, err
	}

	return series, nil
}
