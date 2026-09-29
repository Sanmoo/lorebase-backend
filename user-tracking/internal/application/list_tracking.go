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
	SortBy    string // Optional: rating (requires status and media type)
	UserId    valueobject.UserId
	Status    *domain.TrackingStatus // Optional: filter by status
	MediaType *valueobject.MediaType // Optional: filter by media type
	Page      int                    // Pagination: page number (1-based)
	PageSize  int                    // Pagination: items per page
}

type ListTrackingOutput struct {
	Items      []*entity.TrackedMedia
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

	if input.SortBy != "" && input.SortBy != "rating" {
		return nil, errors.NewValidation("sortBy", "unsupported sorting")
	}
	if input.SortBy == "rating" && (input.Status == nil || input.MediaType == nil) {
		return nil, errors.NewValidation("sortBy", "rating requires status and mediaType")
	}

	// Calculate limit for repository query
	// We fetch one extra to determine if there's a next page
	limit := input.PageSize + 1

	// Query repository
	var trackings []*entity.TrackedMedia
	var err error
	if input.SortBy == "rating" {
		trackings, err = uc.repository.ListByUserRating(ctx, input.UserId, statusFilter, *input.MediaType, limit)
	} else {
		trackings, err = uc.repository.ListByUser(ctx, input.UserId, statusFilter, input.MediaType, limit)
	}
	if err != nil {
		return nil, err
	}

	totalCount, err := uc.repository.CountByUserAndStatus(ctx, input.UserId, statusFilter, input.MediaType)
	if err != nil {
		return nil, err
	}

	// Apply pagination slice
	var items []*entity.TrackedMedia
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
