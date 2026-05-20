package application

import (
	"context"

	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

const MaxPublicTrackingPageSize = 50
const DefaultPublicTrackingPageSize = 20

type ListPublicTrackingUseCase struct{ repository ports.TrackingRepository }

func NewListPublicTrackingUseCase(repository ports.TrackingRepository) *ListPublicTrackingUseCase {
	return &ListPublicTrackingUseCase{repository: repository}
}

type PublicTrackingItem struct {
	MediaId     string `json:"mediaId"`
	MediaType   string `json:"mediaType"`
	Status      string `json:"status"`
	Rating      *int   `json:"rating,omitempty"`
	AddedAt     string `json:"addedAt"`
	LastUpdated string `json:"lastUpdated"`
}

type PublicTrackingPage struct {
	Items      []PublicTrackingItem `json:"items"`
	NextCursor string               `json:"nextCursor,omitempty"`
}

type ListPublicTrackingInput struct {
	UserId    string
	Status    string
	MediaType string
	Limit     int
	Cursor    string
}

func (uc *ListPublicTrackingUseCase) Execute(ctx context.Context, input ListPublicTrackingInput) (*PublicTrackingPage, error) {
	if input.Limit <= 0 {
		input.Limit = DefaultPublicTrackingPageSize
	}
	if input.Limit > MaxPublicTrackingPageSize {
		input.Limit = MaxPublicTrackingPageSize
	}

	var status domain.TrackingStatus
	if input.Status != "" {
		switch input.Status {
		case "PLAN_TO_WATCH":
			status = domain.TrackingStatusWantToWatch
		default:
			status = domain.TrackingStatus(input.Status)
			if !status.IsValid() {
				return nil, errors.NewValidation("status", "invalid tracking status")
			}
		}
	}

	var mediaType *valueobject.MediaType
	if input.MediaType != "" {
		mt := valueobject.MediaType(input.MediaType)
		if !mt.IsValid() {
			return nil, errors.NewValidation("mediaType", "invalid media type")
		}
		mediaType = &mt
	}

	page, err := uc.repository.ListPublicByUser(ctx, valueobject.NewUserId(input.UserId), status, mediaType, input.Limit, input.Cursor)
	if err != nil {
		return nil, err
	}

	items := make([]PublicTrackingItem, len(page.Items))
	for i, tracking := range page.Items {
		status := string(tracking.Status)
		if tracking.Status == domain.TrackingStatusWantToWatch {
			status = "PLAN_TO_WATCH"
		}
		items[i] = PublicTrackingItem{
			MediaId:     tracking.MediaId.String(),
			MediaType:   tracking.MediaType.String(),
			Status:      status,
			Rating:      tracking.Rating,
			AddedAt:     tracking.AddedAt.Format("2006-01-02T15:04:05Z07:00"),
			LastUpdated: tracking.LastUpdated.Format("2006-01-02T15:04:05Z07:00"),
		}
	}
	return &PublicTrackingPage{Items: items, NextCursor: page.NextCursor}, nil
}
