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

	for key, series := range unresolved {
		tmdbIdStr := series.TmdbId
		if tmdbIdStr == "" {
			tmdbIdStr = key
		}

		tmdbId, convErr := strconv.Atoi(tmdbIdStr)
		if convErr != nil {
			fmt.Printf("[search_series] invalid tmdbId=%q for cached seriesId=%s locale=%s; keeping cached result\n", tmdbIdStr, series.SeriesId.String(), locale)
			continue
		}

		details, detailsErr := uc.tmdbClient.GetSeriesDetails(ctx, tmdbId, locale)
		if detailsErr != nil {
			if isTmdbNotFound(detailsErr) {
				if delErr := uc.repository.Delete(ctx, series.SeriesId); delErr != nil {
					fmt.Printf("[search_series] cleanup delete failed for seriesId=%s: %v\n", series.SeriesId.String(), delErr)
				} else {
					fmt.Printf("[search_series] cached seriesId=%s removed from cache (TMDB 404); keeping cached result in current response\n", series.SeriesId.String())
				}
			} else {
				fmt.Printf("[search_series] TMDB details failed for cached seriesId=%s locale=%s; keeping cached result: %v\n", series.SeriesId.String(), locale, detailsErr)
			}
			continue
		}

		ld := domain.LocalizedData{
			Title:       details.Title,
			Description: details.Description,
			PosterUrl:   details.PosterUrl,
		}
		if saveErr := uc.repository.SaveLocalized(ctx, series.SeriesId, locale, ld); saveErr != nil {
			fmt.Printf("[search_series] SaveLocalized error for seriesId=%s locale=%s: %v\n", series.SeriesId.String(), locale, saveErr)
		}
		series.SetLocalizedData(locale, details.Title, details.Description, details.PosterUrl)
		series.ApplyLocale(locale)
		results[key] = SearchResult{
			Series:  series,
			TmdbId:  tmdbId,
			Title:   series.Title,
			InCache: true,
		}
		delete(unresolved, key)
	}

	if len(results) < limit {
		tmdbResults, err := uc.tmdbClient.SearchSeries(ctx, query, locale)
		if err != nil {
		} else {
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

	searchResults := make([]SearchResult, 0, len(results))
	for _, result := range results {
		searchResults = append(searchResults, result)
	}

	if len(searchResults) > limit {
		searchResults = searchResults[:limit]
	}

	return searchResults, nil
}
