package infrastructure

import (
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMin(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"a less than b", 1, 5, 1},
		{"b less than a", 5, 1, 1},
		{"equal values", 3, 3, 3},
		{"negative values", -5, 3, -5},
		{"both negative", -10, -3, -10},
		{"zero values", 0, 10, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := min(tt.a, tt.b)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestToRecord(t *testing.T) {
	now := time.Now().UTC()

	t.Run("full data", func(t *testing.T) {
		r := &SeriesDynamoRepository{}
		series := &domain.Series{
			SeriesId:     domain.NewSeriesId("123"),
			Title:        "Test Show",
			Description:  "A test description",
			Genre:        domain.GenreDrama,
			TotalSeasons: 5,
			PosterUrl:    "/poster.jpg",
			TmdbId:       "tmdb-123",
			LastUpdated:  now,
			Status:       "Ended",
		}

		record := r.toRecord(series)

		assert.Equal(t, "SERIES#123", record.PK)
		assert.Equal(t, "META#123", record.SK)
		assert.Equal(t, "123", record.SeriesId)
		assert.Equal(t, "Test Show", record.Title)
		assert.Equal(t, "A test description", record.Description)
		assert.Equal(t, "Drama", record.Genre)
		assert.Equal(t, 5, record.TotalSeasons)
		assert.Equal(t, "/poster.jpg", record.PosterUrl)
		assert.Equal(t, "tmdb-123", record.TmdbId)
		assert.WithinDuration(t, now, record.LastUpdated, time.Second)
		assert.Equal(t, "Ended", record.Status)
		assert.Equal(t, "GENRE#Drama", record.GSI1PK)
		assert.Equal(t, "123", record.GSI1SK)
		assert.Equal(t, "TITLE", record.GSI2PK)
		assert.Equal(t, "test show", record.GSI2SK)
	})

	t.Run("empty fields", func(t *testing.T) {
		r := &SeriesDynamoRepository{}
		series := &domain.Series{
			SeriesId:     domain.NewSeriesId("456"),
			Title:        "",
			Description:  "",
			Genre:        domain.Genre(""),
			TotalSeasons: 0,
			PosterUrl:    "",
			TmdbId:       "",
		}

		record := r.toRecord(series)

		assert.Equal(t, "SERIES#456", record.PK)
		assert.Equal(t, "META#456", record.SK)
		assert.Equal(t, "", record.Title)
		assert.Equal(t, "", record.Description)
		assert.Equal(t, "", record.Genre)
		assert.Equal(t, 0, record.TotalSeasons)
		assert.Equal(t, "GENRE#", record.GSI1PK)
		assert.Equal(t, "TITLE", record.GSI2PK)
		assert.Equal(t, "", record.GSI2SK)
	})
}

func TestToRecord_WithNewFields(t *testing.T) {
	now := time.Now().UTC()
	r := &SeriesDynamoRepository{}
	series := &domain.Series{
		SeriesId:     domain.NewSeriesId("123"),
		Title:        "Test Show",
		Description:  "A test description",
		Genre:        domain.GenreDrama,
		TotalSeasons: 5,
		PosterUrl:    "/poster.jpg",
		BackdropUrl:  "/backdrop.jpg",
		FirstAirDate: "2023-01-15",
		Networks:     []string{"Netflix", "HBO"},
		TmdbId:       "tmdb-123",
		Language:     "pt-BR",
		TmdbEnrichment: &domain.TmdbEnrichment{
			VoteAverage:      8.5,
			VoteCount:        100,
			Popularity:       99.1,
			OriginCountry:    []string{"US"},
			EpisodeRunTime:   []int{42},
			NumberOfEpisodes: 10,
			CreatedBy:        []string{"Creator One"},
			Type:             "Scripted",
			LastEpisodeToAir: &domain.EpisodeAirInfo{AirDate: "2024-01-01", EpisodeNumber: 10, SeasonNumber: 1, Name: "Finale", Overview: "The end"},
			NextEpisodeToAir: &domain.EpisodeAirInfo{AirDate: "2024-01-08", EpisodeNumber: 11, SeasonNumber: 1, Name: "Next", Overview: "The next one"},
		},
		LastUpdated:   now,
		SchemaVersion: 1,
		Status:        "Ended",
	}

	record := r.toRecord(series)

	assert.Equal(t, "/backdrop.jpg", record.BackdropUrl)
	assert.Equal(t, "2023-01-15", record.FirstAirDate)
	assert.Equal(t, []string{"Netflix", "HBO"}, record.Networks)
	assert.Equal(t, 1, record.SchemaVersion)
	assert.Equal(t, "Ended", record.Status)
	assert.Equal(t, "pt-BR", record.Language)
	require.NotNil(t, record.TmdbEnrichment)
	assert.Equal(t, 8.5, record.TmdbEnrichment.VoteAverage)
	assert.Equal(t, 100, record.TmdbEnrichment.VoteCount)
	assert.Equal(t, 99.1, record.TmdbEnrichment.Popularity)
	assert.Equal(t, []string{"US"}, record.TmdbEnrichment.OriginCountry)
	assert.Equal(t, []int{42}, record.TmdbEnrichment.EpisodeRunTime)
	assert.Equal(t, 10, record.TmdbEnrichment.NumberOfEpisodes)
	assert.Equal(t, []string{"Creator One"}, record.TmdbEnrichment.CreatedBy)
	assert.Equal(t, "Scripted", record.TmdbEnrichment.Type)
	require.NotNil(t, record.TmdbEnrichment.LastEpisodeToAir)
	assert.Equal(t, "Finale", record.TmdbEnrichment.LastEpisodeToAir.Name)
	require.NotNil(t, record.TmdbEnrichment.NextEpisodeToAir)
	assert.Equal(t, "Next", record.TmdbEnrichment.NextEpisodeToAir.Name)
}

func TestToDomain_WithNewFields(t *testing.T) {
	now := time.Now().UTC()
	r := &SeriesDynamoRepository{}
	record := seriesRecord{
		PK:           "SERIES#123",
		SK:           "META#123",
		SeriesId:     "123",
		Title:        "Test Show",
		Description:  "A test description",
		Genre:        "Drama",
		TotalSeasons: 5,
		PosterUrl:    "/poster.jpg",
		BackdropUrl:  "/backdrop.jpg",
		FirstAirDate: "2023-01-15",
		Networks:     []string{"Netflix"},
		TmdbId:       "tmdb-123",
		Language:     "en-US",
		TmdbEnrichment: &tmdbEnrichmentRecord{
			VoteAverage:      8.5,
			VoteCount:        100,
			Popularity:       99.1,
			OriginCountry:    []string{"US"},
			EpisodeRunTime:   []int{42},
			NumberOfEpisodes: 10,
			CreatedBy:        []string{"Creator One"},
			Type:             "Scripted",
			LastEpisodeToAir: &episodeAirRecord{AirDate: "2024-01-01", EpisodeNumber: 10, SeasonNumber: 1, Name: "Finale", Overview: "The end"},
			NextEpisodeToAir: &episodeAirRecord{AirDate: "2024-01-08", EpisodeNumber: 11, SeasonNumber: 1, Name: "Next", Overview: "The next one"},
		},
		LastUpdated:   now,
		SchemaVersion: 1,
		Status:        "Ended",
	}

	series := r.toDomain(record)

	assert.Equal(t, "/backdrop.jpg", series.BackdropUrl)
	assert.Equal(t, "2023-01-15", series.FirstAirDate)
	assert.Equal(t, []string{"Netflix"}, series.Networks)
	assert.Equal(t, 1, series.SchemaVersion)
	assert.Equal(t, "Ended", series.Status)
	assert.Equal(t, "en-US", series.Language)
	require.NotNil(t, series.TmdbEnrichment)
	assert.Equal(t, 8.5, series.TmdbEnrichment.VoteAverage)
	assert.Equal(t, 100, series.TmdbEnrichment.VoteCount)
	assert.Equal(t, 99.1, series.TmdbEnrichment.Popularity)
	assert.Equal(t, []string{"US"}, series.TmdbEnrichment.OriginCountry)
	assert.Equal(t, []int{42}, series.TmdbEnrichment.EpisodeRunTime)
	assert.Equal(t, 10, series.TmdbEnrichment.NumberOfEpisodes)
	assert.Equal(t, []string{"Creator One"}, series.TmdbEnrichment.CreatedBy)
	assert.Equal(t, "Scripted", series.TmdbEnrichment.Type)
	require.NotNil(t, series.TmdbEnrichment.LastEpisodeToAir)
	assert.Equal(t, "Finale", series.TmdbEnrichment.LastEpisodeToAir.Name)
	require.NotNil(t, series.TmdbEnrichment.NextEpisodeToAir)
	assert.Equal(t, "Next", series.TmdbEnrichment.NextEpisodeToAir.Name)
}

func TestToDomain_MissingSchemaVersionDefaultsToZero(t *testing.T) {
	r := &SeriesDynamoRepository{}
	record := seriesRecord{
		PK:       "SERIES#456",
		SK:       "META#456",
		SeriesId: "456",
		Title:    "Old Show",
		Genre:    "Comedy",
	}

	series := r.toDomain(record)

	assert.Equal(t, 0, series.SchemaVersion)
	assert.True(t, series.NeedsMetadataEnrichment(""))
}

func TestToDomain(t *testing.T) {
	now := time.Now().UTC()

	t.Run("full record", func(t *testing.T) {
		r := &SeriesDynamoRepository{}
		record := seriesRecord{
			PK:           "SERIES#123",
			SK:           "META#123",
			SeriesId:     "123",
			Title:        "Test Show",
			Description:  "A test description",
			Genre:        "Drama",
			TotalSeasons: 5,
			PosterUrl:    "/poster.jpg",
			TmdbId:       "tmdb-123",
			LastUpdated:  now,
			Status:       "Ended",
		}

		series := r.toDomain(record)

		assert.Equal(t, "123", series.SeriesId.String())
		assert.Equal(t, "Test Show", series.Title)
		assert.Equal(t, "A test description", series.Description)
		assert.Equal(t, domain.GenreDrama, series.Genre)
		assert.Equal(t, 5, series.TotalSeasons)
		assert.Equal(t, "/poster.jpg", series.PosterUrl)
		assert.Equal(t, "tmdb-123", series.TmdbId)
		assert.WithinDuration(t, now, series.LastUpdated, time.Second)
		assert.Equal(t, "Ended", series.Status)
	})

	t.Run("empty title", func(t *testing.T) {
		r := &SeriesDynamoRepository{}
		record := seriesRecord{
			PK:       "SERIES#456",
			SK:       "META#456",
			SeriesId: "456",
			Title:    "",
			Genre:    "Comedy",
		}

		series := r.toDomain(record)

		assert.Equal(t, "456", series.SeriesId.String())
		assert.Equal(t, "", series.Title)
		assert.Equal(t, domain.GenreComedy, series.Genre)
	})

	t.Run("empty genre", func(t *testing.T) {
		r := &SeriesDynamoRepository{}
		record := seriesRecord{
			PK:       "SERIES#789",
			SK:       "META#789",
			SeriesId: "789",
			Title:    "No Genre",
			Genre:    "",
		}

		series := r.toDomain(record)

		assert.Equal(t, "", string(series.Genre))
		assert.Equal(t, "No Genre", series.Title)
	})
}
