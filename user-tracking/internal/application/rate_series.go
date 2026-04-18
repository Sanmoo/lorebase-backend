package application

import (
	"context"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

type RateSeriesUseCase struct {
	repository ports.TrackingRepository
}

func NewRateSeriesUseCase(repository ports.TrackingRepository) *RateSeriesUseCase {
	return &RateSeriesUseCase{
		repository: repository,
	}
}

type RateSeriesInput struct {
	TrackingId     valueobject.TrackingId
	SeriesRating   *int                    // Optional: series-level rating (1-10)
	SeasonRatings  []valueobject.SeasonRating // Optional: season-level ratings
}

type RateSeriesOutput struct {
	Tracking *entity.TrackedSeries
}

func (uc *RateSeriesUseCase) Execute(ctx context.Context, input RateSeriesInput) (*RateSeriesOutput, error) {
	// Validate that at least one rating is provided
	if input.SeriesRating == nil && len(input.SeasonRatings) == 0 {
		return nil, errors.NewValidation("rating", "at least one rating must be provided")
	}

	// Get existing tracking
	trackedSeries, err := uc.repository.GetById(ctx, input.TrackingId)
	if err != nil {
		return nil, err
	}
	if trackedSeries == nil {
		return nil, errors.NewNotFound("tracking")
	}

	// Update series rating if provided
	if input.SeriesRating != nil {
		if *input.SeriesRating < 1 || *input.SeriesRating > 10 {
			return nil, errors.NewValidation("seriesRating", "must be between 1 and 10")
		}
		if err := trackedSeries.UpdateRating(*input.SeriesRating); err != nil {
			return nil, err
		}
	}

	// Add/update season ratings
	for _, rating := range input.SeasonRatings {
		// Validate season rating
		if rating.Rating < 1 || rating.Rating > 10 {
			return nil, errors.NewValidation("seasonRating", "must be between 1 and 10")
		}
		trackedSeries.AddSeasonRating(rating)
	}

	// Save changes
	if err := uc.repository.Save(ctx, trackedSeries); err != nil {
		return nil, err
	}

	return &RateSeriesOutput{
		Tracking: trackedSeries,
	}, nil
}
