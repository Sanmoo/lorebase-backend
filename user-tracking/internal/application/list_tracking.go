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
	Cursor    string                 // Pagination: opaque token returned as NextCursor by the previous page
	Page      int                    // Deprecated: accepted and echoed, but the cursor moves the window
	PageSize  int                    // Pagination: items per page
}

type ListTrackingOutput struct {
	Items []*entity.TrackedMedia
	// TotalCount is only computed for the first page. A cursor page leaves it nil
	// because counting is a full partition scan and NextCursor already tells the
	// client whether more items exist.
	TotalCount *int
	NextCursor string
	Page       int
	PageSize   int
}

const DefaultPageSize = 20
const MaxPageSize = 1000

// sortByRating orders the list by the user's own rating, highest first.
const sortByRating = "rating"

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

	if input.SortBy != "" && input.SortBy != sortByRating {
		return nil, errors.NewValidation("sortBy", "unsupported sorting")
	}
	if input.SortBy == sortByRating && (input.Status == nil || input.MediaType == nil) {
		return nil, errors.NewValidation("sortBy", "rating requires status and mediaType")
	}

	// Query repository. PageSize bounds the page; the cursor (not Page) selects the
	// window, so the repository reports exhaustion through NextCursor instead of an
	// extra probe item.
	var page *ports.TrackingRepositoryPage
	var err error
	if input.SortBy == sortByRating {
		page, err = uc.repository.ListByUserRating(ctx, input.UserId, statusFilter, *input.MediaType, input.PageSize, input.Cursor)
	} else {
		page, err = uc.repository.ListByUser(ctx, input.UserId, statusFilter, input.MediaType, input.PageSize, input.Cursor)
	}
	if err != nil {
		return nil, err
	}

	var totalCount *int
	if input.Cursor == "" {
		count, err := uc.repository.CountByUserAndStatus(ctx, input.UserId, statusFilter, input.MediaType)
		if err != nil {
			return nil, err
		}
		totalCount = &count
	}

	return &ListTrackingOutput{
		Items:      page.Items,
		TotalCount: totalCount,
		NextCursor: page.NextCursor,
		Page:       input.Page,
		PageSize:   input.PageSize,
	}, nil
}
