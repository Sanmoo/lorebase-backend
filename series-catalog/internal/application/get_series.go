package application

import (
	"context"
	"strconv"
	"time"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

type GetSeriesUseCase struct {
	repository         ports.SeriesRepository
	tmdbClient         ports.TmdbClient
	stalenessThreshold time.Duration
}

func NewGetSeriesUseCase(tmdb ports.TmdbClient, repo ports.SeriesRepository, ttlDays int) *GetSeriesUseCase {
	return &GetSeriesUseCase{
		tmdbClient:         tmdb,
		repository:         repo,
		stalenessThreshold: time.Duration(ttlDays) * 24 * time.Hour,
	}
}

func (uc *GetSeriesUseCase) Execute(ctx context.Context, id string) (*domain.Series, error) {
	seriesID := domain.NewSeriesId(id)

	series, err := uc.repository.GetById(ctx, seriesID)
	if err != nil {
		return uc.refreshFromTmdb(ctx, id)
	}

	if series.NeedsMetadataEnrichment() {
		enriched, enrichErr := uc.refreshFromTmdb(ctx, id)
		if enrichErr != nil {
			return series, nil
		}
		return enriched, nil
	}

	if time.Since(series.LastUpdated) > uc.stalenessThreshold {
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if _, bgErr := uc.refreshFromTmdb(bgCtx, id); bgErr != nil {
			}
		}()
	}

	return series, nil
}

func (uc *GetSeriesUseCase) refreshFromTmdb(ctx context.Context, seriesIdStr string) (*domain.Series, error) {
	tmdbId, err := strconv.Atoi(seriesIdStr)
	if err != nil {
		return nil, errors.NewValidation("id", "invalid series ID")
	}

	details, err := uc.tmdbClient.GetSeriesDetails(ctx, tmdbId)
	if err != nil {
		return nil, err
	}

	sid := domain.NewSeriesId(seriesIdStr)
	existing, _ := uc.repository.GetById(ctx, sid)
	if existing != nil {
		existing.UpdateMetadata(details.Title, details.Description, details.Genre, details.TotalSeasons, details.PosterUrl, details.BackdropUrl, details.FirstAirDate, details.Networks, details.Status)
		if saveErr := uc.repository.Save(ctx, existing); saveErr != nil {
			return existing, saveErr
		}
		return existing, nil
	}

	if saveErr := uc.repository.Save(ctx, details); saveErr != nil {
		return nil, saveErr
	}

	return details, nil
}
