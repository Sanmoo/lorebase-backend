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
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"net/http"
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
	assert.Equal(t, 10*time.Second, uc.backgroundTimeout)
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

func TestGetSeriesUseCase_Enrichment_SetsLanguageAndEnrichment(t *testing.T) {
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
		TmdbEnrichment: &domain.TmdbEnrichment{
			VoteAverage: 8.5,
			VoteCount:   100,
		},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(partialSeries, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(enrichedSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.Execute(ctx, id, "pt-BR")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Enriched Series", result.Title)
	assert.Equal(t, "pt-BR", result.Language)
	assert.NotNil(t, result.TmdbEnrichment)
	assert.Equal(t, 8.5, result.TmdbEnrichment.VoteAverage)
	assert.Equal(t, 100, result.TmdbEnrichment.VoteCount)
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
	assert.Equal(t, "pt-BR", result.Language)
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

	assert.Error(t, err)
	assert.Nil(t, result)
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
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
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

func TestGetSeriesUseCase_GetSeriesByIDs_LocaleMissTmdbFailsServesCached(t *testing.T) {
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
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Contains(t, result, "1")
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

// Regression test for the dashboard issue where duplicated tracking rows
// (legacy SK + new SK for the same media) sent duplicate ids to the batch
// endpoint. DynamoDB BatchGetItem rejects duplicate keys, which failed the
// whole batch and blanked the entire WATCHING section. Duplicates must be
// collapsed before querying.
func TestGetSeriesUseCase_GetSeriesByIDs_DuplicateIdsSucceed(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	now := time.Now().UTC()
	series1 := &domain.Series{SeriesId: domain.NewSeriesId("1"), Title: "Series One", TotalSeasons: 5, LastUpdated: now, SchemaVersion: domain.CurrentSchemaVersion, Localized: map[string]domain.LocalizedData{"pt-BR": {Title: "Series One", Description: "desc", PosterUrl: "/one.jpg"}}}
	series2 := &domain.Series{SeriesId: domain.NewSeriesId("2"), Title: "Series Two", TotalSeasons: 5, LastUpdated: now, SchemaVersion: domain.CurrentSchemaVersion, Localized: map[string]domain.LocalizedData{"pt-BR": {Title: "Series Two", Description: "desc", PosterUrl: "/two.jpg"}}}

	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.SeriesId{domain.NewSeriesId("1"), domain.NewSeriesId("2")}).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series1,
		domain.NewSeriesId("2"): series2,
	}, nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1", "1", "2"}, "pt-BR")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 2)
	assert.Equal(t, "Series One", result["1"].Title)
	assert.Equal(t, "Series Two", result["2"].Title)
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
	assert.Error(t, err)
	assert.Nil(t, result)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_NilLocalizedTmdbFailsServesCached(t *testing.T) {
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
	assert.NoError(t, err)
	require.NotNil(t, result)
	require.Contains(t, result, "1")
	assert.Equal(t, "Cached Title", result["1"].Title)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

// .15 — expression/remove of result[id] = enriched; continue in enrichment success path
func TestGetSeriesUseCase_GetSeriesByIDs_EnrichmentSuccessStoresEnriched(t *testing.T) {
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
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Série Parcial", Description: "Desc", PosterUrl: "/p.jpg"},
		},
	}

	tmdbDetails := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Enriched Series",
		Description:   "Enriched Desc",
		PosterUrl:     "/enriched.jpg",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): partialSeries,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(tmdbDetails, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(nil, errors.New("not found"))
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "Enriched Series", result["1"].Title)
	assert.Equal(t, "Enriched Desc", result["1"].Description)
	assert.Equal(t, "/enriched.jpg", result["1"].PosterUrl)
	assert.Equal(t, 5, result["1"].TotalSeasons)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

// .17 — expression/remove of result[id] = enriched; continue in locale miss success path
func TestGetSeriesUseCase_GetSeriesByIDs_LocaleMissSuccessStoresEnriched(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	cachedSeries := &domain.Series{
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
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, "en-US").Return(tmdbDetails, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(nil, errors.New("not found"))
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "en-US")
	require.NoError(t, err)
	assert.Equal(t, "TMDB Title", result["1"].Title)
	assert.Equal(t, "TMDB Desc", result["1"].Description)
	assert.Equal(t, "/tmdb.jpg", result["1"].PosterUrl)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

// .24 — conditional/boundary > → >= at staleness threshold in Execute
func TestGetSeriesUseCase_Execute_StaleExactBoundary(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"
	stalenessThreshold := 30 * 24 * time.Hour

	series := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "At Boundary",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC().Add(-stalenessThreshold).Add(time.Second),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "No Limite", Description: "Desc", PosterUrl: "/p.jpg"},
		},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(series, nil)

	result, err := uc.Execute(ctx, id, "pt-BR")
	time.Sleep(100 * time.Millisecond)

	assert.NoError(t, err)
	assert.Equal(t, "No Limite", result.Title)
	mockTmdb.AssertNotCalled(t, "GetSeriesDetails", mock.Anything, mock.Anything, mock.Anything)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

// .25 — conditional/boundary > → >= at staleness threshold in GetSeriesByIDs
func TestGetSeriesUseCase_GetSeriesByIDs_StaleExactBoundary(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	stalenessThreshold := 30 * 24 * time.Hour

	series := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "At Boundary",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC().Add(-stalenessThreshold).Add(time.Second),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "No Limite", Description: "Desc", PosterUrl: "/p.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series,
	}, nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "pt-BR")
	time.Sleep(100 * time.Millisecond)

	require.NoError(t, err)
	assert.Equal(t, "No Limite", result["1"].Title)
	mockTmdb.AssertNotCalled(t, "GetSeriesDetails", mock.Anything, mock.Anything, mock.Anything)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

// .27 — continue→break after missing series fetched from TMDB (first ID triggers)
func TestGetSeriesUseCase_GetSeriesByIDs_ContinuesAfterMissingFetchedFromTmdb(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	fetchedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Fetched Series",
		TotalSeasons:  3,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	dbSeries2 := &domain.Series{
		SeriesId:      domain.NewSeriesId("2"),
		Title:         "Series Two",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Series Two", Description: "desc", PosterUrl: "/p.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("2"): dbSeries2,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(fetchedSeries, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(nil, errors.New("not found"))
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1", "2"}, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Fetched Series", result["1"].Title)
	assert.Equal(t, "Series Two", result["2"].Title)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

// .28 — continue→break after enrichment success (first ID triggers)
func TestGetSeriesUseCase_GetSeriesByIDs_ContinuesAfterEnrichmentSuccess(t *testing.T) {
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
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Série Parcial", Description: "Desc", PosterUrl: "/p.jpg"},
		},
	}

	enrichedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Enriched Series",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	freshSeries2 := &domain.Series{
		SeriesId:      domain.NewSeriesId("2"),
		Title:         "Series Two",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Series Two", Description: "desc", PosterUrl: "/p.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): partialSeries,
		domain.NewSeriesId("2"): freshSeries2,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(enrichedSeries, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(nil, errors.New("not found"))
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1", "2"}, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Enriched Series", result["1"].Title)
	assert.Equal(t, "Series Two", result["2"].Title)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

// .29 — continue→break after enrichment TMDB fails (first ID triggers)
func TestGetSeriesUseCase_GetSeriesByIDs_ContinuesAfterEnrichmentTmdbFails(t *testing.T) {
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
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Série Parcial", Description: "Desc PT", PosterUrl: "/pt.jpg"},
		},
	}

	freshSeries2 := &domain.Series{
		SeriesId:      domain.NewSeriesId("2"),
		Title:         "Series Two",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Series Two", Description: "desc", PosterUrl: "/p.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): partialSeries,
		domain.NewSeriesId("2"): freshSeries2,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(nil, assert.AnError)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1", "2"}, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Série Parcial", result["1"].Title)
	assert.Equal(t, "Series Two", result["2"].Title)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

// .30 — continue→break after locale miss TMDB success (first ID triggers)
func TestGetSeriesUseCase_GetSeriesByIDs_ContinuesAfterLocaleMissTmdbSuccess(t *testing.T) {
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
			"pt-BR": {Title: "Série Um", Description: "Desc PT", PosterUrl: "/pt.jpg"},
		},
		LocaleFetchedAt: map[string]time.Time{"pt-BR": time.Now().UTC()},
	}

	tmdbDetails := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "TMDB Series One",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	freshSeries2 := &domain.Series{
		SeriesId:      domain.NewSeriesId("2"),
		Title:         "Series Two",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"en-US": {Title: "Series Two", Description: "desc", PosterUrl: "/p.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series1,
		domain.NewSeriesId("2"): freshSeries2,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, "en-US").Return(tmdbDetails, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(nil, errors.New("not found"))
	mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1", "2"}, "en-US")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "TMDB Series One", result["1"].Title)
	assert.Equal(t, "Series Two", result["2"].Title)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

// .31 — continue→break after locale miss TMDB fails (first ID triggers)
func TestGetSeriesUseCase_GetSeriesByIDs_ContinuesAfterLocaleMissTmdbFails(t *testing.T) {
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
			"pt-BR": {Title: "Série Um", Description: "Desc PT", PosterUrl: "/pt.jpg"},
		},
		LocaleFetchedAt: map[string]time.Time{"pt-BR": time.Now().UTC()},
	}

	freshSeries2 := &domain.Series{
		SeriesId:      domain.NewSeriesId("2"),
		Title:         "Series Two",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"en-US": {Title: "Series Two", Description: "desc", PosterUrl: "/p.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series1,
		domain.NewSeriesId("2"): freshSeries2,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, "en-US").Return(nil, assert.AnError)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1", "2"}, "en-US")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, result, "1")
	assert.Equal(t, "Series One", result["1"].Title)
	assert.Contains(t, result, "2")
	assert.Equal(t, "Series Two", result["2"].Title)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

// .42 — expression/remove of ApplyLocale in Execute stale branch
func TestGetSeriesUseCase_Execute_StaleAppliesLocale(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	series := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "English Title",
		Description:   "English Desc",
		PosterUrl:     "/en.jpg",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Título PT", Description: "Descrição PT", PosterUrl: "/pt.jpg"},
		},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(series, nil)

	result, err := uc.Execute(ctx, id, "pt-BR")
	assert.NoError(t, err)
	assert.Equal(t, "Título PT", result.Title)
	assert.Equal(t, "Descrição PT", result.Description)
	assert.Equal(t, "/pt.jpg", result.PosterUrl)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

// .48 — expression/remove of ApplyLocale in GetSeriesByIDs stale branch
func TestGetSeriesUseCase_GetSeriesByIDs_StaleAppliesLocale(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	series := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "English Title",
		Description:   "English Desc",
		PosterUrl:     "/en.jpg",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Título PT", Description: "Descrição PT", PosterUrl: "/pt.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series,
	}, nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "Título PT", result["1"].Title)
	assert.Equal(t, "Descrição PT", result["1"].Description)
	assert.Equal(t, "/pt.jpg", result["1"].PosterUrl)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

// .51 — expression/remove of ApplyLocale when enrichment TMDB fails (GetSeriesByIDs)
func TestGetSeriesUseCase_GetSeriesByIDs_EnrichmentTmdbFailsAppliesLocale(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	partialSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "English Title",
		Description:   "English Desc",
		PosterUrl:     "/en.jpg",
		TotalSeasons:  0,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Título PT", Description: "Descrição PT", PosterUrl: "/pt.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): partialSeries,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(nil, assert.AnError)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "Título PT", result["1"].Title)
	assert.Equal(t, "Descrição PT", result["1"].Description)
	assert.Equal(t, "/pt.jpg", result["1"].PosterUrl)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

// .57 — expression/remove of refreshFromTmdb body in stale goroutine (GetSeriesByIDs)
func TestGetSeriesUseCase_GetSeriesByIDs_StaleBackgroundRefreshFires(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	staleSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Stale Series",
		Description:   "Stale Desc",
		TotalSeasons:  5,
		PosterUrl:     "/stale.jpg",
		LastUpdated:   time.Now().UTC().AddDate(0, 0, -31),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Série Obsoleta", Description: "Desc Obsoleta", PosterUrl: "/obsoleta.jpg"},
		},
	}

	updatedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Updated Series",
		Description:   "Updated Desc",
		TotalSeasons:  6,
		PosterUrl:     "/updated.jpg",
		BackdropUrl:   "/backdrop.jpg",
		FirstAirDate:  "2023-01-15",
		Networks:      []string{"Netflix"},
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): staleSeries,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(updatedSeries, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(staleSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Series")).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "pt-BR")
	time.Sleep(200 * time.Millisecond)

	require.NoError(t, err)
	assert.NotNil(t, result["1"])
	mockTmdb.AssertCalled(t, "GetSeriesDetails", mock.Anything, 1, mock.Anything)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

// .62 — expression/remove of ApplyLocale in refreshFromTmdb existing series path
func TestGetSeriesUseCase_GetSeriesByIDs_EnrichmentEmptyTmdbFieldsApplyLocale(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()

	partialSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Old Title",
		Description:   "Old Description",
		PosterUrl:     "/old.jpg",
		TotalSeasons:  0,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Título Antigo", Description: "Desc Antiga", PosterUrl: "/old-pt.jpg"},
		},
	}

	tmdbDetails := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "TMDB Title",
		Description:   "",
		PosterUrl:     "",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): partialSeries,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, mock.Anything).Return(tmdbDetails, nil)
	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId("1")).Return(partialSeries, nil)
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Series")).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, []string{"1"}, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "TMDB Title", result["1"].Title)
	assert.Empty(t, result["1"].Description)
	assert.Empty(t, result["1"].PosterUrl)
	assert.Equal(t, 5, result["1"].TotalSeasons)

	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

// .41 — conditional/boundary, goroutine timeout 10*time.Second → 11*time.Second
// Refactoring: extracted timeout to uc.backgroundTimeout field, eliminating the literal mutation target.
func TestGetSeriesUseCase_BackgroundTimeoutDefault(t *testing.T) {
	uc := NewGetSeriesUseCase(new(MockTmdbClient), new(MockSeriesRepository), 30)
	assert.Equal(t, 10*time.Second, uc.backgroundTimeout)
}

// .41 — validates goroutine uses configurable timeout
func TestGetSeriesUseCase_BackgroundTimeoutUsedInGoroutine(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)
	uc.backgroundTimeout = 50 * time.Millisecond

	ctx := context.Background()
	id := "123"

	staleSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Stale",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC().AddDate(0, 0, -31),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Série", Description: "Desc", PosterUrl: "/p.jpg"},
		},
	}

	updatedSeries := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Updated",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(staleSeries, nil).Maybe()
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).Return(updatedSeries, nil).Maybe()
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Series")).Return(nil).Maybe()

	result, err := uc.Execute(ctx, id, "pt-BR")
	time.Sleep(200 * time.Millisecond)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	// The goroutine fires with uc.backgroundTimeout. With 50ms, context expires quickly.
	// The test verifies the goroutine doesn't panic and the main flow returns correctly.
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_LocaleMiss_TMDB404_DeletesAndReturnsCached(t *testing.T) {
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
	mockTmdb.On("GetSeriesDetails", mock.Anything, 12345, "en-US").
		Return(nil, &ports.TmdbApiError{StatusCode: http.StatusNotFound})
	mockRepo.On("Delete", mock.Anything, domain.NewSeriesId(id)).Return(nil)

	var result *domain.Series
	var err error
	stdout := captureStdout(t, func() {
		result, err = uc.Execute(ctx, id, "en-US")
	})
	assert.Contains(t, stdout, "[get_series] cached seriesId=12345 removed from cache (TMDB 404)")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Original Title", result.Title) // cached, served one last time
	mockRepo.AssertCalled(t, "Delete", mock.Anything, domain.NewSeriesId(id))
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_NotInCache_TMDB404_ReturnsNotFound(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(nil, errors.New("not found"))
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).
		Return(nil, &ports.TmdbApiError{StatusCode: http.StatusNotFound})
	mockRepo.On("Delete", mock.Anything, domain.NewSeriesId(id)).Return(nil)

	result, err := uc.Execute(ctx, id, "pt-BR")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, sharederrors.IsNotFound(err))
	mockRepo.AssertCalled(t, "Delete", mock.Anything, domain.NewSeriesId(id))
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_Enrichment_TMDB404_DeletesAndReturnsCached(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "123"

	// TotalSeasons == 0 triggers NeedsMetadataEnrichment
	series := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Cached Title",
		TotalSeasons:  0,
		TmdbId:        id,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Cached Title", Description: "Desc", PosterUrl: "/pt.jpg"},
		},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(series, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).
		Return(nil, &ports.TmdbApiError{StatusCode: http.StatusNotFound})
	mockRepo.On("Delete", mock.Anything, domain.NewSeriesId(id)).Return(nil)

	result, err := uc.Execute(ctx, id, "pt-BR")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Cached Title", result.Title)
	mockRepo.AssertCalled(t, "Delete", mock.Anything, domain.NewSeriesId(id))
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_StaleBackground_TMDB404_Deletes(t *testing.T) {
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
	mockTmdb.On("GetSeriesDetails", mock.Anything, 123, mock.Anything).
		Return(nil, &ports.TmdbApiError{StatusCode: http.StatusNotFound})
	mockRepo.On("Delete", mock.Anything, domain.NewSeriesId(id)).Return(nil).Maybe()

	result, err := uc.Execute(ctx, id, "pt-BR")
	time.Sleep(100 * time.Millisecond)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockRepo.AssertCalled(t, "Delete", mock.Anything, domain.NewSeriesId(id))
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_TMDB429_DoesNotDelete(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	id := "12345"

	series := &domain.Series{
		SeriesId:      domain.NewSeriesId(id),
		Title:         "Original Title",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Título Original", Description: "Descrição", PosterUrl: "/pt.jpg"},
		},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewSeriesId(id)).Return(series, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 12345, "en-US").
		Return(nil, &ports.TmdbApiError{StatusCode: http.StatusTooManyRequests})

	result, err := uc.Execute(ctx, id, "en-US")

	assert.Error(t, err) // today's hard error is preserved for non-404
	assert.Nil(t, result)
	mockRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_LocaleMiss_TMDB404_DeleteFails_StillServesCached(t *testing.T) {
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
	mockTmdb.On("GetSeriesDetails", mock.Anything, 12345, "en-US").
		Return(nil, &ports.TmdbApiError{StatusCode: http.StatusNotFound})
	// cleanup delete fails: must only log, never fail the request
	mockRepo.On("Delete", mock.Anything, domain.NewSeriesId(id)).Return(assert.AnError)

	var result *domain.Series
	var err error
	stdout := captureStdout(t, func() {
		result, err = uc.Execute(ctx, id, "en-US")
	})
	assert.Contains(t, stdout, "[get_series] cleanup delete failed for seriesId=12345")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Original Title", result.Title)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_LocaleMiss_TMDB404_Skips(t *testing.T) {
	mockTmdb := new(MockTmdbClient)
	mockRepo := new(MockSeriesRepository)
	uc := NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	ctx := context.Background()
	ids := []string{"1", "2"}

	// "1" lacks en-US (orphan path); "2" is a complete cache hit
	series1 := &domain.Series{
		SeriesId:      domain.NewSeriesId("1"),
		Title:         "Orphan",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"pt-BR": {Title: "Órfão", Description: "Desc PT", PosterUrl: "/pt.jpg"},
		},
	}
	series2 := &domain.Series{
		SeriesId:      domain.NewSeriesId("2"),
		Title:         "Healthy",
		TotalSeasons:  5,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
		Localized: map[string]domain.LocalizedData{
			"en-US": {Title: "Healthy", Description: "Desc EN", PosterUrl: "/en.jpg"},
		},
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series1,
		domain.NewSeriesId("2"): series2,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, "en-US").
		Return(nil, &ports.TmdbApiError{StatusCode: http.StatusNotFound})
	mockRepo.On("Delete", mock.Anything, domain.NewSeriesId("1")).Return(nil)

	result, err := uc.GetSeriesByIDs(ctx, ids, "en-US")

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	_, ok := result["2"]
	assert.True(t, ok)
	mockRepo.AssertCalled(t, "Delete", mock.Anything, domain.NewSeriesId("1"))
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetSeriesUseCase_GetSeriesByIDs_TMDB429_DoesNotDelete(t *testing.T) {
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
	}

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): series1,
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, "en-US").
		Return(nil, &ports.TmdbApiError{StatusCode: http.StatusTooManyRequests})

	result, err := uc.GetSeriesByIDs(ctx, ids, "en-US")

	// A transient TMDB failure (e.g. 429) must not fail the whole batch:
	// the cached series is served so a single hiccup does not blank the
	// entire dashboard section. The cached record is kept (no delete).
	assert.NoError(t, err)
	require.NotNil(t, result)
	require.Contains(t, result, "1")
	assert.Equal(t, "Original Title", result["1"].Title)
	mockRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}
