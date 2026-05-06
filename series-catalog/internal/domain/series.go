package domain

import (
	"time"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

type Series struct {
	SeriesId      SeriesId
	Title         string
	Description   string
	Genre         Genre
	TotalSeasons  int
	PosterUrl     string
	TmdbId        string
	LastUpdated   time.Time
}

func NewSeries(id SeriesId, title, description string, genre Genre, totalSeasons int, posterUrl, tmdbId string) (*Series, error) {
	if title == "" {
		return nil, errors.NewValidation("title", "title is required")
	}

	if totalSeasons < 0 {
		return nil, errors.NewValidation("totalSeasons", "must be at least 0")
	}

	return &Series{
		SeriesId:     id,
		Title:        title,
		Description:  description,
		Genre:        genre,
		TotalSeasons: totalSeasons,
		PosterUrl:    posterUrl,
		TmdbId:       tmdbId,
		LastUpdated:  time.Now().UTC(),
	}, nil
}

func (s *Series) UpdateMetadata(title, description string, genre Genre, totalSeasons int, posterUrl string) error {
	if title != "" {
		s.Title = title
	}
	if description != "" {
		s.Description = description
	}
	if genre != "" {
		s.Genre = genre
	}
	if totalSeasons > 0 {
		s.TotalSeasons = totalSeasons
	}
	if posterUrl != "" {
		s.PosterUrl = posterUrl
	}

	s.LastUpdated = time.Now().UTC()
	return nil
}
