package domain

import (
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
)

func TestNewMovie_Success(t *testing.T) {
	m, err := NewMovie(
		NewMovieId("mv_123"),
		"Inception",
		"A thief who steals corporate secrets through dream-sharing technology",
		GenreSciFi,
		148,
		"2010-07-16",
		"/inception.jpg",
		"/inception_bg.jpg",
		"tmdb_27205",
	)
	assert.NoError(t, err)
	assert.NotNil(t, m)
	assert.Equal(t, NewMovieId("mv_123"), m.MovieId)
	assert.Equal(t, "Inception", m.Title)
	assert.Equal(t, "A thief who steals corporate secrets through dream-sharing technology", m.Overview)
	assert.Equal(t, GenreSciFi, m.Genre)
	assert.Equal(t, 148, m.Runtime)
	assert.Equal(t, "2010-07-16", m.ReleaseDate)
	assert.Equal(t, "/inception.jpg", m.PosterUrl)
	assert.Equal(t, "/inception_bg.jpg", m.BackdropUrl)
	assert.Equal(t, "tmdb_27205", m.TmdbId)
	assert.WithinDuration(t, time.Now().UTC(), m.LastUpdated, time.Second)
}

func TestNewMovie_EmptyTitle(t *testing.T) {
	_, err := NewMovie(
		NewMovieId("mv_123"),
		"",
		"Overview",
		GenreAction,
		120,
		"2024-01-01",
		"/poster.jpg",
		"/backdrop.jpg",
		"tmdb_1",
	)
	assert.Error(t, err)
	var de *errors.DomainError
	assert.ErrorAs(t, err, &de)
	assert.Equal(t, "VALIDATION_ERROR", de.Code)
	assert.Contains(t, de.Message, "title")
	assert.Contains(t, de.Message, "cannot be empty")
}

func TestNewMovie_NonZeroRuntime(t *testing.T) {
	// runtime=1 should be accepted (boundary: original checks runtime <= 0)
	m, err := NewMovie(
		NewMovieId("mv_1"),
		"Test",
		"A test movie with runtime=1",
		GenreAction,
		1,
		"2024-01-01",
		"/poster.jpg",
		"/backdrop.jpg",
		"tmdb_1",
	)
	assert.NoError(t, err)
	assert.NotNil(t, m)
	assert.Equal(t, 1, m.Runtime)
}

func TestNewMovie_ZeroRuntime(t *testing.T) {
	_, err := NewMovie(
		NewMovieId("mv_123"),
		"Inception",
		"Overview",
		GenreAction,
		0,
		"2024-01-01",
		"/poster.jpg",
		"/backdrop.jpg",
		"tmdb_1",
	)
	assert.Error(t, err)
	var de *errors.DomainError
	assert.ErrorAs(t, err, &de)
	assert.Equal(t, "VALIDATION_ERROR", de.Code)
	assert.Contains(t, de.Message, "runtime")
	assert.Contains(t, de.Message, "must be positive")
}

func TestMovie_UpdateTmdbMetrics(t *testing.T) {
	m, _ := NewMovie(
		NewMovieId("mv_123"),
		"Inception",
		"A thief who steals corporate secrets through dream-sharing technology",
		GenreSciFi,
		148,
		"2010-07-16",
		"/inception.jpg",
		"/inception_bg.jpg",
		"27205",
	)
	previouslyUpdated := m.LastUpdated
	originCountry := []string{"US", "GB"}

	time.Sleep(time.Millisecond)
	m.UpdateTmdbMetrics(8.4, 35000, 85.5, originCountry, "Released")
	originCountry[0] = "CA"

	assert.InDelta(t, 8.4, m.VoteAverage, 0.0001)
	assert.Equal(t, 35000, m.VoteCount)
	assert.InDelta(t, 85.5, m.Popularity, 0.0001)
	assert.Equal(t, []string{"US", "GB"}, m.OriginCountry)
	assert.Equal(t, "Released", m.Status)
	assert.True(t, m.LastUpdated.After(previouslyUpdated))
	assert.WithinDuration(t, time.Now().UTC(), m.LastUpdated, time.Second)
}

func TestMovie_UpdateMetadata(t *testing.T) {
	m, _ := NewMovie(
		NewMovieId("mv_123"),
		"Inception",
		"A thief who steals corporate secrets through dream-sharing technology",
		GenreSciFi,
		148,
		"2010-07-16",
		"/inception.jpg",
		"/inception_bg.jpg",
		"tmdb_27205",
	)

	time.Sleep(time.Millisecond)

	err := m.UpdateMetadata(
		"The Dark Knight",
		"When a menace known as the Joker wreaks havoc",
		GenreAction,
		152,
		"2008-07-18",
		"/dark_knight.jpg",
		"/dark_knight_bg.jpg",
	)
	assert.NoError(t, err)
	assert.Equal(t, "The Dark Knight", m.Title)
	assert.Equal(t, "When a menace known as the Joker wreaks havoc", m.Overview)
	assert.Equal(t, GenreAction, m.Genre)
	assert.Equal(t, 152, m.Runtime)
	assert.Equal(t, "2008-07-18", m.ReleaseDate)
	assert.Equal(t, "/dark_knight.jpg", m.PosterUrl)
	assert.Equal(t, "/dark_knight_bg.jpg", m.BackdropUrl)
	assert.WithinDuration(t, time.Now().UTC(), m.LastUpdated, time.Second)
}

func TestMovie_NeedsMetadataEnrichment(t *testing.T) {
	tests := []struct {
		name          string
		runtime       int
		movieLanguage string
		locale        string
		want          bool
	}{
		{name: "missing runtime enriches", runtime: 0, locale: "en-US", movieLanguage: "en-US", want: true},
		{name: "positive runtime one does not enrich without locale mismatch", runtime: 1, locale: "en-US", movieLanguage: "en-US", want: false},
		{name: "positive runtime enriches on locale mismatch", runtime: 120, locale: "pt-BR", movieLanguage: "en-US", want: true},
		{name: "empty requested locale never enriches by locale", runtime: 120, locale: "", movieLanguage: "en-US", want: false},
		{name: "empty movie language never enriches by locale", runtime: 120, locale: "pt-BR", movieLanguage: "", want: false},
		{name: "matching locale does not enrich", runtime: 120, locale: "pt-BR", movieLanguage: "pt-BR", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &Movie{Runtime: tt.runtime, Language: tt.movieLanguage}
			assert.Equal(t, tt.want, m.NeedsMetadataEnrichment(tt.locale))
		})
	}
}

func TestMovieId_String(t *testing.T) {
	id := NewMovieId("mv_456")
	assert.Equal(t, "mv_456", id.String())
}
