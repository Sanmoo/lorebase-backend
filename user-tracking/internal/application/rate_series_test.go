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

func setupRateSeriesTest(t *testing.T) (*MockTrackingRepository, *RateSeriesUseCase, context.Context, valueobject.TrackingId, *entity.TrackedSeries) {
	t.Helper()
	mockRepo := new(MockTrackingRepository)
	useCase := NewRateSeriesUseCase(mockRepo)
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

func TestRateSeriesUseCase_Execute_RateSeriesOnly(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupRateSeriesTest(t)

	rating := 8
	input := RateSeriesInput{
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

func TestRateSeriesUseCase_Execute_RateSeasonsOnly(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupRateSeriesTest(t)

	sr1, _ := valueobject.NewSeasonRating(1, 7)
	sr2, _ := valueobject.NewSeasonRating(2, 9)
	input := RateSeriesInput{
		TrackingId:    trackingId,
		SeasonRatings: []valueobject.SeasonRating{*sr1, *sr2},
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Len(t, output.Tracking.SeasonRatings, 2)
	assert.Equal(t, 7, output.Tracking.SeasonRatings[0].Rating)
	assert.Equal(t, 9, output.Tracking.SeasonRatings[1].Rating)
	mockRepo.AssertExpectations(t)
}

func TestRateSeriesUseCase_Execute_RateBoth(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupRateSeriesTest(t)

	rating := 8
	sr1, _ := valueobject.NewSeasonRating(1, 7)
	sr2, _ := valueobject.NewSeasonRating(2, 9)
	input := RateSeriesInput{
		TrackingId:    trackingId,
		SeriesRating:  &rating,
		SeasonRatings: []valueobject.SeasonRating{*sr1, *sr2},
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(nil)

	output, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 8, *output.Tracking.SeriesRating)
	assert.Len(t, output.Tracking.SeasonRatings, 2)
	mockRepo.AssertExpectations(t)
}

func TestRateSeriesUseCase_Execute_NoRatingProvided(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, _ := setupRateSeriesTest(t)

	input := RateSeriesInput{
		TrackingId: trackingId,
	}

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "at least one rating")
	mockRepo.AssertNotCalled(t, "GetById")
	mockRepo.AssertNotCalled(t, "Save")
}

func TestRateSeriesUseCase_Execute_InvalidSeriesRating(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupRateSeriesTest(t)

	rating := 15
	input := RateSeriesInput{
		TrackingId:   trackingId,
		SeriesRating: &rating,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "seriesRating")
	assert.Contains(t, err.Error(), "between 1 and 10")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestRateSeriesUseCase_Execute_GetByIdError(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, _ := setupRateSeriesTest(t)

	rating := 8
	input := RateSeriesInput{
		TrackingId:   trackingId,
		SeriesRating: &rating,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(nil, assert.AnError)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	mockRepo.AssertExpectations(t)
}

func TestRateSeriesUseCase_Execute_SaveError(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupRateSeriesTest(t)

	rating := 8
	input := RateSeriesInput{
		TrackingId:   trackingId,
		SeriesRating: &rating,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)
	mockRepo.On("Save", ctx, mock.AnythingOfType("*entity.TrackedSeries")).Return(assert.AnError)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	mockRepo.AssertExpectations(t)
}

func TestRateSeriesUseCase_Execute_InvalidSeasonRating(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, existing := setupRateSeriesTest(t)

	// Bypass NewSeasonRating validation to test the use case's own validation
	input := RateSeriesInput{
		TrackingId: trackingId,
		SeasonRatings: []valueobject.SeasonRating{
			{SeasonNumber: 1, Rating: 15},
		},
	}

	mockRepo.On("GetById", ctx, trackingId).Return(existing, nil)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "seasonRating")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}

func TestRateSeriesUseCase_Execute_NotFound(t *testing.T) {
	mockRepo, useCase, ctx, trackingId, _ := setupRateSeriesTest(t)

	rating := 8
	input := RateSeriesInput{
		TrackingId:   trackingId,
		SeriesRating: &rating,
	}

	mockRepo.On("GetById", ctx, trackingId).Return(nil, nil)

	output, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not found")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "Save")
}
