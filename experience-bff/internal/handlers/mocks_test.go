package handlers

import (
	"context"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/dto"
	"github.com/stretchr/testify/mock"
)

type MockDashboardBuilder struct{ mock.Mock }

func (m *MockDashboardBuilder) Build(ctx context.Context, userID string, pageSize int, authToken string) (*dto.DashboardResponse, error) {
	args := m.Called(ctx, userID, pageSize, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.DashboardResponse), args.Error(1)
}

type MockSeriesGetter struct{ mock.Mock }

func (m *MockSeriesGetter) Search(ctx context.Context, query string, limit int) (*clients.SearchResponse, error) {
	args := m.Called(ctx, query, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.SearchResponse), args.Error(1)
}

func (m *MockSeriesGetter) Get(ctx context.Context, seriesID string) (*clients.Series, error) {
	args := m.Called(ctx, seriesID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.Series), args.Error(1)
}

type MockTrackingOperator struct{ mock.Mock }

func (m *MockTrackingOperator) ListTracking(ctx context.Context, userID, status string, page, pageSize int, authToken string, includeSeries ...bool) (*clients.ListTrackingResponse, error) {
	args := m.Called(ctx, userID, status, page, pageSize, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ListTrackingResponse), args.Error(1)
}

func (m *MockTrackingOperator) StartTracking(ctx context.Context, userID, seriesID, status, authToken string) (*clients.TrackedSeries, error) {
	args := m.Called(ctx, userID, seriesID, status, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.TrackedSeries), args.Error(1)
}

func (m *MockTrackingOperator) UpdateProgress(ctx context.Context, userID, seriesID string, req clients.UpdateProgressRequest, authToken string) (*clients.TrackedSeries, error) {
	args := m.Called(ctx, userID, seriesID, req, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.TrackedSeries), args.Error(1)
}

func (m *MockTrackingOperator) DeleteTracking(ctx context.Context, userID, seriesID, authToken string) error {
	args := m.Called(ctx, userID, seriesID, authToken)
	return args.Error(0)
}

type MockRecGetter struct{ mock.Mock }

func (m *MockRecGetter) GetNextRecommendation(ctx context.Context, userID string, authToken string) (*clients.Recommendation, error) {
	args := m.Called(ctx, userID, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.Recommendation), args.Error(1)
}

type mockLogger struct{}

func (m *mockLogger) Error(msg string, err error, fields map[string]interface{}) {}
