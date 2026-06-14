package application

import (
	"context"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

const maxProfileActivityLimit = 50

type ListProfileActivityInput struct {
	ViewerId valueobject.UserId
	UserId   valueobject.UserId
	Limit    int
	Cursor   string
}

type ProfileActivityItem struct {
	EventId        string
	UserId         string
	ActivityType   string
	MediaId        string
	MediaType      string
	MediaTitle     string
	MediaPosterUrl string
	Metadata       map[string]interface{}
	CreatedAt      string
}

type ListProfileActivityOutput struct {
	Items      []ProfileActivityItem
	NextCursor string
	HasMore    bool
}

type ListProfileActivityUseCase struct {
	repo  ports.SocialRepository
	media ports.MediaCatalogClient
}

func NewListProfileActivityUseCase(repo ports.SocialRepository, media ports.MediaCatalogClient) *ListProfileActivityUseCase {
	return &ListProfileActivityUseCase{repo: repo, media: media}
}

func (uc *ListProfileActivityUseCase) Execute(ctx context.Context, input ListProfileActivityInput) (*ListProfileActivityOutput, error) {
	limit := input.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > maxProfileActivityLimit {
		limit = maxProfileActivityLimit
	}

	profile, err := uc.repo.GetProfile(ctx, input.UserId)
	if err != nil {
		// When the profile owner is also the viewer, a NotFound is
		// non-fatal: the user can still see their own activity even
		// though no profile record exists yet.
		if !sharederrors.IsNotFound(err) || input.ViewerId != input.UserId {
			return nil, err
		}
		profile = nil
	}
	if profile != nil && !profile.IsPublic && input.ViewerId != input.UserId {
		return nil, sharederrors.NewNotFound("UserProfile")
	}

	page, err := uc.repo.ListActivityByUser(ctx, input.UserId, limit, input.Cursor)
	if err != nil {
		return nil, err
	}
	if page == nil {
		page = &ports.ActivityPage{}
	}

	refs := make([]ports.MediaReference, 0, len(page.Items))
	for _, event := range page.Items {
		refs = append(refs, ports.MediaReference{MediaId: event.MediaId.String(), MediaType: event.MediaType.String(), FallbackTitle: event.MediaTitle})
	}
	found := map[string]ports.MediaDetails{}
	if uc.media != nil && len(refs) > 0 {
		if details, err := uc.media.BatchGetMedia(ctx, refs); err == nil {
			found = details
		}
	}
	details := mediaDetailsWithFallback(refs, found)

	items := make([]ProfileActivityItem, 0, len(page.Items))
	for _, event := range page.Items {
		detail := details[ports.MediaKey(event.MediaType.String(), event.MediaId.String())]
		items = append(items, ProfileActivityItem{
			EventId:        event.EventId.String(),
			UserId:         event.UserId.String(),
			ActivityType:   event.ActivityType.String(),
			MediaId:        event.MediaId.String(),
			MediaType:      event.MediaType.String(),
			MediaTitle:     detail.Title,
			MediaPosterUrl: detail.PosterUrl,
			Metadata:       event.Metadata,
			CreatedAt:      event.CreatedAt.Format("2006-01-02T15:04:05.999999999Z07:00"),
		})
	}
	return &ListProfileActivityOutput{Items: items, NextCursor: page.NextCursor, HasMore: page.HasMore}, nil
}
