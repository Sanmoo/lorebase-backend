package aggregator

import (
	"context"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/mock"
)

type MockTrackingLister struct{ mock.Mock }

func (m *MockTrackingLister) ListTracking(ctx context.Context, userID, status, mediaType string, page, pageSize int, authToken string, locale string, options ...clients.ListTrackingOptions) (*clients.ListTrackingResponse, error) {
	args := m.Called(ctx, userID, status, mediaType, page, pageSize, authToken, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ListTrackingResponse), args.Error(1)
}
