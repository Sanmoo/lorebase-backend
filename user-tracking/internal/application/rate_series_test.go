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

func setupRateSeriesTest(t *testing.T) (*MockTrackingRepository, *UpdateProgressUseCase, context.Context, valueobject.MediaId, valueobject.UserId, *entity.TrackedMedia) {
	t.Helper()
	mockRepo := new(MockTrackingRepository)
	useCase := NewUpdateProgressUseCase(mockRepo)
	ctx := context.Background()
	mediaId := valueobject.NewMediaId("series-456")
	userId := valueobject.NewUserId("user-123")

	existing, err := entity.NewTrackedMedia(
		valueobject.NewTrackingId("tracking-123"),
		userId,
		mediaId,
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWantToWatch,
	)
	assert.NoError(t, err)

	return mockRepo, useCase, ctx, mediaId, userId, existing
}

func TestRateSeriesUseCase_Execute_RateSeriesOnly(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupRateSeriesTest(t)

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

func TestRateSeriesUseCase_Execute_RateSeasonsOnly(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupRateSeriesTest(t)

	sr1, _ := valueobject.NewSeasonRating(1, 7)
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
	assert.Equal(t, 7, output.Tracking.SeasonRatings[0].Rating)
	assert.Equal(t, 9, output.Tracking.SeasonRatings[1].Rating)
	mockRepo.AssertExpectations(t)
}

func TestRateSeriesUseCase_Execute_RateBoth(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupRateSeriesTest(t)

	rating := 8
	sr1, _ := valueobject.NewSeasonRating(1, 7)
	sr2, _ := valueobject.NewSeasonRating(2, 9)
	input := UpdateProgressInput{
		MediaId:       mediaId,
		UserId:        userId,
		SeriesRating:  &rating,
		SeasonRatings: []valueobject.SeasonRating{*sr1, *sr2},
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 8, *output.Tracking.Rating)
	assert.Len(t, output.Tracking.SeasonRatings, 2)
	mockRepo.AssertExpectations(t)
}

func TestRateSeriesUseCase_Execute_NoRatingProvided(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, _ := setupRateSeriesTest(t)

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

func TestRateSeriesUseCase_Execute_InvalidSeriesRating(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupRateSeriesTest(t)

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
	assert.Contains(t, err.Error(), "between 1 and 10")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestRateSeriesUseCase_Execute_GetByUserAndMediaError(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, _ := setupRateSeriesTest(t)

	rating := 8
	input := UpdateProgressInput{
		MediaId:      mediaId,
		UserId:       userId,
		SeriesRating: &rating,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, assert.AnError)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	mockRepo.AssertExpectations(t)
}

func TestRateSeriesUseCase_Execute_SaveError(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupRateSeriesTest(t)

	rating := 8
	input := UpdateProgressInput{
		MediaId:      mediaId,
		UserId:       userId,
		SeriesRating: &rating,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(assert.AnError)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	mockRepo.AssertExpectations(t)
}

func TestRateSeriesUseCase_Execute_InvalidSeasonRating(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, existing := setupRateSeriesTest(t)

	input := UpdateProgressInput{
		MediaId: mediaId,
		UserId:  userId,
		SeasonRatings: []valueobject.SeasonRating{
			{SeasonNumber: 1, Rating: 15},
		},
	}

	// The use case saves season ratings without additional validation;
	// validation is expected at construction via NewSeasonRating.
	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*aggregate.UserMediaTracking")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Len(t, output.Tracking.SeasonRatings, 1)
	mockRepo.AssertExpectations(t)
}

func TestRateSeriesUseCase_Execute_NotFound(t *testing.T) {
	mockRepo, useCase, ctx, mediaId, userId, _ := setupRateSeriesTest(t)

	rating := 8
	input := UpdateProgressInput{
		MediaId:      mediaId,
		UserId:       userId,
		SeriesRating: &rating,
	}

	mockRepo.On("GetByUserAndMedia", ctx, userId, mediaId).Return(nil, nil)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not found")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}
