package main

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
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

type mockCatalogClient struct {
	mock.Mock
}

func (m *mockCatalogClient) MediaExists(ctx context.Context, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (bool, error) {
	args := m.Called(ctx, mediaId, mediaType)
	return args.Bool(0), args.Error(1)
}

func (m *mockCatalogClient) GetMediaByIDs(ctx context.Context, ids []valueobject.MediaId, mediaType valueobject.MediaType, locale string) (map[string]ports.CatalogDTO, error) {
	args := m.Called(ctx, ids, mediaType, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]ports.CatalogDTO), args.Error(1)
}

func (m *mockTrackingRepository) GetById(ctx context.Context, id valueobject.TrackingId) (*entity.TrackedMedia, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.TrackedMedia), args.Error(1)
}

func (m *mockTrackingRepository) GetByUserAndMedia(ctx context.Context, userId valueobject.UserId, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (*entity.TrackedMedia, error) {
	args := m.Called(ctx, userId, mediaId, mediaType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.TrackedMedia), args.Error(1)
}

func (m *mockTrackingRepository) ListByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int, cursor string) (*ports.TrackingRepositoryPage, error) {
	args := m.Called(ctx, userId, status, mediaType, limit, cursor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ports.TrackingRepositoryPage), args.Error(1)
}

func (m *mockTrackingRepository) ListPublicByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int, cursor string) (*ports.TrackingRepositoryPage, error) {
	args := m.Called(ctx, userId, status, mediaType, limit, cursor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ports.TrackingRepositoryPage), args.Error(1)
}

func (m *mockTrackingRepository) ListByUserRating(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType valueobject.MediaType, limit int, cursor string) (*ports.TrackingRepositoryPage, error) {
	args := m.Called(ctx, userId, status, mediaType, limit, cursor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ports.TrackingRepositoryPage), args.Error(1)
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

func (m *mockTrackingRepository) DeleteByUserAndMedia(ctx context.Context, userId valueobject.UserId, mediaId valueobject.MediaId, mediaType valueobject.MediaType) error {
	args := m.Called(ctx, userId, mediaId, mediaType)
	return args.Error(0)
}

func (m *mockTrackingRepository) CountByUserAndStatus(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType) (int, error) {
	args := m.Called(ctx, userId, status, mediaType)
	return args.Int(0), args.Error(1)
}

// trackingPage wraps repository items in the page shape the repository returns.
func trackingPage(items []*entity.TrackedMedia) *ports.TrackingRepositoryPage {
	return &ports.TrackingRepositoryPage{Items: items}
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

func makeTrackedMediaWithType(t *testing.T, trackingID, userID, mediaID string, mediaType valueobject.MediaType, status domain.TrackingStatus) *entity.TrackedMedia {
	t.Helper()

	tracked := entity.NewTrackedMedia(
		valueobject.NewTrackingId(trackingID),
		valueobject.NewUserId(userID),
		valueobject.NewMediaId(mediaID),
		mediaType,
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
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("user-123"), domain.TrackingStatusWantToWatch, (*valueobject.MediaType)(nil), 20, "").Return(trackingPage([]*entity.TrackedMedia{fresh}), nil)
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

// Regression test for the dashboard issue where WATCHING items were returned
// without media metadata (title/posterPath) while other status sections were
// enriched. The WATCHING section goes through the exact same enrichment path;
// this test pins the contract: a WATCHING series item with includeMedia=true
// must carry its catalog media metadata.
func TestListTrackingSeriesEnrichment_WatchingStatus(t *testing.T) {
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
	previousListUseCase := listTrackingUseCase
	previousCache := trackingCache
	previousSeriesClient := seriesCatalogClient
	previousMovieClient := movieCatalogClient
	previousGameClient := gameCatalogClient
	previousBookClient := bookCatalogClient
	defer func() {
		trackingRepo = previousRepo
		listTrackingUseCase = previousListUseCase
		trackingCache = previousCache
		seriesCatalogClient = previousSeriesClient
		movieCatalogClient = previousMovieClient
		gameCatalogClient = previousGameClient
		bookCatalogClient = previousBookClient
	}()

	repo := new(mockTrackingRepository)
	seriesClient := new(mockCatalogClient)
	trackingRepo = repo
	listTrackingUseCase = application.NewListTrackingUseCase(repo)
	trackingCache = infrastructure.NewTrackingCache()
	seriesCatalogClient = seriesClient
	movieCatalogClient = nil
	gameCatalogClient = nil
	bookCatalogClient = nil

	seriesType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWatching
	tracked := makeTrackedMedia(t, "track-watching", "authenticated-user", "1422", domain.TrackingStatusWatching)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("authenticated-user"), status, &seriesType, 20, "").Return(trackingPage([]*entity.TrackedMedia{tracked}), nil)
	repo.On("CountByUserAndStatus", mock.Anything, valueobject.NewUserId("authenticated-user"), status, &seriesType).Return(1, nil)
	seriesClient.On("GetMediaByIDs", mock.Anything, []valueobject.MediaId{valueobject.NewMediaId("1422")}, valueobject.MediaTypeSeries, "pt-BR").Return(map[string]ports.CatalogDTO{
		"1422": {TmdbID: 1422, Title: "Manhattan", Overview: "Set against the backdrop of the race to build the world's first atomic bomb", PosterPath: "https://image.tmdb.org/t/p/w500/poster-1422.jpg", SeasonCount: 2},
	}, nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		RawQueryString: "status=WATCHING&mediaType=SERIES&includeMedia=true",
		Headers:        map[string]string{"Accept-Language": "pt-BR"},
		RequestContext: authenticatedRequest("/tracking", http.MethodGet, "status=WATCHING&mediaType=SERIES&includeMedia=true").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"mediaId":"1422"`)
	assert.Contains(t, resp.Body, `"status":"WATCHING"`)
	assert.Contains(t, resp.Body, `"title":"Manhattan"`)
	assert.Contains(t, resp.Body, `"posterPath":"https://image.tmdb.org/t/p/w500/poster-1422.jpg"`)
	repo.AssertExpectations(t)
	seriesClient.AssertExpectations(t)
}

// Regression test for the dashboard issue where duplicated tracking rows
// (legacy SK + new SK for the same media) sent duplicate ids to the catalog
// batch endpoint, which rejected duplicate DynamoDB keys and blanked the
// whole section. The enrichment must dedupe ids and attach media to every
// returned tracking item.
func TestListTrackingSeriesEnrichment_DuplicateMediaIds(t *testing.T) {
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
	previousListUseCase := listTrackingUseCase
	previousCache := trackingCache
	previousSeriesClient := seriesCatalogClient
	previousMovieClient := movieCatalogClient
	previousGameClient := gameCatalogClient
	previousBookClient := bookCatalogClient
	defer func() {
		trackingRepo = previousRepo
		listTrackingUseCase = previousListUseCase
		trackingCache = previousCache
		seriesCatalogClient = previousSeriesClient
		movieCatalogClient = previousMovieClient
		gameCatalogClient = previousGameClient
		bookCatalogClient = previousBookClient
	}()

	repo := new(mockTrackingRepository)
	seriesClient := new(mockCatalogClient)
	trackingRepo = repo
	listTrackingUseCase = application.NewListTrackingUseCase(repo)
	trackingCache = infrastructure.NewTrackingCache()
	seriesCatalogClient = seriesClient
	movieCatalogClient = nil
	gameCatalogClient = nil
	bookCatalogClient = nil

	seriesType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWatching
	legacy := makeTrackedMedia(t, "track-legacy", "authenticated-user", "220102", domain.TrackingStatusWatching)
	current := makeTrackedMedia(t, "track-current", "authenticated-user", "220102", domain.TrackingStatusWatching)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("authenticated-user"), status, &seriesType, 20, "").Return(trackingPage([]*entity.TrackedMedia{legacy, current}), nil)
	repo.On("CountByUserAndStatus", mock.Anything, valueobject.NewUserId("authenticated-user"), status, &seriesType).Return(2, nil)
	seriesClient.On("GetMediaByIDs", mock.Anything, []valueobject.MediaId{valueobject.NewMediaId("220102")}, valueobject.MediaTypeSeries, "pt-BR").Return(map[string]ports.CatalogDTO{
		"220102": {TmdbID: 220102, Title: "Spider-Noir", PosterPath: "https://image.tmdb.org/t/p/w500/poster-220102.jpg"},
	}, nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		RawQueryString: "status=WATCHING&mediaType=SERIES&includeMedia=true",
		Headers:        map[string]string{"Accept-Language": "pt-BR"},
		RequestContext: authenticatedRequest("/tracking", http.MethodGet, "status=WATCHING&mediaType=SERIES&includeMedia=true").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 2, strings.Count(resp.Body, `"mediaId":"220102"`))
	assert.Equal(t, 2, strings.Count(resp.Body, `"title":"Spider-Noir"`))
	repo.AssertExpectations(t)
	seriesClient.AssertExpectations(t)
}

func TestHandleListPublicTracking_AllStatuses(t *testing.T) {
	previousRepo, previousUC := trackingRepo, listPublicTrackingUseCase
	defer func() { trackingRepo, listPublicTrackingUseCase = previousRepo, previousUC }()
	repo := new(mockTrackingRepository)
	trackingRepo = repo
	listPublicTrackingUseCase = application.NewListPublicTrackingUseCase(repo)
	item := makeTrackedMedia(t, "t1", "public-user", "m1", domain.TrackingStatusWatching)
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("public-user"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 10, "").Return(&ports.TrackingRepositoryPage{Items: []*entity.TrackedMedia{item}}, nil)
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

func TestHandler_GetTrackingByMedia_ReturnsSeriesTrackingWhenMediaTypeMatches(t *testing.T) {
	previousRepo := trackingRepo
	defer func() { trackingRepo = previousRepo }()

	repo := new(mockTrackingRepository)
	trackingRepo = repo
	item := makeTrackedMediaWithType(t, "track-series", "authenticated-user", "1396", valueobject.MediaTypeSeries, domain.TrackingStatusWatching)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("1396"), valueobject.MediaTypeSeries).Return(item, nil)

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking/1396", http.MethodGet, "mediaType=series"))

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"trackingId":"track-series"`)
	assert.Contains(t, resp.Body, `"mediaId":"1396"`)
	assert.Contains(t, resp.Body, `"mediaType":"SERIES"`)
	repo.AssertExpectations(t)
}

func TestHandler_GetTrackingByMedia_ReturnsMovieTrackingWhenMediaTypeMatches(t *testing.T) {
	previousRepo := trackingRepo
	defer func() { trackingRepo = previousRepo }()

	repo := new(mockTrackingRepository)
	trackingRepo = repo
	item := makeTrackedMediaWithType(t, "track-movie", "authenticated-user", "550", valueobject.MediaTypeMovie, domain.TrackingStatusWantToWatch)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("550"), valueobject.MediaTypeMovie).Return(item, nil)

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking/550", http.MethodGet, "mediaType=movie"))

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"trackingId":"track-movie"`)
	assert.Contains(t, resp.Body, `"mediaId":"550"`)
	assert.Contains(t, resp.Body, `"mediaType":"MOVIE"`)
	repo.AssertExpectations(t)
}

func TestHandler_GetTrackingByMedia_ReturnsNotFoundWhenTrackingDoesNotExist(t *testing.T) {
	previousRepo := trackingRepo
	defer func() { trackingRepo = previousRepo }()

	repo := new(mockTrackingRepository)
	trackingRepo = repo
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("9999"), valueobject.MediaTypeSeries).Return(nil, errors.NewNotFound("TrackedMedia"))

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking/9999", http.MethodGet, "mediaType=SERIES"))

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	repo.AssertExpectations(t)
}

func TestHandler_GetTrackingByMedia_ReturnsNotFoundWhenMediaTypeDiffers(t *testing.T) {
	previousRepo := trackingRepo
	defer func() { trackingRepo = previousRepo }()

	repo := new(mockTrackingRepository)
	trackingRepo = repo
	item := makeTrackedMediaWithType(t, "track-movie", "authenticated-user", "550", valueobject.MediaTypeMovie, domain.TrackingStatusWatching)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("550"), valueobject.MediaTypeSeries).Return(item, nil)

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking/550", http.MethodGet, "mediaType=SERIES"))

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	repo.AssertExpectations(t)
}

func TestHandler_GetTrackingByMedia_RequiresMediaType(t *testing.T) {
	repo := new(mockTrackingRepository)
	previousRepo := trackingRepo
	trackingRepo = repo
	defer func() { trackingRepo = previousRepo }()

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking/1396", http.MethodGet, ""))

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "mediaType is required")
	repo.AssertNotCalled(t, "GetByUserAndMedia", mock.Anything, mock.Anything, mock.Anything)
}

func TestHandler_GetTrackingByMedia_RejectsInvalidMediaType(t *testing.T) {
	repo := new(mockTrackingRepository)
	previousRepo := trackingRepo
	trackingRepo = repo
	defer func() { trackingRepo = previousRepo }()

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking/1396", http.MethodGet, "mediaType=album"))

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "invalid mediaType")
	repo.AssertNotCalled(t, "GetByUserAndMedia", mock.Anything, mock.Anything, mock.Anything)
}

func TestHandler_GetTrackingByMedia_RequiresAuthentication(t *testing.T) {
	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking/1396",
		RawQueryString: "mediaType=SERIES",
		Headers:        map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: http.MethodGet,
				Path:   "/tracking/1396",
			},
		},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestHandler_ListPublicTrackingDispatchesToPublicUseCase(t *testing.T) {
	previousRepo, previousUC := trackingRepo, listPublicTrackingUseCase
	defer func() { trackingRepo, listPublicTrackingUseCase = previousRepo, previousUC }()
	repo := new(mockTrackingRepository)
	trackingRepo = repo
	listPublicTrackingUseCase = application.NewListPublicTrackingUseCase(repo)
	item := makeTrackedMedia(t, "t1", "public-user", "m1", domain.TrackingStatusWatching)
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("public-user"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 20, "").Return(&ports.TrackingRepositoryPage{Items: []*entity.TrackedMedia{item}}, nil)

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
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("public-user"), domain.TrackingStatusWantToWatch, (*valueobject.MediaType)(nil), 20, "").Return(&ports.TrackingRepositoryPage{}, nil)
	resp, err := handleListPublicTracking(context.Background(), "public-user", events.APIGatewayV2HTTPRequest{RawQueryString: "visibility=public&status=PLAN_TO_WATCH"})
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	repo.AssertExpectations(t)
}

func TestHandler_InternalSummariesPost_ReturnsBatchSummaries(t *testing.T) {
	previousRepo := trackingRepo
	previousUseCase := getSummaryUseCase
	previousSeriesClient := seriesCatalogClient
	previousMovieClient := movieCatalogClient
	defer func() {
		trackingRepo = previousRepo
		getSummaryUseCase = previousUseCase
		seriesCatalogClient = previousSeriesClient
		movieCatalogClient = previousMovieClient
	}()

	repo := new(mockTrackingRepository)
	seriesClient := new(mockCatalogClient)
	trackingRepo = repo
	seriesCatalogClient = seriesClient
	movieCatalogClient = nil
	getSummaryUseCase = application.NewGetSummaryUseCase(repo, seriesClient, nil, nil, nil)

	user1Media := makeTrackedMedia(t, "track-1", "user-1", "series-1", domain.TrackingStatusWatching)
	user2Media := makeTrackedMedia(t, "track-2", "user-2", "series-2", domain.TrackingStatusCompleted)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("user-1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{user1Media}), nil)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("user-2"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{user2Media}), nil)
	seriesClient.On("GetMediaByIDs", mock.Anything, []valueobject.MediaId{valueobject.NewMediaId("series-1")}, valueobject.MediaTypeSeries, "pt-BR").Return(map[string]ports.CatalogDTO{
		"series-1": {Title: "Series One", Genres: []string{"Drama"}},
	}, nil)
	seriesClient.On("GetMediaByIDs", mock.Anything, []valueobject.MediaId{valueobject.NewMediaId("series-2")}, valueobject.MediaTypeSeries, "pt-BR").Return(map[string]ports.CatalogDTO{
		"series-2": {Title: "Series Two", Genres: []string{"Comedy"}},
	}, nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath: "/internal/summaries",
		Body:    `{"userIds":["user-1","","  ","user-2"]}`,
		Headers: map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: http.MethodPost, Path: "/internal/summaries"},
		},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"summaries":{"user-1"`)
	assert.Contains(t, resp.Body, `"title":"Series One"`)
	assert.Contains(t, resp.Body, `"user-2"`)
	assert.Contains(t, resp.Body, `"title":"Series Two"`)
	repo.AssertExpectations(t)
	seriesClient.AssertExpectations(t)
}

func TestHandler_InternalSummariesPost_RejectsEmptyEffectiveUserIds(t *testing.T) {
	previousUseCase := getSummaryUseCase
	defer func() { getSummaryUseCase = previousUseCase }()
	getSummaryUseCase = application.NewGetSummaryUseCase(new(mockTrackingRepository), nil, nil, nil, nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath: "/internal/summaries",
		Body:    `{"userIds":["","  "]}`,
		Headers: map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: http.MethodPost, Path: "/internal/summaries"},
		},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, `"code":"VALIDATION_ERROR"`)
	assert.Contains(t, resp.Body, `"message":"userIds must not be empty"`)
}

func TestHandler_InternalSummariesPost_RejectsOversizedBatch(t *testing.T) {
	previousUseCase := getSummaryUseCase
	defer func() { getSummaryUseCase = previousUseCase }()
	getSummaryUseCase = application.NewGetSummaryUseCase(new(mockTrackingRepository), nil, nil, nil, nil)

	userIDs := make([]string, maxSummaryBatchSize+1)
	for i := range userIDs {
		userIDs[i] = `"user-` + strconv.Itoa(i) + `"`
	}

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath: "/internal/summaries",
		Body:    `{"userIds":[` + strings.Join(userIDs, ",") + `]}`,
		Headers: map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: http.MethodPost, Path: "/internal/summaries"},
		},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, `"code":"VALIDATION_ERROR"`)
	assert.Contains(t, resp.Body, `"message":"too many userIds"`)
}

func TestHandler_InternalSummariesPost_DeduplicatesUserIds(t *testing.T) {
	previousRepo := trackingRepo
	previousUseCase := getSummaryUseCase
	defer func() {
		trackingRepo = previousRepo
		getSummaryUseCase = previousUseCase
	}()

	repo := new(mockTrackingRepository)
	trackingRepo = repo
	getSummaryUseCase = application.NewGetSummaryUseCase(repo, nil, nil, nil, nil)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("user-1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{}), nil).Once()

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath: "/internal/summaries",
		Body:    `{"userIds":[" user-1 ","user-1"]}`,
		Headers: map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: http.MethodPost, Path: "/internal/summaries"},
		},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	repo.AssertNumberOfCalls(t, "ListByUser", 1)
	repo.AssertExpectations(t)
}

func TestHandler_InternalSummariesPost_RejectsTooLongUserId(t *testing.T) {
	previousUseCase := getSummaryUseCase
	defer func() { getSummaryUseCase = previousUseCase }()
	getSummaryUseCase = application.NewGetSummaryUseCase(new(mockTrackingRepository), nil, nil, nil, nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath: "/internal/summaries",
		Body:    `{"userIds":["` + strings.Repeat("a", 129) + `"]}`,
		Headers: map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: http.MethodPost, Path: "/internal/summaries"},
		},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, `"code":"VALIDATION_ERROR"`)
	assert.Contains(t, resp.Body, `"message":"invalid userId"`)
}

func TestHandler_InternalSummariesPost_InvalidJSONReturnsValidationError(t *testing.T) {
	previousUseCase := getSummaryUseCase
	defer func() { getSummaryUseCase = previousUseCase }()
	getSummaryUseCase = application.NewGetSummaryUseCase(new(mockTrackingRepository), nil, nil, nil, nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath: "/internal/summaries",
		Body:    `{`,
		Headers: map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: http.MethodPost, Path: "/internal/summaries"},
		},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, `"code":"VALIDATION_ERROR"`)
	assert.Contains(t, resp.Body, `"message":"Invalid request body"`)
}

func TestHandler_InternalSummariesGet_DoesNotUseInternalBatchRoute(t *testing.T) {
	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath: "/internal/summaries",
		Headers: map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: http.MethodGet, Path: "/internal/summaries"},
		},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}
func TestEnvSQSDelaySeconds(t *testing.T) {
	previousLog := log
	log = nil
	defer func() { log = previousLog }()

	tests := []struct {
		name     string
		raw      string
		fallback int
		want     int
	}{
		{name: "empty uses fallback", raw: "", fallback: 30, want: 30},
		{name: "zero uses fallback", raw: "0", fallback: 30, want: 30},
		{name: "positive value", raw: "45", fallback: 30, want: 45},
		{name: "negative uses fallback", raw: "-1", fallback: 30, want: 30},
		{name: "non numeric uses fallback", raw: "soon", fallback: 30, want: 30},
		{name: "over max clamps", raw: "901", fallback: 30, want: 900},
		{name: "invalid fallback defaults positive", raw: "", fallback: 0, want: 30},
		{name: "large fallback clamps", raw: "", fallback: 1200, want: 900},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, sqsDelaySecondsFromValue("SUMMARY_DEBOUNCE_SECONDS", tt.raw, tt.fallback))
		})
	}
}

func withGameHandlerTestGlobals(t *testing.T, repo *mockTrackingRepository, gameClient ports.CatalogClient) {
	t.Helper()
	previousRepo := trackingRepo
	previousUpdateUseCase := updateProgressUseCase
	previousListUseCase := listTrackingUseCase
	previousGameClient := gameCatalogClient
	previousCache := trackingCache
	previousSummaryRepo := summaryRepo
	previousSummaryQueue := summaryQueue
	trackingRepo = repo
	updateProgressUseCase = application.NewUpdateProgressUseCase(repo)
	listTrackingUseCase = application.NewListTrackingUseCase(repo)
	gameCatalogClient = gameClient
	trackingCache = infrastructure.NewTrackingCache()
	summaryRepo = nil
	summaryQueue = nil
	t.Cleanup(func() {
		trackingRepo = previousRepo
		updateProgressUseCase = previousUpdateUseCase
		listTrackingUseCase = previousListUseCase
		gameCatalogClient = previousGameClient
		trackingCache = previousCache
		summaryRepo = previousSummaryRepo
		summaryQueue = previousSummaryQueue
	})
}

func TestStartTrackingGameWithSelectedPlatform(t *testing.T) {
	repo := new(mockTrackingRepository)
	gameClient := new(mockCatalogClient)
	withGameHandlerTestGlobals(t, repo, gameClient)

	gameClient.On("MediaExists", mock.Anything, valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(true, nil)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(nil, errors.NewNotFound("TrackedMedia"))
	repo.On("Save", mock.Anything, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil).Once()

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"game-1","mediaType":"game","status":"WANT_TO_PLAY","selectedPlatform":"PC"}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, `"mediaId":"game-1"`)
	assert.Contains(t, resp.Body, `"mediaType":"GAME"`)
	assert.Contains(t, resp.Body, `"status":"WANT_TO_PLAY"`)
	assert.Contains(t, resp.Body, `"selectedPlatform":"PC"`)
	repo.AssertExpectations(t)
	gameClient.AssertExpectations(t)
}

func TestStartTrackingGameWithHoursPlayed(t *testing.T) {
	repo := new(mockTrackingRepository)
	gameClient := new(mockCatalogClient)
	withGameHandlerTestGlobals(t, repo, gameClient)

	gameClient.On("MediaExists", mock.Anything, valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(true, nil)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(nil, errors.NewNotFound("TrackedMedia"))
	repo.On("Save", mock.Anything, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"game-1","mediaType":"game","status":"WANT_TO_PLAY","selectedPlatform":"PC","hoursPlayed":12.5}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, `"mediaId":"game-1"`)
	assert.Contains(t, resp.Body, `"mediaType":"GAME"`)
	assert.Contains(t, resp.Body, `"status":"WANT_TO_PLAY"`)
	assert.Contains(t, resp.Body, `"selectedPlatform":"PC"`)
	assert.Contains(t, resp.Body, `"hoursPlayed":12.5`)
	repo.AssertExpectations(t)
	gameClient.AssertExpectations(t)
}

func TestStartTrackingGameRejectsNegativeHours(t *testing.T) {
	repo := new(mockTrackingRepository)
	gameClient := new(mockCatalogClient)
	withGameHandlerTestGlobals(t, repo, gameClient)

	gameClient.On("MediaExists", mock.Anything, valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(true, nil)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(nil, errors.NewNotFound("TrackedMedia"))

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"game-1","mediaType":"game","status":"WANT_TO_PLAY","hoursPlayed":-1}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "hoursPlayed")
	repo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
	gameClient.AssertExpectations(t)
}

func TestStartTrackingGameRejectsWatchStatus(t *testing.T) {
	repo := new(mockTrackingRepository)
	gameClient := new(mockCatalogClient)
	withGameHandlerTestGlobals(t, repo, gameClient)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"game-1","mediaType":"game","status":"WANT_TO_WATCH"}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "invalid status")
	gameClient.AssertNotCalled(t, "MediaExists", mock.Anything, mock.Anything, mock.Anything)
}

func TestUpdateGameProgressAcceptsPlatformHours(t *testing.T) {
	repo := new(mockTrackingRepository)
	withGameHandlerTestGlobals(t, repo, nil)
	tracked := makeTrackedMediaWithType(t, "track-game", "authenticated-user", "game-1", valueobject.MediaTypeGame, domain.TrackingStatusPlaying)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(tracked, nil)
	repo.On("Save", mock.Anything, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking/game-1",
		RawQueryString: "mediaType=game",
		Body:           `{"selectedPlatform":"PC","hoursPlayed":12.5}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking/game-1", http.MethodPut, "mediaType=game").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"selectedPlatform":"PC"`)
	assert.Contains(t, resp.Body, `"hoursPlayed":12.5`)
	repo.AssertExpectations(t)
}

func TestUpdateGameProgressQueryMediaTypeOverridesBody(t *testing.T) {
	repo := new(mockTrackingRepository)
	withGameHandlerTestGlobals(t, repo, nil)
	tracked := makeTrackedMediaWithType(t, "track-game", "authenticated-user", "game-1", valueobject.MediaTypeGame, domain.TrackingStatusPlaying)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(tracked, nil)
	repo.On("Save", mock.Anything, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking/game-1",
		RawQueryString: "mediaType=game",
		Body:           `{"mediaType":"movie","selectedPlatform":"PC","hoursPlayed":12.5}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking/game-1", http.MethodPut, "mediaType=game").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"mediaType":"GAME"`)
	assert.Contains(t, resp.Body, `"selectedPlatform":"PC"`)
	assert.Contains(t, resp.Body, `"hoursPlayed":12.5`)
	repo.AssertExpectations(t)
}

func TestUpdateGameProgressRejectsNegativeHours(t *testing.T) {
	repo := new(mockTrackingRepository)
	withGameHandlerTestGlobals(t, repo, nil)
	tracked := makeTrackedMediaWithType(t, "track-game", "authenticated-user", "game-1", valueobject.MediaTypeGame, domain.TrackingStatusPlaying)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(tracked, nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking/game-1",
		RawQueryString: "mediaType=game",
		Body:           `{"hoursPlayed":-1}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking/game-1", http.MethodPut, "mediaType=game").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	repo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func TestDeleteTrackingUsesMediaTypeQuery(t *testing.T) {
	repo := new(mockTrackingRepository)
	withGameHandlerTestGlobals(t, repo, nil)
	tracked := makeTrackedMediaWithType(t, "track-game", "authenticated-user", "game-1", valueobject.MediaTypeGame, domain.TrackingStatusWantToPlay)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(tracked, nil)
	repo.On("DeleteByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(nil)

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking/game-1", http.MethodDelete, "mediaType=game"))

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	repo.AssertExpectations(t)
}

func TestListTrackingGameStatusFilter(t *testing.T) {
	repo := new(mockTrackingRepository)
	withGameHandlerTestGlobals(t, repo, nil)
	gameType := valueobject.MediaTypeGame
	status := domain.TrackingStatusWantToPlay
	tracked := makeTrackedMediaWithType(t, "track-game", "authenticated-user", "game-1", valueobject.MediaTypeGame, domain.TrackingStatusWantToPlay)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("authenticated-user"), status, &gameType, 20, "").Return(trackingPage([]*entity.TrackedMedia{tracked}), nil)
	repo.On("CountByUserAndStatus", mock.Anything, valueobject.NewUserId("authenticated-user"), status, &gameType).Return(1, nil)

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking", http.MethodGet, "status=WANT_TO_PLAY&mediaType=game"))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"status":"WANT_TO_PLAY"`)

	resp, err = Handler(context.Background(), authenticatedRequest("/tracking", http.MethodGet, "status=WANT_TO_WATCH&mediaType=game"))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	repo.AssertExpectations(t)
}

func TestGetTrackingGame(t *testing.T) {
	repo := new(mockTrackingRepository)
	withGameHandlerTestGlobals(t, repo, nil)
	tracked := makeTrackedMediaWithType(t, "track-game", "authenticated-user", "game-1", valueobject.MediaTypeGame, domain.TrackingStatusPlaying)
	tracked.UpdateSelectedPlatform("PC")
	assert.NoError(t, tracked.UpdateHoursPlayed(32.25))
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(tracked, nil)

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking/game-1", http.MethodGet, "mediaType=game"))

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"selectedPlatform":"PC"`)
	assert.Contains(t, resp.Body, `"hoursPlayed":32.25`)
	repo.AssertExpectations(t)
}

func TestStartTrackingGameWithRatingAndReview(t *testing.T) {
	repo := new(mockTrackingRepository)
	gameClient := new(mockCatalogClient)
	withGameHandlerTestGlobals(t, repo, gameClient)

	gameClient.On("MediaExists", mock.Anything, valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(true, nil)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(nil, errors.NewNotFound("TrackedMedia"))
	repo.On("Save", mock.Anything, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"game-1","mediaType":"game","status":"WANT_TO_PLAY","selectedPlatform":"PC","hoursPlayed":12.5,"rating":9,"review":"Combate fluido."}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, `"rating":9`)
	assert.Contains(t, resp.Body, `"review":"Combate fluido."`)
	assert.Contains(t, resp.Body, `"hoursPlayed":12.5`)
	assert.Contains(t, resp.Body, `"selectedPlatform":"PC"`)
	repo.AssertExpectations(t)
	gameClient.AssertExpectations(t)
}

func TestStartTrackingSeriesAcceptsLegacyAliases(t *testing.T) {
	repo := new(mockTrackingRepository)
	seriesClient := new(mockCatalogClient)
	previousSeriesClient := seriesCatalogClient
	seriesCatalogClient = seriesClient
	t.Cleanup(func() { seriesCatalogClient = previousSeriesClient })
	withGameHandlerTestGlobals(t, repo, nil)

	seriesClient.On("MediaExists", mock.Anything, valueobject.NewMediaId("1396"), valueobject.MediaTypeSeries).Return(true, nil)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("1396"), valueobject.MediaTypeSeries).Return(nil, errors.NewNotFound("TrackedMedia"))
	repo.On("Save", mock.Anything, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"1396","mediaType":"SERIES","status":"WANT_TO_WATCH","seriesRating":8,"seriesReview":"Ótima obra."}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, `"rating":8`)
	assert.Contains(t, resp.Body, `"review":"Ótima obra."`)
	repo.AssertExpectations(t)
	seriesClient.AssertExpectations(t)
}

func TestStartTrackingModernRatingWinsOverLegacy(t *testing.T) {
	repo := new(mockTrackingRepository)
	gameClient := new(mockCatalogClient)
	withGameHandlerTestGlobals(t, repo, gameClient)

	gameClient.On("MediaExists", mock.Anything, valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(true, nil)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(nil, errors.NewNotFound("TrackedMedia"))
	repo.On("Save", mock.Anything, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"game-1","mediaType":"game","status":"WANT_TO_PLAY","rating":5,"seriesRating":8}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, `"rating":5`)
	assert.NotContains(t, resp.Body, `"rating":8`)
	repo.AssertExpectations(t)
	gameClient.AssertExpectations(t)
}

func TestStartTrackingRejectsInvalidRating(t *testing.T) {
	repo := new(mockTrackingRepository)
	gameClient := new(mockCatalogClient)
	withGameHandlerTestGlobals(t, repo, gameClient)

	gameClient.On("MediaExists", mock.Anything, valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(true, nil)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("game-1"), valueobject.MediaTypeGame).Return(nil, errors.NewNotFound("TrackedMedia"))

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"game-1","mediaType":"game","status":"WANT_TO_PLAY","rating":11}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "rating")
	repo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
	gameClient.AssertExpectations(t)
}

func withBookHandlerTestGlobals(t *testing.T, repo *mockTrackingRepository, bookClient ports.CatalogClient) {
	t.Helper()
	previousRepo := trackingRepo
	previousUpdateUseCase := updateProgressUseCase
	previousListUseCase := listTrackingUseCase
	previousBookClient := bookCatalogClient
	previousCache := trackingCache
	previousSummaryRepo := summaryRepo
	previousSummaryQueue := summaryQueue
	trackingRepo = repo
	updateProgressUseCase = application.NewUpdateProgressUseCase(repo)
	listTrackingUseCase = application.NewListTrackingUseCase(repo)
	bookCatalogClient = bookClient
	trackingCache = infrastructure.NewTrackingCache()
	summaryRepo = nil
	summaryQueue = nil
	t.Cleanup(func() {
		trackingRepo = previousRepo
		updateProgressUseCase = previousUpdateUseCase
		listTrackingUseCase = previousListUseCase
		bookCatalogClient = previousBookClient
		trackingCache = previousCache
		summaryRepo = previousSummaryRepo
		summaryQueue = previousSummaryQueue
	})
}

func TestStartTrackingBookWithWantToRead(t *testing.T) {
	repo := new(mockTrackingRepository)
	bookClient := new(mockCatalogClient)
	withBookHandlerTestGlobals(t, repo, bookClient)

	bookClient.On("MediaExists", mock.Anything, valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook).Return(true, nil)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook).Return(nil, errors.NewNotFound("TrackedMedia"))
	repo.On("Save", mock.Anything, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"book-1","mediaType":"book","status":"WANT_TO_READ"}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, `"mediaId":"book-1"`)
	assert.Contains(t, resp.Body, `"mediaType":"BOOK"`)
	assert.Contains(t, resp.Body, `"status":"WANT_TO_READ"`)
	repo.AssertExpectations(t)
	bookClient.AssertExpectations(t)
}

func TestStartTrackingBookWithReading(t *testing.T) {
	repo := new(mockTrackingRepository)
	bookClient := new(mockCatalogClient)
	withBookHandlerTestGlobals(t, repo, bookClient)

	bookClient.On("MediaExists", mock.Anything, valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook).Return(true, nil)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook).Return(nil, errors.NewNotFound("TrackedMedia"))
	repo.On("Save", mock.Anything, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"book-1","mediaType":"BOOK","status":"READING"}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, `"status":"READING"`)
	repo.AssertExpectations(t)
	bookClient.AssertExpectations(t)
}

func TestStartTrackingBookUnknownBookIdRejected(t *testing.T) {
	repo := new(mockTrackingRepository)
	bookClient := new(mockCatalogClient)
	withBookHandlerTestGlobals(t, repo, bookClient)

	bookClient.On("MediaExists", mock.Anything, valueobject.NewMediaId("unknown-book"), valueobject.MediaTypeBook).Return(false, nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"unknown-book","mediaType":"book","status":"WANT_TO_READ"}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Contains(t, resp.Body, "media")
	repo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
	bookClient.AssertExpectations(t)
}

func TestStartTrackingBookRejectsWatchStatus(t *testing.T) {
	repo := new(mockTrackingRepository)
	bookClient := new(mockCatalogClient)
	withBookHandlerTestGlobals(t, repo, bookClient)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		Body:           `{"mediaId":"book-1","mediaType":"book","status":"WANT_TO_WATCH"}`,
		Headers:        map[string]string{},
		RequestContext: authenticatedRequest("/tracking", http.MethodPost, "").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "invalid status")
	bookClient.AssertNotCalled(t, "MediaExists", mock.Anything, mock.Anything, mock.Anything)
}

func TestGetTrackingBook(t *testing.T) {
	repo := new(mockTrackingRepository)
	withBookHandlerTestGlobals(t, repo, nil)
	tracked := makeTrackedMediaWithType(t, "track-book", "authenticated-user", "book-1", valueobject.MediaTypeBook, domain.TrackingStatusReading)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook).Return(tracked, nil)

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking/book-1", http.MethodGet, "mediaType=book"))

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"mediaType":"BOOK"`)
	assert.Contains(t, resp.Body, `"status":"READING"`)
	repo.AssertExpectations(t)
}

func TestDeleteTrackingBook(t *testing.T) {
	repo := new(mockTrackingRepository)
	withBookHandlerTestGlobals(t, repo, nil)
	tracked := makeTrackedMediaWithType(t, "track-book", "authenticated-user", "book-1", valueobject.MediaTypeBook, domain.TrackingStatusWantToRead)
	repo.On("GetByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook).Return(tracked, nil)
	repo.On("DeleteByUserAndMedia", mock.Anything, valueobject.NewUserId("authenticated-user"), valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook).Return(nil)

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking/book-1", http.MethodDelete, "mediaType=book"))

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	repo.AssertExpectations(t)
}

func TestListTrackingBookStatusFilter(t *testing.T) {
	repo := new(mockTrackingRepository)
	withBookHandlerTestGlobals(t, repo, nil)
	bookType := valueobject.MediaTypeBook
	status := domain.TrackingStatusReading
	tracked := makeTrackedMediaWithType(t, "track-book", "authenticated-user", "book-1", valueobject.MediaTypeBook, domain.TrackingStatusReading)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("authenticated-user"), status, &bookType, 20, "").Return(trackingPage([]*entity.TrackedMedia{tracked}), nil)
	repo.On("CountByUserAndStatus", mock.Anything, valueobject.NewUserId("authenticated-user"), status, &bookType).Return(1, nil)

	resp, err := Handler(context.Background(), authenticatedRequest("/tracking", http.MethodGet, "status=READING&mediaType=book"))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"status":"READING"`)

	resp, err = Handler(context.Background(), authenticatedRequest("/tracking", http.MethodGet, "status=WATCHING&mediaType=book"))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	repo.AssertExpectations(t)
}

func TestListTrackingBookEnrichment(t *testing.T) {
	repo := new(mockTrackingRepository)
	bookClient := new(mockCatalogClient)
	withBookHandlerTestGlobals(t, repo, bookClient)
	bookType := valueobject.MediaTypeBook
	status := domain.TrackingStatusReading
	tracked := makeTrackedMediaWithType(t, "track-book", "authenticated-user", "book-1", valueobject.MediaTypeBook, domain.TrackingStatusReading)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("authenticated-user"), status, &bookType, 20, "").Return(trackingPage([]*entity.TrackedMedia{tracked}), nil)
	repo.On("CountByUserAndStatus", mock.Anything, valueobject.NewUserId("authenticated-user"), status, &bookType).Return(1, nil)
	bookClient.On("GetMediaByIDs", mock.Anything, []valueobject.MediaId{valueobject.NewMediaId("book-1")}, valueobject.MediaTypeBook, "pt-BR").Return(map[string]ports.CatalogDTO{
		"book-1": {MediaId: "book-1", Title: "Book One", Genres: []string{"Fiction"}},
	}, nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath:        "/tracking",
		RawQueryString: "status=READING&mediaType=book&includeMedia=true",
		Headers:        map[string]string{"Accept-Language": "pt-BR"},
		RequestContext: authenticatedRequest("/tracking", http.MethodGet, "status=READING&mediaType=book&includeMedia=true").RequestContext,
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"mediaId":"book-1"`)
	assert.Contains(t, resp.Body, `"title":"Book One"`)
	repo.AssertExpectations(t)
	bookClient.AssertExpectations(t)
}

func TestHandler_InternalSummariesPost_IncludesBookGenres(t *testing.T) {
	previousRepo := trackingRepo
	previousUseCase := getSummaryUseCase
	previousBookClient := bookCatalogClient
	defer func() {
		trackingRepo = previousRepo
		getSummaryUseCase = previousUseCase
		bookCatalogClient = previousBookClient
	}()

	repo := new(mockTrackingRepository)
	bookClient := new(mockCatalogClient)
	trackingRepo = repo
	bookCatalogClient = bookClient
	getSummaryUseCase = application.NewGetSummaryUseCase(repo, nil, nil, nil, bookClient)

	user1Media := makeTrackedMediaWithType(t, "track-1", "user-1", "book-1", valueobject.MediaTypeBook, domain.TrackingStatusReading)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("user-1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{user1Media}), nil)
	bookClient.On("GetMediaByIDs", mock.Anything, []valueobject.MediaId{valueobject.NewMediaId("book-1")}, valueobject.MediaTypeBook, "pt-BR").Return(map[string]ports.CatalogDTO{
		"book-1": {Title: "Book One", Genres: []string{"Fiction"}},
	}, nil)

	resp, err := Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		RawPath: "/internal/summaries",
		Body:    `{"userIds":["user-1"]}`,
		Headers: map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: http.MethodPost, Path: "/internal/summaries"},
		},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"title":"Book One"`)
	assert.Contains(t, resp.Body, `"Fiction":1`)
	repo.AssertExpectations(t)
	bookClient.AssertExpectations(t)
}
