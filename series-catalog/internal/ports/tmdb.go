package ports

import (
	"context"
	"fmt"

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

// TmdbApiError is returned by TmdbClient implementations when the TMDB API
// answers with a non-200 status. StatusCode lets callers distinguish a
// permanently missing resource (404) from a temporary failure (429, 5xx).
type TmdbApiError struct {
	StatusCode int
}

func (e *TmdbApiError) Error() string {
	return fmt.Sprintf("TMDB API returned status %d", e.StatusCode)
}
