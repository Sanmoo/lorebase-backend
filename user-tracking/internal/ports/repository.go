package ports

import (
	"context"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/event"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

// SortByRating orders a tracking list by the user's own rating, highest first.
// The list must also be filtered by status and media type.
const SortByRating = "rating"

// TrackingRepositoryPage is one page of tracking items plus the opaque token
// that resumes the same query. An empty NextCursor means the list is exhausted.
type TrackingRepositoryPage struct {
	Items      []*entity.TrackedMedia
	NextCursor string
}

type TrackingActionPublisher interface {
	PublishTrackingActionCompleted(ctx context.Context, evt *event.TrackingActionCompleted) error
}

type TrackingRepository interface {
	GetById(ctx context.Context, id valueobject.TrackingId) (*entity.TrackedMedia, error)
	GetByUserAndMedia(ctx context.Context, userId valueobject.UserId, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (*entity.TrackedMedia, error)
	ListByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int, cursor string) (*TrackingRepositoryPage, error)
	ListPublicByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int, cursor string) (*TrackingRepositoryPage, error)
	ListByUserRating(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType valueobject.MediaType, limit int, cursor string) (*TrackingRepositoryPage, error)
	ListByStatus(ctx context.Context, status domain.TrackingStatus, limit int) ([]*entity.TrackedMedia, error)
	CountByUserAndStatus(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType) (int, error)
	Save(ctx context.Context, aggregate *aggregate.UserMediaTracking) error
	Delete(ctx context.Context, id valueobject.TrackingId) error
	DeleteByUserAndMedia(ctx context.Context, userId valueobject.UserId, mediaId valueobject.MediaId, mediaType valueobject.MediaType) error
}

type CatalogDTO struct {
	MediaId      string   `json:"mediaId,omitempty"`
	TmdbID       int      `json:"tmdbId"`
	Title        string   `json:"title"`
	Overview     string   `json:"overview,omitempty"`
	PosterPath   string   `json:"posterPath,omitempty"`
	BackdropPath string   `json:"backdropPath,omitempty"`
	ReleaseDate  string   `json:"releaseDate,omitempty"`
	Runtime      int      `json:"runtime,omitempty"`
	SeasonCount  int      `json:"seasonCount,omitempty"`
	Status       string   `json:"status,omitempty"`
	Genres       []string `json:"genres,omitempty"`
}

type CatalogClient interface {
	MediaExists(ctx context.Context, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (bool, error)
	GetMediaByIDs(ctx context.Context, ids []valueobject.MediaId, mediaType valueobject.MediaType, locale string) (map[string]CatalogDTO, error)
}
