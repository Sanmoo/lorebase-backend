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
}

type ListFollowersOutput struct {
	Items []*entity.FollowRelationship
}

type ListFollowersUseCase struct {
	repo ports.SocialRepository
}

func NewListFollowersUseCase(repo ports.SocialRepository) *ListFollowersUseCase {
	return &ListFollowersUseCase{repo: repo}
}

func (uc *ListFollowersUseCase) Execute(ctx context.Context, input ListFollowersInput) (*ListFollowersOutput, error) {
	items, err := uc.repo.ListFollowers(ctx, input.UserId, input.Limit)
	if err != nil {
		return nil, err
	}
	return &ListFollowersOutput{Items: items}, nil
}
