package domain

import (
	"time"

	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

type Movie struct {
	MovieId       MovieId
	Title         string
	Overview      string
	Genre         Genre
	Runtime       int
	ReleaseDate   string
	PosterUrl     string
	BackdropUrl   string
	TmdbId        string
	Language      string
	VoteAverage   float64
	VoteCount     int
	Popularity    float64
	OriginCountry []string
	Status        string
	LastUpdated   time.Time
}

func NewMovie(id MovieId, title, overview string, genre Genre, runtime int, releaseDate, posterUrl, backdropUrl, tmdbId string) (*Movie, error) {
	if title == "" {
		return nil, errors.NewValidation("title", "cannot be empty")
	}
	if runtime <= 0 {
		return nil, errors.NewValidation("runtime", "must be positive")
	}
	return &Movie{
		MovieId:     id,
		Title:       title,
		Overview:    overview,
		Genre:       genre,
		Runtime:     runtime,
		ReleaseDate: releaseDate,
		PosterUrl:   posterUrl,
		BackdropUrl: backdropUrl,
		TmdbId:      tmdbId,
		LastUpdated: time.Now().UTC(),
	}, nil
}

func (m *Movie) UpdateTmdbMetrics(voteAverage float64, voteCount int, popularity float64, originCountry []string, status string) {
	m.VoteAverage = voteAverage
	m.VoteCount = voteCount
	m.Popularity = popularity
	m.OriginCountry = append([]string(nil), originCountry...)
	m.Status = status
	m.LastUpdated = time.Now().UTC()
}

func (m *Movie) UpdateMetadata(title, overview string, genre Genre, runtime int, releaseDate, posterUrl, backdropUrl string) error {
	m.Title = title
	m.Overview = overview
	m.Genre = genre
	m.Runtime = runtime
	m.ReleaseDate = releaseDate
	m.PosterUrl = posterUrl
	m.BackdropUrl = backdropUrl
	m.LastUpdated = time.Now().UTC()
	return nil
}

func (m *Movie) NeedsMetadataEnrichment(locale string) bool {
	return m.Runtime <= 0 || (locale != "" && m.Language != "" && m.Language != locale)
}
