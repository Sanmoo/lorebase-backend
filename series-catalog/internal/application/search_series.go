package application

import (
	"context"
	"fmt"
	"strconv"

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
	unresolved := make(map[string]*domain.Series)

	cachedSeries, err := uc.repository.SearchByTitle(ctx, query, limit)
	if err != nil {
		fmt.Printf("[search_series] SearchByTitle error: %v\n", err)
	} else {
		for _, series := range cachedSeries {
			key := series.SeriesId.String()
			if series.TmdbId != "" {
				key = series.TmdbId
			}
			if _, hasLocale := series.Localized[locale]; hasLocale {
				series.ApplyLocale(locale)
				results[key] = SearchResult{Series: series, Title: series.Title, InCache: true}
				continue
			}

			unresolved[key] = series
			results[key] = SearchResult{Series: series, Title: series.Title, InCache: true}
		}
	}

	if len(results) < limit || len(unresolved) > 0 {
		tmdbResults, err := uc.tmdbClient.SearchSeries(ctx, query, locale)
		if err != nil {
			if len(unresolved) > 0 {
				fmt.Printf("[search_series] TMDB search failed for unresolved locales: %v\n", err)
				return nil, fmt.Errorf("failed to resolve locale for cached results: %w", err)
			}
		} else {
			tmdbMap := make(map[int]ports.TmdbSearchResult, len(tmdbResults))
			for _, tr := range tmdbResults {
				tmdbMap[tr.Id] = tr
			}

			for key, series := range unresolved {
				tmdbId, _ := strconv.Atoi(key)
				if tr, ok := tmdbMap[tmdbId]; ok {
					ld := domain.LocalizedData{
						Title:       tr.Title,
						Description: tr.Description,
						PosterUrl:   tr.PosterUrl,
					}
					if saveErr := uc.repository.SaveLocalized(ctx, series.SeriesId, locale, ld); saveErr != nil {
						fmt.Printf("[search_series] SaveLocalized error for seriesId=%s locale=%s: %v\n", series.SeriesId.String(), locale, saveErr)
					}
					series.SetLocalizedData(locale, tr.Title, tr.Description, tr.PosterUrl)
					series.ApplyLocale(locale)
					results[key] = SearchResult{
						Series:  series,
						TmdbId:  tr.Id,
						Title:   series.Title,
						InCache: true,
					}
					delete(unresolved, key)
				}
			}

			for _, tr := range tmdbResults {
				tmdbIdStr := fmt.Sprintf("%d", tr.Id)
				if _, exists := results[tmdbIdStr]; exists {
					continue
				}

				seriesId := domain.NewSeriesId(tmdbIdStr)
				series, err := domain.NewSeries(
					seriesId,
					tr.Title,
					tr.Description,
					domain.Genre(tr.Genre),
					placeholderTotalSeasons,
					tr.PosterUrl,
					tr.BackdropUrl,
					tr.FirstAirDate,
					nil,
					tmdbIdStr,
					"",
				)
				if err == nil {
					series.Language = locale
					series.UpdateEnrichment(&domain.TmdbEnrichment{
						VoteAverage:   tr.VoteAverage,
						VoteCount:     tr.VoteCount,
						Popularity:    tr.Popularity,
						OriginCountry: tr.OriginCountry,
					})
					series.SetLocalizedData(locale, tr.Title, tr.Description, tr.PosterUrl)
					if saveErr := uc.repository.Save(ctx, series); saveErr != nil {
						fmt.Printf("[search_series] Save error for new series tmdbId=%s: %v\n", tmdbIdStr, saveErr)
					}

					results[tmdbIdStr] = SearchResult{
						Series:  series,
						TmdbId:  tr.Id,
						Title:   tr.Title,
						InCache: false,
					}
				}
			}
		}
	}

	if len(unresolved) > 0 {
		var ids []string
		for k := range unresolved {
			ids = append(ids, k)
		}
		return nil, fmt.Errorf("locale %s could not be resolved for cached series: %v", locale, ids)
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
