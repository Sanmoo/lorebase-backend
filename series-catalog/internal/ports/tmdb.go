package ports

import (
	"context"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
)

type TmdbSearchResult struct {
	Id           int
	Title        string
	Description  string
	Genre        string
	PosterUrl    string
	BackdropUrl  string
	FirstAirDate string
	Networks     []string
	VoteAverage  float64
	VoteCount    int
	Popularity   float64
	OriginCountry []string
}

type TmdbClient interface {
	SearchSeries(ctx context.Context, query string, locale string) ([]TmdbSearchResult, error)
	GetSeriesDetails(ctx context.Context, tmdbId int, locale string) (*domain.Series, error)
}
