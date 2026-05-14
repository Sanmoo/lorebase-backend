package aggregator

import (
	"context"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
)

type TrackingLister interface {
	ListTracking(ctx context.Context, userID, status, mediaType string, page, pageSize int, authToken string, locale string, includeSeries ...bool) (*clients.ListTrackingResponse, error)
}
