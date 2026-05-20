package application

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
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

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, 0, results[0].Movie.Runtime)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchMoviesUseCase_TMDBFallback_NonZeroRuntime(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "test"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Movie{}, nil)
	// Runtime=1 from TMDB: original keeps it (1 > 0), mutant would replace it (1 <= 1)
	mockTmdb.On("SearchMovies", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 1, Title: "Low Runtime", Overview: "1 minute runtime", Genre: "Action", Runtime: 1},
	}, nil)

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, 1, results[0].Movie.Runtime)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestSearchMoviesUseCase_KeyFromTmdbId(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "test"
	// Cached movie with MovieId != TmdbId
	// Original: key = movie.TmdbId = "100"
	// Mutant: key stays as movie.MovieId.String() = "cached_100"
	mockRepo.On("SearchByTitle", mock.Anything, query, 10).Return([]*domain.Movie{
		{
			MovieId:     domain.NewMovieId("cached_100"),
			Title:       "Cached Movie",
			TmdbId:      "100",
			LastUpdated: time.Now().UTC(),
		},
	}, nil)
	// TMDB returns result with Id=100 (matches cached movie's TmdbId)
	// Original: key "100" exists in results → skip → 1 result
	// Mutant: key "100" does NOT exist → add TMDB result → 2 results
	mockTmdb.On("SearchMovies", mock.Anything, query, mock.Anything).Return([]ports.TmdbSearchResult{
		{Id: 100, Title: "TMDB Movie", Runtime: 120},
	}, nil)
	// Allow Save if mutant introduces it (not called in original)

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "en-US")
	assert.NoError(t, err)
	// Original:	results = {cached movie} (TMDB result skipped)
	// Mutant:		results = {cached movie, TMDB movie} (key assignment removed)
	assert.Len(t, results, 1)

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

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	results, err := uc.Execute(context.Background(), query, 10, "en-US")
	assert.NoError(t, err)
	assert.Len(t, results, 2)
	for _, result := range results {
		if result.Movie.MovieId.String() == "1" {
			assert.True(t, result.InCache)
			assert.Equal(t, "Cached Movie", result.Title)
		}
	}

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

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	// Capture stdout to verify the log message
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	results, err := uc.Execute(context.Background(), query, 10, "en-US")

	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Movie With Save Error", results[0].Title)
	assert.NotContains(t, string(out), "[search_movie] Save error for new movie")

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

func TestSearchMoviesUseCase_ExactlyLimitKeepsAllResults(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)

	query := "test"
	movies := []*domain.Movie{
		{MovieId: domain.NewMovieId("1"), Title: "Movie 1", TmdbId: "1"},
		{MovieId: domain.NewMovieId("2"), Title: "Movie 2", TmdbId: "2"},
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

	uc := NewSearchMoviesUseCase(mockTmdb, mockRepo)

	// Capture stdout to verify the log message
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	results, err := uc.Execute(context.Background(), query, 10, "en-US")

	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Fallback Movie", results[0].Title)
	assert.Contains(t, string(out), "[search_movie] SearchByTitle error")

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

	// Capture stdout to verify the log message
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	results, err := uc.Execute(context.Background(), query, 10, "en-US")

	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	assert.NoError(t, err)
	assert.Empty(t, results)
	assert.Contains(t, string(out), "[search_movie] TMDB search error")

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}
