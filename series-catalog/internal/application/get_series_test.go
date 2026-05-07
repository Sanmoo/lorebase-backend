package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
)

func TestGetSeriesUseCase_CompleteAndFresh(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	freshSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Fresh Series",
		Description:   "Fresh description",
		Genre:         domain.GenreDrama,
		TotalSeasons:  5,
		PosterUrl:     "http://poster.jpg",
		TmdbId:        id,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(freshSeries, nil)

	result, err := uc.Execute(ctx, id)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockTmdb.AssertNotCalled(t, "GetSeriesDetails", mock.Anything, mock.Anything)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_CompleteAndStale(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	staleSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Stale Series",
		Description:   "Stale description",
		Genre:         domain.GenreDrama,
		TotalSeasons:  5,
		PosterUrl:     "http://poster.jpg",
		TmdbId:        id,
		LastUpdated:   time.Now().UTC().AddDate(0, 0, -31),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	updatedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Updated Series",
		Description:   "Updated description",
		Genre:         domain.GenreAction,
		TotalSeasons:  6,
		PosterUrl:     "http://new-poster.jpg",
		BackdropUrl:   "http://new-backdrop.jpg",
		FirstAirDate:  "2023-01-15",
		Networks:      []string{"Netflix"},
		TmdbId:        id,
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(staleSeries, nil).Maybe()
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123).Return(updatedSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Series")).Return(nil).Maybe()

	result, err := uc.Execute(ctx, id)
	time.Sleep(100 * time.Millisecond)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockTmdb.AssertCalled(t, "GetSeriesDetails", mock.Anything, 123)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_PartialRecord(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	partialSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Partial Series",
		Description:   "Partial description",
		Genre:         domain.GenreDrama,
		TotalSeasons:  placeholderTotalSeasons,
		PosterUrl:     "http://poster.jpg",
		TmdbId:        id,
		LastUpdated:   time.Now().UTC().AddDate(0, 0, -31),
		SchemaVersion: 0,
	}

	enrichedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Enriched Series",
		Description:   "Enriched description",
		Genre:         domain.GenreAction,
		TotalSeasons:  5,
		PosterUrl:     "http://new-poster.jpg",
		BackdropUrl:   "http://new-backdrop.jpg",
		FirstAirDate:  "2023-01-15",
		Networks:      []string{"Netflix"},
		TmdbId:        id,
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(partialSeries, nil).Maybe()
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123).Return(enrichedSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.Execute(ctx, id)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 5, result.TotalSeasons)
	assert.Equal(t, "Enriched Series", result.Title)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_OldSchemaVersion(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	oldSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Old Series",
		Description:   "Old description",
		Genre:         domain.GenreDrama,
		TotalSeasons:  5,
		PosterUrl:     "http://poster.jpg",
		TmdbId:        id,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: 0,
	}

	enrichedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Updated Series",
		Description:   "Updated description",
		Genre:         domain.GenreAction,
		TotalSeasons:  6,
		PosterUrl:     "http://new-poster.jpg",
		BackdropUrl:   "http://new-backdrop.jpg",
		FirstAirDate:  "2023-01-15",
		Networks:      []string{"Netflix"},
		TmdbId:        id,
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(oldSeries, nil).Maybe()
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123).Return(enrichedSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.Execute(ctx, id)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, domain.CurrentSchemaVersion, result.SchemaVersion)
	assert.Equal(t, "http://new-backdrop.jpg", result.BackdropUrl)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_NotInCache(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	newSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "New Series",
		Description:   "New description",
		Genre:         domain.GenreDrama,
		TotalSeasons:  5,
		PosterUrl:     "http://poster.jpg",
		BackdropUrl:   "http://backdrop.jpg",
		FirstAirDate:  "2023-01-15",
		Networks:      []string{"Netflix"},
		TmdbId:        id,
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(nil, errors.New("not found")).Maybe()
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123).Return(newSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.Execute(ctx, id)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "New Series", result.Title)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_NotInCacheTmdbFails(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(nil, errors.New("not found"))
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123).Return(nil, errors.New("tmdb API error"))

	result, err := uc.Execute(ctx, id)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "tmdb API error")
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_PartialTmdbFails(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	partialSeries := &domain.Series{
		SeriesId:     domain.NewSeriesId(id),
		Title:        "Partial Series",
		Description:  "Partial description",
		Genre:        domain.GenreDrama,
		TotalSeasons: placeholderTotalSeasons,
		PosterUrl:    "http://poster.jpg",
		TmdbId:       id,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(partialSeries, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123).Return(nil, errors.New("tmdb API error"))

	result, err := uc.Execute(ctx, id)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, placeholderTotalSeasons, result.TotalSeasons)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_InvalidSeriesID(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "invalid-id"

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(nil, errors.New("not found"))

	result, err := uc.Execute(ctx, id)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid series ID")
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_PartialRecordSaveFails(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	partialSeries := &domain.Series{
		SeriesId:     domain.NewSeriesId(id),
		Title:        "Partial Series",
		Description:  "Partial description",
		Genre:        domain.GenreDrama,
		TotalSeasons: placeholderTotalSeasons,
		PosterUrl:    "http://poster.jpg",
		TmdbId:       id,
	}

	enrichedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Enriched Series",
		Description:   "Enriched description",
		Genre:         domain.GenreAction,
		TotalSeasons:  5,
		PosterUrl:     "http://new-poster.jpg",
		BackdropUrl:   "http://new-backdrop.jpg",
		FirstAirDate:  "2023-01-15",
		Networks:      []string{"Netflix"},
		TmdbId:        id,
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(partialSeries, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123).Return(enrichedSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(errors.New("save error"))

	result, err := uc.Execute(ctx, id)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockTmdb.AssertCalled(t, "GetSeriesDetails", mock.Anything, 123)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_NotInCacheSaveFails(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	newSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "New Series",
		Description:   "New description",
		Genre:         domain.GenreDrama,
		TotalSeasons:  5,
		PosterUrl:     "http://poster.jpg",
		BackdropUrl:   "http://backdrop.jpg",
		FirstAirDate:  "2023-01-15",
		Networks:      []string{"Netflix"},
		TmdbId:        id,
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(nil, errors.New("not found"))
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123).Return(newSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(errors.New("save error"))

	result, err := uc.Execute(ctx, id)

	assert.Error(t, err)
	assert.Nil(t, result)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_StaleBackgroundRefreshFails(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	staleSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Stale Series",
		Description:   "Stale description",
		Genre:         domain.GenreDrama,
		TotalSeasons:  5,
		PosterUrl:     "http://poster.jpg",
		TmdbId:        id,
		LastUpdated:   time.Now().UTC().AddDate(0, 0, -31),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(staleSeries, nil).Maybe()
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123).Return(nil, errors.New("tmdb API error"))
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Series")).Return(nil).Maybe()

	result, err := uc.Execute(ctx, id)
	time.Sleep(100 * time.Millisecond)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockTmdb.AssertCalled(t, "GetSeriesDetails", mock.Anything, 123)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}
