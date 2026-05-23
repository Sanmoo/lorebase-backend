package infrastructure

import (
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestMovieToRecord(t *testing.T) {
	now := time.Now().UTC()

	m := &domain.Movie{
		MovieId:       domain.NewMovieId("27205"),
		Title:         "Inception",
		Overview:      "A mind-bending thriller",
		Genre:         domain.GenreSciFi,
		Runtime:       148,
		ReleaseDate:   "2010-07-16",
		PosterUrl:     "/inception.jpg",
		BackdropUrl:   "/inception_bg.jpg",
		TmdbId:        "27205",
		Language:      "en-US",
		VoteAverage:   8.4,
		VoteCount:     35000,
		Popularity:    85.5,
		OriginCountry: []string{"US", "GB"},
		Status:        "Released",
		LastUpdated:   now,
	}

	record := movieToRecord(m)

	assert.Equal(t, "MOVIE#27205", record.PK)
	assert.Equal(t, "META#27205", record.SK)
	assert.Equal(t, "27205", record.MovieId)
	assert.Equal(t, "Inception", record.Title)
	assert.Equal(t, "A mind-bending thriller", record.Overview)
	assert.Equal(t, "Sci-Fi", record.Genre)
	assert.Equal(t, 148, record.Runtime)
	assert.Equal(t, "2010-07-16", record.ReleaseDate)
	assert.Equal(t, "/inception.jpg", record.PosterUrl)
	assert.Equal(t, "/inception_bg.jpg", record.BackdropUrl)
	assert.Equal(t, "27205", record.TmdbId)
	assert.Equal(t, "en-US", record.Language)
	assert.InDelta(t, 8.4, record.VoteAverage, 0.0001)
	assert.Equal(t, 35000, record.VoteCount)
	assert.InDelta(t, 85.5, record.Popularity, 0.0001)
	assert.Equal(t, []string{"US", "GB"}, record.OriginCountry)
	assert.Equal(t, "Released", record.Status)
	assert.WithinDuration(t, now, record.LastUpdated, time.Second)
	assert.Equal(t, "GENRE#Sci-Fi", record.GSI1PK)
	assert.Equal(t, "TITLE#inception", record.GSI1SK)
	assert.Equal(t, "TITLE_PREFIX#inc", record.GSI2PK)
	assert.Equal(t, "TITLE#inception", record.GSI2SK)
}

func TestMovieToRecord_EmptyFields(t *testing.T) {
	m := &domain.Movie{
		MovieId: domain.NewMovieId("1"),
		Title:   "",
		Genre:   domain.Genre(""),
	}

	record := movieToRecord(m)

	assert.Equal(t, "MOVIE#1", record.PK)
	assert.Equal(t, "META#1", record.SK)
	assert.Equal(t, "", record.Title)
	assert.Equal(t, "", record.Genre)
	assert.Equal(t, 0, record.Runtime)
	assert.Equal(t, "GENRE#", record.GSI1PK)
	assert.Equal(t, "TITLE#", record.GSI1SK)
	assert.Equal(t, "TITLE_PREFIX#", record.GSI2PK)
	assert.Equal(t, "TITLE#", record.GSI2SK)
}

func TestRecordToMovie(t *testing.T) {
	now := time.Now().UTC()

	record := movieRecord{
		PK:            "MOVIE#27205",
		SK:            "META#27205",
		MovieId:       "27205",
		Title:         "Inception",
		Overview:      "A mind-bending thriller",
		Genre:         "Sci-Fi",
		Runtime:       148,
		ReleaseDate:   "2010-07-16",
		PosterUrl:     "/inception.jpg",
		BackdropUrl:   "/inception_bg.jpg",
		TmdbId:        "27205",
		Language:      "en-US",
		VoteAverage:   8.4,
		VoteCount:     35000,
		Popularity:    85.5,
		OriginCountry: []string{"US", "GB"},
		Status:        "Released",
		LastUpdated:   now,
	}

	m := recordToMovie(record)

	assert.Equal(t, "27205", m.MovieId.String())
	assert.Equal(t, "Inception", m.Title)
	assert.Equal(t, "A mind-bending thriller", m.Overview)
	assert.Equal(t, domain.GenreSciFi, m.Genre)
	assert.Equal(t, 148, m.Runtime)
	assert.Equal(t, "2010-07-16", m.ReleaseDate)
	assert.Equal(t, "/inception.jpg", m.PosterUrl)
	assert.Equal(t, "/inception_bg.jpg", m.BackdropUrl)
	assert.Equal(t, "27205", m.TmdbId)
	assert.Equal(t, "en-US", m.Language)
	assert.InDelta(t, 8.4, m.VoteAverage, 0.0001)
	assert.Equal(t, 35000, m.VoteCount)
	assert.InDelta(t, 85.5, m.Popularity, 0.0001)
	assert.Equal(t, []string{"US", "GB"}, m.OriginCountry)
	assert.Equal(t, "Released", m.Status)
	assert.WithinDuration(t, now, m.LastUpdated, time.Second)
}

func TestRecordToMovie_EmptyFields(t *testing.T) {
	record := movieRecord{
		PK:      "MOVIE#1",
		SK:      "META#1",
		MovieId: "1",
		Title:   "",
		Genre:   "",
	}

	m := recordToMovie(record)

	assert.Equal(t, "1", m.MovieId.String())
	assert.Equal(t, "", m.Title)
	assert.Equal(t, domain.Genre(""), m.Genre)
	assert.Equal(t, 0, m.Runtime)
	assert.Empty(t, m.Overview)
	assert.Empty(t, m.ReleaseDate)
}

func TestRecordsToMovies(t *testing.T) {
	now := time.Now().UTC()
	records := []movieRecord{
		{
			PK:          "MOVIE#1",
			SK:          "META#1",
			MovieId:     "1",
			Title:       "Movie 1",
			Overview:    "Overview 1",
			Genre:       "Action",
			Runtime:     120,
			ReleaseDate: "2020-01-01",
			PosterUrl:   "/poster1.jpg",
			BackdropUrl: "/backdrop1.jpg",
			TmdbId:      "1",
			Language:    "en",
			LastUpdated: now,
		},
		{
			PK:          "MOVIE#2",
			SK:          "META#2",
			MovieId:     "2",
			Title:       "Movie 2",
			Overview:    "Overview 2",
			Genre:       "Comedy",
			Runtime:     90,
			ReleaseDate: "2021-02-02",
			PosterUrl:   "/poster2.jpg",
			BackdropUrl: "/backdrop2.jpg",
			TmdbId:      "2",
			Language:    "en",
			LastUpdated: now,
		},
	}

	movies := make([]*domain.Movie, 0, len(records))
	for _, rec := range records {
		movies = append(movies, recordToMovie(rec))
	}

	assert.Len(t, movies, 2)
	assert.Equal(t, "Movie 1", movies[0].Title)
	assert.Equal(t, "Movie 2", movies[1].Title)
	assert.Equal(t, "1", movies[0].TmdbId)
	assert.Equal(t, "2", movies[1].TmdbId)
}

func TestTitlePrefix(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"long title", "Inception", "inc"},
		{"short title", "It", "it"},
		{"exactly 3 chars", "ABC", "abc"},
		{"empty string", "", ""},
		{"mixed case", "The Dark Knight", "the"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := titlePrefix(tt.title)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestStrPtr(t *testing.T) {
	s := "test"
	p := strPtr(s)
	assert.Equal(t, s, *p)
}

func TestInt32Ptr(t *testing.T) {
	var i int32 = 42
	p := int32Ptr(i)
	assert.Equal(t, i, *p)
}
