package dto

import (
	"strconv"
	"time"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
)

type EpisodeAirInfoDTO struct {
	AirDate       string `json:"airDate,omitempty"`
	EpisodeNumber int    `json:"episodeNumber,omitempty"`
	SeasonNumber  int    `json:"seasonNumber,omitempty"`
	Name          string `json:"name,omitempty"`
	Overview      string `json:"overview,omitempty"`
}

type SeriesResponse struct {
	SeriesID         string              `json:"seriesId"`
	TmdbID           int                 `json:"tmdbId"`
	Title            string              `json:"title"`
	Overview         string              `json:"overview"`
	PosterPath       string              `json:"posterPath,omitempty"`
	BackdropPath     string              `json:"backdropPath,omitempty"`
	FirstAirDate     string              `json:"firstAirDate,omitempty"`
	Genres           []string            `json:"genres,omitempty"`
	Networks         []string            `json:"networks,omitempty"`
	SeasonCount      int                 `json:"seasonCount"`
	Status           string              `json:"status,omitempty"`
	CreatedAt        string              `json:"createdAt"`
	VoteAverage      float64             `json:"voteAverage,omitempty"`
	VoteCount        int                 `json:"voteCount,omitempty"`
	Popularity       float64             `json:"popularity,omitempty"`
	OriginCountry    []string            `json:"originCountry,omitempty"`
	EpisodeRunTime   []int               `json:"episodeRunTime,omitempty"`
	NumberOfEpisodes int                 `json:"numberOfEpisodes,omitempty"`
	CreatedBy        []string            `json:"createdBy,omitempty"`
	Type             string              `json:"type,omitempty"`
	LastEpisodeToAir *EpisodeAirInfoDTO  `json:"lastEpisodeToAir,omitempty"`
	NextEpisodeToAir *EpisodeAirInfoDTO  `json:"nextEpisodeToAir,omitempty"`
}

type SearchResultResponse struct {
	TmdbID         int      `json:"tmdbId"`
	Title          string   `json:"title"`
	Overview       string   `json:"overview"`
	PosterPath     string   `json:"posterPath,omitempty"`
	BackdropPath   string   `json:"backdropPath,omitempty"`
	FirstAirDate   string   `json:"firstAirDate,omitempty"`
	Genres         []string `json:"genres,omitempty"`
	Networks       []string `json:"networks,omitempty"`
	SeasonCount    int      `json:"seasonCount"`
	VoteAverage    float64  `json:"voteAverage,omitempty"`
	VoteCount      int      `json:"voteCount,omitempty"`
	Popularity     float64  `json:"popularity,omitempty"`
	OriginCountry  []string `json:"originCountry,omitempty"`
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
	resp := &SeriesResponse{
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

	if s.TmdbEnrichment != nil {
		e := s.TmdbEnrichment
		resp.VoteAverage = e.VoteAverage
		resp.VoteCount = e.VoteCount
		resp.Popularity = e.Popularity
		resp.OriginCountry = e.OriginCountry
		resp.EpisodeRunTime = e.EpisodeRunTime
		resp.NumberOfEpisodes = e.NumberOfEpisodes
		resp.CreatedBy = e.CreatedBy
		resp.Type = e.Type
		if e.LastEpisodeToAir != nil {
			resp.LastEpisodeToAir = &EpisodeAirInfoDTO{
				AirDate:       e.LastEpisodeToAir.AirDate,
				EpisodeNumber: e.LastEpisodeToAir.EpisodeNumber,
				SeasonNumber:  e.LastEpisodeToAir.SeasonNumber,
				Name:          e.LastEpisodeToAir.Name,
				Overview:      e.LastEpisodeToAir.Overview,
			}
		}
		if e.NextEpisodeToAir != nil {
			resp.NextEpisodeToAir = &EpisodeAirInfoDTO{
				AirDate:       e.NextEpisodeToAir.AirDate,
				EpisodeNumber: e.NextEpisodeToAir.EpisodeNumber,
				SeasonNumber:  e.NextEpisodeToAir.SeasonNumber,
				Name:          e.NextEpisodeToAir.Name,
				Overview:      e.NextEpisodeToAir.Overview,
			}
		}
	}

	return resp
}
