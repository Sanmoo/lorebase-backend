package application

import (
	"context"

	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/ports"
	"github.com/stretchr/testify/mock"
)

type MockMovieRepository struct {
	mock.Mock
}

func (m *MockMovieRepository) GetById(ctx context.Context, id domain.MovieId) (*domain.Movie, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Movie), args.Error(1)
}

func (m *MockMovieRepository) SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Movie, error) {
	args := m.Called(ctx, query, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Movie), args.Error(1)
}

func (m *MockMovieRepository) SearchByGenre(ctx context.Context, genre domain.Genre, limit int) ([]*domain.Movie, error) {
	args := m.Called(ctx, genre, limit)
	return args.Get(0).([]*domain.Movie), args.Error(1)
}

func (m *MockMovieRepository) BatchGetByIDs(ctx context.Context, ids []domain.MovieId) (map[domain.MovieId]*domain.Movie, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.MovieId]*domain.Movie), args.Error(1)
}

func (m *MockMovieRepository) Save(ctx context.Context, movie *domain.Movie) error {
	args := m.Called(ctx, movie)
	return args.Error(0)
}

func (m *MockMovieRepository) Delete(ctx context.Context, id domain.MovieId) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type MockTmdbClient struct {
	mock.Mock
}

func (m *MockTmdbClient) SearchMovies(ctx context.Context, query string, locale string) ([]ports.TmdbSearchResult, error) {
	args := m.Called(ctx, query, locale)
	return args.Get(0).([]ports.TmdbSearchResult), args.Error(1)
}

func (m *MockTmdbClient) GetMovieDetails(ctx context.Context, tmdbId int, locale string) (*domain.Movie, error) {
	args := m.Called(ctx, tmdbId, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Movie), args.Error(1)
}
