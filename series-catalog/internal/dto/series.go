package dto

import (
	"strconv"
	"time"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
)

type SeriesResponse struct {
	SeriesID     string   `json:"seriesId"`
	TmdbID       int      `json:"tmdbId"`
	Title        string   `json:"title"`
	Overview     string   `json:"overview"`
	PosterPath   string   `json:"posterPath,omitempty"`
	BackdropPath string   `json:"backdropPath,omitempty"`
	FirstAirDate string   `json:"firstAirDate,omitempty"`
	Genres       []string `json:"genres,omitempty"`
	Networks     []string `json:"networks,omitempty"`
	SeasonCount  int      `json:"seasonCount"`
	Status       string   `json:"status,omitempty"`
	CreatedAt    string   `json:"createdAt"`
}

type SearchResultResponse struct {
	TmdbID       int      `json:"tmdbId"`
	Title        string   `json:"title"`
	Overview     string   `json:"overview"`
	PosterPath   string   `json:"posterPath,omitempty"`
	BackdropPath string   `json:"backdropPath,omitempty"`
	FirstAirDate string   `json:"firstAirDate,omitempty"`
	Genres       []string `json:"genres,omitempty"`
	Networks     []string `json:"networks,omitempty"`
	SeasonCount  int      `json:"seasonCount"`
}

type SearchResponse struct {
	Items []SearchResultResponse `json:"items"`
	Query string                 `json:"query"`
	Count int                    `json:"count"`
}

type SeriesBatchResponse struct {
	Series []SeriesResponse `json:"series"`
}

func FromDomain(s *domain.Series) *SeriesResponse {
	tmdbID, _ := strconv.Atoi(s.TmdbId)
	genres := []string{}
	if s.Genre != "" {
		genres = []string{string(s.Genre)}
	}
	return &SeriesResponse{
		SeriesID:     s.SeriesId.String(),
		TmdbID:       tmdbID,
		Title:        s.Title,
		Overview:     s.Description,
		PosterPath:   s.PosterUrl,
		BackdropPath: s.BackdropUrl,
		FirstAirDate: s.FirstAirDate,
		Genres:       genres,
		Networks:     s.Networks,
		SeasonCount:  s.TotalSeasons,
		Status:       s.Status,
		CreatedAt:    s.LastUpdated.Format(time.RFC3339),
	}
}
