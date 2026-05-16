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
}

type ListFollowingOutput struct {
	Items []*entity.FollowRelationship
}

type ListFollowingUseCase struct {
	repo ports.SocialRepository
}

func NewListFollowingUseCase(repo ports.SocialRepository) *ListFollowingUseCase {
	return &ListFollowingUseCase{repo: repo}
}

func (uc *ListFollowingUseCase) Execute(ctx context.Context, input ListFollowingInput) (*ListFollowingOutput, error) {
	items, err := uc.repo.ListFollowing(ctx, input.UserId, input.Limit)
	if err != nil {
		return nil, err
	}
	return &ListFollowingOutput{Items: items}, nil
}
