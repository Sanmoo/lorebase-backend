package application

import (
	"context"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/aggregate"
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
	MediaId          valueobject.MediaId
	UserId           valueobject.UserId
	MediaType        *valueobject.MediaType     // Optional: disambiguate if needed
	Status           *domain.TrackingStatus     // Optional: update status
	SeriesRating     *int                       // Optional: update media rating (1-10)
	SeriesReview     *string                    // Optional: update media review
	SelectedPlatform *string                    // Optional: update selected game platform
	HoursPlayed      *float64                   // Optional: update game hours played
	SeasonRatings    []valueobject.SeasonRating // Optional: add/update season ratings
	MediaTitle       string                     // Optional: media title for domain events
}

type UpdateProgressOutput struct {
	Tracking *entity.TrackedMedia
}

func (uc *UpdateProgressUseCase) Execute(ctx context.Context, input UpdateProgressInput) (*UpdateProgressOutput, error) {
	// Get existing tracking
	lookupMediaTypes := []valueobject.MediaType{valueobject.MediaType("")}
	if input.MediaType != nil {
		lookupMediaTypes = []valueobject.MediaType{*input.MediaType}
	} else {
		lookupMediaTypes = []valueobject.MediaType{valueobject.MediaTypeSeries, valueobject.MediaTypeMovie, valueobject.MediaTypeGame, valueobject.MediaTypeBook, valueobject.MediaType("")}
	}
	var trackedMedia *entity.TrackedMedia
	var err error
	for _, lookupMediaType := range lookupMediaTypes {
		trackedMedia, err = uc.repository.GetByUserAndMedia(ctx, input.UserId, input.MediaId, lookupMediaType)
		if err == nil || !errors.IsNotFound(err) {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	if trackedMedia == nil {
		return nil, errors.NewNotFound("tracking")
	}

	// Create aggregate and add existing tracking
	agg := aggregate.NewUserMediaTracking(input.UserId)
	agg.AddTracking(*trackedMedia)

	// Apply updates via aggregate commands (which produce domain events)
	if input.Status != nil {
		if !input.Status.IsValidForMediaType(trackedMedia.MediaType) {
			return nil, errors.NewValidation("status", "invalid tracking status")
		}
		_ = agg.UpdateStatus(input.MediaId, *input.Status, input.MediaTitle)
	}

	if input.SelectedPlatform != nil || input.HoursPlayed != nil {
		if err := agg.UpdateGameFields(input.MediaId, input.SelectedPlatform, input.HoursPlayed, input.MediaTitle); err != nil {
			return nil, err
		}
	}

	if input.SeriesRating != nil {
		if err := agg.RateMedia(input.MediaId, *input.SeriesRating, input.MediaTitle); err != nil {
			return nil, err
		}
	}

	if input.SeriesReview != nil {
		agg.ReviewMedia(input.MediaId, *input.SeriesReview, input.MediaTitle)
	}

	for _, rating := range input.SeasonRatings {
		agg.AddSeasonRating(input.MediaId, rating, input.MediaTitle)
	}

	// Save changes (tracking + domain events)
	if err := uc.repository.Save(ctx, agg); err != nil {
		return nil, err
	}

	// Get the updated tracking from the aggregate
	updated := agg.GetTrackingByMediaId(input.MediaId)

	return &UpdateProgressOutput{
		Tracking: updated,
	}, nil
}
