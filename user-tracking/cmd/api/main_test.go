package main

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/application"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/infrastructure"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockTrackingRepository struct {
	mock.Mock
}

func (m *mockTrackingRepository) GetById(ctx context.Context, id valueobject.TrackingId) (*entity.TrackedSeries, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.TrackedSeries), args.Error(1)
}

func (m *mockTrackingRepository) GetByUserAndSeries(ctx context.Context, userId valueobject.UserId, seriesId valueobject.SeriesId) (*entity.TrackedSeries, error) {
	args := m.Called(ctx, userId, seriesId)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.TrackedSeries), args.Error(1)
}

func (m *mockTrackingRepository) ListByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, limit int) ([]*entity.TrackedSeries, error) {
	args := m.Called(ctx, userId, status, limit)
	return args.Get(0).([]*entity.TrackedSeries), args.Error(1)
}

func (m *mockTrackingRepository) ListByStatus(ctx context.Context, status domain.TrackingStatus, limit int) ([]*entity.TrackedSeries, error) {
	args := m.Called(ctx, status, limit)
	return args.Get(0).([]*entity.TrackedSeries), args.Error(1)
}

func (m *mockTrackingRepository) Save(ctx context.Context, tracking *entity.TrackedSeries) error {
	args := m.Called(ctx, tracking)
	return args.Error(0)
}

func (m *mockTrackingRepository) Delete(ctx context.Context, id valueobject.TrackingId) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockTrackingRepository) CountByUserAndStatus(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus) (int, error) {
	args := m.Called(ctx, userId, status)
	return args.Int(0), args.Error(1)
}

func makeTrackedSeries(t *testing.T, trackingID, userID, seriesID string, status domain.TrackingStatus) *entity.TrackedSeries {
	t.Helper()

	tracked, err := entity.NewTrackedSeries(
		valueobject.NewTrackingId(trackingID),
		valueobject.NewUserId(userID),
		valueobject.NewSeriesId(seriesID),
		status,
	)
	assert.NoError(t, err)
	return tracked
}

func TestHandleListTracking_IgnoresProcessCacheInLambdaEnvironment(t *testing.T) {
	previousLambdaName, hadLambdaName := os.LookupEnv("AWS_LAMBDA_FUNCTION_NAME")
	assert.NoError(t, os.Setenv("AWS_LAMBDA_FUNCTION_NAME", "user-tracking-api-qa"))
	defer func() {
		if hadLambdaName {
			_ = os.Setenv("AWS_LAMBDA_FUNCTION_NAME", previousLambdaName)
			return
		}
		_ = os.Unsetenv("AWS_LAMBDA_FUNCTION_NAME")
	}()

	previousRepo := trackingRepo
	previousUseCase := listTrackingUseCase
	previousCache := trackingCache
	previousSeriesClient := seriesCatalogClient
	defer func() {
		trackingRepo = previousRepo
		listTrackingUseCase = previousUseCase
		trackingCache = previousCache
		seriesCatalogClient = previousSeriesClient
	}()

	repo := new(mockTrackingRepository)
	trackingRepo = repo
	listTrackingUseCase = application.NewListTrackingUseCase(repo)
	trackingCache = infrastructure.NewTrackingCache()
	seriesCatalogClient = nil

	trackingCache.Set("user-123:WANT_TO_WATCH:true:pt-BR", []byte(`{"items":[{"seriesId":"1396"}],"totalCount":1,"page":1,"pageSize":20}`))

	fresh := makeTrackedSeries(t, "track-1", "user-123", "1399", domain.TrackingStatusWantToWatch)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("user-123"), domain.TrackingStatusWantToWatch, 21).Return([]*entity.TrackedSeries{fresh}, nil)
	repo.On("CountByUserAndStatus", mock.Anything, valueobject.NewUserId("user-123"), domain.TrackingStatusWantToWatch).Return(1, nil)

	response, err := handleListTracking(context.Background(), "user-123", events.APIGatewayV2HTTPRequest{
		RawQueryString: "status=WANT_TO_WATCH&includeSeries=true",
		Headers:        map[string]string{"Accept-Language": "pt-BR"},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Contains(t, response.Body, `"seriesId":"1399"`)
	assert.NotContains(t, response.Body, `"seriesId":"1396"`)
	repo.AssertExpectations(t)
}
