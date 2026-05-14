package application

import (
	"context"
	"github.com/google/uuid"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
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
	UserId    valueobject.UserId
	MediaId   valueobject.MediaId
	MediaType valueobject.MediaType
	Status    domain.TrackingStatus
}

type StartTrackingOutput struct {
	Tracking *entity.TrackedMedia
}

func (uc *StartTrackingUseCase) Execute(ctx context.Context, input StartTrackingInput) (*StartTrackingOutput, error) {
	// Validate input
	if !input.MediaType.IsValid() {
		return nil, errors.NewValidation("mediaType", "invalid media type")
	}
	if !input.Status.IsValid() {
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
	existing, err := uc.repository.GetByUserAndMedia(ctx, input.UserId, input.MediaId)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.NewConflict("user is already tracking this media")
	}

	// Create new tracking ID
	trackingId := valueobject.NewTrackingId(uuid.New().String())

	// Create new tracked media
	trackedMedia, _ := entity.NewTrackedMedia(
		trackingId,
		input.UserId,
		input.MediaId,
		input.MediaType,
		input.Status,
	)

	// Save to repository
	if err := uc.repository.Save(ctx, trackedMedia); err != nil {
		return nil, err
	}

	return &StartTrackingOutput{
		Tracking: trackedMedia,
	}, nil
}
