package application

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSearchMoviesUseCase_CacheOnly(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "inception"
	cachedMovies := []*domain.Movie{
		{
			MovieId:     domain.NewMovieId("27205"),
			Title:       "Inception",
			TmdbId:      "27205",
			LastUpdated: time.Now().UTC(),
		},
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 1).Return(cachedMovies, nil)
	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 1, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Inception", results[0].Title)
	assert.True(t, results[0].InCache)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertNotCalled(t, "SearchMovies", mock.Anything, mock.Anything, mock.Anything)
}

func TestSearchMoviesUseCase_TMDBFallback(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "unknown"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Movie{}, nil)
	mockTmdb.On("SearchMovies", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 999, Title: "Unknown Movie", Overview: "Found on TMDB", Genre: "Mystery", PosterUrl: "https://img.example/poster.jpg", Runtime: 120},
	}, nil)

	mockRepo.On("Save", mock.Anything, mock.MatchedBy(func(m *domain.Movie) bool {
		return m.TmdbId == "999" && m.Title == "Unknown Movie"
	})).Return(nil)

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Unknown Movie", results[0].Title)
	assert.False(t, results[0].InCache)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchMoviesUseCase_TMDBFallback_ZeroRuntime(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "test"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Movie{}, nil)
	mockTmdb.On("SearchMovies", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 1, Title: "Zero Runtime", Overview: "No runtime data", Genre: "Action", Runtime: 0},
	}, nil)

	mockRepo.On("Save", mock.Anything, mock.MatchedBy(func(m *domain.Movie) bool {
		return m.Runtime == placeholderRuntime
	})).Return(nil)

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, placeholderRuntime, results[0].Movie.Runtime)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchMoviesUseCase_TMDBFallback_DuplicateID(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "test"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Movie{
		{
			MovieId:     domain.NewMovieId("1"),
			Title:       "Cached Movie",
			TmdbId:      "1",
			LastUpdated: time.Now().UTC(),
		},
	}, nil)
	mockTmdb.On("SearchMovies", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 1, Title: "Cached Movie", Runtime: 120},
		{Id: 2, Title: "New Movie", Runtime: 90},
	}, nil)

	mockRepo.On("Save", mock.Anything, mock.MatchedBy(func(m *domain.Movie) bool {
		return m.TmdbId == "2"
	})).Return(nil)

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 2)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchMoviesUseCase_TMDBFallback_ValidationError(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "test"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Movie{}, nil)
	mockTmdb.On("SearchMovies", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 1, Title: "", Runtime: 120},
		{Id: 2, Title: "Valid Movie", Runtime: 90},
	}, nil)

	mockRepo.On("Save", mock.Anything, mock.MatchedBy(func(m *domain.Movie) bool {
		return m.TmdbId == "2"
	})).Return(nil)

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Valid Movie", results[0].Title)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchMoviesUseCase_TMDBFallback_SaveError(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "test"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Movie{}, nil)
	mockTmdb.On("SearchMovies", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 1, Title: "Movie With Save Error", Runtime: 120},
	}, nil)

	mockRepo.On("Save", mock.Anything, mock.Anything).Return(errors.New("db error"))

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Movie With Save Error", results[0].Title)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchMoviesUseCase_TruncateResults(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "test"
	movies := []*domain.Movie{}
	for i := 0; i < 5; i++ {
		id := fmt.Sprintf("%d", 1000+i)
		movies = append(movies, &domain.Movie{
			MovieId:     domain.NewMovieId(id),
			Title:       fmt.Sprintf("Movie %d", i),
			TmdbId:      id,
			LastUpdated: time.Now().UTC(),
		})
	}

	mockRepo.On("SearchByTitle", mock.Anything, query, 2).Return(movies, nil)

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 2, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 2)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertNotCalled(t, "SearchMovies", mock.Anything, mock.Anything, mock.Anything)
}

func TestSearchMoviesUseCase_SearchByTitleError(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "error"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return(nil, errors.New("db error"))
	mockTmdb.On("SearchMovies", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 1, Title: "Fallback Movie", Runtime: 120},
	}, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Fallback Movie", results[0].Title)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchMoviesUseCase_Error(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "something"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Movie{}, nil)
	mockTmdb.On("SearchMovies", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{}, assert.AnError)

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "en-US")
	assert.NoError(t, err)
	assert.Empty(t, results)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}
