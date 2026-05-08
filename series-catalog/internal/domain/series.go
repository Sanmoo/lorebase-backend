package domain

import (
	"time"

	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

const CurrentSchemaVersion = 2

type Series struct {
	SeriesId      SeriesId
	Title         string
	Description   string
	Genre         Genre
	TotalSeasons  int
	PosterUrl     string
	BackdropUrl   string
	FirstAirDate  string
	Networks      []string
	TmdbId        string
	Status        string
	LastUpdated   time.Time
	SchemaVersion int
}

func NewSeries(id SeriesId, title, description string, genre Genre, totalSeasons int, posterUrl, backdropUrl, firstAirDate string, networks []string, tmdbId string, status string) (*Series, error) {
	if title == "" {
		return nil, errors.NewValidation("title", "title is required")
	}

	if totalSeasons < 0 {
		return nil, errors.NewValidation("totalSeasons", "must be at least 0")
	}

	if networks == nil {
		networks = []string{}
	}

	return &Series{
		SeriesId:      id,
		Title:         title,
		Description:   description,
		Genre:         genre,
		TotalSeasons:  totalSeasons,
		PosterUrl:     posterUrl,
		BackdropUrl:   backdropUrl,
		FirstAirDate:  firstAirDate,
		Networks:      networks,
		TmdbId:        tmdbId,
		Status:        status,
		LastUpdated:   time.Now().UTC(),
		SchemaVersion: CurrentSchemaVersion,
	}, nil
}

func (s *Series) UpdateMetadata(title, description string, genre Genre, totalSeasons int, posterUrl, backdropUrl, firstAirDate string, networks []string, status string) error {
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
	if backdropUrl != "" {
		s.BackdropUrl = backdropUrl
	}
	if firstAirDate != "" {
		s.FirstAirDate = firstAirDate
	}
	if networks != nil {
		s.Networks = networks
	}
	if status != "" {
		s.Status = status
	}

	s.SchemaVersion = CurrentSchemaVersion
	s.LastUpdated = time.Now().UTC()
	return nil
}

func (s *Series) NeedsMetadataEnrichment() bool {
	return s.SchemaVersion < CurrentSchemaVersion || s.TotalSeasons == 0
}
