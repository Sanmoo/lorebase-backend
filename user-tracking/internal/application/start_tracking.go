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
	repository          ports.TrackingRepository
	seriesCatalogClient ports.SeriesCatalogClient
}

func NewStartTrackingUseCase(
	repository ports.TrackingRepository,
	seriesCatalogClient ports.SeriesCatalogClient,
) *StartTrackingUseCase {
	return &StartTrackingUseCase{
		repository:          repository,
		seriesCatalogClient: seriesCatalogClient,
	}
}

type StartTrackingInput struct {
	UserId   valueobject.UserId
	SeriesId valueobject.SeriesId
	Status   domain.TrackingStatus
}

type StartTrackingOutput struct {
	Tracking *entity.TrackedSeries
}

func (uc *StartTrackingUseCase) Execute(ctx context.Context, input StartTrackingInput) (*StartTrackingOutput, error) {
	// Validate series exists
	exists, err := uc.seriesCatalogClient.SeriesExists(ctx, input.SeriesId)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.NewNotFound("series")
	}

	// Check if already tracking
	existing, err := uc.repository.GetByUserAndSeries(ctx, input.UserId, input.SeriesId)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.NewConflict("user is already tracking this series")
	}

	// Validate status
	if !input.Status.IsValid() {
		return nil, errors.NewValidation("status", "invalid tracking status")
	}

	// Create new tracking ID
	trackingId := valueobject.NewTrackingId(uuid.New().String())

	// Create new tracked series
	trackedSeries, err := entity.NewTrackedSeries(
		trackingId,
		input.UserId,
		input.SeriesId,
		input.Status,
	)
	if err != nil {
		return nil, err
	}

	// Save to repository
	if err := uc.repository.Save(ctx, trackedSeries); err != nil {
		return nil, err
	}

	return &StartTrackingOutput{
		Tracking: trackedSeries,
	}, nil
}
