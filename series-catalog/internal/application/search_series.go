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

func (uc *SearchSeriesUseCase) Execute(ctx context.Context, query string, limit int, locale string) ([]SearchResult, error) {
	results := make(map[string]SearchResult)

	cachedSeries, err := uc.repository.SearchByTitle(ctx, query, limit)
	if err != nil {
	} else {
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

	if len(results) < limit {
		tmdbResults, err := uc.tmdbClient.SearchSeries(ctx, query, locale)
		if err != nil {
		} else {
			for _, tmdbResult := range tmdbResults {
				tmdbIdStr := fmt.Sprintf("%d", tmdbResult.Id)

				if _, exists := results[tmdbIdStr]; exists {
					continue
				}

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
					nil,
					tmdbIdStr,
					"",
				)
				if err == nil {
					series.Language = locale
					series.UpdateEnrichment(&domain.TmdbEnrichment{
						VoteAverage:   tmdbResult.VoteAverage,
						VoteCount:     tmdbResult.VoteCount,
						Popularity:    tmdbResult.Popularity,
						OriginCountry: tmdbResult.OriginCountry,
					})
					series.SetLocalizedData(locale, tmdbResult.Title, tmdbResult.Description, tmdbResult.PosterUrl)
					if saveErr := uc.repository.Save(ctx, series); saveErr != nil {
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

	searchResults := make([]SearchResult, 0, len(results))
	for _, result := range results {
		searchResults = append(searchResults, result)
	}

	if len(searchResults) > limit {
		searchResults = searchResults[:limit]
	}

	return searchResults, nil
}
