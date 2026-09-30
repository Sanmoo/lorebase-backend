package application

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

func makeTrackedMediaPtr(trackingId, userId, mediaId string, status domain.TrackingStatus) *entity.TrackedMedia {
	ts := entity.NewTrackedMedia(
		valueobject.NewTrackingId(trackingId),
		valueobject.NewUserId(userId),
		valueobject.NewMediaId(mediaId),
		valueobject.MediaTypeSeries,
		status,
	)
	return ts
}

func TestListTrackingUseCase_Execute_DefaultPagination(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewListTrackingUseCase(mockRepo)
	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	input := ListTrackingInput{
		UserId: userId,
	}

	mockItems := []*entity.TrackedMedia{
		makeTrackedMediaPtr("track-1", "user-123", "series-1", domain.TrackingStatusWantToWatch),
		makeTrackedMediaPtr("track-2", "user-123", "series-2", domain.TrackingStatusWatching),
	}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 20, "").Return(trackingPage(mockItems), nil)
	mockRepo.On("CountByUserAndStatus", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil)).Return(2, nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 1, output.Page)
	assert.Equal(t, 20, output.PageSize)
	assert.Len(t, output.Items, 2)
	assert.NotNil(t, output.TotalCount)
	assert.Equal(t, 2, *output.TotalCount)
	mockRepo.AssertExpectations(t)
}

func TestListTrackingUseCase_Execute_DeprecatedPageIsEchoedWithoutShiftingWindow(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewListTrackingUseCase(mockRepo)
	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	// page is deprecated: it is echoed for compatibility, but only the cursor moves
	// the window, so a page without a cursor still starts at the beginning.
	input := ListTrackingInput{
		UserId:   userId,
		Page:     2,
		PageSize: 10,
	}

	mockItems := []*entity.TrackedMedia{
		makeTrackedMediaPtr("track-1", "user-123", "series-1", domain.TrackingStatusWantToWatch),
	}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 10, "").Return(trackingPage(mockItems), nil)
	mockRepo.On("CountByUserAndStatus", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil)).Return(1, nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 2, output.Page)
	assert.Equal(t, 10, output.PageSize)
	assert.Len(t, output.Items, 1)
	assert.NotNil(t, output.TotalCount)
	assert.Equal(t, 1, *output.TotalCount)
	assert.Empty(t, output.NextCursor)
	mockRepo.AssertExpectations(t)
}

func TestListTrackingUseCase_Execute_WithStatusFilter(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewListTrackingUseCase(mockRepo)
	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	status := domain.TrackingStatusWatching
	input := ListTrackingInput{
		UserId: userId,
		Status: &status,
		Page:   1,
	}

	mockItems := []*entity.TrackedMedia{
		makeTrackedMediaPtr("track-1", "user-123", "series-1", domain.TrackingStatusWatching),
	}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatusWatching, (*valueobject.MediaType)(nil), 20, "").Return(trackingPage(mockItems), nil)
	mockRepo.On("CountByUserAndStatus", ctx, userId, domain.TrackingStatusWatching, (*valueobject.MediaType)(nil)).Return(1, nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 1, output.Page)
	assert.Len(t, output.Items, 1)
	assert.NotNil(t, output.TotalCount)
	assert.Equal(t, 1, *output.TotalCount)
	mockRepo.AssertExpectations(t)
}

func TestListTrackingUseCase_Execute_InvalidStatus(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewListTrackingUseCase(mockRepo)
	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	invalidStatus := domain.TrackingStatus("INVALID")
	input := ListTrackingInput{
		UserId: userId,
		Status: &invalidStatus,
	}

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "status")
	assert.Contains(t, err.Error(), "invalid")
	mockRepo.AssertNotCalled(t, "ListByUser")
}

func TestListTrackingUseCase_Execute_PageSizeLimit(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewListTrackingUseCase(mockRepo)
	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	input := ListTrackingInput{
		UserId:   userId,
		PageSize: 2000,
	}

	mockItems := make([]*entity.TrackedMedia, 1000)
	for i := 0; i < 1000; i++ {
		mockItems[i] = makeTrackedMediaPtr(
			fmt.Sprintf("track-%d", i+1),
			"user-123",
			fmt.Sprintf("series-%d", i+1),
			domain.TrackingStatusWantToWatch,
		)
	}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 1000, "").Return(trackingPage(mockItems), nil)
	mockRepo.On("CountByUserAndStatus", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil)).Return(1000, nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 1000, output.PageSize)
	assert.Equal(t, 1, output.Page)
	assert.Len(t, output.Items, 1000)
	assert.NotNil(t, output.TotalCount)
	assert.Equal(t, 1000, *output.TotalCount)
	mockRepo.AssertExpectations(t)
}

func TestListTrackingUseCase_Execute_RepositoryError(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewListTrackingUseCase(mockRepo)
	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	input := ListTrackingInput{
		UserId: userId,
	}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 20, "").Return(trackingPage([]*entity.TrackedMedia{}), assert.AnError)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), assert.AnError.Error())
	mockRepo.AssertExpectations(t)
}

func TestListTrackingUseCase_Execute_PropagatesNextCursorFromRepository(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewListTrackingUseCase(mockRepo)
	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	input := ListTrackingInput{
		UserId:   userId,
		PageSize: 5,
	}

	items := make([]*entity.TrackedMedia, 5)
	for i := 0; i < 5; i++ {
		items[i] = makeTrackedMediaPtr(
			fmt.Sprintf("track-%d", i+1),
			"user-123",
			fmt.Sprintf("series-%d", i+1),
			domain.TrackingStatusWantToWatch,
		)
	}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 5, "").Return(trackingPageWithCursor(items, "next-token"), nil)
	mockRepo.On("CountByUserAndStatus", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil)).Return(12, nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Len(t, output.Items, 5)
	assert.Equal(t, "next-token", output.NextCursor)
	assert.NotNil(t, output.TotalCount)
	assert.Equal(t, 12, *output.TotalCount)
	mockRepo.AssertExpectations(t)
}

func TestListTrackingUseCase_Execute_CursorPageSkipsCount(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewListTrackingUseCase(mockRepo)
	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	input := ListTrackingInput{
		UserId:   userId,
		Cursor:   "token-1",
		PageSize: 5,
	}

	items := []*entity.TrackedMedia{makeTrackedMediaPtr("track-6", "user-123", "series-6", domain.TrackingStatusWantToWatch)}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 5, "token-1").Return(trackingPageWithCursor(items, "token-2"), nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, items, output.Items)
	assert.Equal(t, "token-2", output.NextCursor)
	// The count is a full partition scan, so a cursor page does not pay for it.
	assert.Nil(t, output.TotalCount)
	mockRepo.AssertNotCalled(t, "CountByUserAndStatus")
	mockRepo.AssertExpectations(t)
}

func TestListTrackingUseCase_Execute_RatingPassesCursor(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewListTrackingUseCase(mockRepo)
	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")
	status := domain.TrackingStatusCompleted
	mediaType := valueobject.MediaTypeSeries

	mockRepo.On("ListByUserRating", ctx, userId, status, mediaType, 3, "token-1").Return(trackingPage(nil), nil)

	output, err := useCase.Execute(ctx, ListTrackingInput{
		UserId:    userId,
		Status:    &status,
		MediaType: &mediaType,
		SortBy:    "rating",
		Cursor:    "token-1",
		PageSize:  3,
	})

	assert.NoError(t, err)
	assert.Empty(t, output.Items)
	assert.Empty(t, output.NextCursor)
	assert.Nil(t, output.TotalCount)
	mockRepo.AssertNotCalled(t, "CountByUserAndStatus")
	mockRepo.AssertExpectations(t)
}

func TestListTrackingUseCase_Execute_CountError(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewListTrackingUseCase(mockRepo)
	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	input := ListTrackingInput{
		UserId: userId,
	}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 20, "").Return(trackingPage([]*entity.TrackedMedia{}), nil)
	mockRepo.On("CountByUserAndStatus", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil)).Return(0, assert.AnError)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	mockRepo.AssertExpectations(t)
}

func TestListTrackingUseCase_Execute_EmptyList(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	useCase := NewListTrackingUseCase(mockRepo)
	ctx := context.Background()
	userId := valueobject.NewUserId("user-123")

	input := ListTrackingInput{
		UserId: userId,
	}

	mockRepo.On("ListByUser", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 20, "").Return(trackingPage([]*entity.TrackedMedia{}), nil)
	mockRepo.On("CountByUserAndStatus", ctx, userId, domain.TrackingStatus(""), (*valueobject.MediaType)(nil)).Return(0, nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Empty(t, output.Items)
	assert.NotNil(t, output.TotalCount)
	assert.Equal(t, 0, *output.TotalCount)
	assert.Equal(t, 1, output.Page)
	assert.Equal(t, 20, output.PageSize)
	mockRepo.AssertExpectations(t)
}
