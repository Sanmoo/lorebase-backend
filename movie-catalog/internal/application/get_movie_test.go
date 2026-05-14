package application

import (
	"context"
	"errors"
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

	result, err := uc.Execute(ctx, id, "en-US")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "save error")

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

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Stale Inception", result.Title)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}
