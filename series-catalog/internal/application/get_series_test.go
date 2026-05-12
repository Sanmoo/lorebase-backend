package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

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
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Fresh Series", Description: "Fresh description", PosterUrl: "http://poster.jpg"},
		},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(freshSeries, nil)

	result, err := uc.Execute(ctx, id, "pt-BR")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockTmdb.AssertNotCalled(t, "GetSeriesDetails", mock.Anything, mock.Anything, mock.Anything)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestNewGetSeriesUseCase_UsesDayToDurationConversion(t *testing.T) {
	uc := NewGetSeriesUseCase(new(MockTmdbClient), new(MockSeriesRepository), 30)
	assert.Equal(t, 30*24*time.Hour, uc.stalenessThreshold)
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
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(updatedSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Series")).Return(nil).Maybe()

	result, err := uc.Execute(ctx, id, "pt-BR")
	time.Sleep(100 * time.Millisecond)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockTmdb.AssertCalled(t, "GetSeriesDetails", mock.Anything, 123, mock.Anything)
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

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(partialSeries, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(enrichedSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.Execute(ctx, id, "pt-BR")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 5, result.TotalSeasons)
	assert.Equal(t, "Enriched Series", result.Title)
	localized, ok := result.Localized["pt-BR"]
	assert.True(t, ok)
	assert.Equal(t, "Enriched Series", localized.Title)
	assert.Equal(t, "Enriched description", localized.Description)
	assert.Equal(t, "http://new-poster.jpg", localized.PosterUrl)
	assert.False(t, result.LocaleFetchedAt["pt-BR"].IsZero())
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

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(oldSeries, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(enrichedSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.Execute(ctx, id, "pt-BR")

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

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(nil, errors.New("not found"))
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(newSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.Execute(ctx, id, "pt-BR")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "New Series", result.Title)
	localized, ok := result.Localized["pt-BR"]
	assert.True(t, ok)
	assert.Equal(t, "New Series", localized.Title)
	assert.Equal(t, "New description", localized.Description)
	assert.Equal(t, "http://poster.jpg", localized.PosterUrl)
	assert.False(t, result.LocaleFetchedAt["pt-BR"].IsZero())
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
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(nil, errors.New("tmdb API error"))

	result, err := uc.Execute(ctx, id, "pt-BR")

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
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(nil, errors.New("tmdb API error"))

	result, err := uc.Execute(ctx, id, "pt-BR")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, placeholderTotalSeasons, result.TotalSeasons)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_PartialLocaleMiss(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "12345"

	series := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Original Title",
		Description:   "Original description",
		Genre:         domain.GenreDrama,
		TotalSeasons:  5,
		PosterUrl:     "http://poster.jpg",
		TmdbId:        id,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Título Original", Description: "Descrição", PosterUrl: "http://poster-pt.jpg"},
		},
	}

	enrichedDetails := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "English Title",
		Description:   "English description",
		Genre:         domain.GenreDrama,
		TotalSeasons:  5,
		PosterUrl:     "http://poster.jpg",
		BackdropUrl:   "http://backdrop.jpg",
		FirstAirDate:  "2023-01-15",
		Networks:      []string{"Netflix"},
		TmdbId:        id,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(series, nil).Maybe()
	mockTmdb.On("GetSeriesDetails", mock.Anything, 12345, "en-US").Return(enrichedDetails, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.Execute(ctx, id, "en-US")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "English Title", result.Title)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_PartialLocaleMissTmdbFails(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "12345"

	series := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Original Title",
		Description:   "Original description",
		Genre:         domain.GenreDrama,
		TotalSeasons:  5,
		PosterUrl:     "http://poster.jpg",
		TmdbId:        id,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Título Original", Description: "Descrição", PosterUrl: "http://poster-pt.jpg"},
		},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(series, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 12345, "en-US").Return(nil, errors.New("tmdb API error"))

	result, err := uc.Execute(ctx, id, "en-US")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Original Title", result.Title)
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

	result, err := uc.Execute(ctx, id, "pt-BR")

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
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(enrichedSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(errors.New("save error"))

	result, err := uc.Execute(ctx, id, "pt-BR")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockTmdb.AssertCalled(t, "GetSeriesDetails", mock.Anything, 123, mock.Anything)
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
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(newSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(errors.New("save error"))

	result, err := uc.Execute(ctx, id, "pt-BR")

	assert.Error(t, err)
	assert.Nil(t, result)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_DBError(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(nil, errors.New("db error"))

	_, err := uc.GetSeriesByIDs(context.Background(), []string{"1"}, "pt-BR")
	assert.Error(t, err)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_NeedsEnrichment(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	partialSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Partial Series",
		TotalSeasons:  0,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	enrichedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Enriched Series",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): partialSeries,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(enrichedSeries, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(partialSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "Enriched Series", result["1"].Title)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_Stale(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	staleSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Stale Series",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC().AddDate(0, 0, -31),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Stale Series", Description: "desc", PosterUrl: "/p.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): staleSeries,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(staleSeries, nil).Maybe()
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(staleSeries, nil).Maybe()
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil).Maybe()

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "Stale Series", result["1"].Title)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_MissingFromDBTmdbFails(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	series1 := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Series One",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Series One", Description: "desc", PosterUrl: "/p.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series1,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 2, mock.Anything).Return(nil, errors.New("tmdb error"))

	result, err := uc.GetSeriesByIDs(ctx, []string{"1", "2"}, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "Series One", result["1"].Title)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_EnrichmentSaveFails(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	dbSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Partial Series",
		TotalSeasons:  0,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	existingSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Partial Series",
		TotalSeasons:  0,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	enrichedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Enriched Series",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): dbSeries,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(enrichedSeries, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(existingSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(errors.New("save error"))

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "Partial Series", result["1"].Title)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_AllFresh(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	ids := []string{"1", "2"}

	series1 := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Series One",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Series One", Description: "desc", PosterUrl: "/p.jpg"},
		},
	}
	series2 := &domain.Series{
		SeriesId:      domain.NewSeriesId("2"),
		Title:         "Series Two",
		TotalSeasons:  3,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Series Two", Description: "desc", PosterUrl: "/p.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series1,
		domain.NewSeriesId("2"): series2,
	}, nil)

	result, err := uc.GetSeriesByIDs(ctx, ids, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Series One", result["1"].Title)
	assert.Equal(t, "Series Two", result["2"].Title)
	mockTmdb.AssertNotCalled(t, "GetSeriesDetails", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_SomeMissingFromDB(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	ids := []string{"1", "2"}

	series1 := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Series One",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Series One", Description: "desc", PosterUrl: "/p.jpg"},
		},
	}
	fetched2 := &domain.Series{
		SeriesId:      domain.NewSeriesId("2"),
		Title:         "Fetched Series",
		TotalSeasons:  3,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series1,
	}, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("2")).Return(nil, errors.New("not found"))
	mockTmdb.On("GetSeriesDetails", mock.Anything, 2, mock.Anything).Return(fetched2, nil)
	mockRepo.On("Save", mock.Anything, fetched2).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, ids, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Series One", result["1"].Title)
	assert.Equal(t, "Fetched Series", result["2"].Title)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_PassesConvertedSeriesIDsToRepository(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	ids := []string{"1", "2"}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.MatchedBy(func(domainIDs []domain.SeriesId) bool {
		return len(domainIDs) == 2 &&
			domainIDs[0] == domain.NewSeriesId("1") &&
			domainIDs[1] == domain.NewSeriesId("2")
	})).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): {
			SeriesId:      domain.NewSeriesId("1"),
			Title:         "Series One",
			TotalSeasons:  5,
			LastUpdated:   time.Now().UTC(),
			SchemaVersion: domain.CurrentSchemaVersion,
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Series One", Description: "desc", PosterUrl: "/p.jpg"},
			},
		},
		domain.NewSeriesId("2"): {
			SeriesId:      domain.NewSeriesId("2"),
			Title:         "Series Two",
			TotalSeasons:  3,
			LastUpdated:   time.Now().UTC(),
			SchemaVersion: domain.CurrentSchemaVersion,
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Series Two", Description: "desc", PosterUrl: "/p.jpg"},
			},
		},
	}, nil)

	result, err := uc.GetSeriesByIDs(ctx, ids, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Series One", result["1"].Title)
	assert.Equal(t, "Series Two", result["2"].Title)
	mockTmdb.AssertNotCalled(t, "GetSeriesDetails", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_ContinuesAfterMissingFirstID(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	ids := []string{"1", "2"}

	secondSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("2"),
		Title:         "Series Two",
		TotalSeasons:  3,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Series Two", Description: "desc", PosterUrl: "/p.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("2"): secondSeries,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(nil, errors.New("tmdb error"))

	result, err := uc.GetSeriesByIDs(ctx, ids, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "Series Two", result["2"].Title)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_PartialLocaleMiss(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	ids := []string{"1"}

	series1 := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Original Title",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Título PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
		},
		LocaleFetchedAt: map[string]time.Time{"pt-BR": time.Now().UTC()},
	}

	enriched := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "EN Title",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series1,
	}, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(series1, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, "en-US").Return(enriched, nil)
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Series")).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, ids, "en-US")
	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "EN Title", result["1"].Title)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_PartialLocaleMissTmdbFails(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	ids := []string{"1"}

	series1 := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Original Title",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Título PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
		},
		LocaleFetchedAt: map[string]time.Time{"pt-BR": time.Now().UTC()},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series1,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, "en-US").Return(nil, assert.AnError)

	result, err := uc.GetSeriesByIDs(ctx, ids, "en-US")
	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "Original Title", result["1"].Title)
	mockTmdb.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_EmptyList(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	result, err := uc.GetSeriesByIDs(context.Background(), []string{}, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 0)
	mockRepo.AssertNotCalled(t, "BatchGetByIDs", mock.Anything, mock.Anything)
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
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Stale Series", Description: "Stale description", PosterUrl: "http://poster.jpg"},
		},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(staleSeries, nil).Maybe()
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(nil, errors.New("tmdb API error"))
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Series")).Return(nil).Maybe()

	result, err := uc.Execute(ctx, id, "pt-BR")
	time.Sleep(100 * time.Millisecond)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockTmdb.AssertCalled(t, "GetSeriesDetails", mock.Anything, 123, mock.Anything)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_NilLocalizedFetchesFromTmdb(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	cachedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Cached Title",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	tmdbDetails := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "TMDB Title",
		Description:   "TMDB Desc",
		PosterUrl:     "/tmdb.jpg",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(cachedSeries, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(tmdbDetails, nil)
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Series")).Return(nil)

	result, err := uc.Execute(ctx, id, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "TMDB Title", result.Title)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_NilLocalizedFetchesFromTmdb(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	cachedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Cached Title",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	tmdbDetails := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "TMDB Title",
		Description:   "TMDB Desc",
		PosterUrl:     "/tmdb.jpg",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): cachedSeries,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(tmdbDetails, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(cachedSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Series")).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "TMDB Title", result["1"].Title)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_NilLocalizedTmdbFails(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	cachedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Cached Title",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(cachedSeries, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(nil, assert.AnError)

	result, err := uc.Execute(ctx, id, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "Cached Title", result.Title)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_NilLocalizedTmdbFails(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	cachedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Cached Title",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): cachedSeries,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(nil, assert.AnError)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "Cached Title", result["1"].Title)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}
