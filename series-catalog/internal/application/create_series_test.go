package application

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
)

// MockTmdbClient is a mock implementation of TmdbClient
type MockTmdbClient struct {
	mock.Mock
}

func (m *MockTmdbClient) SearchSeries(ctx context.Context, query string) ([]ports.TmdbSearchResult, error) {
	args := m.Called(ctx, query)
	return args.Get(0).([]ports.TmdbSearchResult), args.Error(1)
}

func (m *MockTmdbClient) GetSeriesDetails(ctx context.Context, tmdbId int) (*domain.Series, error) {
	args := m.Called(ctx, tmdbId)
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

func TestCreateSeriesUseCase_Execute_NewSeries(t *testing.T) {
	// Arrange
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	useCase := NewCreateSeriesUseCase(mockTmdb, mockRepo)

	ctx := context.Background()
	tmdbId := 123

	newSeries := &domain.Series{
		SeriesId:     domain.NewSeriesId("series-123"),
		Title:        "Test Series",
		Description:  "Test Description",
		Genre:        domain.GenreDrama,
		TotalSeasons: 5,
		PosterUrl:    "http://poster.jpg",
		TmdbId:       "123",
	}

	mockTmdb.On("GetSeriesDetails", ctx, tmdbId).Return(newSeries, nil)
	mockRepo.On("GetById", ctx, domain.NewSeriesId("series-123")).Return(nil, errors.New("not found"))
	mockRepo.On("Save", ctx, newSeries).Return(nil)

	// Act
	result, err := useCase.Execute(ctx, tmdbId)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Test Series", result.Title)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestCreateSeriesUseCase_Execute_ExistingSeries(t *testing.T) {
	// Arrange
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	useCase := NewCreateSeriesUseCase(mockTmdb, mockRepo)

	ctx := context.Background()
	tmdbId := 123

	existingSeries := &domain.Series{
		SeriesId:     domain.NewSeriesId("series-123"),
		Title:        "Old Title",
		Description:  "Old Description",
		Genre:        domain.GenreComedy,
		TotalSeasons: 3,
		PosterUrl:    "http://old-poster.jpg",
		TmdbId:       "123",
	}

	updatedSeries := &domain.Series{
		SeriesId:     domain.NewSeriesId("series-123"),
		Title:        "New Title",
		Description:  "New Description",
		Genre:        domain.GenreDrama,
		TotalSeasons: 5,
		PosterUrl:    "http://new-poster.jpg",
		TmdbId:       "123",
	}

	mockTmdb.On("GetSeriesDetails", ctx, tmdbId).Return(updatedSeries, nil)
	mockRepo.On("GetById", ctx, domain.NewSeriesId("series-123")).Return(existingSeries, nil)
	mockRepo.On("Save", ctx, existingSeries).Return(nil)

	// Act
	result, err := useCase.Execute(ctx, tmdbId)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	// The existing series should have been updated
	assert.Equal(t, "New Title", result.Title)
	assert.Equal(t, "New Description", result.Description)
	assert.Equal(t, domain.GenreDrama, result.Genre)
	assert.Equal(t, 5, result.TotalSeasons)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestCreateSeriesUseCase_Execute_TmdbClientError(t *testing.T) {
	// Arrange
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	useCase := NewCreateSeriesUseCase(mockTmdb, mockRepo)

	ctx := context.Background()
	tmdbId := 123

	mockTmdb.On("GetSeriesDetails", ctx, tmdbId).Return(nil, errors.New("tmdb API error"))

	// Act
	result, err := useCase.Execute(ctx, tmdbId)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "tmdb API error")
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "GetById")
	mockRepo.AssertNotCalled(t, "Save")
}

func TestCreateSeriesUseCase_Execute_SaveError(t *testing.T) {
	// Arrange
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	useCase := NewCreateSeriesUseCase(mockTmdb, mockRepo)

	ctx := context.Background()
	tmdbId := 123

	newSeries := &domain.Series{
		SeriesId:     domain.NewSeriesId("series-123"),
		Title:        "Test Series",
		Description:  "Test Description",
		Genre:        domain.GenreDrama,
		TotalSeasons: 5,
		PosterUrl:    "http://poster.jpg",
		TmdbId:       "123",
	}

	mockTmdb.On("GetSeriesDetails", ctx, tmdbId).Return(newSeries, nil)
	mockRepo.On("GetById", ctx, domain.NewSeriesId("series-123")).Return(nil, errors.New("not found"))
	mockRepo.On("Save", ctx, newSeries).Return(errors.New("database error"))

	// Act
	result, err := useCase.Execute(ctx, tmdbId)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "database error")
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestCreateSeriesUseCase_Execute_ExistingSeriesSaveError(t *testing.T) {
	// Arrange
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	useCase := NewCreateSeriesUseCase(mockTmdb, mockRepo)

	ctx := context.Background()
	tmdbId := 123

	existingSeries := &domain.Series{
		SeriesId:     domain.NewSeriesId("series-123"),
		Title:        "Old Title",
		Description:  "Old Description",
		Genre:        domain.GenreComedy,
		TotalSeasons: 3,
		PosterUrl:    "http://old-poster.jpg",
		TmdbId:       "123",
	}

	updatedSeries := &domain.Series{
		SeriesId:     domain.NewSeriesId("series-123"),
		Title:        "New Title",
		Description:  "New Description",
		Genre:        domain.GenreDrama,
		TotalSeasons: 5,
		PosterUrl:    "http://new-poster.jpg",
		TmdbId:       "123",
	}

	mockTmdb.On("GetSeriesDetails", ctx, tmdbId).Return(updatedSeries, nil)
	mockRepo.On("GetById", ctx, domain.NewSeriesId("series-123")).Return(existingSeries, nil)
	mockRepo.On("Save", ctx, existingSeries).Return(errors.New("update failed"))

	// Act
	result, err := useCase.Execute(ctx, tmdbId)

	// Assert
	assert.Error(t, err)
	// The existing series is returned even when save fails (it was already updated in memory)
	assert.NotNil(t, result)
	assert.Equal(t, "New Title", result.Title)
	assert.Contains(t, err.Error(), "update failed")
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}
