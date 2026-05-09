package ports

import (
	"context"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

type TrackingRepository interface {
	GetById(ctx context.Context, id valueobject.TrackingId) (*entity.TrackedSeries, error)
	GetByUserAndSeries(ctx context.Context, userId valueobject.UserId, seriesId valueobject.SeriesId) (*entity.TrackedSeries, error)
	ListByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, limit int) ([]*entity.TrackedSeries, error)
	ListByStatus(ctx context.Context, status domain.TrackingStatus, limit int) ([]*entity.TrackedSeries, error)
	CountByUserAndStatus(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus) (int, error)
	Save(ctx context.Context, tracking *entity.TrackedSeries) error
	Delete(ctx context.Context, id valueobject.TrackingId) error
}

// SeriesDTO represents series metadata for enrichment
type SeriesDTO struct {
	TmdbID       int      `json:"tmdbId"`
	Title        string   `json:"title"`
	Overview     string   `json:"overview,omitempty"`
	PosterPath   string   `json:"posterPath,omitempty"`
	BackdropPath string   `json:"backdropPath,omitempty"`
	FirstAirDate string   `json:"firstAirDate,omitempty"`
	Genres       []string `json:"genres,omitempty"`
	Networks     []string `json:"networks,omitempty"`
	SeasonCount  int      `json:"seasonCount"`
	Status       string   `json:"status,omitempty"`
}

// SeriesCatalogClient is the interface for interacting with the SeriesCatalog service
type SeriesCatalogClient interface {
	SeriesExists(ctx context.Context, seriesId valueobject.SeriesId) (bool, error)
	GetSeriesByIDs(ctx context.Context, ids []valueobject.SeriesId, locale string) ([]SeriesDTO, error)
}
