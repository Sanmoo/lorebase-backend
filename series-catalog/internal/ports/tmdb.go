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
}

type TmdbClient interface {
	SearchSeries(ctx context.Context, query string, locale string) ([]TmdbSearchResult, error)
	GetSeriesDetails(ctx context.Context, tmdbId int, locale string) (*domain.Series, error)
}
