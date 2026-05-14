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
	MediaId       valueobject.MediaId
	UserId        valueobject.UserId
	MediaType     *valueobject.MediaType     // Optional: disambiguate if needed
	Status        *domain.TrackingStatus     // Optional: update status
	SeriesRating  *int                       // Optional: update media rating (1-10)
	SeriesReview  *string                    // Optional: update media review
	SeasonRatings []valueobject.SeasonRating // Optional: add/update season ratings
}

type UpdateProgressOutput struct {
	Tracking *entity.TrackedMedia
}

func (uc *UpdateProgressUseCase) Execute(ctx context.Context, input UpdateProgressInput) (*UpdateProgressOutput, error) {
	// Get existing tracking
	trackedMedia, err := uc.repository.GetByUserAndMedia(ctx, input.UserId, input.MediaId)
	if err != nil {
		return nil, err
	}
	if trackedMedia == nil {
		return nil, errors.NewNotFound("tracking")
	}

	// Update status if provided
	if input.Status != nil {
		if err := trackedMedia.UpdateStatus(*input.Status); err != nil {
			return nil, err
		}
	}

	// Update media rating if provided
	if input.SeriesRating != nil {
		if err := trackedMedia.UpdateRating(*input.SeriesRating); err != nil {
			return nil, err
		}
	}

	// Update media review if provided
	if input.SeriesReview != nil {
		trackedMedia.UpdateReview(*input.SeriesReview)
	}

	// Add/update season ratings
	for _, rating := range input.SeasonRatings {
		trackedMedia.AddSeasonRating(rating)
	}

	// Save changes
	if err := uc.repository.Save(ctx, trackedMedia); err != nil {
		return nil, err
	}

	return &UpdateProgressOutput{
		Tracking: trackedMedia,
	}, nil
}
