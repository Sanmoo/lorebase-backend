package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

func setupUpdateProgressTest(t *testing.T) (*MockTrackingRepository, *UpdateProgressUseCase, context.Context, valueobject.TrackingId, *entity.TrackedSeries) {
	t.Helper()
	mockRepo := new(MockTrackingRepository)
	useCase := NewUpdateProgressUseCase(mockRepo)
	ctx := context.Background()
	trackingId := valueobject.NewTrackingId("tracking-123")

	existing, err := entity.NewTrackedSeries(
		trackingId,
		valueobject.NewUserId("user-123"),
		valueobject.NewSeriesId("series-456"),
		domain.TrackingStatusWantToWatch,
	)
	assert.NoError(t, err)

	return mockRepo, useCase, ctx, trackingId, existing
}

func TestUpdateProgressUseCase_Execute_UpdateStatusOnly(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupUpdateProgressTest(t)

	status := domain.TrackingStatusWatching
	input := UpdateProgressInput{
		TrackingId: trackingId,
		Status:     &status,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, domain.TrackingStatusWatching, output.Tracking.Status)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_UpdateSeriesRating(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupUpdateProgressTest(t)

	rating := 8
	input := UpdateProgressInput{
		TrackingId:   trackingId,
		SeriesRating: &rating,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.NotNil(t, output.Tracking.SeriesRating)
	assert.Equal(t, 8, *output.Tracking.SeriesRating)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_UpdateSeriesReview(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupUpdateProgressTest(t)

	review := "Great series!"
	input := UpdateProgressInput{
		TrackingId:   trackingId,
		SeriesReview: &review,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, "Great series!", output.Tracking.SeriesReview)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_AddSeasonRatings(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupUpdateProgressTest(t)

	sr1, _ := valueobject.NewSeasonRating(1, 8)
	sr2, _ := valueobject.NewSeasonRating(2, 9)
	input := UpdateProgressInput{
		TrackingId:    trackingId,
		SeasonRatings: []valueobject.SeasonRating{*sr1, *sr2},
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Len(t, output.Tracking.SeasonRatings, 2)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_NotFound(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, _ := setupUpdateProgressTest(t)

	input := UpdateProgressInput{
		TrackingId: trackingId,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(nil, nil)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not found")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestUpdateProgressUseCase_Execute_GetByIdError(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, _ := setupUpdateProgressTest(t)

	input := UpdateProgressInput{
		TrackingId: trackingId,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(nil, assert.AnError)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), assert.AnError.Error())
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestUpdateProgressUseCase_Execute_InvalidSeriesRating(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupUpdateProgressTest(t)

	rating := 15
	input := UpdateProgressInput{
		TrackingId:   trackingId,
		SeriesRating: &rating,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "rating")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestUpdateProgressUseCase_Execute_SaveError(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupUpdateProgressTest(t)

	status := domain.TrackingStatusWatching
	input := UpdateProgressInput{
		TrackingId: trackingId,
		Status:     &status,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(assert.AnError)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProgressUseCase_Execute_InvalidStatus(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupUpdateProgressTest(t)

	invalidStatus := domain.TrackingStatus("INVALID")
	input := UpdateProgressInput{
		TrackingId: trackingId,
		Status:     &invalidStatus,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "invalid tracking status")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}
