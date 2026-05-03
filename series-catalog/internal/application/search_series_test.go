package application

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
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
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedSeries, nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 1)
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Breaking Bad", results[0].Series.Title)
	assert.True(t, results[0].InCache)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_TMDBFallback(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "unknown series"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Series{}, nil)
	mockTmdb.On("SearchSeries", mock.Anything, query).Return([]ports.TmdbSearchResult{
		{Id: 999, Title: "Unknown Series", Description: "Found on TMDB", Genre: "Mystery"},
	}, nil)

	mockRepo.On("Save", mock.Anything, mock.MatchedBy(func(s *domain.Series) bool {
		return s.TmdbId == "999"
	})).Return(nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10)
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Unknown Series", results[0].Series.Title)
	assert.False(t, results[0].InCache)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchSeriesUseCase_TMDBError(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "something"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Series{}, nil)
	mockTmdb.On("SearchSeries", mock.Anything, query).Return([]ports.TmdbSearchResult{}, assert.AnError)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10)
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
	mockTmdb.On("SearchSeries", mock.Anything, query).Return([]ports.TmdbSearchResult{
		{Id: 1, Title: "Only from TMDB"},
	}, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10)
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Only from TMDB", results[0].Series.Title)
}

func TestSearchSeriesUseCase_Limit(t *testing.T) {
	mockRepo := new(MockSeriesRepository)
	mockTmdb := new(MockTmdbClient)

	query := "many results"
	cacheResults := make([]*domain.Series, 5)
	for i := 0; i < 5; i++ {
		cacheResults[i] = &domain.Series{
			SeriesId: domain.NewSeriesId(string(rune('a'+i))),
			Title:    "Series " + string(rune('a'+i)),
		}
	}
	mockRepo.On("SearchByTitle", mock.Anything, query, 3).Return(cacheResults, nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 3)
	assert.NoError(t, err)
	assert.Len(t, results, 3)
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
		},
	}
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return(cachedSeries, nil)
	mockTmdb.On("SearchSeries", mock.Anything, query).Return([]ports.TmdbSearchResult{
		{Id: 1396, Title: "Breaking Bad", Description: "Already cached"},
	}, nil)

	uc := NewSearchSeriesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10)
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.True(t, results[0].InCache)
	assert.Equal(t, "Breaking Bad", results[0].Series.Title)
}
