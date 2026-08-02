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

type StartTrackingUseCase struct {
	repository    ports.TrackingRepository
	catalogClient ports.CatalogClient
}

func NewStartTrackingUseCase(
	repository ports.TrackingRepository,
	catalogClient ports.CatalogClient,
) *StartTrackingUseCase {
	return &StartTrackingUseCase{
		repository:    repository,
		catalogClient: catalogClient,
	}
}

type StartTrackingInput struct {
	UserId           valueobject.UserId
	MediaId          valueobject.MediaId
	MediaType        valueobject.MediaType
	Status           domain.TrackingStatus
	MediaTitle       string
	SelectedPlatform *string  // Optional: only valid for games
	HoursPlayed      *float64 // Optional: only valid for games
	Rating           *int     // Optional: 1-10
	Review           *string  // Optional: free text
}

type StartTrackingOutput struct {
	Tracking *entity.TrackedMedia
}

func (uc *StartTrackingUseCase) Execute(ctx context.Context, input StartTrackingInput) (*StartTrackingOutput, error) {
	// Validate input
	if !input.MediaType.IsValid() {
		return nil, errors.NewValidation("mediaType", "invalid media type")
	}
	if !input.Status.IsValid() || !input.Status.IsValidForMediaType(input.MediaType) {
		return nil, errors.NewValidation("status", "invalid tracking status")
	}

	// Validate media exists
	exists, err := uc.catalogClient.MediaExists(ctx, input.MediaId, input.MediaType)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.NewNotFound("media")
	}

	// Check if already tracking
	existing, err := uc.repository.GetByUserAndMedia(ctx, input.UserId, input.MediaId, input.MediaType)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.NewConflict("user is already tracking this media")
	}

	// Create aggregate and start tracking
	agg := aggregate.NewUserMediaTracking(input.UserId)
	trackedMedia := agg.StartTracking(
		input.MediaId,
		input.MediaType,
		input.Status,
		input.MediaTitle,
	)

	// Apply optional game fields (selectedPlatform / hoursPlayed) at creation
	// time, mirroring the update progress flow.
	if input.SelectedPlatform != nil || input.HoursPlayed != nil {
		if input.MediaType != valueobject.MediaTypeGame {
			return nil, errors.NewValidation("selectedPlatform", "selectedPlatform and hoursPlayed are only valid for games")
		}
		if err := agg.UpdateGameFields(input.MediaId, input.SelectedPlatform, input.HoursPlayed, input.MediaTitle); err != nil {
			return nil, err
		}
		// Re-fetch from the aggregate: StartTracking returns a pointer to the
		// pre-slice entity, so mutations applied through the aggregate are not
		// visible on the original pointer.
		trackedMedia = agg.GetTrackingByMediaId(input.MediaId)
	}

	// Apply optional rating/review at creation time, mirroring the update
	// progress flow (RateMedia/ReviewMedia emit Rated/Reviewed domain events).
	if input.Rating != nil {
		if err := agg.RateMedia(input.MediaId, *input.Rating, input.MediaTitle); err != nil {
			return nil, err
		}
		trackedMedia = agg.GetTrackingByMediaId(input.MediaId)
	}

	if input.Review != nil {
		agg.ReviewMedia(input.MediaId, *input.Review, input.MediaTitle)
		trackedMedia = agg.GetTrackingByMediaId(input.MediaId)
	}

	// Save aggregate (tracking + domain events)
	if err := uc.repository.Save(ctx, agg); err != nil {
		return nil, err
	}

	return &StartTrackingOutput{
		Tracking: trackedMedia,
	}, nil
}
