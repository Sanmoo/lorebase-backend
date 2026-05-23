package ports

import (
	"context"
	"errors"
	"time"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

var ErrSummaryDirtySinceChanged = errors.New("summary dirtySince changed")

// PersistedSummary is a precomputed tracking summary stored outside the request path.
type PersistedSummary struct {
	UserId                 valueobject.UserId
	Genres                 map[string]int
	RecentMedia            []MediaSummary
	TotalTracked           int
	ComputedAt             time.Time
	DirtySince             *time.Time
	RecomputeAfter         *time.Time
	RecomputeInFlightUntil *time.Time
	UpdatedAt              time.Time
}

// MediaSummary is the persisted representation of a recent media item.
type MediaSummary struct {
	MediaId   string   `json:"mediaId"`
	MediaType string   `json:"mediaType"`
	Title     string   `json:"title"`
	Poster    string   `json:"poster,omitempty"`
	Genres    []string `json:"genres,omitempty"`
	Rating    *int     `json:"rating"`
}

// SummaryRepository reads and updates persisted user tracking summaries.
type SummaryRepository interface {
	GetSummary(ctx context.Context, userId valueobject.UserId) (*PersistedSummary, error)
	GetSummaries(ctx context.Context, userIds []valueobject.UserId) (map[string]*PersistedSummary, error)
	SaveComputedSummary(ctx context.Context, summary *PersistedSummary, observedDirtySince *time.Time) error
	MarkDirty(ctx context.Context, userId valueobject.UserId, now time.Time, recomputeAfter time.Time) error
	TryAcquireRecomputeLock(ctx context.Context, userId valueobject.UserId, now time.Time, lockUntil time.Time) (bool, *PersistedSummary, error)
	ClearRecomputeLock(ctx context.Context, userId valueobject.UserId, observedDirtySince *time.Time) error
}

// SummaryRefreshQueue schedules asynchronous summary recomputation.
type SummaryRefreshQueue interface {
	EnqueueSummaryRefresh(ctx context.Context, userId valueobject.UserId, delaySeconds int32) error
}
