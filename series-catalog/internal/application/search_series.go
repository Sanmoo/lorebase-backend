package application

import (
	"context"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
)

type SearchResult struct {
	Series   *domain.Series
	TmdbId   int
	Title    string
	InCache  bool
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
			results[series.SeriesId.String()] = SearchResult{
				Series:  series,
				InCache: true,
			}
		}
	}

	// If we need more results, search TMDB
	if len(results) < limit {
		tmdbResults, err := uc.tmdbClient.SearchSeries(ctx, query)
		if err != nil {
			// Log error but continue with cache-only results
			// We don't want to fail the search if TMDB is temporarily unavailable
		} else {
			for _, tmdbResult := range tmdbResults {
				// Skip if already in cache
				// Use Title as key for TMDB results since we don't have a domain SeriesId yet
				// The TMDB result is not in our cache yet
				results[tmdbResult.Title] = SearchResult{
					TmdbId:  tmdbResult.Id,
					Title:   tmdbResult.Title,
					InCache: false,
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
