package domain

import (
	"time"

	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

const CurrentSchemaVersion = 3

type LocalizedData struct {
	Title       string
	Description string
	PosterUrl   string
}

type Series struct {
	SeriesId        SeriesId
	Title           string
	Description     string
	Genre           Genre
	TotalSeasons    int
	PosterUrl       string
	BackdropUrl     string
	FirstAirDate    string
	Networks        []string
	TmdbId          string
	Status          string
	Language         string
	TmdbEnrichment   *TmdbEnrichment
	LastUpdated     time.Time
	SchemaVersion   int
	Localized       map[string]LocalizedData    `json:"localized,omitempty"`
	LocaleFetchedAt map[string]time.Time         `json:"localeFetchedAt,omitempty"`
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

func (s *Series) UpdateEnrichment(e *TmdbEnrichment) {
	s.TmdbEnrichment = e
	s.SchemaVersion = CurrentSchemaVersion
	s.LastUpdated = time.Now().UTC()
}

func (s *Series) NeedsMetadataEnrichment(language string) bool {
	return s.SchemaVersion < CurrentSchemaVersion || s.TotalSeasons == 0 || (language != "" && s.Language != "" && s.Language != language)
}

func (s *Series) SetLocalizedData(locale, title, description, posterUrl string) {
	if s.Localized == nil {
		s.Localized = make(map[string]LocalizedData)
	}
	if s.LocaleFetchedAt == nil {
		s.LocaleFetchedAt = make(map[string]time.Time)
	}
	s.Localized[locale] = LocalizedData{
		Title:       title,
		Description: description,
		PosterUrl:   posterUrl,
	}
	s.LocaleFetchedAt[locale] = time.Now().UTC()
}

func (s *Series) ApplyLocale(locale string) {
	if s.Localized == nil {
		return
	}
	ld, ok := s.Localized[locale]
	if !ok {
		return
	}
	s.Title = ld.Title
	s.Description = ld.Description
	s.PosterUrl = ld.PosterUrl
}
