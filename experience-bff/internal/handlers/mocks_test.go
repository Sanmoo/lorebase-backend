package handlers

import (
	"context"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/dto"
	"github.com/stretchr/testify/mock"
)

type MockDashboardBuilder struct{ mock.Mock }

func (m *MockDashboardBuilder) Build(ctx context.Context, userID string, pageSize int, authToken string, locale string, mediaType string) (*dto.DashboardResponse, error) {
	args := m.Called(ctx, userID, pageSize, authToken, locale, mediaType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.DashboardResponse), args.Error(1)
}

type MockSeriesGetter struct{ mock.Mock }

func (m *MockSeriesGetter) Search(ctx context.Context, query string, limit int, locale string) (*clients.SearchResponse, error) {
	args := m.Called(ctx, query, limit, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.SearchResponse), args.Error(1)
}

func (m *MockSeriesGetter) Get(ctx context.Context, seriesID string, locale string) (*clients.Series, error) {
	args := m.Called(ctx, seriesID, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.Series), args.Error(1)
}

type MockTrackingOperator struct{ mock.Mock }

func (m *MockTrackingOperator) ListTracking(ctx context.Context, userID, status, mediaType string, page, pageSize int, authToken string, locale string, options ...clients.ListTrackingOptions) (*clients.ListTrackingResponse, error) {
	callArgs := []interface{}{ctx, userID, status, mediaType, page, pageSize, authToken, locale}
	for _, option := range options {
		callArgs = append(callArgs, option)
	}
	args := m.Called(callArgs...)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ListTrackingResponse), args.Error(1)
}

func (m *MockTrackingOperator) GetTracking(ctx context.Context, userID, mediaID, mediaType, authToken string, locale string) (*clients.TrackedMedia, error) {
	args := m.Called(ctx, userID, mediaID, mediaType, authToken, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.TrackedMedia), args.Error(1)
}

func (m *MockTrackingOperator) StartTracking(ctx context.Context, userID, mediaID, mediaType, status string, selectedPlatform *string, hoursPlayed *float64, rating *int, review *string, authToken string, locale string) (*clients.TrackedMedia, error) {
	args := m.Called(ctx, userID, mediaID, mediaType, status, selectedPlatform, hoursPlayed, rating, review, authToken, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.TrackedMedia), args.Error(1)
}

func (m *MockTrackingOperator) UpdateProgress(ctx context.Context, userID, mediaID string, req clients.UpdateProgressRequest, authToken string, locale string) (*clients.TrackedMedia, error) {
	args := m.Called(ctx, userID, mediaID, req, authToken, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.TrackedMedia), args.Error(1)
}

func (m *MockTrackingOperator) DeleteTracking(ctx context.Context, userID, mediaID, mediaType, authToken string, locale string) error {
	args := m.Called(ctx, userID, mediaID, mediaType, authToken, locale)
	return args.Error(0)
}

type MockRecGetter struct{ mock.Mock }

func (m *MockRecGetter) GetNextRecommendation(ctx context.Context, userID string, authToken string, locale string) (*clients.Recommendation, error) {
	args := m.Called(ctx, userID, authToken, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.Recommendation), args.Error(1)
}

type mockLogger struct{}

func (m *mockLogger) Error(msg string, err error, fields map[string]interface{}) {}
