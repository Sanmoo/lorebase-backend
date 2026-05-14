package ports

import (
	"context"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
)

type TmdbSearchResult struct {
	Id            int
	Title         string
	Overview      string
	Genre         string
	PosterUrl     string
	BackdropUrl   string
	ReleaseDate   string
	Runtime       int
	VoteAverage   float64
	VoteCount     int
	Popularity    float64
	OriginCountry []string
}

type TmdbClient interface {
	SearchMovies(ctx context.Context, query string, locale string) ([]TmdbSearchResult, error)
	GetMovieDetails(ctx context.Context, tmdbId int, locale string) (*domain.Movie, error)
}
