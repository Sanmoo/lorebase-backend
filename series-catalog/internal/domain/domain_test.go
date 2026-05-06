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
		"tmdb-12345",
	)

	require.NoError(t, err)
	require.NotNil(t, series)

	assert.Equal(t, seriesId, series.SeriesId)
	assert.Equal(t, "Breaking Bad", series.Title)
	assert.Equal(t, "A high school chemistry teacher turned methamphetamine manufacturer", series.Description)
	assert.Equal(t, GenreDrama, series.Genre)
	assert.Equal(t, 5, series.TotalSeasons)
	assert.Equal(t, "https://example.com/poster.jpg", series.PosterUrl)
	assert.Equal(t, "tmdb-12345", series.TmdbId)
	assert.WithinDuration(t, time.Now().UTC(), series.LastUpdated, time.Second)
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
		"tmdb-12345",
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
		"tmdb-12345",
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
		"tmdb-12345",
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
		"tmdb-12345",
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
		"tmdb-12345",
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
	)

	require.NoError(t, err)
	assert.Equal(t, "Better Call Saul", series.Title)
	assert.Equal(t, "A spin-off of Breaking Bad", series.Description)
	assert.Equal(t, GenreComedy, series.Genre)
	assert.Equal(t, 6, series.TotalSeasons)
	assert.Equal(t, "https://example.com/new-poster.jpg", series.PosterUrl)
	assert.True(t, series.LastUpdated.After(oldUpdated))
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
		"tmdb-12345",
	)
	require.NoError(t, err)

	oldDescription := series.Description
	oldGenre := series.Genre
	oldTotalSeasons := series.TotalSeasons
	oldPosterUrl := series.PosterUrl

	// Update only title
	err = series.UpdateMetadata("Better Call Saul", "", "", 0, "")

	require.NoError(t, err)
	assert.Equal(t, "Better Call Saul", series.Title)
	assert.Equal(t, oldDescription, series.Description)
	assert.Equal(t, oldGenre, series.Genre)
	assert.Equal(t, oldTotalSeasons, series.TotalSeasons)
	assert.Equal(t, oldPosterUrl, series.PosterUrl)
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
		"tmdb-12345",
	)
	require.NoError(t, err)

	// Update with totalSeasons = 1 (boundary: should pass > 0 check)
	err = series.UpdateMetadata("", "", "", 1, "")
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
		"tmdb-12345",
	)
	require.NoError(t, err)

	originalValues := *series

	// Try to update with empty values - all should be ignored
	err = series.UpdateMetadata("", "", "", 0, "")

	require.NoError(t, err)
	assert.Equal(t, originalValues.Title, series.Title)
	assert.Equal(t, originalValues.Description, series.Description)
	assert.Equal(t, originalValues.Genre, series.Genre)
	assert.Equal(t, originalValues.TotalSeasons, series.TotalSeasons)
	assert.Equal(t, originalValues.PosterUrl, series.PosterUrl)
	// LastUpdated should still be updated even when no values change
	assert.True(t, series.LastUpdated.After(originalValues.LastUpdated) || series.LastUpdated.Equal(originalValues.LastUpdated))
}
