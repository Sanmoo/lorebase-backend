package dto

import (
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFromDomain_FullData(t *testing.T) {
	m := &domain.Movie{
		MovieId:       domain.NewMovieId("27205"),
		TmdbId:        "27205",
		Title:         "Inception",
		Overview:      "A mind-bending thriller",
		Genre:         domain.GenreSciFi,
		Runtime:       148,
		ReleaseDate:   "2010-07-16",
		PosterUrl:     "/inception.jpg",
		BackdropUrl:   "/inception_bg.jpg",
		Language:      "en-US",
		VoteAverage:   8.4,
		VoteCount:     35000,
		Popularity:    85.0,
		OriginCountry: []string{"US", "UK"},
		Status:        "Released",
		LastUpdated:   time.Now().UTC(),
	}

	resp := FromDomain(m)

	require.NotNil(t, resp)
	assert.Equal(t, "27205", resp.MovieId)
	assert.Equal(t, 27205, resp.TmdbID)
	assert.Equal(t, "Inception", resp.Title)
	assert.Equal(t, "A mind-bending thriller", resp.Overview)
	assert.Equal(t, "/inception.jpg", resp.PosterPath)
	assert.Equal(t, "/inception_bg.jpg", resp.BackdropPath)
	assert.Equal(t, "Sci-Fi", resp.Genre)
	assert.Equal(t, 148, resp.Runtime)
	assert.Equal(t, "2010-07-16", resp.ReleaseDate)
	assert.Equal(t, "en-US", resp.Language)
	assert.InDelta(t, 8.4, resp.VoteAverage, 0.0001)
	assert.Equal(t, 35000, resp.VoteCount)
	assert.InDelta(t, 85.0, resp.Popularity, 0.0001)
	assert.Equal(t, []string{"US", "UK"}, resp.OriginCountry)
	assert.Equal(t, "Released", resp.Status)
}

func TestFromDomain_DefensivelyCopiesOriginCountry(t *testing.T) {
	m := &domain.Movie{
		MovieId:       domain.NewMovieId("27205"),
		Title:         "Inception",
		OriginCountry: []string{"US", "UK"},
	}

	resp := FromDomain(m)
	require.NotNil(t, resp)
	resp.OriginCountry[0] = "CA"

	assert.Equal(t, []string{"US", "UK"}, m.OriginCountry)
	assert.Equal(t, []string{"CA", "UK"}, resp.OriginCountry)
}

func TestFromDomain_NilMovie(t *testing.T) {
	resp := FromDomain(nil)
	assert.Nil(t, resp)
}

func TestFromDomain_EmptyTmdbId(t *testing.T) {
	m := &domain.Movie{
		MovieId:     domain.NewMovieId("1"),
		Title:       "No TMDB",
		Genre:       domain.GenreAction,
		TmdbId:      "",
		LastUpdated: time.Now().UTC(),
	}

	resp := FromDomain(m)

	assert.Equal(t, 0, resp.TmdbID)
	assert.Equal(t, "Action", resp.Genre)
}

func TestFromDomain_NonNumericTmdbId(t *testing.T) {
	m := &domain.Movie{
		MovieId:     domain.NewMovieId("2"),
		Title:       "Invalid TMDB",
		Genre:       domain.GenreDrama,
		TmdbId:      "not-a-number",
		LastUpdated: time.Now().UTC(),
	}

	resp := FromDomain(m)

	assert.Equal(t, 0, resp.TmdbID)
	assert.Equal(t, "Drama", resp.Genre)
}

func TestFromDomain_EmptyFields(t *testing.T) {
	m := &domain.Movie{
		MovieId:     domain.NewMovieId("1"),
		Title:       "Test",
		Genre:       domain.Genre(""),
		LastUpdated: time.Now().UTC(),
	}

	resp := FromDomain(m)

	assert.Equal(t, "1", resp.MovieId)
	assert.Equal(t, "Test", resp.Title)
	assert.Equal(t, "", resp.Genre)
	assert.Equal(t, 0, resp.Runtime)
	assert.Empty(t, resp.Overview)
	assert.Empty(t, resp.ReleaseDate)
	assert.Empty(t, resp.PosterPath)
	assert.Empty(t, resp.BackdropPath)
}
