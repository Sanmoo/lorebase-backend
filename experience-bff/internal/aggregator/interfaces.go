package aggregator

import (
	"context"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
)

type SeriesGetter interface {
	Get(ctx context.Context, seriesID string) (*clients.Series, error)
}

type TrackingLister interface {
	ListTracking(ctx context.Context, userID, status string, page, pageSize int, authToken string, includeSeries ...bool) (*clients.ListTrackingResponse, error)
}
