package application

import (
	"context"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"net/http"
)

func TestSearchSeriesUseCase_CacheOnly(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("1396"),
			Title:    "Breaking Bad",
			TmdbId:   "1396",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": domain.LocalizedData{Title: "Breaking Bad"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)
	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 1, "pt-BR")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Breaking Bad", results[0].Series.Title)
	assert.True(t, results[0].InCache)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertNotCalled(t, "SearchSeries", mock.Anything, mock.Anything, mock.Anything)
}

func TestSearchSeriesUseCase_TMDBFallback(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "unknown series"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Series{}, nil)
	mockTmdb.On("SearchSeries", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 999, Title: "Unknown Series", Description: "Found on TMDB", Genre: "Mystery", PosterUrl: "https://img.example/poster.jpg"},
	}, nil)

	mockRepo.On("Save", mock.Anything, mock.MatchedBy(func(s *domain.Series) bool {
		ld, ok := s.Localized["pt-BR"]
		fetchedAt, hasFetchedAt := s.LocaleFetchedAt["pt-BR"]
		return ok && hasFetchedAt && !fetchedAt.IsZero() &&
			ld.Title == "Unknown Series" &&
			ld.Description == "Found on TMDB" &&
			ld.PosterUrl == "https://img.example/poster.jpg"
	})).Return(nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "pt-BR")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Unknown Series", results[0].Series.Title)
	ld, ok := results[0].Series.Localized["pt-BR"]
	assert.True(t, ok)
	assert.Equal(t, "Unknown Series", ld.Title)
	assert.Equal(t, "Found on TMDB", ld.Description)
	assert.Equal(t, "https://img.example/poster.jpg", ld.PosterUrl)
	assert.False(t, results[0].Series.LocaleFetchedAt["pt-BR"].IsZero())
	assert.False(t, results[0].InCache)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_TMDBError(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "something"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Series{}, nil)
	mockTmdb.On("SearchSeries", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{}, assert.AnError)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "pt-BR")
	assert.NoError(t, err)
	assert.Empty(t, results)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheError(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "something"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Series{}, assert.AnError)
	mockTmdb.On("SearchSeries", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 1, Title: "Only from TMDB"},
	}, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	var results []SearchResult
	var err error
	stdout := captureStdout(t, func() {
		results, err = uc.Execute(context.Background(), query, 10, "pt-BR")
	})
	assert.Contains(t, stdout, "[search_series] SearchByTitle error")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Only from TMDB", results[0].Series.Title)
}

func TestSearchSeriesUseCase_LimitBoundary(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "exact limit"
	cacheResults := make([]*domain.Series, 3)
	for i := 0; i < 3; i++ {
		cacheResults[i] = &domain.Series{
			SeriesId: domain.NewSeriesId(string(rune('x' + i))),
			Title:    "Series " + string(rune('x'+i)),
			Localized: map[string]domain.LocalizedData{
				"pt-BR": domain.LocalizedData{Title: "Series " + string(rune('x'+i))},
			},
		}
	}
	// Exact match: len(results) == limit, should NOT truncate
	mockRepo.On("SearchByTitle", mock.Anything, query, 3).Return(cacheResults, nil)
	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 3, "pt-BR")
	assert.NoError(t, err)
	assert.Len(t, results, 3)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertNotCalled(t, "SearchSeries", mock.Anything, mock.Anything, mock.Anything)
}

func TestSearchSeriesUseCase_CacheErrorWithMultipleTmdb(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "multi tmdb"
	// Cache returns error, so we fallback to TMDB
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Series{}, assert.AnError)
	mockTmdb.On("SearchSeries", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 1, Title: "First"},
		{Id: 2, Title: "Second"},
	}, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "pt-BR")
	assert.NoError(t, err)
	assert.Len(t, results, 2)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_Limit(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "many results"
	cacheResults := make([]*domain.Series, 5)
	for i := 0; i < 5; i++ {
		cacheResults[i] = &domain.Series{
			SeriesId: domain.NewSeriesId(string(rune('a' + i))),
			Title:    "Series " + string(rune('a'+i)),
			Localized: map[string]domain.LocalizedData{
				"pt-BR": domain.LocalizedData{Title: "Series " + string(rune('a'+i))},
			},
		}
	}
	mockRepo.On("SearchByTitle", mock.Anything, query, 3).Return(cacheResults, nil)
	mockTmdb.On("SearchSeries", mock.Anything, query, "pt-BR").Return([]ports.TmdbSearchResult{}, nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 3, "pt-BR")
	assert.NoError(t, err)
	assert.Len(t, results, 3)
}

func TestSearchSeriesUseCase_PlaceholderSeasons(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "placeholder test"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Series{}, nil)
	mockTmdb.On("SearchSeries", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 456, Title: "Placeholder Series", Description: "Some desc", Genre: "Drama"},
	}, nil)
	mockRepo.On("Save", mock.Anything, mock.MatchedBy(func(s *domain.Series) bool {
		return s.TmdbId == "456"
	})).Return(nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "pt-BR")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, 0, results[0].Series.TotalSeasons)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_DeduplicationWithMultipleTmdb(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "dedup multi"
	// Cache has one result
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("100"),
			Title:    "Cached Only",
			TmdbId:   "100",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Cached Only", Description: "Already in cache", PosterUrl: "/cached.jpg"},
			},
		},
	}
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return(cachedSeries, nil)
	// TMDB returns 3 results, one matches cache, two are new
	mockTmdb.On("SearchSeries", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 100, Title: "Cached Only", Description: "Already in cache"},
		{Id: 200, Title: "New From TMDB 1", Description: "Fresh 1", Genre: "Drama"},
		{Id: 300, Title: "New From TMDB 2", Description: "Fresh 2", Genre: "Comedy"},
	}, nil)
	mockRepo.On("Save", mock.Anything, mock.MatchedBy(func(s *domain.Series) bool {
		return s.TmdbId == "200" || s.TmdbId == "300"
	})).Return(nil).Maybe()

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "pt-BR")
	assert.NoError(t, err)
	// Should have all 3: 1 cached + 2 from TMDB (1 is duplicate)
	assert.Len(t, results, 3)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheDeduplication(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("1396"),
			Title:    "Breaking Bad",
			TmdbId:   "1396",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Breaking Bad", Description: "Already cached", PosterUrl: "/cached.jpg"},
			},
		},
	}
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return(cachedSeries, nil)
	mockTmdb.On("SearchSeries", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 1396, Title: "Breaking Bad", Description: "Already cached"},
	}, nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "pt-BR")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.True(t, results[0].InCache)
	assert.Equal(t, "Breaking Bad", results[0].Series.Title)
}

func TestSearchSeriesUseCase_CacheDeduplicationUsesTmdbID(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "dedupe by tmdb id"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("internal-1"),
			Title:    "Breaking Bad",
			TmdbId:   "1396",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Breaking Bad", Description: "Already cached", PosterUrl: "/cached.jpg"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return(cachedSeries, nil)
	mockTmdb.On("SearchSeries", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 1396, Title: "Breaking Bad", Description: "Already cached", Genre: "Drama"},
	}, nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "pt-BR")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.True(t, results[0].InCache)
	assert.Equal(t, "1396", results[0].Series.TmdbId)
	mockRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_PreservesNewFields(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	ctx := context.Background()

	mockTmdb.On("SearchSeries", mock.Anything, "test", mock.Anything).Return([]ports.TmdbSearchResult{
		{
			Id:            123,
			Title:         "Test Show",
			Description:   "A show",
			Genre:         "Drama",
			PosterUrl:     "http://poster.jpg",
			BackdropUrl:   "http://backdrop.jpg",
			FirstAirDate:  "2023-01-15",
			VoteAverage:   8.7,
			VoteCount:     42,
			Popularity:    99.1,
			OriginCountry: []string{"US"},
		},
	}, nil)

	mockRepo.On("SearchByTitle", mock.Anything, "test", 20).Return([]*domain.Series{}, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	results, err := uc.Execute(ctx, "test", 20, "pt-BR")

	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "http://backdrop.jpg", results[0].Series.BackdropUrl)
	assert.Equal(t, "2023-01-15", results[0].Series.FirstAirDate)
	assert.Equal(t, "pt-BR", results[0].Series.Language)
	assert.NotNil(t, results[0].Series.TmdbEnrichment)
	assert.Equal(t, 8.7, results[0].Series.TmdbEnrichment.VoteAverage)
	assert.Equal(t, 42, results[0].Series.TmdbEnrichment.VoteCount)
	assert.Equal(t, 99.1, results[0].Series.TmdbEnrichment.Popularity)
	assert.Equal(t, []string{"US"}, results[0].Series.TmdbEnrichment.OriginCountry)
	localized, ok := results[0].Series.Localized["pt-BR"]
	assert.True(t, ok)
	assert.Equal(t, "Test Show", localized.Title)
	assert.Equal(t, "A show", localized.Description)
	assert.Equal(t, "http://poster.jpg", localized.PosterUrl)
}

func TestSearchSeriesUseCase_TMDBFallbackPreservesNewSeriesFields(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	ctx := context.Background()

	mockRepo.On("SearchByTitle", mock.Anything, "newfields", 10).Return([]*domain.Series{}, nil)
	mockTmdb.On("SearchSeries", mock.Anything, "newfields", mock.Anything).Return([]ports.TmdbSearchResult{
		{
			Id:           456,
			Title:        "New Fields Show",
			Description:  "A show with all fields",
			Genre:        "Drama",
			PosterUrl:    "http://poster.jpg",
			BackdropUrl:  "http://backdrop.jpg",
			FirstAirDate: "2023-06-01",
		},
	}, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	results, err := uc.Execute(ctx, "newfields", 10, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "http://backdrop.jpg", results[0].Series.BackdropUrl)
	assert.Equal(t, "2023-06-01", results[0].Series.FirstAirDate)
	assert.Equal(t, domain.CurrentSchemaVersion, results[0].Series.SchemaVersion)
	assert.NotNil(t, results[0].Series.Networks)
	assert.Empty(t, results[0].Series.Networks)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_LimitExactBoundary(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	ctx := context.Background()

	mockRepo.On("SearchByTitle", mock.Anything, "limitboundary", 2).Return([]*domain.Series{
		{SeriesId: domain.NewSeriesId("100"), Title: "Cache Only", TmdbId: "100", Localized: map[string]domain.LocalizedData{"pt-BR": {Title: "Cache Only"}}, LocaleFetchedAt: map[string]time.Time{"pt-BR": time.Now().UTC()}},
	}, nil)
	mockTmdb.On("SearchSeries", mock.Anything, "limitboundary", mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 200, Title: "TMDB Result", Description: "From TMDB", Genre: "Drama"},
	}, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	results, err := uc.Execute(ctx, "limitboundary", 2, "pt-BR")
	assert.NoError(t, err)
	assert.Len(t, results, 2)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CachedSeasonCount(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId:     domain.NewSeriesId("1396"),
			Title:        "Breaking Bad",
			TmdbId:       "1396",
			TotalSeasons: 5,
			Localized: map[string]domain.LocalizedData{
				"pt-BR": domain.LocalizedData{Title: "Breaking Bad"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)
	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 1, "pt-BR")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.True(t, results[0].InCache)
	assert.Equal(t, 5, results[0].Series.TotalSeasons)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertNotCalled(t, "SearchSeries", mock.Anything, mock.Anything, mock.Anything)
}

func TestSearchSeriesUseCase_CacheHitAppliesLocale(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("1396"),
			Title:    "Breaking Bad",
			TmdbId:   "1396",
			Localized: map[string]domain.LocalizedData{
				"en-US": domain.LocalizedData{Title: "Breaking Bad EN", Description: "Desc EN", PosterUrl: "/en.jpg"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)
	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 1, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Breaking Bad EN", results[0].Series.Title)
	assert.Equal(t, "Desc EN", results[0].Series.Description)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertNotCalled(t, "SearchSeries", mock.Anything, mock.Anything, mock.Anything)
}

func TestSearchSeriesUseCase_CacheHitMissingLocale_EnrichesFromTMDB(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("1396"),
			Title:    "Breaking Bad",
			TmdbId:   "1396",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": domain.LocalizedData{Title: "Breaking Bad PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)
	details, err := domain.NewSeries(
		domain.NewSeriesId("1396"),
		"Breaking Bad EN",
		"Desc EN",
		domain.Genre("Drama"),
		5,
		"/en.jpg",
		"/en-b.jpg",
		"2008-01-20",
		nil,
		"1396",
		"Ended",
	)
	assert.NoError(t, err)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1396, "en-US").Return(details, nil)
	mockRepo.On("SaveLocalized", mock.Anything, domain.NewSeriesId("1396"), "en-US", domain.LocalizedData{
		Title:       "Breaking Bad EN",
		Description: "Desc EN",
		PosterUrl:   "/en.jpg",
	}).Return(nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 1, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Breaking Bad EN", results[0].Series.Title)
	assert.Equal(t, "Desc EN", results[0].Series.Description)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheHitMissingLocale_TMDBFails_KeepsCachedResult(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("1396"),
			Title:    "Breaking Bad",
			TmdbId:   "1396",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": domain.LocalizedData{Title: "Breaking Bad PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)
	// TMDB details 404s (item removed from TMDB, like QA seriesId=308197)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1396, "en-US").Return(nil, assert.AnError)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	var results []SearchResult
	var err error
	stdout := captureStdout(t, func() {
		results, err = uc.Execute(context.Background(), query, 1, "en-US")
	})
	assert.Contains(t, stdout, "[search_series] TMDB details failed for cached seriesId=1396")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Breaking Bad", results[0].Title)
	assert.Equal(t, "Breaking Bad", results[0].Series.Title)
	assert.True(t, results[0].InCache)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheHitMissingLocale_SaveLocalizedFails(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("1396"),
			Title:    "Breaking Bad",
			TmdbId:   "1396",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Breaking Bad PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)
	details, err := domain.NewSeries(
		domain.NewSeriesId("1396"),
		"Breaking Bad EN",
		"Desc EN",
		domain.Genre("Drama"),
		5,
		"/en.jpg",
		"/en-b.jpg",
		"2008-01-20",
		nil,
		"1396",
		"Ended",
	)
	assert.NoError(t, err)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1396, "en-US").Return(details, nil)
	mockRepo.On("SaveLocalized", mock.Anything, domain.NewSeriesId("1396"), "en-US", mock.Anything).Return(assert.AnError)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	var results []SearchResult
	stdout := captureStdout(t, func() {
		results, err = uc.Execute(context.Background(), query, 1, "en-US")
	})
	assert.Contains(t, stdout, "[search_series] SaveLocalized error for seriesId=1396")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Breaking Bad EN", results[0].Title)
	assert.Equal(t, "Breaking Bad EN", results[0].Series.Title)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_TMDBFallbackSaveFails(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "unknown series"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Series{}, nil)
	mockTmdb.On("SearchSeries", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 999, Title: "Unknown Series", Description: "Found on TMDB", Genre: "Mystery", PosterUrl: "https://img.example/poster.jpg"},
	}, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(assert.AnError)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	var results []SearchResult
	var err error
	stdout := captureStdout(t, func() {
		results, err = uc.Execute(context.Background(), query, 10, "pt-BR")
	})
	assert.Contains(t, stdout, "[search_series] Save error for new series tmdbId=999")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Unknown Series", results[0].Title)
	assert.Equal(t, "Unknown Series", results[0].Series.Title)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheHitMissingLocale_UsesSeriesDetailsForKnownTmdbID(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "O Ensaio"
	cachedSeries := []*domain.Series{
		{
			SeriesId:     domain.NewSeriesId("46260"),
			Title:        "O Ensaio",
			Description:  "Brazilian comedy sketch series.",
			Genre:        domain.Genre("Comedy"),
			TotalSeasons: 4,
			TmdbId:       "46260",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "O Ensaio", Description: "Brazilian comedy sketch series.", PosterUrl: "/pt.jpg"},
			},
		},
	}

	details, err := domain.NewSeries(
		domain.NewSeriesId("46260"),
		"O Ensaio",
		"Brazilian comedy sketch series.",
		domain.Genre("Comedy"),
		4,
		"/en.jpg",
		"/backdrop.jpg",
		"2012-01-01",
		nil,
		"46260",
		"Ended",
	)
	assert.NoError(t, err)

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 46260, "en-US").Return(details, nil)
	mockRepo.On("SaveLocalized", mock.Anything, domain.NewSeriesId("46260"), "en-US", domain.LocalizedData{
		Title:       "O Ensaio",
		Description: "Brazilian comedy sketch series.",
		PosterUrl:   "/en.jpg",
	}).Return(nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 1, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.True(t, results[0].InCache)
	assert.Equal(t, "O Ensaio", results[0].Series.Title)
	assert.Equal(t, "Brazilian comedy sketch series.", results[0].Series.Description)
	mockTmdb.AssertNotCalled(t, "SearchSeries", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheHitMissingLocale_UsesNumericSeriesIDWhenTmdbIDMissing(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("1396"),
			Title:    "Breaking Bad",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Breaking Bad PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
			},
		},
	}

	details, err := domain.NewSeries(
		domain.NewSeriesId("1396"),
		"Breaking Bad EN",
		"Desc EN",
		domain.Genre("Drama"),
		5,
		"/en.jpg",
		"/en-b.jpg",
		"2008-01-20",
		nil,
		"1396",
		"Ended",
	)
	assert.NoError(t, err)

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1396, "en-US").Return(details, nil)
	mockRepo.On("SaveLocalized", mock.Anything, domain.NewSeriesId("1396"), "en-US", domain.LocalizedData{
		Title:       "Breaking Bad EN",
		Description: "Desc EN",
		PosterUrl:   "/en.jpg",
	}).Return(nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 1, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Breaking Bad EN", results[0].Series.Title)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheHitMissingLocale_InvalidSeriesID_KeepsCachedResult(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("internal-1"),
			Title:    "Breaking Bad",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Breaking Bad PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	var results []SearchResult
	var err error
	stdout := captureStdout(t, func() {
		results, err = uc.Execute(context.Background(), query, 1, "en-US")
	})
	assert.Contains(t, stdout, "[search_series] invalid tmdbId")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Breaking Bad", results[0].Title)
	assert.Equal(t, "Breaking Bad", results[0].Series.Title)
	assert.True(t, results[0].InCache)
	mockTmdb.AssertNotCalled(t, "GetSeriesDetails", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheHitMissingLocale_OneBrokenOneOk_KeepsBoth(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("308197"),
			Title:    "Breaking Bad - E01-dj smith",
			TmdbId:   "308197",
			Localized: map[string]domain.LocalizedData{
				"en-US": {Title: "Breaking Bad - E01-dj smith"},
			},
		},
		{
			SeriesId: domain.NewSeriesId("1396"),
			Title:    "Breaking Bad",
			TmdbId:   "1396",
			Localized: map[string]domain.LocalizedData{
				"en-US": {Title: "Breaking Bad EN", Description: "Desc EN", PosterUrl: "/en.jpg"},
			},
		},
	}

	// TMDB removed the first series (404, like QA seriesId=308197)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 308197, "pt-BR").Return(nil, assert.AnError)

	details, err := domain.NewSeries(
		domain.NewSeriesId("1396"),
		"Breaking Bad PT",
		"Desc PT",
		domain.Genre("Drama"),
		5,
		"/pt.jpg",
		"/pt-b.jpg",
		"2008-01-20",
		nil,
		"1396",
		"Ended",
	)
	assert.NoError(t, err)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1396, "pt-BR").Return(details, nil)
	mockRepo.On("SaveLocalized", mock.Anything, domain.NewSeriesId("1396"), "pt-BR", domain.LocalizedData{
		Title:       "Breaking Bad PT",
		Description: "Desc PT",
		PosterUrl:   "/pt.jpg",
	}).Return(nil)

	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return(cachedSeries, nil)
	mockTmdb.On("SearchSeries", mock.Anything, query, "pt-BR").Return([]ports.TmdbSearchResult{
		{Id: 999, Title: "Fresh From TMDB", Description: "New", Genre: "Drama"},
	}, nil)
	mockRepo.On("Save", mock.Anything, mock.MatchedBy(func(s *domain.Series) bool {
		return s.TmdbId == "999"
	})).Return(nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "pt-BR")
	assert.NoError(t, err)
	// one broken cached item must not kill the enriched one nor the TMDB fallback
	assert.Len(t, results, 3)

	byTitle := make(map[string]SearchResult, len(results))
	for _, r := range results {
		byTitle[r.Title] = r
	}
	broken, ok := byTitle["Breaking Bad - E01-dj smith"]
	assert.True(t, ok, "broken cached item should still be returned with cached title")
	assert.True(t, broken.InCache)
	enriched, ok := byTitle["Breaking Bad PT"]
	assert.True(t, ok, "enriched item should keep its localized title")
	assert.True(t, enriched.InCache)
	assert.Contains(t, byTitle, "Fresh From TMDB")
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheHitMissingLocale_EnrichmentAndSearchFail_KeepsCached(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("308197"),
			Title:    "Breaking Bad - E01-dj smith",
			TmdbId:   "308197",
			Localized: map[string]domain.LocalizedData{
				"en-US": {Title: "Breaking Bad - E01-dj smith"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return(cachedSeries, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 308197, "pt-BR").Return(nil, assert.AnError)
	mockTmdb.On("SearchSeries", mock.Anything, query, "pt-BR").Return([]ports.TmdbSearchResult{}, assert.AnError)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "pt-BR")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Breaking Bad - E01-dj smith", results[0].Title)
	assert.Equal(t, "Breaking Bad - E01-dj smith", results[0].Series.Title)
	assert.True(t, results[0].InCache)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheHitMissingLocale_TMDB404_DeletesCachedSeries(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("1396"),
			Title:    "Breaking Bad",
			TmdbId:   "1396",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Breaking Bad PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)
	// TMDB 404: item removed from TMDB (like QA seriesId=308197)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1396, "en-US").
		Return(nil, &ports.TmdbApiError{StatusCode: http.StatusNotFound})
	mockRepo.On("Delete", mock.Anything, domain.NewSeriesId("1396")).Return(nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	var results []SearchResult
	var err error
	stdout := captureStdout(t, func() {
		results, err = uc.Execute(context.Background(), query, 1, "en-US")
	})
	assert.Contains(t, stdout, "[search_series] cached seriesId=1396 removed from cache (TMDB 404)")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	// fallback kept in the current response
	assert.Equal(t, "Breaking Bad", results[0].Series.Title)
	assert.True(t, results[0].InCache)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheHitMissingLocale_TMDBError_DoesNotDelete(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("1396"),
			Title:    "Breaking Bad",
			TmdbId:   "1396",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Breaking Bad PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)
	// 429 = temporary failure; must NOT delete
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1396, "en-US").
		Return(nil, &ports.TmdbApiError{StatusCode: http.StatusTooManyRequests})

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 1, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	mockRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_CacheHitMissingLocale_DeleteFails_KeepsSearchAlive(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "breaking bad"
	cachedSeries := []*domain.Series{
		{
			SeriesId: domain.NewSeriesId("1396"),
			Title:    "Breaking Bad",
			TmdbId:   "1396",
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Breaking Bad PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
			},
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1396, "en-US").
		Return(nil, &ports.TmdbApiError{StatusCode: http.StatusNotFound})
	mockRepo.On("Delete", mock.Anything, domain.NewSeriesId("1396")).Return(assert.AnError)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	var results []SearchResult
	var err error
	stdout := captureStdout(t, func() {
		results, err = uc.Execute(context.Background(), query, 1, "en-US")
	})
	assert.Contains(t, stdout, "[search_series] cleanup delete failed for seriesId=1396")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}
