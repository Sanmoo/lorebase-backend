package application

import (
	"context"
	"fmt"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type GetProfileInput struct {
	UserId valueobject.UserId
}

type GetProfileOutput struct {
	Profile *aggregate.UserProfile
}

type GetProfileUseCase struct {
	repo ports.SocialRepository
}

func NewGetProfileUseCase(repo ports.SocialRepository) *GetProfileUseCase {
	return &GetProfileUseCase{repo: repo}
}

func (uc *GetProfileUseCase) Execute(ctx context.Context, userId valueobject.UserId) (*GetProfileOutput, error) {
	profile, err := uc.repo.GetProfile(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("get profile: %w", err)
	}
	return &GetProfileOutput{Profile: profile}, nil
}
