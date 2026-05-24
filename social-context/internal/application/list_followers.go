package application

import (
	"context"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type ListFollowersInput struct {
	UserId valueobject.UserId
	Limit  int
	Cursor string
}

type ListFollowersOutput struct {
	Items      []*entity.FollowRelationship
	NextCursor string
	HasMore    bool
}

type ListFollowersUseCase struct {
	repo ports.SocialRepository
}

func NewListFollowersUseCase(repo ports.SocialRepository) *ListFollowersUseCase {
	return &ListFollowersUseCase{repo: repo}
}

func (uc *ListFollowersUseCase) Execute(ctx context.Context, input ListFollowersInput) (*ListFollowersOutput, error) {
	page, err := uc.repo.ListFollowers(ctx, input.UserId, input.Limit, input.Cursor)
	if err != nil {
		return nil, err
	}
	if page == nil {
		return &ListFollowersOutput{Items: []*entity.FollowRelationship{}}, nil
	}
	return &ListFollowersOutput{Items: page.Items, NextCursor: page.NextCursor, HasMore: page.HasMore}, nil
}
