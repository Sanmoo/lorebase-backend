package application

import (
	"context"
	"fmt"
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
	backgroundTimeout  time.Duration
}

func NewGetSeriesUseCase(tmdb ports.TmdbClient, repo ports.SeriesRepository, ttlDays int) *GetSeriesUseCase {
	return &GetSeriesUseCase{
		tmdbClient:         tmdb,
		repository:         repo,
		stalenessThreshold: time.Duration(ttlDays) * 24 * time.Hour,
		backgroundTimeout:  10 * time.Second,
	}
}

func (uc *GetSeriesUseCase) Execute(ctx context.Context, id string, locale string) (*domain.Series, error) {
	seriesID := domain.NewSeriesId(id)

	series, err := uc.repository.GetById(ctx, seriesID)
	if err != nil {
		return uc.refreshFromTmdb(ctx, id, locale)
	}

	if series.NeedsMetadataEnrichment(locale) {
		enriched, enrichErr := uc.refreshFromTmdb(ctx, id, locale)
		if enrichErr != nil {
			return series, nil
		}
		return enriched, nil
	}

	if _, hasLocale := series.Localized[locale]; !hasLocale {
		enriched, enrichErr := uc.refreshFromTmdb(ctx, id, locale)
		if enrichErr != nil {
			if errors.IsNotFound(enrichErr) {
				// Orphan removed from TMDB; cache was deleted — serve cached data one last time.
				return series, nil
			}
			return nil, fmt.Errorf("failed to resolve locale %s for series %s: %w", locale, id, enrichErr)
		}
		return enriched, nil
	}

	if time.Since(series.LastUpdated) > uc.stalenessThreshold {
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), uc.backgroundTimeout)
			defer cancel()
			uc.refreshFromTmdb(bgCtx, id, locale)
		}()
	}

	series.ApplyLocale(locale)
	return series, nil
}

func (uc *GetSeriesUseCase) GetSeriesByIDs(ctx context.Context, ids []string, locale string) (map[string]*domain.Series, error) {
	if len(ids) == 0 {
		return map[string]*domain.Series{}, nil
	}

	// Duplicate ids (e.g. duplicated tracking rows for the same series)
	// would otherwise reach DynamoDB BatchGetItem, which rejects duplicate
	// keys and fails the whole batch — blanking the entire dashboard
	// section. Collapse them before querying.
	ids = dedupeStrings(ids)

	domainIDs := make([]domain.SeriesId, len(ids))
	for i, id := range ids {
		domainIDs[i] = domain.NewSeriesId(id)
	}

	dbResults, err := uc.repository.BatchGetByIDs(ctx, domainIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to batch get series: %w", err)
	}

	result := make(map[string]*domain.Series, len(ids))

	for _, id := range ids {
		seriesID := domain.NewSeriesId(id)

		series, found := dbResults[seriesID]
		if !found {
			fetched, err := uc.refreshFromTmdb(ctx, id, locale)
			if err != nil {
				continue
			}
			result[id] = fetched
			continue
		}

		if series.NeedsMetadataEnrichment(locale) {
			enriched, enrichErr := uc.refreshFromTmdb(ctx, id, locale)
			if enrichErr == nil {
				result[id] = enriched
				continue
			}
			series.ApplyLocale(locale)
			result[id] = series
			continue
		}

		if _, hasLocale := series.Localized[locale]; !hasLocale {
			enriched, enrichErr := uc.refreshFromTmdb(ctx, id, locale)
			if enrichErr == nil {
				result[id] = enriched
				continue
			}
			if errors.IsNotFound(enrichErr) {
				// Orphan removed from TMDB; cache already deleted — omit from the grid.
				continue
			}
			// Keep cached results when TMDB locale enrichment fails. Failing
			// the whole batch here blanks the entire dashboard section for a
			// single transient TMDB error (rate limit, timeout, 5xx), while
			// the other branches already degrade gracefully to cached data.
			series.ApplyLocale(locale)
			result[id] = series
			continue
		}

		if time.Since(series.LastUpdated) > uc.stalenessThreshold {
			go func(sid string) {
				bgCtx, cancel := context.WithTimeout(context.Background(), uc.backgroundTimeout)
				defer cancel()
				uc.refreshFromTmdb(bgCtx, sid, locale)
			}(id)
		}

		series.ApplyLocale(locale)
		result[id] = series
	}

	return result, nil
}

func (uc *GetSeriesUseCase) refreshFromTmdb(ctx context.Context, seriesIdStr string, locale string) (*domain.Series, error) {
	tmdbId, err := strconv.Atoi(seriesIdStr)
	if err != nil {
		return nil, errors.NewValidation("id", "invalid series ID")
	}

	details, err := uc.tmdbClient.GetSeriesDetails(ctx, tmdbId, locale)
	if err != nil {
		if isTmdbNotFound(err) {
			sid := domain.NewSeriesId(seriesIdStr)
			if delErr := uc.repository.Delete(ctx, sid); delErr != nil {
				fmt.Printf("[get_series] cleanup delete failed for seriesId=%s: %v\n", seriesIdStr, delErr)
			} else {
				fmt.Printf("[get_series] cached seriesId=%s removed from cache (TMDB 404)\n", seriesIdStr)
			}
			return nil, errors.NewNotFound("series")
		}
		return nil, err
	}

	sid := domain.NewSeriesId(seriesIdStr)
	existing, _ := uc.repository.GetById(ctx, sid)
	if existing != nil {
		existing.UpdateMetadata(details.Title, details.Description, details.Genre, details.TotalSeasons, details.PosterUrl, details.BackdropUrl, details.FirstAirDate, details.Networks, details.Status)
		existing.UpdateEnrichment(details.TmdbEnrichment)
		existing.Language = locale
		existing.SetLocalizedData(locale, details.Title, details.Description, details.PosterUrl)
		if saveErr := uc.repository.Save(ctx, existing); saveErr != nil {
			return existing, saveErr
		}
		existing.ApplyLocale(locale)
		return existing, nil
	}

	details.Language = locale
	details.SetLocalizedData(locale, details.Title, details.Description, details.PosterUrl)
	if saveErr := uc.repository.Save(ctx, details); saveErr != nil {
		return nil, saveErr
	}
	return details, nil
}

// dedupeStrings returns a copy of ids without duplicates, preserving the
// first-occurrence order.
func dedupeStrings(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	unique := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique
}
