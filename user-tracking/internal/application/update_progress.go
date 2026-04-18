package application

import (
	"context"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

type UpdateProgressUseCase struct {
	repository ports.TrackingRepository
}

func NewUpdateProgressUseCase(repository ports.TrackingRepository) *UpdateProgressUseCase {
	return &UpdateProgressUseCase{
		repository: repository,
	}
}

type UpdateProgressInput struct {
	TrackingId    valueobject.TrackingId
	Status        *domain.TrackingStatus  // Optional: update status
	SeriesRating  *int                    // Optional: update series rating (1-10)
	SeriesReview  *string                 // Optional: update series review
	SeasonRatings []valueobject.SeasonRating // Optional: add/update season ratings
}

type UpdateProgressOutput struct {
	Tracking *entity.TrackedSeries
}

func (uc *UpdateProgressUseCase) Execute(ctx context.Context, input UpdateProgressInput) (*UpdateProgressOutput, error) {
	// Get existing tracking
	trackedSeries, err := uc.repository.GetById(ctx, input.TrackingId)
	if err != nil {
		return nil, err
	}
	if trackedSeries == nil {
		return nil, errors.NewNotFound("tracking")
	}

	// Update status if provided
	if input.Status != nil {
		if err := trackedSeries.UpdateStatus(*input.Status); err != nil {
			return nil, err
		}
	}

	// Update series rating if provided
	if input.SeriesRating != nil {
		if err := trackedSeries.UpdateRating(*input.SeriesRating); err != nil {
			return nil, err
		}
	}

	// Update series review if provided
	if input.SeriesReview != nil {
		trackedSeries.UpdateReview(*input.SeriesReview)
	}

	// Add/update season ratings
	for _, rating := range input.SeasonRatings {
		trackedSeries.AddSeasonRating(rating)
	}

	// Save changes
	if err := uc.repository.Save(ctx, trackedSeries); err != nil {
		return nil, err
	}

	return &UpdateProgressOutput{
		Tracking: trackedSeries,
	}, nil
}
