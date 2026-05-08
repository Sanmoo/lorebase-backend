package dto

import (
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestFromDomain_Success(t *testing.T) {
	s := &domain.Series{
		SeriesId:     domain.NewSeriesId("series-abc"),
		Title:        "Test Series",
		Description:  "A test overview",
		Genre:        domain.GenreDrama,
		TotalSeasons: 5,
		PosterUrl:    "/poster.jpg",
		TmdbId:       "12345",
		Status:       "Returning Series",
		LastUpdated:  time.Now().UTC(),
	}

	resp := FromDomain(s)

	assert.Equal(t, "series-abc", resp.SeriesID)
	assert.Equal(t, 12345, resp.TmdbID)
	assert.Equal(t, "Test Series", resp.Title)
	assert.Equal(t, "A test overview", resp.Overview)
	assert.Equal(t, "/poster.jpg", resp.PosterPath)
	assert.Equal(t, []string{"Drama"}, resp.Genres)
	assert.Equal(t, 5, resp.SeasonCount)
	assert.Equal(t, "Returning Series", resp.Status)
	assert.Contains(t, resp.CreatedAt, "T")
}

func TestFromDomain_EmptyFields(t *testing.T) {
	s := &domain.Series{
		SeriesId:    domain.NewSeriesId("series-xyz"),
		Title:       "Minimal",
		Description: "Minimal",
		Genre:       "",
		TmdbId:      "not-a-number",
		LastUpdated: time.Now().UTC(),
	}

	resp := FromDomain(s)

	assert.Equal(t, 0, resp.TmdbID)
	assert.Empty(t, resp.PosterPath)
	assert.Equal(t, "Minimal", resp.Title)
}

func TestFromDomain_EmptyTmdbId(t *testing.T) {
	s := &domain.Series{
		SeriesId:    domain.NewSeriesId("series-1"),
		Title:       "No TMDB",
		Description: "No TMDB ID",
		Genre:       domain.GenreAction,
		TmdbId:      "",
		LastUpdated: time.Now().UTC(),
	}

	resp := FromDomain(s)

	assert.Equal(t, 0, resp.TmdbID)
	assert.Equal(t, []string{"Action"}, resp.Genres)
}

func TestFromDomain_EmptyGenre(t *testing.T) {
	s := &domain.Series{
		SeriesId:    domain.NewSeriesId("series-1"),
		Title:       "No Genre",
		Description: "No genre test",
		Genre:       domain.Genre(""),
		TmdbId:      "999",
		LastUpdated: time.Now().UTC(),
	}

	resp := FromDomain(s)
	assert.Empty(t, resp.Genres)
}

func TestFromDomain_ComedyGenre(t *testing.T) {
	s := &domain.Series{
		SeriesId:     domain.NewSeriesId("series-2"),
		Title:        "Funny Show",
		Description:  "A comedy",
		Genre:        domain.GenreComedy,
		TotalSeasons: 3,
		PosterUrl:    "/comedy.jpg",
		TmdbId:       "67890",
		LastUpdated:  time.Now().UTC(),
	}

	resp := FromDomain(s)

	assert.Equal(t, 67890, resp.TmdbID)
	assert.Equal(t, []string{"Comedy"}, resp.Genres)
	assert.Equal(t, 3, resp.SeasonCount)
	assert.Equal(t, "/comedy.jpg", resp.PosterPath)
}

func TestFromDomain_LastUpdatedFormat(t *testing.T) {
	now := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	s := &domain.Series{
		SeriesId:    domain.NewSeriesId("series-fmt"),
		Title:       "Format Test",
		Description: "Testing format",
		Genre:       domain.GenreDrama,
		TmdbId:      "555",
		LastUpdated: now,
	}

	resp := FromDomain(s)

	assert.Equal(t, "2024-01-15T10:30:00Z", resp.CreatedAt)
}

func TestFromDomain_NewFields(t *testing.T) {
	s := &domain.Series{
		SeriesId:      domain.NewSeriesId("series-abc"),
		Title:         "Test Series",
		Description:   "A test overview",
		Genre:         domain.GenreDrama,
		TotalSeasons:  5,
		PosterUrl:     "/poster.jpg",
		BackdropUrl:   "/backdrop.jpg",
		FirstAirDate:  "2023-01-15",
		Networks:      []string{"Netflix", "HBO"},
		TmdbId:        "12345",
		Status:        "Returning Series",
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: domain.CurrentSchemaVersion,
	}

	resp := FromDomain(s)

	assert.Equal(t, "/backdrop.jpg", resp.BackdropPath)
	assert.Equal(t, "2023-01-15", resp.FirstAirDate)
	assert.Equal(t, []string{"Netflix", "HBO"}, resp.Networks)
	assert.Equal(t, "Returning Series", resp.Status)
}

func TestSeriesBatchResponse_Empty(t *testing.T) {
	resp := SeriesBatchResponse{Series: []SeriesResponse{}}
	assert.Empty(t, resp.Series)
}

func TestSeriesBatchResponse_WithItems(t *testing.T) {
	resp := SeriesBatchResponse{
		Series: []SeriesResponse{
			{TmdbID: 107113, Title: "Test"},
		},
	}
	assert.Len(t, resp.Series, 1)
	assert.Equal(t, 107113, resp.Series[0].TmdbID)
}

func TestSearchResponse_Struct(t *testing.T) {
	resp := SearchResponse{
		Items: []SearchResultResponse{
			{TmdbID: 1, Title: "Show 1", SeasonCount: 5},
			{TmdbID: 2, Title: "Show 2", SeasonCount: 0},
		},
		Query: "test",
		Count: 2,
	}
	assert.Equal(t, 2, resp.Count)
	assert.Len(t, resp.Items, 2)
	assert.Equal(t, "Show 1", resp.Items[0].Title)
	assert.Equal(t, 5, resp.Items[0].SeasonCount)
	assert.Equal(t, 0, resp.Items[1].SeasonCount)
}
