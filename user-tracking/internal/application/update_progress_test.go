package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

func setupUpdateProgressTest(t *testing.T) (*MockTrackingRepository, *UpdateProgressUseCase, context.Context, valueobject.MediaId, valueobject.UserId, *entity.TrackedMedia) {
	t.Helper()
	mockRepo := new(MockTrackingRepository)
	useCase := NewUpdateProgressUseCase(mockRepo)
	ctx := context.Background()
	mediaId := valueobject.NewMediaId("series-456")
	userId := valueobject.NewUserId("user-123")

	existing := entity.NewTrackedMedia(
		valueobject.NewTrackingId("tracking-123"),
		userId,
		mediaId,
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWantToWatch,
	)

	return mockRepo, useCase, ctx, mediaId, userId, existing
}

func TestUpdateProgressUseCase_Execute_UpdateStatusOnly(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupUpdateProgressTest(t)

	status := domain.TrackingStatusWatching
	input := UpdateProgressInput{
		MediaId: mediaId,
		UserId:  userId,
		Status:  &status,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, domain.TrackingStatusWatching, output.Tracking.Status)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_UpdateSeriesRating(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupUpdateProgressTest(t)

	rating := 8
	input := UpdateProgressInput{
		MediaId:      mediaId,
		UserId:       userId,
		SeriesRating: &rating,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.NotNil(t, output.Tracking.Rating)
	assert.Equal(t, 8, *output.Tracking.Rating)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_UpdateSeriesReview(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupUpdateProgressTest(t)

	review := "Great series!"
	input := UpdateProgressInput{
		MediaId:      mediaId,
		UserId:       userId,
		SeriesReview: &review,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, "Great series!", output.Tracking.Review)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_AddSeasonRatings(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupUpdateProgressTest(t)

	sr1, _ := valueobject.NewSeasonRating(1, 8)
	sr2, _ := valueobject.NewSeasonRating(2, 9)
	input := UpdateProgressInput{
		MediaId:       mediaId,
		UserId:        userId,
		SeasonRatings: []valueobject.SeasonRating{*sr1, *sr2},
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Len(t, output.Tracking.SeasonRatings, 2)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_NotFound(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, _ := setupUpdateProgressTest(t)

	input := UpdateProgressInput{
		MediaId: mediaId,
		UserId:  userId,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, nil)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not found")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestUpdateProgressUseCase_Execute_GetByIdError(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, _ := setupUpdateProgressTest(t)

	input := UpdateProgressInput{
		MediaId: mediaId,
		UserId:  userId,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, assert.AnError)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), assert.AnError.Error())
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestUpdateProgressUseCase_Execute_InvalidSeriesRating(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupUpdateProgressTest(t)

	rating := 15
	input := UpdateProgressInput{
		MediaId:      mediaId,
		UserId:       userId,
		SeriesRating: &rating,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "rating")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestUpdateProgressUseCase_Execute_SaveError(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupUpdateProgressTest(t)

	status := domain.TrackingStatusWatching
	input := UpdateProgressInput{
		MediaId: mediaId,
		UserId:  userId,
		Status:  &status,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(assert.AnError)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_InvalidStatus(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupUpdateProgressTest(t)

	invalidStatus := domain.TrackingStatus("INVALID")
	input := UpdateProgressInput{
		MediaId: mediaId,
		UserId:  userId,
		Status:  &invalidStatus,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "invalid tracking status")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestUpdateProgressUseCase_Execute_UpdateExistingRating(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupUpdateProgressTest(t)

	// Pre-populate with an existing rating
	existing.UpdateRating(7)

	newRating := 8
	input := UpdateProgressInput{
		MediaId:      mediaId,
		UserId:       userId,
		SeriesRating: &newRating,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.NotNil(t, output.Tracking.Rating)
	assert.Equal(t, 8, *output.Tracking.Rating)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_UpdateRatingUpdatesLastUpdated(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupUpdateProgressTest(t)

	existing.UpdateRating(7)
	originalLastUpdated := existing.LastUpdated

	newRating := 8
	input := UpdateProgressInput{
		MediaId:      mediaId,
		UserId:       userId,
		SeriesRating: &newRating,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.True(t, output.Tracking.LastUpdated.After(originalLastUpdated),
		"lastUpdated should be updated after rating change")
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_UpdateBookWithoutMediaType(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, _ := setupUpdateProgressTest(t)

	existing := entity.NewTrackedMedia(
		valueobject.NewTrackingId("tracking-book-1"),
		userId,
		mediaId,
		valueobject.MediaTypeBook,
		domain.TrackingStatusWantToRead,
	)
	status := domain.TrackingStatusReading
	input := UpdateProgressInput{
		MediaId: mediaId,
		UserId:  userId,
		Status:  &status,
	}

	// Fallback lookup: SERIES/MOVIE/GAME/legacy-key all miss, BOOK hits.
	notFound := errors.NewNotFound("tracking")
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, notFound).Times(4)
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil).Once()
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, domain.TrackingStatusReading, output.Tracking.Status)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_UpdateGameFields(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTrackingRepository)
	uc := NewUpdateProgressUseCase(mockRepo)
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("game-1")
	existing := entity.NewTrackedMedia(valueobject.NewTrackingId("track-1"), userId, mediaId, valueobject.MediaTypeGame, domain.TrackingStatusPlaying)
	mediaType := valueobject.MediaTypeGame
	platform := "PC"
	hours := 42.0
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	out, err := uc.Execute(ctx, UpdateProgressInput{UserId: userId, MediaId: mediaId, MediaType: &mediaType, SelectedPlatform: &platform, HoursPlayed: &hours})

	assert.NoError(t, err)
	assert.Equal(t, "PC", out.Tracking.SelectedPlatform)
	assert.Equal(t, 42.0, *out.Tracking.HoursPlayed)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_RejectsGameStatusForSeries(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTrackingRepository)
	uc := NewUpdateProgressUseCase(mockRepo)
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-1")
	existing := entity.NewTrackedMedia(valueobject.NewTrackingId("track-1"), userId, mediaId, valueobject.MediaTypeSeries, domain.TrackingStatusWatching)
	status := domain.TrackingStatusPlaying
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)

	_, err := uc.Execute(ctx, UpdateProgressInput{UserId: userId, MediaId: mediaId, Status: &status})

	assert.Error(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_GameFieldsRejectNonGame(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockTrackingRepository)
	uc := NewUpdateProgressUseCase(mockRepo)
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("series-1")
	existing := entity.NewTrackedMedia(valueobject.NewTrackingId("track-1"), userId, mediaId, valueobject.MediaTypeSeries, domain.TrackingStatusWatching)
	platform := "PC"
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)

	_, err := uc.Execute(ctx, UpdateProgressInput{UserId: userId, MediaId: mediaId, SelectedPlatform: &platform})

	assert.Error(t, err)
	mockRepo.AssertExpectations(t)
}
