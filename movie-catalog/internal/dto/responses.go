package dto

import (
	"strconv"

	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
)

type MovieResponse struct {
	MovieId       string   `json:"movieId"`
	TmdbID        int      `json:"tmdbId"`
	Title         string   `json:"title"`
	Overview      string   `json:"overview,omitempty"`
	PosterPath    string   `json:"posterPath,omitempty"`
	BackdropPath  string   `json:"backdropPath,omitempty"`
	Genre         string   `json:"genre,omitempty"`
	Runtime       int      `json:"runtime"`
	ReleaseDate   string   `json:"releaseDate,omitempty"`
	Language      string   `json:"language,omitempty"`
	VoteAverage   float64  `json:"voteAverage,omitempty"`
	VoteCount     int      `json:"voteCount,omitempty"`
	Popularity    float64  `json:"popularity,omitempty"`
	OriginCountry []string `json:"originCountry,omitempty"`
	Status        string   `json:"status,omitempty"`
}

type SearchResultResponse struct {
	TmdbID       int    `json:"tmdbId"`
	Title        string `json:"title"`
	Overview     string `json:"overview,omitempty"`
	PosterPath   string `json:"posterPath,omitempty"`
	BackdropPath string `json:"backdropPath,omitempty"`
	ReleaseDate  string `json:"releaseDate,omitempty"`
	Runtime      int    `json:"runtime"`
}

type SearchResponse struct {
	Items []SearchResultResponse `json:"items"`
	Query string                 `json:"query"`
	Count int                    `json:"count"`
}

type MovieBatchResponse struct {
	Movies []MovieResponse `json:"movies"`
}

func FromDomain(m *domain.Movie) *MovieResponse {
	if m == nil {
		return nil
	}
	return &MovieResponse{
		MovieId: m.MovieId.String(),
		TmdbID: func() int {
			id, _ := strconv.Atoi(m.TmdbId)
			return id
		}(),
		Title:         m.Title,
		Overview:      m.Overview,
		PosterPath:    m.PosterUrl,
		BackdropPath:  m.BackdropUrl,
		Genre:         string(m.Genre),
		Runtime:       m.Runtime,
		ReleaseDate:   m.ReleaseDate,
		Language:      m.Language,
		VoteAverage:   m.VoteAverage,
		VoteCount:     m.VoteCount,
		Popularity:    m.Popularity,
		OriginCountry: append([]string(nil), m.OriginCountry...),
		Status:        m.Status,
	}
}
