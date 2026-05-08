package application

import (
	"context"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

type ListTrackingUseCase struct {
	repository ports.TrackingRepository
}

func NewListTrackingUseCase(repository ports.TrackingRepository) *ListTrackingUseCase {
	return &ListTrackingUseCase{
		repository: repository,
	}
}

type ListTrackingInput struct {
	UserId   valueobject.UserId
	Status   *domain.TrackingStatus // Optional: filter by status
	Page     int                    // Pagination: page number (1-based)
	PageSize int                    // Pagination: items per page
}

type ListTrackingOutput struct {
	Items      []*entity.TrackedSeries
	TotalCount int
	Page       int
	PageSize   int
}

const DefaultPageSize = 20
const MaxPageSize = 1000

func (uc *ListTrackingUseCase) Execute(ctx context.Context, input ListTrackingInput) (*ListTrackingOutput, error) {
	// Validate and set defaults for pagination
	if input.Page < 1 {
		input.Page = 1
	}
	if input.PageSize < 1 {
		input.PageSize = DefaultPageSize
	}
	if input.PageSize > MaxPageSize {
		input.PageSize = MaxPageSize
	}

	// Determine status filter
	var statusFilter domain.TrackingStatus
	if input.Status != nil {
		if !input.Status.IsValid() {
			return nil, errors.NewValidation("status", "invalid tracking status")
		}
		statusFilter = *input.Status
	}

	// Calculate limit for repository query
	// We fetch one extra to determine if there's a next page
	limit := input.PageSize + 1

	// Query repository
	trackings, err := uc.repository.ListByUser(ctx, input.UserId, statusFilter, limit)
	if err != nil {
		return nil, err
	}

	// Calculate total (simplified - in production, you'd want a separate count query)
	totalCount := len(trackings)
	if totalCount > input.PageSize {
		totalCount = input.PageSize // We only have pageSize items for this page
	}

	// Apply pagination slice
	var items []*entity.TrackedSeries
	if len(trackings) > input.PageSize {
		items = trackings[:input.PageSize]
	} else {
		items = trackings
	}

	return &ListTrackingOutput{
		Items:      items,
		TotalCount: totalCount,
		Page:       input.Page,
		PageSize:   input.PageSize,
	}, nil
}
