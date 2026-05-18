package application

import (
	"context"
	"fmt"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type FollowUserInput struct {
	FollowerId valueobject.UserId
	FollowedId valueobject.UserId
	Unfollow   bool
}

type FollowUserUseCase struct {
	repo ports.SocialRepository
}

func NewFollowUserUseCase(repo ports.SocialRepository) *FollowUserUseCase {
	return &FollowUserUseCase{repo: repo}
}

func (uc *FollowUserUseCase) Execute(ctx context.Context, input FollowUserInput) error {
	if !input.Unfollow {
		target, err := uc.repo.GetProfile(ctx, input.FollowedId)
		if err != nil || !target.IsPublic {
			return fmt.Errorf("cannot follow: target profile not found or private")
		}
	}
	isFollowing, err := uc.repo.IsFollowing(ctx, input.FollowerId, input.FollowedId)
	if err != nil {
		return fmt.Errorf("follow: %w", err)
	}
	if input.Unfollow {
		if !isFollowing {
			return fmt.Errorf("not following this user")
		}
		return uc.repo.Unfollow(ctx, input.FollowerId, input.FollowedId)
	}
	if isFollowing {
		return fmt.Errorf("already following this user")
	}
	rel, err := entity.NewFollowRelationship(input.FollowerId, input.FollowedId)
	if err != nil {
		return err
	}
	return uc.repo.Follow(ctx, rel)
}
