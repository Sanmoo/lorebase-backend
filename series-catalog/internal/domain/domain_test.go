package domain

import (
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSeriesId(t *testing.T) {
	id := NewSeriesId("series-123")
	assert.Equal(t, "series-123", id.String())
}

func TestGenreConstants(t *testing.T) {
	assert.Equal(t, Genre("Drama"), GenreDrama)
	assert.Equal(t, Genre("Comedy"), GenreComedy)
	assert.Equal(t, Genre("Action"), GenreAction)
	assert.Equal(t, Genre("Sci-Fi"), GenreSciFi)
	assert.Equal(t, Genre("Horror"), GenreHorror)
	assert.Equal(t, Genre("Thriller"), GenreThriller)
	assert.Equal(t, Genre("Romance"), GenreRomance)
	assert.Equal(t, Genre("Other"), GenreOther)
}

func TestNewSeries_Success(t *testing.T) {
	seriesId := NewSeriesId("series-123")
	series, err := NewSeries(
		seriesId,
		"Breaking Bad",
		"A high school chemistry teacher turned methamphetamine manufacturer",
		GenreDrama,
		5,
		"https://example.com/poster.jpg",
		"https://example.com/backdrop.jpg",
		"2008-01-20",
		[]string{"AMC"},
		"tmdb-12345",
		"Returning Series",
	)

	require.NoError(t, err)
	require.NotNil(t, series)

	assert.Equal(t, seriesId, series.SeriesId)
	assert.Equal(t, "Breaking Bad", series.Title)
	assert.Equal(t, "A high school chemistry teacher turned methamphetamine manufacturer", series.Description)
	assert.Equal(t, GenreDrama, series.Genre)
	assert.Equal(t, 5, series.TotalSeasons)
	assert.Equal(t, "https://example.com/poster.jpg", series.PosterUrl)
	assert.Equal(t, "https://example.com/backdrop.jpg", series.BackdropUrl)
	assert.Equal(t, "2008-01-20", series.FirstAirDate)
	assert.Equal(t, []string{"AMC"}, series.Networks)
	assert.Equal(t, "tmdb-12345", series.TmdbId)
	assert.Equal(t, "Returning Series", series.Status)
	assert.Equal(t, CurrentSchemaVersion, series.SchemaVersion)
	assert.WithinDuration(t, time.Now().UTC(), series.LastUpdated, time.Second)
}

func TestNewSeries_NilNetworksNormalized(t *testing.T) {
	seriesId := NewSeriesId("series-123")
	series, err := NewSeries(
		seriesId,
		"Breaking Bad",
		"Description",
		GenreDrama,
		5,
		"https://example.com/poster.jpg",
		"https://example.com/backdrop.jpg",
		"2008-01-20",
		nil,
		"tmdb-12345",
		"Returning Series",
	)

	require.NoError(t, err)
	require.NotNil(t, series)
	require.NotNil(t, series.Networks)
	assert.Empty(t, series.Networks)
}

func TestNewSeries_EmptyTitle(t *testing.T) {
	seriesId := NewSeriesId("series-123")
	series, err := NewSeries(
		seriesId,
		"",
		"Description",
		GenreDrama,
		5,
		"https://example.com/poster.jpg",
		"",
		"",
		nil,
		"tmdb-12345",
		"",
	)

	require.Error(t, err)
	assert.Nil(t, series)

	domainErr, ok := err.(*errors.DomainError)
	require.True(t, ok)
	assert.Equal(t, "VALIDATION_ERROR", domainErr.Code)
	assert.Contains(t, domainErr.Message, "title")
}

func TestNewSeries_InvalidTotalSeasons(t *testing.T) {
	seriesId := NewSeriesId("series-123")
	series, err := NewSeries(
		seriesId,
		"Breaking Bad",
		"Description",
		GenreDrama,
		-1,
		"https://example.com/poster.jpg",
		"",
		"",
		nil,
		"tmdb-12345",
		"",
	)

	require.Error(t, err)
	assert.Nil(t, series)

	domainErr, ok := err.(*errors.DomainError)
	require.True(t, ok)
	assert.Equal(t, "VALIDATION_ERROR", domainErr.Code)
	assert.Contains(t, domainErr.Message, "totalSeasons")
}

func TestNewSeries_SeasonCountOne(t *testing.T) {
	seriesId := NewSeriesId("series-123")
	series, err := NewSeries(
		seriesId,
		"One Season Show",
		"A show with exactly one season",
		GenreDrama,
		1,
		"https://example.com/poster.jpg",
		"",
		"",
		nil,
		"tmdb-12345",
		"",
	)

	require.NoError(t, err)
	require.NotNil(t, series)
	assert.Equal(t, 1, series.TotalSeasons)
}

func TestNewSeries_TotalSeasonsZero(t *testing.T) {
	seriesId := NewSeriesId("series-123")
	series, err := NewSeries(
		seriesId,
		"Zero Seasons",
		"Placeholder/seed record",
		GenreDrama,
		0,
		"https://example.com/poster.jpg",
		"",
		"",
		nil,
		"tmdb-12345",
		"",
	)

	require.NoError(t, err)
	require.NotNil(t, series)
	assert.Equal(t, 0, series.TotalSeasons)
}

func TestSeries_UpdateMetadata(t *testing.T) {
	seriesId := NewSeriesId("series-123")
	series, err := NewSeries(
		seriesId,
		"Breaking Bad",
		"Original description",
		GenreDrama,
		5,
		"https://example.com/old-poster.jpg",
		"",
		"",
		nil,
		"tmdb-12345",
		"",
	)
	require.NoError(t, err)

	// Wait a bit to ensure LastUpdated changes
	time.Sleep(10 * time.Millisecond)
	oldUpdated := series.LastUpdated

	// Update all fields
	err = series.UpdateMetadata(
		"Better Call Saul",
		"A spin-off of Breaking Bad",
		GenreComedy,
		6,
		"https://example.com/new-poster.jpg",
		"https://example.com/new-backdrop.jpg",
		"2015-02-08",
		[]string{"AMC", "Netflix"},
		"Ended",
	)

	require.NoError(t, err)
	assert.Equal(t, "Better Call Saul", series.Title)
	assert.Equal(t, "A spin-off of Breaking Bad", series.Description)
	assert.Equal(t, GenreComedy, series.Genre)
	assert.Equal(t, 6, series.TotalSeasons)
	assert.Equal(t, "https://example.com/new-poster.jpg", series.PosterUrl)
	assert.Equal(t, "https://example.com/new-backdrop.jpg", series.BackdropUrl)
	assert.Equal(t, "2015-02-08", series.FirstAirDate)
	assert.Equal(t, []string{"AMC", "Netflix"}, series.Networks)
	assert.Equal(t, "Ended", series.Status)
	assert.Equal(t, CurrentSchemaVersion, series.SchemaVersion)
	assert.True(t, series.LastUpdated.After(oldUpdated))
}

func TestSeries_UpdateMetadata_AdvancesSchemaVersionFromLegacyValue(t *testing.T) {
	series := &Series{
		SeriesId:      NewSeriesId("series-123"),
		Title:         "Breaking Bad",
		Description:   "Original description",
		Genre:         GenreDrama,
		TotalSeasons:  5,
		PosterUrl:     "https://example.com/old-poster.jpg",
		BackdropUrl:   "https://example.com/old-backdrop.jpg",
		FirstAirDate:  "2008-01-20",
		Networks:      []string{"AMC"},
		TmdbId:        "tmdb-12345",
		Status:        "Returning Series",
		SchemaVersion: 0,
	}

	err := series.UpdateMetadata("", "", "", 0, "", "", "", nil, "")
	require.NoError(t, err)
	assert.Equal(t, CurrentSchemaVersion, series.SchemaVersion)
}

func TestSeries_UpdateMetadata_PartialUpdate(t *testing.T) {
	seriesId := NewSeriesId("series-123")
	series, err := NewSeries(
		seriesId,
		"Breaking Bad",
		"Original description",
		GenreDrama,
		5,
		"https://example.com/poster.jpg",
		"https://example.com/backdrop.jpg",
		"2008-01-20",
		[]string{"AMC"},
		"tmdb-12345",
		"",
	)
	require.NoError(t, err)

	oldDescription := series.Description
	oldGenre := series.Genre
	oldTotalSeasons := series.TotalSeasons
	oldPosterUrl := series.PosterUrl
	oldBackdropUrl := series.BackdropUrl
	oldFirstAirDate := series.FirstAirDate
	oldNetworks := series.Networks

	// Update only title
	err = series.UpdateMetadata("Better Call Saul", "", "", 0, "", "", "", nil, "")

	require.NoError(t, err)
	assert.Equal(t, "Better Call Saul", series.Title)
	assert.Equal(t, oldDescription, series.Description)
	assert.Equal(t, oldGenre, series.Genre)
	assert.Equal(t, oldTotalSeasons, series.TotalSeasons)
	assert.Equal(t, oldPosterUrl, series.PosterUrl)
	assert.Equal(t, oldBackdropUrl, series.BackdropUrl)
	assert.Equal(t, oldFirstAirDate, series.FirstAirDate)
	assert.Equal(t, oldNetworks, series.Networks)
}

func TestSeries_UpdateMetadata_SeasonCountOne(t *testing.T) {
	seriesId := NewSeriesId("series-123")
	series, err := NewSeries(
		seriesId,
		"Breaking Bad",
		"Original description",
		GenreDrama,
		5,
		"https://example.com/poster.jpg",
		"",
		"",
		nil,
		"tmdb-12345",
		"",
	)
	require.NoError(t, err)

	// Update with totalSeasons = 1 (boundary: should pass > 0 check)
	err = series.UpdateMetadata("", "", "", 1, "", "", "", nil, "")
	require.NoError(t, err)
	assert.Equal(t, 1, series.TotalSeasons)
}

func TestSeries_UpdateMetadata_EmptyValuesIgnored(t *testing.T) {
	seriesId := NewSeriesId("series-123")
	series, err := NewSeries(
		seriesId,
		"Breaking Bad",
		"Original description",
		GenreDrama,
		5,
		"https://example.com/poster.jpg",
		"https://example.com/backdrop.jpg",
		"2008-01-20",
		[]string{"AMC"},
		"tmdb-12345",
		"",
	)
	require.NoError(t, err)

	originalValues := *series

	// Try to update with empty values - all should be ignored
	err = series.UpdateMetadata("", "", "", 0, "", "", "", nil, "")

	require.NoError(t, err)
	assert.Equal(t, originalValues.Title, series.Title)
	assert.Equal(t, originalValues.Description, series.Description)
	assert.Equal(t, originalValues.Genre, series.Genre)
	assert.Equal(t, originalValues.TotalSeasons, series.TotalSeasons)
	assert.Equal(t, originalValues.PosterUrl, series.PosterUrl)
	assert.Equal(t, originalValues.BackdropUrl, series.BackdropUrl)
	assert.Equal(t, originalValues.FirstAirDate, series.FirstAirDate)
	assert.Equal(t, originalValues.Networks, series.Networks)
	// LastUpdated should still be updated even when no values change
	assert.True(t, series.LastUpdated.After(originalValues.LastUpdated) || series.LastUpdated.Equal(originalValues.LastUpdated))
}

func TestSeries_ApplyLocale_NilLocalized(t *testing.T) {
	s := &Series{
		SeriesId: NewSeriesId("123"),
		Title:    "Original Title",
	}
	s.ApplyLocale("pt-BR")
	assert.Equal(t, "Original Title", s.Title)
}

func TestSeries_NeedsMetadataEnrichment(t *testing.T) {
	tests := []struct {
		name          string
		schemaVersion int
		totalSeasons  int
		language      string
		seriesLang    string
		expected      bool
	}{
		{"schema version 0 needs enrichment", 0, 5, "", "", true},
		{"schema version 1 with placeholder seasons needs enrichment", 1, 0, "", "", true},
		{"schema version 1 with valid seasons needs enrichment", 1, 5, "", "", true},
		{"schema version 2 with 0 seasons needs enrichment", 2, 0, "", "", true},
		{"schema version 2 with valid seasons still needs enrichment (current is 4)", 2, 5, "", "", true},
		{"schema version 3 with 0 seasons needs enrichment", 3, 0, "", "", true},
		{"schema version 3 with valid seasons needs enrichment (current is 4)", 3, 5, "", "", true},
		{"schema version 4 with valid seasons does not need enrichment", 4, 5, "", "", false},
		{"language match does not need enrichment", 4, 5, "en", "en", false},
		{"language mismatch needs enrichment", 4, 5, "en", "pt", true},
		{"empty series language skips language check", 4, 5, "en", "", false},
		{"empty param language skips language check", 4, 5, "", "en", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Series{
				SeriesId:      NewSeriesId("123"),
				Title:         "Test",
				TotalSeasons:  tt.totalSeasons,
				SchemaVersion: tt.schemaVersion,
				Language:      tt.seriesLang,
			}
			assert.Equal(t, tt.expected, s.NeedsMetadataEnrichment(tt.language))
		})
	}
}

func TestSeries_UpdateEnrichment(t *testing.T) {
	s := &Series{
		SeriesId:      NewSeriesId("123"),
		Title:         "Test",
		SchemaVersion: 2,
	}

	enrichment := &TmdbEnrichment{
		VoteAverage: 8.5,
		VoteCount:   100,
	}

	s.UpdateEnrichment(enrichment)

	assert.Equal(t, enrichment, s.TmdbEnrichment)
	assert.Equal(t, CurrentSchemaVersion, s.SchemaVersion)
	assert.False(t, s.LastUpdated.IsZero())
}
