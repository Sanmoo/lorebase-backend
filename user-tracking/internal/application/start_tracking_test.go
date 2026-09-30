package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/event"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

// trackingPage wraps repository items in the page shape the repository returns.
func trackingPage(items []*entity.TrackedMedia) *ports.TrackingRepositoryPage {
	return &ports.TrackingRepositoryPage{Items: items}
}

// trackingPageWithCursor wraps items and the token that resumes the query.
func trackingPageWithCursor(items []*entity.TrackedMedia, cursor string) *ports.TrackingRepositoryPage {
	return &ports.TrackingRepositoryPage{Items: items, NextCursor: cursor}
}

// MockTrackingRepository is a mock implementation of TrackingRepository
type MockTrackingRepository struct {
	mock.Mock
}

func (m *MockTrackingRepository) GetById(ctx context.Context, id valueobject.TrackingId) (*entity.TrackedMedia, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.TrackedMedia), args.Error(1)
}

func (m *MockTrackingRepository) GetByUserAndMedia(ctx context.Context, userId valueobject.UserId, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (*entity.TrackedMedia, error) {
	args := m.Called(ctx, userId, mediaId)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.TrackedMedia), args.Error(1)
}

func (m *MockTrackingRepository) ListByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int, cursor string) (*ports.TrackingRepositoryPage, error) {
	args := m.Called(ctx, userId, status, mediaType, limit, cursor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ports.TrackingRepositoryPage), args.Error(1)
}

func (m *MockTrackingRepository) ListPublicByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int, cursor string) (*ports.TrackingRepositoryPage, error) {
	args := m.Called(ctx, userId, status, mediaType, limit, cursor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ports.TrackingRepositoryPage), args.Error(1)
}

func (m *MockTrackingRepository) ListByUserRating(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType valueobject.MediaType, limit int, cursor string) (*ports.TrackingRepositoryPage, error) {
	args := m.Called(ctx, userId, status, mediaType, limit, cursor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ports.TrackingRepositoryPage), args.Error(1)
}

func (m *MockTrackingRepository) ListByStatus(ctx context.Context, status domain.TrackingStatus, limit int) ([]*entity.TrackedMedia, error) {
	args := m.Called(ctx, status, limit)
	return args.Get(0).([]*entity.TrackedMedia), args.Error(1)
}

func (m *MockTrackingRepository) Save(ctx context.Context, agg *aggregate.UserMediaTracking) error {
	args := m.Called(ctx, agg)
	return args.Error(0)
}

func (m *MockTrackingRepository) Delete(ctx context.Context, id valueobject.TrackingId) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTrackingRepository) DeleteByUserAndMedia(ctx context.Context, userId valueobject.UserId, mediaId valueobject.MediaId, mediaType valueobject.MediaType) error {
	args := m.Called(ctx, userId, mediaId, mediaType)
	return args.Error(0)
}

func (m *MockTrackingRepository) CountByUserAndStatus(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType) (int, error) {
	args := m.Called(ctx, userId, status, mediaType)
	return args.Int(0), args.Error(1)
}

// MockSeriesCatalogClient is a mock implementation of CatalogClient
type MockSeriesCatalogClient struct {
	mock.Mock
}

func (m *MockSeriesCatalogClient) MediaExists(ctx context.Context, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (bool, error) {
	args := m.Called(ctx, mediaId, mediaType)
	return args.Bool(0), args.Error(1)
}

func (m *MockSeriesCatalogClient) GetMediaByIDs(ctx context.Context, ids []valueobject.MediaId, mediaType valueobject.MediaType, locale string) (map[string]ports.CatalogDTO, error) {
	args := m.Called(ctx, ids, mediaType, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]ports.CatalogDTO), args.Error(1)
}

func TestStartTrackingUseCase_Execute_Success(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeSeries,
		Status:    status,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeSeries).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, sharederrors.NewNotFound("tracking"))
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.NotNil(t, output.Tracking)
	assert.Equal(t, userId, output.Tracking.UserId)
	assert.Equal(t, mediaId, output.Tracking.MediaId)
	assert.Equal(t, status, output.Tracking.Status)
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestStartTrackingUseCase_Execute_SeriesDoesNotExist(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeSeries,
		Status:    status,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeSeries).Return(false, nil)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "media")
	assert.Contains(t, err.Error(), "not found")
	mockClient.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "GetByUserAndMedia")
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_MediaExistsError(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeSeries,
		Status:    status,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeSeries).Return(false, assert.AnError)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), assert.AnError.Error())
	mockClient.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "GetByUserAndMedia")
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_AlreadyTracking(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeSeries,
		Status:    status,
	}

	existingTracking := &entity.TrackedMedia{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeSeries,
		Status:    domain.TrackingStatusWatching,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeSeries).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existingTracking, nil)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "already tracking")
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_NotFoundErrorAllowed(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeSeries,
		Status:    status,
	}

	// Simulate not found error (which means user is not tracking this media yet)
	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeSeries).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, sharederrors.NewNotFound("tracking"))
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, output)
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestStartTrackingUseCase_Execute_GetByUserAndMediaError(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeSeries,
		Status:    status,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeSeries).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, assert.AnError)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), assert.AnError.Error())
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_InvalidMediaType(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-456")

	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaType("INVALID"),
		Status:    domain.TrackingStatusWatching,
	}

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "invalid media type")
	mockClient.AssertNotCalled(t, "MediaExists")
	mockRepo.AssertNotCalled(t, "GetByUserAndMedia")
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_InvalidStatus(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-456")

	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeSeries,
		Status:    domain.TrackingStatus("INVALID_STATUS"),
	}

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "invalid tracking status")
	mockClient.AssertNotCalled(t, "MediaExists")
	mockRepo.AssertNotCalled(t, "GetByUserAndMedia")
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_SaveError(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeSeries,
		Status:    status,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeSeries).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, sharederrors.NewNotFound("tracking"))
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(assert.AnError)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), assert.AnError.Error())
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestStartTrackingUseCase_Execute_WithGameFields(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("game-456")
	status := domain.TrackingStatusWantToPlay

	platform := "PC"
	hours := 12.5
	input := StartTrackingInput{
		UserId:           userId,
		MediaId:          mediaId,
		MediaType:        valueobject.MediaTypeGame,
		Status:           status,
		SelectedPlatform: &platform,
		HoursPlayed:      &hours,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeGame).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, sharederrors.NewNotFound("tracking"))
	var savedAgg *aggregate.UserMediaTracking
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Run(func(args mock.Arguments) {
		savedAgg = args.Get(1).(*aggregate.UserMediaTracking)
	}).Return(nil)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Tracking)
	require.NotNil(t, output.Tracking.HoursPlayed)
	assert.Equal(t, 12.5, *output.Tracking.HoursPlayed)
	assert.Equal(t, "PC", output.Tracking.SelectedPlatform)
	require.NotNil(t, savedAgg)
	tracked := savedAgg.GetAllTracking()
	require.Len(t, tracked, 1)
	require.NotNil(t, tracked[0].HoursPlayed)
	assert.Equal(t, 12.5, *tracked[0].HoursPlayed)
	assert.Equal(t, "PC", tracked[0].SelectedPlatform)
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestStartTrackingUseCase_Execute_GameFieldsRejectedForSeries(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-456")

	platform := "PC"
	input := StartTrackingInput{
		UserId:           userId,
		MediaId:          mediaId,
		MediaType:        valueobject.MediaTypeSeries,
		Status:           domain.TrackingStatusWantToWatch,
		SelectedPlatform: &platform,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeSeries).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, sharederrors.NewNotFound("tracking"))

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "only valid for games")
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_NegativeHoursRejected(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("game-456")

	hours := -1.0
	input := StartTrackingInput{
		UserId:      userId,
		MediaId:     mediaId,
		MediaType:   valueobject.MediaTypeGame,
		Status:      domain.TrackingStatusWantToPlay,
		HoursPlayed: &hours,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeGame).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, sharederrors.NewNotFound("tracking"))

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "non-negative")
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_AllStatuses(t *testing.T) {
	statuses := []domain.TrackingStatus{
		domain.TrackingStatusWantToWatch,
		domain.TrackingStatusWatching,
		domain.TrackingStatusCompleted,
		domain.TrackingStatusDropped,
	}

	for _, status := range statuses {
		t.Run(string(status), func(t *testing.T) {
			// Arrange
			mockRepo := new(MockTrackingRepository)
			mockClient := new(MockSeriesCatalogClient)
			useCase := NewStartTrackingUseCase(mockRepo, mockClient)

			ctx := context.Background()
			userId := valueobject.NewUserId("user-123")
			mediaId := valueobject.NewMediaId("series-456")

			input := StartTrackingInput{
				UserId:    userId,
				MediaId:   mediaId,
				MediaType: valueobject.MediaTypeSeries,
				Status:    status,
			}

			mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeSeries).Return(true, nil)
			mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, sharederrors.NewNotFound("tracking"))
			mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

			// Act
			output, err := useCase.Execute(ctx, input)

			// Assert
			assert.NoError(t, err)
			assert.NotNil(t, output)
			assert.Equal(t, status, output.Tracking.Status)
			mockClient.AssertExpectations(t)
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestStartTrackingUseCase_Execute_WithRatingAndReview(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("game-456")
	status := domain.TrackingStatusWantToPlay

	rating := 9
	review := "Combate fluido e história envolvente."
	platform := "PC"
	hours := 12.5
	input := StartTrackingInput{
		UserId:           userId,
		MediaId:          mediaId,
		MediaType:        valueobject.MediaTypeGame,
		Status:           status,
		SelectedPlatform: &platform,
		HoursPlayed:      &hours,
		Rating:           &rating,
		Review:           &review,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeGame).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, sharederrors.NewNotFound("tracking"))
	var savedAgg *aggregate.UserMediaTracking
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Run(func(args mock.Arguments) {
		savedAgg = args.Get(1).(*aggregate.UserMediaTracking)
	}).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Tracking)
	require.NotNil(t, output.Tracking.Rating)
	assert.Equal(t, 9, *output.Tracking.Rating)
	assert.Equal(t, review, output.Tracking.Review)
	require.NotNil(t, output.Tracking.HoursPlayed)
	assert.Equal(t, 12.5, *output.Tracking.HoursPlayed)
	assert.Equal(t, "PC", output.Tracking.SelectedPlatform)

	require.NotNil(t, savedAgg)
	tracked := savedAgg.GetAllTracking()
	require.Len(t, tracked, 1)
	require.NotNil(t, tracked[0].Rating)
	assert.Equal(t, 9, *tracked[0].Rating)
	assert.Equal(t, review, tracked[0].Review)

	// Domain events: added + rated + reviewed. UpdateGameFields also emits a
	// REVIEWED event when game fields are set (unchanged from the update-progress
	// flow), so the combined case yields 4 events total.
	activityTypes := make([]event.ActivityType, 0)
	for _, ev := range savedAgg.DomainEvents() {
		if tac, ok := ev.(*event.TrackingActionCompleted); ok {
			activityTypes = append(activityTypes, tac.ActivityType)
		}
	}
	assert.Len(t, activityTypes, 4)
	assert.Contains(t, activityTypes, event.ActivityTypeRated)
	assert.Contains(t, activityTypes, event.ActivityTypeReviewed)
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestStartTrackingUseCase_Execute_InvalidRatingRejected(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("game-456")

	rating := 11
	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeGame,
		Status:    domain.TrackingStatusWantToPlay,
		Rating:    &rating,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeGame).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, sharederrors.NewNotFound("tracking"))

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "between 1 and 10")
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_ReviewOnly(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-456")

	review := "Ótima obra."
	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeSeries,
		Status:    domain.TrackingStatusWantToWatch,
		Review:    &review,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeSeries).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, sharederrors.NewNotFound("tracking"))
	var savedAgg *aggregate.UserMediaTracking
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Run(func(args mock.Arguments) {
		savedAgg = args.Get(1).(*aggregate.UserMediaTracking)
	}).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	require.NotNil(t, output)
	assert.Equal(t, review, output.Tracking.Review)
	assert.Nil(t, output.Tracking.Rating)
	require.NotNil(t, savedAgg)
	// Exactly 2 events: added + reviewed (no Rated without rating).
	activityTypes := make([]event.ActivityType, 0)
	for _, ev := range savedAgg.DomainEvents() {
		if tac, ok := ev.(*event.TrackingActionCompleted); ok {
			activityTypes = append(activityTypes, tac.ActivityType)
		}
	}
	assert.Len(t, activityTypes, 2)
	assert.Contains(t, activityTypes, event.ActivityTypeReviewed)
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestStartTrackingUseCase_Execute_BookSuccess(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("book-1")
	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeBook,
		Status:    domain.TrackingStatusWantToRead,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeBook).Return(true, nil)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, sharederrors.NewNotFound("tracking"))
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	require.NotNil(t, output)
	assert.Equal(t, valueobject.MediaTypeBook, output.Tracking.MediaType)
	assert.Equal(t, domain.TrackingStatusWantToRead, output.Tracking.Status)
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestStartTrackingUseCase_Execute_BookUnknownIdRejected(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("unknown-book")
	input := StartTrackingInput{
		UserId:    userId,
		MediaId:   mediaId,
		MediaType: valueobject.MediaTypeBook,
		Status:    domain.TrackingStatusWantToRead,
	}

	mockClient.On("MediaExists", ctx, mediaId, valueobject.MediaTypeBook).Return(false, nil)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "media")
	assert.Contains(t, err.Error(), "not found")
	mockClient.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "GetByUserAndMedia")
	mockRepo.AssertNotCalled(t, "Save")
}
