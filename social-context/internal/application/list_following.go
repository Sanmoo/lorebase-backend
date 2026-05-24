package application

import (
	"context"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type ListFollowingInput struct {
	UserId valueobject.UserId
	Limit  int
	Cursor string
}

type ListFollowingOutput struct {
	Items      []*entity.FollowRelationship
	NextCursor string
	HasMore    bool
}

type ListFollowingUseCase struct {
	repo ports.SocialRepository
}

func NewListFollowingUseCase(repo ports.SocialRepository) *ListFollowingUseCase {
	return &ListFollowingUseCase{repo: repo}
}

func (uc *ListFollowingUseCase) Execute(ctx context.Context, input ListFollowingInput) (*ListFollowingOutput, error) {
	page, err := uc.repo.ListFollowing(ctx, input.UserId, input.Limit, input.Cursor)
	if err != nil {
		return nil, err
	}
	if page == nil {
		return &ListFollowingOutput{Items: []*entity.FollowRelationship{}}, nil
	}
	return &ListFollowingOutput{Items: page.Items, NextCursor: page.NextCursor, HasMore: page.HasMore}, nil
}
