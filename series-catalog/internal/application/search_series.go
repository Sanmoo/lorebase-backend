package application

import (
	"context"
	"fmt"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
)

const placeholderTotalSeasons = 0

type SearchResult struct {
	Series  *domain.Series
	TmdbId  int
	Title   string
	InCache bool
}

type SearchSeriesUseCase struct {
	tmdbClient ports.TmdbClient
	repository ports.SeriesRepository
}

func NewSearchSeriesUseCase(tmdb ports.TmdbClient, repo ports.SeriesRepository) *SearchSeriesUseCase {
	return &SearchSeriesUseCase{
		tmdbClient: tmdb,
		repository: repo,
	}
}

func (uc *SearchSeriesUseCase) Execute(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	// Build result map to avoid duplicates
	results := make(map[string]SearchResult)

	// Search local cache first
	cachedSeries, err := uc.repository.SearchByTitle(ctx, query, limit)
	if err != nil {
		// Log error but continue with TMDB-only results
		// We don't want to fail the search if cache is temporarily unavailable
		// TODO: add structured logging here
	} else {
		// Mark cached results
		for _, series := range cachedSeries {
			key := series.SeriesId.String()
			if series.TmdbId != "" {
				key = series.TmdbId
			}
			results[key] = SearchResult{
				Series:  series,
				Title:   series.Title,
				InCache: true,
			}
		}
	}

	// If we need more results, search TMDB
	if len(results) < limit {
		tmdbResults, err := uc.tmdbClient.SearchSeries(ctx, query, "")
		if err != nil {
			// Log error but continue with cache-only results
			// We don't want to fail the search if TMDB is temporarily unavailable
		} else {
			for _, tmdbResult := range tmdbResults {
				// Build a stable key from the TMDB ID
				tmdbIdStr := fmt.Sprintf("%d", tmdbResult.Id)

				// Skip if already in cache (checked by TMDB ID)
				if _, exists := results[tmdbIdStr]; exists {
					continue
				}

				// Persist partial result to cache (best-effort)
				seriesIdStr := fmt.Sprintf("%d", tmdbResult.Id)
				seriesId := domain.NewSeriesId(seriesIdStr)
			series, err := domain.NewSeries(
				seriesId,
				tmdbResult.Title,
				tmdbResult.Description,
				domain.Genre(tmdbResult.Genre),
				placeholderTotalSeasons,
				tmdbResult.PosterUrl,
				tmdbResult.BackdropUrl,
				tmdbResult.FirstAirDate,
				nil, // networks not available from search endpoint
				tmdbIdStr,
				"",
			)
				if err == nil {
					if saveErr := uc.repository.Save(ctx, series); saveErr != nil {
						// Log error but continue — cache write failure is non-fatal
						// TODO: add structured logging here
					}

					results[tmdbIdStr] = SearchResult{
						Series:  series,
						TmdbId:  tmdbResult.Id,
						Title:   tmdbResult.Title,
						InCache: false,
					}
				}
			}
		}
	}

	// Convert map to slice
	searchResults := make([]SearchResult, 0, len(results))
	for _, result := range results {
		searchResults = append(searchResults, result)
	}

	// Limit results
	if len(searchResults) > limit {
		searchResults = searchResults[:limit]
	}

	return searchResults, nil
}
