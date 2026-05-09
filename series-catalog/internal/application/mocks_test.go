package application

import (
	"context"

	"github.com/stretchr/testify/mock"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
)

// MockTmdbClient is a mock implementation of TmdbClient
type MockTmdbClient struct {
	mock.Mock
}

func (m *MockTmdbClient) SearchSeries(ctx context.Context, query string, locale string) ([]ports.TmdbSearchResult, error) {
	args := m.Called(ctx, query, locale)
	return args.Get(0).([]ports.TmdbSearchResult), args.Error(1)
}

func (m *MockTmdbClient) GetSeriesDetails(ctx context.Context, tmdbId int, locale string) (*domain.Series, error) {
	args := m.Called(ctx, tmdbId, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Series), args.Error(1)
}

// MockSeriesRepository is a mock implementation of SeriesRepository
type MockSeriesRepository struct {
	mock.Mock
}

func (m *MockSeriesRepository) GetById(ctx context.Context, id domain.SeriesId) (*domain.Series, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Series), args.Error(1)
}

func (m *MockSeriesRepository) SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Series, error) {
	args := m.Called(ctx, query, limit)
	return args.Get(0).([]*domain.Series), args.Error(1)
}

func (m *MockSeriesRepository) SearchByGenre(ctx context.Context, genre domain.Genre, limit int) ([]*domain.Series, error) {
	args := m.Called(ctx, genre, limit)
	return args.Get(0).([]*domain.Series), args.Error(1)
}

func (m *MockSeriesRepository) Save(ctx context.Context, series *domain.Series) error {
	args := m.Called(ctx, series)
	return args.Error(0)
}

func (m *MockSeriesRepository) Delete(ctx context.Context, id domain.SeriesId) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSeriesRepository) BatchGetByIDs(ctx context.Context, ids []domain.SeriesId) (map[domain.SeriesId]*domain.Series, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.SeriesId]*domain.Series), args.Error(1)
}

func (m *MockSeriesRepository) SaveLocalized(ctx context.Context, id domain.SeriesId, locale string, data domain.LocalizedData) error {
	args := m.Called(ctx, id, locale, data)
	return args.Error(0)
}
