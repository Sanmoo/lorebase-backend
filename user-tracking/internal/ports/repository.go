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

// SeriesCatalogClient is the interface for validating series existence
type SeriesCatalogClient interface {
	SeriesExists(ctx context.Context, seriesId valueobject.SeriesId) (bool, error)
}
