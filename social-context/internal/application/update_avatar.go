package application

import (
	"context"
	"fmt"
	"io"
	"log"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type UpdateAvatarInput struct {
	UserId      valueobject.UserId
	Content     io.Reader
	ContentType string
	Extension   string
	Size        int64
}

type UpdateAvatarOutput struct {
	Profile *aggregate.UserProfile
}

type UpdateAvatarUseCase struct {
	repo    ports.SocialRepository
	storage ports.AvatarStorage
}

var logAvatarDeleteFailure = func(ctx context.Context, avatarURL string, err error) {
	log.Printf("failed to delete old avatar %q: %v", avatarURL, err)
}

func NewUpdateAvatarUseCase(repo ports.SocialRepository, storage ports.AvatarStorage) *UpdateAvatarUseCase {
	return &UpdateAvatarUseCase{repo: repo, storage: storage}
}

func (uc *UpdateAvatarUseCase) Execute(ctx context.Context, input UpdateAvatarInput) (*UpdateAvatarOutput, error) {
	profile, err := uc.repo.GetProfile(ctx, input.UserId)
	if err != nil {
		if !sharederrors.IsNotFound(err) {
			return nil, fmt.Errorf("update profile avatar: %w", err)
		}
		profile = aggregate.NewUserProfile(input.UserId, "", "", true)
	}

	oldAvatarURL := profile.AvatarUrl
	saved, err := uc.storage.SaveAvatar(ctx, ports.SaveAvatarInput{
		UserId:      input.UserId,
		Content:     input.Content,
		ContentType: input.ContentType,
		Extension:   input.Extension,
		Size:        input.Size,
	})
	if err != nil {
		return nil, fmt.Errorf("upload avatar: %w", err)
	}
	if saved == nil {
		return nil, fmt.Errorf("upload avatar: storage returned nil output")
	}

	profile.Update(profile.DisplayName, saved.URL, profile.IsPublic)
	if err := uc.repo.SaveProfile(ctx, profile); err != nil {
		_ = uc.storage.DeleteAvatarByURL(ctx, saved.URL)
		return nil, fmt.Errorf("update profile avatar: %w", err)
	}

	if oldAvatarURL != "" && oldAvatarURL != saved.URL {
		if err := uc.storage.DeleteAvatarByURL(ctx, oldAvatarURL); err != nil {
			logAvatarDeleteFailure(ctx, oldAvatarURL, err)
		}
	}

	return &UpdateAvatarOutput{Profile: profile}, nil
}
