package application

import (
	"context"
	"fmt"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type UpdateProfileInput struct {
	UserId      valueobject.UserId
	DisplayName string
	AvatarUrl   string
	IsPublic    bool
}

type UpdateProfileOutput struct {
	Profile *aggregate.UserProfile
}

type UpdateProfileUseCase struct {
	repo ports.SocialRepository
}

func NewUpdateProfileUseCase(repo ports.SocialRepository) *UpdateProfileUseCase {
	return &UpdateProfileUseCase{repo: repo}
}

func (uc *UpdateProfileUseCase) Execute(ctx context.Context, input UpdateProfileInput) (*UpdateProfileOutput, error) {
	profile, err := uc.repo.GetProfile(ctx, input.UserId)
	if err != nil {
		if !sharederrors.IsNotFound(err) {
			return nil, fmt.Errorf("update profile: %w", err)
		}
		profile = aggregate.NewUserProfile(input.UserId, input.DisplayName, input.AvatarUrl, input.IsPublic)
	} else {
		profile.Update(input.DisplayName, input.AvatarUrl, input.IsPublic)
	}
	if err := uc.repo.SaveProfile(ctx, profile); err != nil {
		return nil, fmt.Errorf("update profile: %w", err)
	}
	return &UpdateProfileOutput{Profile: profile}, nil
}
