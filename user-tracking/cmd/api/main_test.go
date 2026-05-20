package main

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/application"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/infrastructure"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockTrackingRepository struct {
	mock.Mock
}

func (m *mockTrackingRepository) GetById(ctx context.Context, id valueobject.TrackingId) (*entity.TrackedMedia, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.TrackedMedia), args.Error(1)
}

func (m *mockTrackingRepository) GetByUserAndMedia(ctx context.Context, userId valueobject.UserId, mediaId valueobject.MediaId) (*entity.TrackedMedia, error) {
	args := m.Called(ctx, userId, mediaId)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.TrackedMedia), args.Error(1)
}

func (m *mockTrackingRepository) ListByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int) ([]*entity.TrackedMedia, error) {
	args := m.Called(ctx, userId, status, mediaType, limit)
	return args.Get(0).([]*entity.TrackedMedia), args.Error(1)
}

func (m *mockTrackingRepository) ListPublicByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int, cursor string) (*ports.PublicTrackingRepositoryPage, error) {
	args := m.Called(ctx, userId, status, mediaType, limit, cursor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ports.PublicTrackingRepositoryPage), args.Error(1)
}

func (m *mockTrackingRepository) ListByStatus(ctx context.Context, status domain.TrackingStatus, limit int) ([]*entity.TrackedMedia, error) {
	args := m.Called(ctx, status, limit)
	return args.Get(0).([]*entity.TrackedMedia), args.Error(1)
}

func (m *mockTrackingRepository) Save(ctx context.Context, agg *aggregate.UserMediaTracking) error {
	args := m.Called(ctx, agg)
	return args.Error(0)
}

func (m *mockTrackingRepository) Delete(ctx context.Context, id valueobject.TrackingId) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockTrackingRepository) CountByUserAndStatus(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType) (int, error) {
	args := m.Called(ctx, userId, status, mediaType)
	return args.Int(0), args.Error(1)
}

func makeTrackedMedia(t *testing.T, trackingID, userID, mediaID string, status domain.TrackingStatus) *entity.TrackedMedia {
	t.Helper()

	tracked := entity.NewTrackedMedia(
		valueobject.NewTrackingId(trackingID),
		valueobject.NewUserId(userID),
		valueobject.NewMediaId(mediaID),
		valueobject.MediaTypeSeries,
		status,
	)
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

	trackingCache.Set("user-123:WANT_TO_WATCH:true:pt-BR", []byte(`{"items":[{"mediaId":"1396"}],"totalCount":1,"page":1,"pageSize":20}`))

	fresh := makeTrackedMedia(t, "track-1", "user-123", "1399", domain.TrackingStatusWantToWatch)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("user-123"), domain.TrackingStatusWantToWatch, (*valueobject.MediaType)(nil), 21).Return([]*entity.TrackedMedia{fresh}, nil)
	repo.On("CountByUserAndStatus", mock.Anything, valueobject.NewUserId("user-123"), domain.TrackingStatusWantToWatch, (*valueobject.MediaType)(nil)).Return(1, nil)

	response, err := handleListTracking(context.Background(), "user-123", events.APIGatewayV2HTTPRequest{
		RawQueryString: "status=WANT_TO_WATCH&includeMedia=true",
		Headers:        map[string]string{"Accept-Language": "pt-BR"},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Contains(t, response.Body, `"mediaId":"1399"`)
	assert.NotContains(t, response.Body, `"mediaId":"1396"`)
	repo.AssertExpectations(t)
}

func TestHandleListPublicTracking_AllStatuses(t *testing.T) {
	previousRepo, previousUC := trackingRepo, listPublicTrackingUseCase
	defer func() { trackingRepo, listPublicTrackingUseCase = previousRepo, previousUC }()
	repo := new(mockTrackingRepository)
	trackingRepo = repo
	listPublicTrackingUseCase = application.NewListPublicTrackingUseCase(repo)
	item := makeTrackedMedia(t, "t1", "public-user", "m1", domain.TrackingStatusWatching)
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("public-user"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 10, "").Return(&ports.PublicTrackingRepositoryPage{Items: []*entity.TrackedMedia{item}}, nil)
	resp, err := handleListPublicTracking(context.Background(), "public-user", events.APIGatewayV2HTTPRequest{RawQueryString: "visibility=public&limit=10"})
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"mediaId":"m1"`)
	assert.NotContains(t, resp.Body, "review")
	repo.AssertExpectations(t)
}

func authenticatedRequest(path, method, query string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		RawPath:        path,
		RawQueryString: query,
		Headers:        map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: method,
				Path:   path,
			},
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"sub": "authenticated-user"},
				},
			},
		},
	}
}

func TestHandler_ListPublicTrackingDispatchesToPublicUseCase(t *testing.T) {
	previousRepo, previousUC := trackingRepo, listPublicTrackingUseCase
	defer func() { trackingRepo, listPublicTrackingUseCase = previousRepo, previousUC }()
	repo := new(mockTrackingRepository)
	trackingRepo = repo
	listPublicTrackingUseCase = application.NewListPublicTrackingUseCase(repo)
	item := makeTrackedMedia(t, "t1", "public-user", "m1", domain.TrackingStatusWatching)
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("public-user"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 20, "").Return(&ports.PublicTrackingRepositoryPage{Items: []*entity.TrackedMedia{item}}, nil)

	resp, err := Handler(context.Background(), authenticatedRequest("/users/public-user/tracking", http.MethodGet, "visibility=public"))

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"mediaId":"m1"`)
	repo.AssertExpectations(t)
}

func TestHandleListPublicTracking_RejectsNonPublicVisibility(t *testing.T) {
	resp, err := handleListPublicTracking(context.Background(), "public-user", events.APIGatewayV2HTTPRequest{RawQueryString: "visibility=private"})
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandler_ListPublicTrackingRejectsNonPublicVisibility(t *testing.T) {
	resp, err := Handler(context.Background(), authenticatedRequest("/users/public-user/tracking", http.MethodGet, "visibility=private"))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleListPublicTracking_StatusPlanToWatchMapsToWantToWatch(t *testing.T) {
	previousRepo, previousUC := trackingRepo, listPublicTrackingUseCase
	defer func() { trackingRepo, listPublicTrackingUseCase = previousRepo, previousUC }()
	repo := new(mockTrackingRepository)
	trackingRepo = repo
	listPublicTrackingUseCase = application.NewListPublicTrackingUseCase(repo)
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("public-user"), domain.TrackingStatusWantToWatch, (*valueobject.MediaType)(nil), 20, "").Return(&ports.PublicTrackingRepositoryPage{}, nil)
	resp, err := handleListPublicTracking(context.Background(), "public-user", events.APIGatewayV2HTTPRequest{RawQueryString: "visibility=public&status=PLAN_TO_WATCH"})
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	repo.AssertExpectations(t)
}
