package aggregator

import (
	"context"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/mock"
)

type MockSeriesGetter struct{ mock.Mock }

func (m *MockSeriesGetter) Get(ctx context.Context, seriesID string) (*clients.Series, error) {
	args := m.Called(ctx, seriesID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.Series), args.Error(1)
}

type MockTrackingLister struct{ mock.Mock }

func (m *MockTrackingLister) ListTracking(ctx context.Context, userID, status string, page, pageSize int, authToken string, includeSeries ...bool) (*clients.ListTrackingResponse, error) {
	args := m.Called(ctx, userID, status, page, pageSize, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ListTrackingResponse), args.Error(1)
}
