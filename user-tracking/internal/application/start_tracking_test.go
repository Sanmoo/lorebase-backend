package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

// MockTrackingRepository is a mock implementation of TrackingRepository
type MockTrackingRepository struct {
	mock.Mock
}

func (m *MockTrackingRepository) GetById(ctx context.Context, id valueobject.TrackingId) (*entity.TrackedSeries, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.TrackedSeries), args.Error(1)
}

func (m *MockTrackingRepository) GetByUserAndSeries(ctx context.Context, userId valueobject.UserId, seriesId valueobject.SeriesId) (*entity.TrackedSeries, error) {
	args := m.Called(ctx, userId, seriesId)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.TrackedSeries), args.Error(1)
}

func (m *MockTrackingRepository) ListByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, limit int) ([]*entity.TrackedSeries, error) {
	args := m.Called(ctx, userId, status, limit)
	return args.Get(0).([]*entity.TrackedSeries), args.Error(1)
}

func (m *MockTrackingRepository) ListByStatus(ctx context.Context, status domain.TrackingStatus, limit int) ([]*entity.TrackedSeries, error) {
	args := m.Called(ctx, status, limit)
	return args.Get(0).([]*entity.TrackedSeries), args.Error(1)
}

func (m *MockTrackingRepository) Save(ctx context.Context, tracking *entity.TrackedSeries) error {
	args := m.Called(ctx, tracking)
	return args.Error(0)
}

func (m *MockTrackingRepository) Delete(ctx context.Context, id valueobject.TrackingId) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTrackingRepository) CountByUserAndStatus(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus) (int, error) {
	args := m.Called(ctx, userId, status)
	return args.Int(0), args.Error(1)
}

// MockSeriesCatalogClient is a mock implementation of SeriesCatalogClient
type MockSeriesCatalogClient struct {
	mock.Mock
}

func (m *MockSeriesCatalogClient) SeriesExists(ctx context.Context, seriesId valueobject.SeriesId) (bool, error) {
	args := m.Called(ctx, seriesId)
	return args.Bool(0), args.Error(1)
}

func (m *MockSeriesCatalogClient) GetSeriesByIDs(ctx context.Context, ids []valueobject.SeriesId, locale string) ([]ports.SeriesDTO, error) {
	args := m.Called(ctx, ids, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]ports.SeriesDTO), args.Error(1)
}

func TestStartTrackingUseCase_Execute_Success(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	seriesId := valueobject.NewSeriesId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:   userId,
		SeriesId: seriesId,
		Status:   status,
	}

	mockClient.On("SeriesExists", ctx, seriesId).Return(true, nil)
	mockRepo.On("GetByUserAndSeries", ctx, userId, seriesId).Return(nil, sharederrors.NewNotFound("tracking"))
	mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(nil)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.NotNil(t, output.Tracking)
	assert.Equal(t, userId, output.Tracking.UserId)
	assert.Equal(t, seriesId, output.Tracking.SeriesId)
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
	seriesId := valueobject.NewSeriesId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:   userId,
		SeriesId: seriesId,
		Status:   status,
	}

	mockClient.On("SeriesExists", ctx, seriesId).Return(false, nil)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "series")
	assert.Contains(t, err.Error(), "not found")
	mockClient.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "GetByUserAndSeries")
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_SeriesExistsError(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	seriesId := valueobject.NewSeriesId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:   userId,
		SeriesId: seriesId,
		Status:   status,
	}

	mockClient.On("SeriesExists", ctx, seriesId).Return(false, assert.AnError)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), assert.AnError.Error())
	mockClient.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "GetByUserAndSeries")
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_AlreadyTracking(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	seriesId := valueobject.NewSeriesId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:   userId,
		SeriesId: seriesId,
		Status:   status,
	}

	existingTracking := &entity.TrackedSeries{
		UserId:   userId,
		SeriesId: seriesId,
		Status:   domain.TrackingStatusWatching,
	}

	mockClient.On("SeriesExists", ctx, seriesId).Return(true, nil)
	mockRepo.On("GetByUserAndSeries", ctx, userId, seriesId).Return(existingTracking, nil)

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
	seriesId := valueobject.NewSeriesId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:   userId,
		SeriesId: seriesId,
		Status:   status,
	}

	// Simulate not found error (which means user is not tracking this series yet)
	mockClient.On("SeriesExists", ctx, seriesId).Return(true, nil)
	mockRepo.On("GetByUserAndSeries", ctx, userId, seriesId).Return(nil, sharederrors.NewNotFound("tracking"))
	mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(nil)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, output)
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestStartTrackingUseCase_Execute_GetByUserAndSeriesError(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	seriesId := valueobject.NewSeriesId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:   userId,
		SeriesId: seriesId,
		Status:   status,
	}

	mockClient.On("SeriesExists", ctx, seriesId).Return(true, nil)
	mockRepo.On("GetByUserAndSeries", ctx, userId, seriesId).Return(nil, assert.AnError)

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

func TestStartTrackingUseCase_Execute_InvalidStatus(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	seriesId := valueobject.NewSeriesId("series-456")

	input := StartTrackingInput{
		UserId:   userId,
		SeriesId: seriesId,
		Status:   domain.TrackingStatus("INVALID_STATUS"),
	}

	mockClient.On("SeriesExists", ctx, seriesId).Return(true, nil)
	mockRepo.On("GetByUserAndSeries", ctx, userId, seriesId).Return(nil, sharederrors.NewNotFound("tracking"))

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "invalid tracking status")
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestStartTrackingUseCase_Execute_SaveError(t *testing.T) {
	// Arrange
	mockRepo := new(MockTrackingRepository)
	mockClient := new(MockSeriesCatalogClient)
	useCase := NewStartTrackingUseCase(mockRepo, mockClient)

	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	seriesId := valueobject.NewSeriesId("series-456")
	status := domain.TrackingStatusWantToWatch

	input := StartTrackingInput{
		UserId:   userId,
		SeriesId: seriesId,
		Status:   status,
	}

	mockClient.On("SeriesExists", ctx, seriesId).Return(true, nil)
	mockRepo.On("GetByUserAndSeries", ctx, userId, seriesId).Return(nil, sharederrors.NewNotFound("tracking"))
	mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(assert.AnError)

	// Act
	output, err := useCase.Execute(ctx, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), assert.AnError.Error())
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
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
			seriesId := valueobject.NewSeriesId("series-456")

			input := StartTrackingInput{
				UserId:   userId,
				SeriesId: seriesId,
				Status:   status,
			}

			mockClient.On("SeriesExists", ctx, seriesId).Return(true, nil)
			mockRepo.On("GetByUserAndSeries", ctx, userId, seriesId).Return(nil, sharederrors.NewNotFound("tracking"))
			mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(nil)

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
