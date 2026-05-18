package application

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGetMovieUseCase_FromCache(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	freshMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Inception",
		Overview:    "A mind-bending thriller",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(freshMovie, nil)

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Inception", result.Title)

	mockTmdb.AssertNotCalled(t, "GetMovieDetails", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_TMDBFetch(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(nil, errors.New("not found"))

	tmdbMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Inception",
		Overview:    "From TMDB",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(nil)

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Inception", result.Title)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_TMDBError(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(nil, errors.New("not found"))
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(nil, errors.New("tmdb API error"))

	result, err := uc.Execute(ctx, id, "en-US")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "tmdb API error")

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_RefreshFromTmdb_InvalidID(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "not-a-number"

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(nil, errors.New("not found"))

	result, err := uc.Execute(ctx, id, "en-US")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid movie ID")

	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_RefreshFromTmdb_SaveError(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(nil, errors.New("not found"))

	tmdbMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Inception",
		Overview:    "From TMDB",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(errors.New("save error"))

	// Capture stdout to verify the log message
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	result, err := uc.Execute(ctx, id, "en-US")

	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "save error")
	assert.Contains(t, string(out), "[get_movie] Save error after TMDB fetch")

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_RefreshFromTmdb_SaveErrorStaleFallback(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	staleMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Stale Inception",
		Overview:    "Stale overview",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Time{},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(staleMovie, nil)

	tmdbMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Inception",
		Overview:    "From TMDB",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(errors.New("save error"))

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Stale Inception", result.Title)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_CacheWithinStalenessThreshold(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	// ttlDays=1 gives threshold=24h original, 0h (mutant .1) or 23h (mutant .12)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 1)

	ctx := context.Background()
	id := "27205"

	// Movie last updated ~23h ago — still within the 24h threshold
	staleMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Borderline Inception",
		Overview:    "Just within threshold",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().Add(-23 * time.Hour).UTC(),
	}

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(staleMovie, nil)

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, "Borderline Inception", result.Title)

	// Must be served from cache — TMDB should NOT be called
	mockTmdb.AssertNotCalled(t, "GetMovieDetails", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_CacheBeyondStalenessThreshold(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	// ttlDays=1 gives threshold=24h original, 25h (mutant .14)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 1)

	ctx := context.Background()
	id := "27205"

	// Movie last updated ~24.5h ago — beyond the 24h threshold
	staleMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Stale Inception",
		Overview:    "Beyond threshold",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().Add(-24*time.Hour - 30*time.Minute).UTC(),
	}

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(staleMovie, nil)

	tmdbMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Fresh Inception",
		Overview:    "Refreshed from TMDB",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(nil)

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, "Fresh Inception", result.Title)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_StaleFallback(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	staleMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Stale Inception",
		Overview:    "Stale overview",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Time{},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(staleMovie, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(nil, errors.New("tmdb API error"))

	// Capture stdout to verify the log message
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	result, err := uc.Execute(ctx, id, "en-US")

	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Stale Inception", result.Title)
	assert.Contains(t, string(out), "[get_movie] TMDB fetch failed, returning stale cache")

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}
