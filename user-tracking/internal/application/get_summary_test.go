package application

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

// MockSummaryCatalogClient is a mock implementation of CatalogClient for summary tests.
type MockSummaryCatalogClient struct {
	mock.Mock
}

func (m *MockSummaryCatalogClient) MediaExists(ctx context.Context, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (bool, error) {
	args := m.Called(ctx, mediaId, mediaType)
	return args.Bool(0), args.Error(1)
}

func (m *MockSummaryCatalogClient) GetMediaByIDs(ctx context.Context, ids []valueobject.MediaId, mediaType valueobject.MediaType, locale string) (map[string]ports.CatalogDTO, error) {
	args := m.Called(ctx, ids, mediaType, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]ports.CatalogDTO), args.Error(1)
}

func TestGetSummaryUseCase_Execute_Success(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	// Create tracked media: 1 series with rating, 1 series without rating, 1 movie
	series1 := makeTrackedMediaPtr("track-1", "user-123", "series-1", domain.TrackingStatusCompleted)
	series1.Rating = intPtr(8)
	series1.MediaType = valueobject.MediaTypeSeries

	series2 := makeTrackedMediaPtr("track-2", "user-123", "series-2", domain.TrackingStatusWatching)
	series2.Rating = intPtr(6)
	series2.MediaType = valueobject.MediaTypeSeries

	movie1 := makeTrackedMediaPtr("track-3", "user-123", "movie-1", domain.TrackingStatusWantToWatch)
	movie1.Rating = nil
	movie1.MediaType = valueobject.MediaTypeMovie

	trackings := []*entity.TrackedMedia{series1, series2, movie1}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage(trackings), nil)

	// Mock series catalog response
	seriesDTO := map[string]ports.CatalogDTO{
		"series-1": {Title: "Series One", PosterPath: "/poster1.jpg", Genres: []string{"Action", "Drama"}},
		"series-2": {Title: "Series Two", PosterPath: "/poster2.jpg", Genres: []string{"Comedy", "Drama"}},
	}
	mockSeriesClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("series-1"), valueobject.NewMediaId("series-2")}, valueobject.MediaTypeSeries, "pt-BR").Return(seriesDTO, nil)

	// Mock movie catalog response
	movieDTO := map[string]ports.CatalogDTO{
		"movie-1": {Title: "Movie One", PosterPath: "/poster3.jpg", Genres: []string{"Action", "Thriller"}},
	}
	mockMovieClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("movie-1")}, valueobject.MediaTypeMovie, "pt-BR").Return(movieDTO, nil)

	output, err := useCase.Execute(ctx, userId)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 3, output.TotalTracked)

	// Check genre counts
	assert.Equal(t, map[string]int{
		"Action":   2,
		"Drama":    2,
		"Comedy":   1,
		"Thriller": 1,
	}, output.Genres)

	// Check recent media sorted by rating DESC (8, 6, nil)
	require.Len(t, output.RecentMedia, 3)
	assert.Equal(t, "series-1", output.RecentMedia[0].MediaId)
	assert.Equal(t, 8, *output.RecentMedia[0].Rating)
	assert.Equal(t, "Series One", output.RecentMedia[0].Title)
	assert.Equal(t, "/poster1.jpg", output.RecentMedia[0].Poster)
	assert.Equal(t, []string{"Action", "Drama"}, output.RecentMedia[0].Genres)

	assert.Equal(t, "series-2", output.RecentMedia[1].MediaId)
	assert.Equal(t, 6, *output.RecentMedia[1].Rating)

	assert.Equal(t, "movie-1", output.RecentMedia[2].MediaId)
	assert.Nil(t, output.RecentMedia[2].Rating)

	mockRepo.AssertExpectations(t)
	mockSeriesClient.AssertExpectations(t)
	mockMovieClient.AssertExpectations(t)
}

func TestGetSummaryUseCase_ExecuteBatch_SkipsPerUserError(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	failedUser := valueobject.NewUserId("user-failed")
	successfulUser := valueobject.NewUserId("user-successful")

	successfulSeries := makeTrackedMediaPtr("track-1", "user-successful", "series-1", domain.TrackingStatusCompleted)
	successfulSeries.MediaType = valueobject.MediaTypeSeries

	mockRepo.On("ListByUser", ctx, failedUser, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").
		Return(trackingPage([]*entity.TrackedMedia{}), assert.AnError)
	mockRepo.On("ListByUser", ctx, successfulUser, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").
		Return(trackingPage([]*entity.TrackedMedia{successfulSeries}), nil)
	mockSeriesClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("series-1")}, valueobject.MediaTypeSeries, "pt-BR").
		Return(map[string]ports.CatalogDTO{
			"series-1": {Title: "Series One", Genres: []string{"Drama"}},
		}, nil)

	output, err := useCase.ExecuteBatch(ctx, []valueobject.UserId{valueobject.NewUserId(""), failedUser, successfulUser})

	require.NoError(t, err)
	require.Len(t, output, 1)
	require.NotContains(t, output, failedUser.String())
	require.Contains(t, output, successfulUser.String())
	assert.Equal(t, 1, output[successfulUser.String()].TotalTracked)
	assert.Equal(t, map[string]int{"Drama": 1}, output[successfulUser.String()].Genres)

	mockRepo.AssertExpectations(t)
	mockSeriesClient.AssertExpectations(t)
	mockMovieClient.AssertNotCalled(t, "GetMediaByIDs")
}

func TestGetSummaryUseCase_ExecuteBatch_ReturnsDeadlineExceeded(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	userID := valueobject.NewUserId("user-timeout")

	mockRepo.On("ListByUser", ctx, userID, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").
		Return(trackingPage([]*entity.TrackedMedia{}), context.DeadlineExceeded)

	output, err := useCase.ExecuteBatch(ctx, []valueobject.UserId{userID})

	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Nil(t, output)

	mockRepo.AssertExpectations(t)
	mockSeriesClient.AssertNotCalled(t, "GetMediaByIDs")
	mockMovieClient.AssertNotCalled(t, "GetMediaByIDs")
}

func TestGetSummaryUseCase_ExecuteBatch_ReturnsDeadlineExceededWhenSeriesCatalogDeadline(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	userID := valueobject.NewUserId("user-timeout")
	series := makeTrackedMediaPtr("track-1", "user-timeout", "series-1", domain.TrackingStatusCompleted)
	series.MediaType = valueobject.MediaTypeSeries

	mockRepo.On("ListByUser", ctx, userID, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").
		Return(trackingPage([]*entity.TrackedMedia{series}), nil)
	mockSeriesClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("series-1")}, valueobject.MediaTypeSeries, "pt-BR").
		Return(nil, context.DeadlineExceeded)

	output, err := useCase.ExecuteBatch(ctx, []valueobject.UserId{userID})

	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Nil(t, output)

	mockRepo.AssertExpectations(t)
	mockSeriesClient.AssertExpectations(t)
	mockMovieClient.AssertNotCalled(t, "GetMediaByIDs")
}

func TestGetSummaryUseCase_ExecuteBatch_ReturnsCanceledWhenMovieCatalogCanceled(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	userID := valueobject.NewUserId("user-canceled")
	movie := makeTrackedMediaPtr("track-1", "user-canceled", "movie-1", domain.TrackingStatusCompleted)
	movie.MediaType = valueobject.MediaTypeMovie

	mockRepo.On("ListByUser", ctx, userID, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").
		Return(trackingPage([]*entity.TrackedMedia{movie}), nil)
	mockMovieClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("movie-1")}, valueobject.MediaTypeMovie, "pt-BR").
		Return(nil, context.Canceled)

	output, err := useCase.ExecuteBatch(ctx, []valueobject.UserId{userID})

	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, output)

	mockRepo.AssertExpectations(t)
	mockSeriesClient.AssertNotCalled(t, "GetMediaByIDs")
	mockMovieClient.AssertExpectations(t)
}

func TestGetSummaryUseCase_ExecuteBatch_Success(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	user1 := valueobject.NewUserId("user-1")
	user2 := valueobject.NewUserId("user-2")

	user1Series := makeTrackedMediaPtr("track-1", "user-1", "series-1", domain.TrackingStatusCompleted)
	user1Series.MediaType = valueobject.MediaTypeSeries
	user1Movie := makeTrackedMediaPtr("track-2", "user-1", "movie-1", domain.TrackingStatusCompleted)
	user1Movie.MediaType = valueobject.MediaTypeMovie

	user2Series := makeTrackedMediaPtr("track-3", "user-2", "series-2", domain.TrackingStatusWatching)
	user2Series.MediaType = valueobject.MediaTypeSeries
	user2Movie := makeTrackedMediaPtr("track-4", "user-2", "movie-2", domain.TrackingStatusWantToWatch)
	user2Movie.MediaType = valueobject.MediaTypeMovie

	mockRepo.On("ListByUser", ctx, user1, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").
		Return(trackingPage([]*entity.TrackedMedia{user1Series, user1Movie}), nil)
	mockRepo.On("ListByUser", ctx, user2, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").
		Return(trackingPage([]*entity.TrackedMedia{user2Series, user2Movie}), nil)

	mockSeriesClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("series-1")}, valueobject.MediaTypeSeries, "pt-BR").
		Return(map[string]ports.CatalogDTO{
			"series-1": {Title: "Series One", Genres: []string{"Drama"}},
		}, nil)
	mockMovieClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("movie-1")}, valueobject.MediaTypeMovie, "pt-BR").
		Return(map[string]ports.CatalogDTO{
			"movie-1": {Title: "Movie One", Genres: []string{"Action"}},
		}, nil)
	mockSeriesClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("series-2")}, valueobject.MediaTypeSeries, "pt-BR").
		Return(map[string]ports.CatalogDTO{
			"series-2": {Title: "Series Two", Genres: []string{"Comedy"}},
		}, nil)
	mockMovieClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("movie-2")}, valueobject.MediaTypeMovie, "pt-BR").
		Return(map[string]ports.CatalogDTO{
			"movie-2": {Title: "Movie Two", Genres: []string{"Drama"}},
		}, nil)

	output, err := useCase.ExecuteBatch(ctx, []valueobject.UserId{user1, user2})

	require.NoError(t, err)
	require.Len(t, output, 2)
	require.Contains(t, output, user1.String())
	require.Contains(t, output, user2.String())
	assert.Equal(t, 2, output[user1.String()].TotalTracked)
	assert.Equal(t, map[string]int{"Drama": 1, "Action": 1}, output[user1.String()].Genres)
	assert.Equal(t, 2, output[user2.String()].TotalTracked)
	assert.Equal(t, map[string]int{"Comedy": 1, "Drama": 1}, output[user2.String()].Genres)

	mockRepo.AssertExpectations(t)
	mockSeriesClient.AssertExpectations(t)
	mockMovieClient.AssertExpectations(t)
}

func TestGetSummaryUseCase_Execute_NoTracking(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-empty")

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{}), nil)

	output, err := useCase.Execute(ctx, userId)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 0, output.TotalTracked)
	assert.Empty(t, output.Genres)
	assert.Empty(t, output.RecentMedia)

	mockRepo.AssertExpectations(t)
	mockSeriesClient.AssertNotCalled(t, "GetMediaByIDs")
	mockMovieClient.AssertNotCalled(t, "GetMediaByIDs")
}

func TestGetSummaryUseCase_Execute_NilCatalogClients(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewGetSummaryUseCase(mockRepo, nil, nil, nil, nil)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{}), nil)

	output, err := useCase.Execute(ctx, userId)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 0, output.TotalTracked)
	assert.Empty(t, output.Genres)
	assert.Empty(t, output.RecentMedia)

	mockRepo.AssertExpectations(t)
}

func TestGetSummaryUseCase_Execute_SeriesCatalogError(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	series := makeTrackedMediaPtr("track-1", "user-123", "series-1", domain.TrackingStatusCompleted)
	series.MediaType = valueobject.MediaTypeSeries
	trackings := []*entity.TrackedMedia{series}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage(trackings), nil)
	mockSeriesClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("series-1")}, valueobject.MediaTypeSeries, "pt-BR").Return(nil, assert.AnError)

	// Even with error, should return summary with just the total count
	output, err := useCase.Execute(ctx, userId)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 1, output.TotalTracked)
	assert.Empty(t, output.Genres)
	assert.Len(t, output.RecentMedia, 1)
	assert.Equal(t, "series-1", output.RecentMedia[0].MediaId)
	assert.Empty(t, output.RecentMedia[0].Title) // No enrichment due to error

	mockRepo.AssertExpectations(t)
	mockSeriesClient.AssertExpectations(t)
}

func TestGetSummaryUseCase_Execute_MovieCatalogError(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	movie := makeTrackedMediaPtr("track-1", "user-123", "movie-1", domain.TrackingStatusCompleted)
	movie.MediaType = valueobject.MediaTypeMovie
	trackings := []*entity.TrackedMedia{movie}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage(trackings), nil)
	mockMovieClient.On("GetMediaByIDs", ctx,
		[]valueobject.MediaId{valueobject.NewMediaId("movie-1")},
		valueobject.MediaTypeMovie, "pt-BR").Return(nil, assert.AnError)

	output, err := useCase.Execute(ctx, userId)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 1, output.TotalTracked)
	assert.Empty(t, output.Genres)
	assert.Len(t, output.RecentMedia, 1)
	assert.Equal(t, "movie-1", output.RecentMedia[0].MediaId)
	assert.Empty(t, output.RecentMedia[0].Title) // No enrichment due to error

	mockRepo.AssertExpectations(t)
	mockMovieClient.AssertExpectations(t)
}

func TestGetSummaryUseCase_Execute_RepositoryError(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{}), assert.AnError)

	output, err := useCase.Execute(ctx, userId)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), assert.AnError.Error())

	mockRepo.AssertExpectations(t)
	mockSeriesClient.AssertNotCalled(t, "GetMediaByIDs")
	mockMovieClient.AssertNotCalled(t, "GetMediaByIDs")
}

func TestGetSummaryUseCase_Execute_LimitRecentMedia(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	// Create 15 trackings with various ratings
	trackings := make([]*entity.TrackedMedia, 15)
	ids := make([]valueobject.MediaId, 15)
	for i := 0; i < 15; i++ {
		rating := (15-i)%10 + 1 // ratings: 6,7,8,9,10,1,2,3,4,5,6,7,8,9,10
		t := makeTrackedMediaPtr(
			fmt.Sprintf("track-%d", i+1),
			"user-123",
			fmt.Sprintf("media-%d", i+1),
			domain.TrackingStatusCompleted,
		)
		t.Rating = &rating
		t.MediaType = valueobject.MediaTypeSeries
		trackings[i] = t
		ids[i] = t.MediaId
	}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage(trackings), nil)
	mockSeriesClient.On("GetMediaByIDs", ctx, ids, valueobject.MediaTypeSeries, "pt-BR").Return(nil, nil)

	output, err := useCase.Execute(ctx, userId)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 15, output.TotalTracked)
	assert.Len(t, output.RecentMedia, 10) // Limited to 10

	mockRepo.AssertExpectations(t)
	mockSeriesClient.AssertExpectations(t)
}

func TestGetSummaryUseCase_Execute_MultipleNilRatings(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockSeriesClient := new(MockSummaryCatalogClient)
	mockMovieClient := new(MockSummaryCatalogClient)
	useCase := NewGetSummaryUseCase(mockRepo, mockSeriesClient, mockMovieClient, nil, nil)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	// Create 3 trackings: one rated (placed last to exercise all sort branches),
	// two with nil ratings
	series1 := makeTrackedMediaPtr("track-1", "user-123", "series-1", domain.TrackingStatusCompleted)
	series1.Rating = intPtr(8)
	series1.MediaType = valueobject.MediaTypeSeries

	series2 := makeTrackedMediaPtr("track-2", "user-123", "series-2", domain.TrackingStatusWatching)
	series2.Rating = nil // nil rating
	series2.MediaType = valueobject.MediaTypeSeries

	series3 := makeTrackedMediaPtr("track-3", "user-123", "series-3", domain.TrackingStatusWatching)
	series3.Rating = nil // nil rating
	series3.MediaType = valueobject.MediaTypeSeries

	// Order: two nils first, rated last — exercises the "j nil, i not nil" sort branch
	trackings := []*entity.TrackedMedia{series2, series3, series1}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage(trackings), nil)
	// Return nil data so genres are empty (we only care about sort order)
	mockSeriesClient.On("GetMediaByIDs", ctx, mock.Anything, valueobject.MediaTypeSeries, "pt-BR").Return(nil, nil)

	output, err := useCase.Execute(ctx, userId)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 3, output.TotalTracked)
	// series-1 (rating 8) should be first, then the two nils
	assert.Len(t, output.RecentMedia, 3)
	assert.Equal(t, "series-1", output.RecentMedia[0].MediaId)
	assert.Equal(t, 8, *output.RecentMedia[0].Rating)

	mockRepo.AssertExpectations(t)
	mockSeriesClient.AssertExpectations(t)
}

func intPtr(n int) *int {
	return &n
}

type fakeSummaryRepo struct {
	items           map[string]*ports.PersistedSummary
	markedDirty     []string
	recomputeAfters []time.Time
	requestedIDs    []string
	acquire         *bool
	saveErr         error
	clearErr        error
	clearedLocks    []string
}

func (f *fakeSummaryRepo) GetSummary(ctx context.Context, userId valueobject.UserId) (*ports.PersistedSummary, error) {
	return f.items[userId.String()], nil
}

func (f *fakeSummaryRepo) GetSummaries(ctx context.Context, userIds []valueobject.UserId) (map[string]*ports.PersistedSummary, error) {
	out := map[string]*ports.PersistedSummary{}
	for _, id := range userIds {
		f.requestedIDs = append(f.requestedIDs, id.String())
		if f.items[id.String()] != nil {
			out[id.String()] = f.items[id.String()]
		}
	}
	return out, nil
}

func (f *fakeSummaryRepo) SaveComputedSummary(ctx context.Context, summary *ports.PersistedSummary, observedDirtySince *time.Time) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	if f.items == nil {
		f.items = map[string]*ports.PersistedSummary{}
	}
	f.items[summary.UserId.String()] = summary
	return nil
}

func (f *fakeSummaryRepo) MarkDirty(ctx context.Context, userId valueobject.UserId, now time.Time, recomputeAfter time.Time) error {
	f.markedDirty = append(f.markedDirty, userId.String())
	f.recomputeAfters = append(f.recomputeAfters, recomputeAfter)
	return nil
}

func (f *fakeSummaryRepo) ClearRecomputeLock(ctx context.Context, userId valueobject.UserId, observedDirtySince *time.Time) error {
	f.clearedLocks = append(f.clearedLocks, userId.String())
	if f.clearErr != nil {
		return f.clearErr
	}
	if item := f.items[userId.String()]; item != nil {
		item.RecomputeInFlightUntil = nil
	}
	return nil
}

func (f *fakeSummaryRepo) TryAcquireRecomputeLock(ctx context.Context, userId valueobject.UserId, now time.Time, lockUntil time.Time) (bool, *ports.PersistedSummary, error) {
	item := f.items[userId.String()]
	if item == nil || item.DirtySince == nil {
		return false, nil, nil
	}
	if f.acquire != nil && !*f.acquire {
		return false, item, nil
	}
	item.RecomputeInFlightUntil = &lockUntil
	return true, item, nil
}

type fakeSummaryQueue struct {
	enqueued []string
	delays   []int32
	err      error
}

func (f *fakeSummaryQueue) EnqueueSummaryRefresh(ctx context.Context, userId valueobject.UserId, delaySeconds int32) error {
	if f.err != nil {
		return f.err
	}
	f.enqueued = append(f.enqueued, userId.String())
	f.delays = append(f.delays, delaySeconds)
	return nil
}

var errFakeSummaryQueue = errors.New("queue unavailable")

func TestGetSummaryUseCase_Execute_ReturnsPersistedSummary(t *testing.T) {
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{
		"user-1": {
			UserId:       valueobject.NewUserId("user-1"),
			Genres:       map[string]int{"Action": 2},
			RecentMedia:  []ports.MediaSummary{{MediaId: "m1", MediaType: "series", Title: "One"}},
			TotalTracked: 3,
			ComputedAt:   time.Now(),
		},
	}}
	trackingRepo := new(MockTrackingRepository)
	uc := NewGetSummaryUseCase(trackingRepo, nil, nil, nil, repo)

	out, err := uc.Execute(context.Background(), valueobject.NewUserId("user-1"))

	require.NoError(t, err)
	assert.Equal(t, 3, out.TotalTracked)
	assert.Equal(t, 2, out.Genres["Action"])
	require.Len(t, out.RecentMedia, 1)
	assert.Equal(t, "One", out.RecentMedia[0].Title)
	trackingRepo.AssertNotCalled(t, "ListByUser")
}

func TestGetSummaryUseCase_Execute_DirtyPersistedSummaryComputesFreshAndClearsDirty(t *testing.T) {
	ctx := context.Background()
	userID := valueobject.NewUserId("user-dirty")
	dirtySince := time.Unix(1000, 0)
	computedAt := time.Unix(2000, 0)
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{
		userID.String(): {
			UserId:       userID,
			Genres:       map[string]int{},
			RecentMedia:  []ports.MediaSummary{},
			TotalTracked: 0,
			ComputedAt:   time.Unix(900, 0),
			DirtySince:   &dirtySince,
		},
	}}
	trackingRepo := new(MockTrackingRepository)
	seriesClient := new(MockSummaryCatalogClient)
	uc := NewGetSummaryUseCase(trackingRepo, seriesClient, nil, nil, repo, func() time.Time { return computedAt })

	series := makeTrackedMediaPtr("track-1", userID.String(), "series-1", domain.TrackingStatusCompleted)
	series.MediaType = valueobject.MediaTypeSeries
	trackingRepo.On("ListByUser", ctx, userID, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").
		Return(trackingPage([]*entity.TrackedMedia{series}), nil).Once()
	seriesClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("series-1")}, valueobject.MediaTypeSeries, "pt-BR").
		Return(map[string]ports.CatalogDTO{"series-1": {Title: "Series One", PosterPath: "/series.jpg", Genres: []string{"Other"}}}, nil).Once()

	out, err := uc.Execute(ctx, userID)

	require.NoError(t, err)
	assert.Equal(t, 1, out.TotalTracked)
	assert.Equal(t, map[string]int{"Other": 1}, out.Genres)
	saved := repo.items[userID.String()]
	require.NotNil(t, saved)
	assert.Nil(t, saved.DirtySince)
	assert.Equal(t, computedAt, saved.ComputedAt)
	assert.Equal(t, map[string]int{"Other": 1}, saved.Genres)
	trackingRepo.AssertExpectations(t)
	seriesClient.AssertExpectations(t)
}

func TestGetSummaryUseCase_Execute_CacheMissComputesFreshAndSaves(t *testing.T) {
	ctx := context.Background()
	userID := valueobject.NewUserId("user-cache-miss")
	computedAt := time.Unix(1234, 0)
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{}}
	trackingRepo := new(MockTrackingRepository)
	seriesClient := new(MockSummaryCatalogClient)
	movieClient := new(MockSummaryCatalogClient)
	uc := NewGetSummaryUseCase(trackingRepo, seriesClient, movieClient, nil, repo, func() time.Time { return computedAt })

	series := makeTrackedMediaPtr("track-1", userID.String(), "series-1", domain.TrackingStatusCompleted)
	series.Rating = intPtr(9)
	series.MediaType = valueobject.MediaTypeSeries
	movie := makeTrackedMediaPtr("track-2", userID.String(), "movie-1", domain.TrackingStatusWatching)
	movie.Rating = intPtr(7)
	movie.MediaType = valueobject.MediaTypeMovie

	trackingRepo.On("ListByUser", ctx, userID, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").
		Return(trackingPage([]*entity.TrackedMedia{series, movie}), nil).Once()
	seriesClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("series-1")}, valueobject.MediaTypeSeries, "pt-BR").
		Return(map[string]ports.CatalogDTO{"series-1": {Title: "Series One", PosterPath: "/series.jpg", Genres: []string{"Drama"}}}, nil).Once()
	movieClient.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("movie-1")}, valueobject.MediaTypeMovie, "pt-BR").
		Return(map[string]ports.CatalogDTO{"movie-1": {Title: "Movie One", PosterPath: "/movie.jpg", Genres: []string{"Drama", "Action"}}}, nil).Once()

	out, err := uc.Execute(ctx, userID)

	require.NoError(t, err)
	assert.Equal(t, 2, out.TotalTracked)
	assert.Equal(t, map[string]int{"Drama": 2, "Action": 1}, out.Genres)
	require.Len(t, out.RecentMedia, 2)
	assert.Equal(t, "series-1", out.RecentMedia[0].MediaId)
	assert.Equal(t, "Series One", out.RecentMedia[0].Title)
	assert.Equal(t, "movie-1", out.RecentMedia[1].MediaId)

	saved := repo.items[userID.String()]
	require.NotNil(t, saved)
	assert.Equal(t, userID, saved.UserId)
	assert.Equal(t, 2, saved.TotalTracked)
	assert.Equal(t, map[string]int{"Drama": 2, "Action": 1}, saved.Genres)
	assert.Equal(t, computedAt, saved.ComputedAt)
	assert.Equal(t, computedAt, saved.UpdatedAt)
	require.Len(t, saved.RecentMedia, 2)
	assert.Equal(t, ports.MediaSummary{MediaId: "series-1", MediaType: string(valueobject.MediaTypeSeries), Title: "Series One", Poster: "/series.jpg", Genres: []string{"Drama"}, Rating: intPtr(9)}, saved.RecentMedia[0])
	assert.Equal(t, ports.MediaSummary{MediaId: "movie-1", MediaType: string(valueobject.MediaTypeMovie), Title: "Movie One", Poster: "/movie.jpg", Genres: []string{"Drama", "Action"}, Rating: intPtr(7)}, saved.RecentMedia[1])
	assert.NotSame(t, out.RecentMedia[0].Rating, saved.RecentMedia[0].Rating)
	assert.NotSame(t, out.RecentMedia[1].Rating, saved.RecentMedia[1].Rating)
	trackingRepo.AssertExpectations(t)
	seriesClient.AssertExpectations(t)
	movieClient.AssertExpectations(t)
}

func TestGetSummaryUseCase_ExecuteBatch_UsesPersistedAndEnqueuesMissing(t *testing.T) {
	rating := 8
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{
		"user-1": {
			UserId:       valueobject.NewUserId("user-1"),
			Genres:       map[string]int{"Drama": 1},
			RecentMedia:  []ports.MediaSummary{{MediaId: "series-1", MediaType: "series", Title: "Series One", Rating: &rating}},
			TotalTracked: 1,
			ComputedAt:   time.Now(),
		},
	}}
	queue := &fakeSummaryQueue{}
	trackingRepo := new(MockTrackingRepository)
	uc := NewGetSummaryUseCase(trackingRepo, nil, nil, nil, repo, queue, func() time.Time { return time.Unix(100, 0) })

	out, err := uc.ExecuteBatch(context.Background(), []valueobject.UserId{valueobject.NewUserId(""), valueobject.NewUserId("user-1"), valueobject.NewUserId("user-2")})

	require.NoError(t, err)
	assert.Contains(t, out, "user-1")
	assert.NotContains(t, out, "user-2")
	assert.Equal(t, []string{"user-1", "user-2"}, repo.requestedIDs)
	assert.Equal(t, []string{"user-2"}, repo.markedDirty)
	assert.Equal(t, []string{"user-2"}, queue.enqueued)
	assert.Equal(t, []int32{30}, queue.delays)
	require.NotNil(t, out["user-1"].RecentMedia[0].Rating)
	assert.Equal(t, 8, *out["user-1"].RecentMedia[0].Rating)
	assert.NotSame(t, &rating, out["user-1"].RecentMedia[0].Rating)
	trackingRepo.AssertNotCalled(t, "ListByUser")
}

func TestSummaryFromPersisted_NilAndDeepCopy(t *testing.T) {
	assert.Nil(t, summaryFromPersisted(nil))
	rating := 5
	persisted := &ports.PersistedSummary{Genres: map[string]int{"Drama": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "m1", Genres: []string{"Drama"}, Rating: &rating}}, TotalTracked: 1}
	got := summaryFromPersisted(persisted)
	require.NotNil(t, got)
	got.Genres["Drama"] = 9
	got.RecentMedia[0].Genres[0] = "Changed"
	*got.RecentMedia[0].Rating = 10
	assert.Equal(t, 1, persisted.Genres["Drama"])
	assert.Equal(t, "Drama", persisted.RecentMedia[0].Genres[0])
	assert.Equal(t, 5, *persisted.RecentMedia[0].Rating)
}

func TestGetSummaryUseCase_Execute_ReturnsSummaryRepositoryError(t *testing.T) {
	repo := &fakeSummaryRepoWithErrors{getErr: assert.AnError}
	uc := NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, repo)
	got, err := uc.Execute(context.Background(), valueobject.NewUserId("u1"))
	require.ErrorIs(t, err, assert.AnError)
	assert.Nil(t, got)
}

func TestGetSummaryUseCase_ExecuteBatch_ReturnsSummaryRepositoryError(t *testing.T) {
	repo := &fakeSummaryRepoWithErrors{batchErr: assert.AnError}
	uc := NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, repo)
	got, err := uc.ExecuteBatch(context.Background(), []valueobject.UserId{valueobject.NewUserId("u1")})
	require.ErrorIs(t, err, assert.AnError)
	assert.Nil(t, got)
}

func TestGetSummaryUseCase_EnqueueMissing_UsesCustomDebounce(t *testing.T) {
	repo := &fakeSummaryRepo{}
	queue := &fakeSummaryQueue{}
	now := time.Unix(100, 0)
	uc := NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, repo, queue, 45)

	uc.enqueueMissing(context.Background(), valueobject.NewUserId("u1"), now)

	assert.Equal(t, []string{"u1"}, repo.markedDirty)
	assert.Equal(t, []time.Time{now.Add(45 * time.Second)}, repo.recomputeAfters)
	assert.Equal(t, []string{"u1"}, queue.enqueued)
	assert.Equal(t, []int32{45}, queue.delays)
}

func TestGetSummaryUseCase_EnqueueMissing_NoopsWithoutDependenciesOrWhenMarkDirtyFails(t *testing.T) {
	uc := NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, nil)
	uc.enqueueMissing(context.Background(), valueobject.NewUserId("u1"), time.Unix(1, 0))

	repo := &fakeSummaryRepoWithErrors{markErr: assert.AnError}
	queue := &fakeSummaryQueue{}
	uc = NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, repo, queue)
	uc.enqueueMissing(context.Background(), valueobject.NewUserId("u1"), time.Unix(1, 0))
	assert.Empty(t, queue.enqueued)
}

type fakeSummaryRepoWithErrors struct {
	fakeSummaryRepo
	getErr   error
	batchErr error
	markErr  error
}

func (f *fakeSummaryRepoWithErrors) GetSummary(ctx context.Context, userId valueobject.UserId) (*ports.PersistedSummary, error) {
	return nil, f.getErr
}

func (f *fakeSummaryRepoWithErrors) GetSummaries(ctx context.Context, userIds []valueobject.UserId) (map[string]*ports.PersistedSummary, error) {
	return nil, f.batchErr
}

func (f *fakeSummaryRepoWithErrors) MarkDirty(ctx context.Context, userId valueobject.UserId, now time.Time, recomputeAfter time.Time) error {
	return f.markErr
}

func TestGetSummaryUseCase_ComputeFresh_IncludesGameCatalog(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTrackingRepository)
	seriesCatalog := new(MockSeriesCatalogClient)
	movieCatalog := new(MockSeriesCatalogClient)
	gameCatalog := new(MockSeriesCatalogClient)
	userId := valueobject.NewUserId("user-123")
	rating := 9
	game := entity.NewTrackedMedia(valueobject.NewTrackingId("track-game"), userId, valueobject.NewMediaId("1020"), valueobject.MediaTypeGame, domain.TrackingStatusPlaying)
	game.Rating = &rating
	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{game}), nil)
	gameCatalog.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("1020")}, valueobject.MediaTypeGame, "pt-BR").Return(map[string]ports.CatalogDTO{"1020": {TmdbID: 1020, Title: "Game", PosterPath: "cover", Genres: []string{"RPG"}}}, nil)

	uc := NewGetSummaryUseCase(mockRepo, seriesCatalog, movieCatalog, gameCatalog)
	out, err := uc.ComputeFresh(ctx, userId)

	assert.NoError(t, err)
	assert.Equal(t, 1, out.Genres["RPG"])
	assert.Equal(t, "Game", out.RecentMedia[0].Title)
	assert.Equal(t, "GAME", out.RecentMedia[0].MediaType)
	mockRepo.AssertExpectations(t)
	gameCatalog.AssertExpectations(t)
}

func TestGetSummaryUseCase_ComputeFresh_GameCatalogCanceled(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTrackingRepository)
	gameCatalog := new(MockSeriesCatalogClient)
	userId := valueobject.NewUserId("user-123")
	game := entity.NewTrackedMedia(valueobject.NewTrackingId("track-game"), userId, valueobject.NewMediaId("1020"), valueobject.MediaTypeGame, domain.TrackingStatusPlaying)
	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{game}), nil)
	gameCatalog.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("1020")}, valueobject.MediaTypeGame, "pt-BR").Return(nil, context.Canceled)

	uc := NewGetSummaryUseCase(mockRepo, nil, nil, gameCatalog)
	_, err := uc.ComputeFresh(ctx, userId)

	assert.ErrorIs(t, err, context.Canceled)
	mockRepo.AssertExpectations(t)
	gameCatalog.AssertExpectations(t)
}

func TestGetSummaryUseCase_ComputeFresh_IncludesBookCatalog(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTrackingRepository)
	seriesCatalog := new(MockSeriesCatalogClient)
	movieCatalog := new(MockSeriesCatalogClient)
	gameCatalog := new(MockSeriesCatalogClient)
	bookCatalog := new(MockSeriesCatalogClient)
	userId := valueobject.NewUserId("user-123")
	rating := 9
	book := entity.NewTrackedMedia(valueobject.NewTrackingId("track-book"), userId, valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook, domain.TrackingStatusReading)
	book.Rating = &rating
	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{book}), nil)
	bookCatalog.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("book-1")}, valueobject.MediaTypeBook, "pt-BR").Return(map[string]ports.CatalogDTO{"book-1": {MediaId: "book-1", Title: "Book", PosterPath: "cover", Genres: []string{"Fiction"}}}, nil)

	uc := NewGetSummaryUseCase(mockRepo, seriesCatalog, movieCatalog, gameCatalog, bookCatalog)
	out, err := uc.ComputeFresh(ctx, userId)

	assert.NoError(t, err)
	assert.Equal(t, 1, out.Genres["Fiction"])
	assert.Equal(t, "Book", out.RecentMedia[0].Title)
	assert.Equal(t, "BOOK", out.RecentMedia[0].MediaType)
	mockRepo.AssertExpectations(t)
	bookCatalog.AssertExpectations(t)
}

func TestGetSummaryUseCase_ComputeFresh_BookCatalogCanceled(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTrackingRepository)
	bookCatalog := new(MockSeriesCatalogClient)
	userId := valueobject.NewUserId("user-123")
	book := entity.NewTrackedMedia(valueobject.NewTrackingId("track-book"), userId, valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook, domain.TrackingStatusReading)
	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{book}), nil)
	bookCatalog.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("book-1")}, valueobject.MediaTypeBook, "pt-BR").Return(nil, context.Canceled)

	uc := NewGetSummaryUseCase(mockRepo, nil, nil, nil, bookCatalog)
	_, err := uc.ComputeFresh(ctx, userId)

	assert.ErrorIs(t, err, context.Canceled)
	mockRepo.AssertExpectations(t)
	bookCatalog.AssertExpectations(t)
}

func TestGetSummaryUseCase_ComputeFresh_BookCatalogNotCalledWithoutBooks(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTrackingRepository)
	bookCatalog := new(MockSeriesCatalogClient)
	userId := valueobject.NewUserId("user-123")
	series := entity.NewTrackedMedia(valueobject.NewTrackingId("track-series"), userId, valueobject.NewMediaId("series-1"), valueobject.MediaTypeSeries, domain.TrackingStatusWatching)
	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{series}), nil)

	uc := NewGetSummaryUseCase(mockRepo, nil, nil, nil, bookCatalog)
	out, err := uc.ComputeFresh(ctx, userId)

	assert.NoError(t, err)
	assert.Equal(t, 1, out.TotalTracked)
	mockRepo.AssertExpectations(t)
	bookCatalog.AssertNotCalled(t, "GetMediaByIDs", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestGetSummaryUseCase_ComputeFresh_NilBookCatalogClient(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTrackingRepository)
	userId := valueobject.NewUserId("user-123")
	book := entity.NewTrackedMedia(valueobject.NewTrackingId("track-book"), userId, valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook, domain.TrackingStatusReading)
	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{book}), nil)

	uc := NewGetSummaryUseCase(mockRepo, nil, nil, nil, nil)
	out, err := uc.ComputeFresh(ctx, userId)

	assert.NoError(t, err)
	assert.Empty(t, out.RecentMedia[0].Title)
	assert.Empty(t, out.Genres)
	mockRepo.AssertExpectations(t)
}

func TestGetSummaryUseCase_ComputeFresh_BookCatalogErrorSkipped(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTrackingRepository)
	bookCatalog := new(MockSeriesCatalogClient)
	userId := valueobject.NewUserId("user-123")
	book := entity.NewTrackedMedia(valueobject.NewTrackingId("track-book"), userId, valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook, domain.TrackingStatusReading)
	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{book}), nil)
	bookCatalog.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("book-1")}, valueobject.MediaTypeBook, "pt-BR").Return(nil, errors.New("catalog down"))

	uc := NewGetSummaryUseCase(mockRepo, nil, nil, nil, bookCatalog)
	out, err := uc.ComputeFresh(ctx, userId)

	assert.NoError(t, err)
	assert.Equal(t, 1, out.TotalTracked)
	assert.Empty(t, out.Genres)
	mockRepo.AssertExpectations(t)
	bookCatalog.AssertExpectations(t)
}

func TestGetSummaryUseCase_ComputeFresh_BookCatalogDeadlineExceeded(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTrackingRepository)
	bookCatalog := new(MockSeriesCatalogClient)
	userId := valueobject.NewUserId("user-123")
	book := entity.NewTrackedMedia(valueobject.NewTrackingId("track-book"), userId, valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook, domain.TrackingStatusReading)
	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{book}), nil)
	bookCatalog.On("GetMediaByIDs", ctx, []valueobject.MediaId{valueobject.NewMediaId("book-1")}, valueobject.MediaTypeBook, "pt-BR").Return(nil, context.DeadlineExceeded)

	uc := NewGetSummaryUseCase(mockRepo, nil, nil, nil, bookCatalog)
	_, err := uc.ComputeFresh(ctx, userId)

	assert.ErrorIs(t, err, context.DeadlineExceeded)
	mockRepo.AssertExpectations(t)
	bookCatalog.AssertExpectations(t)
}
