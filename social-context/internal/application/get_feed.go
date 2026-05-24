package application

import (
	"context"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type GetFeedInput struct {
	UserId valueobject.UserId
	Limit  int
	Offset int
}

type GetFeedOutput struct {
	Items   []*entity.ActivityEvent
	HasMore bool
}

type GetFeedUseCase struct {
	repo ports.SocialRepository
}

func NewGetFeedUseCase(repo ports.SocialRepository) *GetFeedUseCase {
	return &GetFeedUseCase{repo: repo}
}

func (uc *GetFeedUseCase) Execute(ctx context.Context, input GetFeedInput) (*GetFeedOutput, error) {
	if input.Limit == 0 {
		input.Limit = 20
	}
	following, err := uc.repo.ListFollowing(ctx, input.UserId, 1000, "")
	if err != nil {
		return nil, err
	}
	if following == nil || len(following.Items) == 0 {
		return &GetFeedOutput{Items: []*entity.ActivityEvent{}, HasMore: false}, nil
	}
	followedIds := make([]valueobject.UserId, len(following.Items))
	for i, f := range following.Items {
		followedIds[i] = f.FollowedId
	}
	fetchLimit := input.Limit + input.Offset + 1
	events, err := uc.repo.GetFeed(ctx, followedIds, fetchLimit)
	if err != nil {
		return nil, err
	}
	if events == nil {
		events = []*entity.ActivityEvent{}
	}
	if input.Offset > 0 {
		if input.Offset >= len(events) {
			events = []*entity.ActivityEvent{}
		} else {
			events = events[input.Offset:]
		}
	}
	hasMore := len(events) >= input.Limit
	if input.Offset > 0 {
		hasMore = len(events) > input.Limit
	}
	if len(events) > input.Limit {
		events = events[:input.Limit]
	}
	return &GetFeedOutput{Items: events, HasMore: hasMore}, nil
}
