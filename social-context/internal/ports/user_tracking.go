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
	Rating    *int
}

type UserTrackingSummaryClient interface {
	GetSummary(ctx context.Context, userId valueobject.UserId) (*GenreSummary, error)
}
