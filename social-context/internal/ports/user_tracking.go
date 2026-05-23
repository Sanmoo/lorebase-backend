package ports

import (
	"context"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

type GenreSummary struct {
	Genres      valueobject.GenreVector
	RecentMedia []MediaSummary
	Total       int
}

type MediaSummary struct {
	MediaId   string
	MediaType string
	Title     string
	Poster    string
	Rating    *int
}

type PublicTrackingListInput struct {
	UserId    valueobject.UserId
	Status    string
	MediaType string
	Limit     int
	Cursor    string
}

type PublicTrackingItem struct {
	MediaId     string
	MediaType   string
	Status      string
	Title       string
	PosterUrl   string
	Rating      *int
	Review      string
	StartedAt   *string
	CompletedAt *string
	UpdatedAt   string
}

type PublicTrackingListOutput struct {
	Items      []PublicTrackingItem
	NextCursor string
	HasMore    bool
}

type UserTrackingSummaryClient interface {
	GetSummary(ctx context.Context, userId valueobject.UserId) (*GenreSummary, error)
	GetSummaries(ctx context.Context, userIds []valueobject.UserId) (map[string]*GenreSummary, error)
}

type UserTrackingPublicListClient interface {
	ListPublicTracking(ctx context.Context, input PublicTrackingListInput) (*PublicTrackingListOutput, error)
}
