package application

import (
	"context"
	"fmt"
	"testing"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

func TestUpdateProfileUseCase_Update(t *testing.T) {
	userId := valueobject.NewUserId("user-1")
	originalProfile := aggregate.NewUserProfile(userId, "OldName", "old.jpg", false)

	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, uid valueobject.UserId) (*aggregate.UserProfile, error) {
			return originalProfile, nil
		},
		saveProfileFn: func(_ context.Context, profile *aggregate.UserProfile) error {
			if profile.UserId.String() != "user-1" {
				t.Errorf("expected userId 'user-1', got '%s'", profile.UserId.String())
			}
			if profile.DisplayName != "NewName" {
				t.Errorf("expected DisplayName 'NewName', got '%s'", profile.DisplayName)
			}
			if profile.AvatarUrl != "new.jpg" {
				t.Errorf("expected AvatarUrl 'new.jpg', got '%s'", profile.AvatarUrl)
			}
			if !profile.IsPublic {
				t.Error("expected IsPublic true")
			}
			return nil
		},
	}

	uc := NewUpdateProfileUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), UpdateProfileInput{
		UserId:      userId,
		DisplayName: "NewName",
		AvatarUrl:   "new.jpg",
		IsPublic:    true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Profile.DisplayName != "NewName" {
		t.Errorf("expected DisplayName 'NewName', got '%s'", result.Profile.DisplayName)
	}
}

func TestUpdateProfileUseCase_SaveProfileError(t *testing.T) {
	userId := valueobject.NewUserId("user-1")
	originalProfile := aggregate.NewUserProfile(userId, "OldName", "old.jpg", false)

	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, uid valueobject.UserId) (*aggregate.UserProfile, error) {
			return originalProfile, nil
		},
		saveProfileFn: func(_ context.Context, profile *aggregate.UserProfile) error {
			return fmt.Errorf("save failed")
		},
	}

	uc := NewUpdateProfileUseCase(mockRepo)
	_, err := uc.Execute(context.Background(), UpdateProfileInput{
		UserId:      userId,
		DisplayName: "NewName",
		AvatarUrl:   "new.jpg",
		IsPublic:    true,
	})
	if err == nil {
		t.Fatal("expected an error when SaveProfile fails, got nil")
	}
}

func TestUpdateProfileUseCase_NotFoundCreatesProfile(t *testing.T) {
	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, uid valueobject.UserId) (*aggregate.UserProfile, error) {
			return nil, sharederrors.NewNotFound("UserProfile")
		},
		saveProfileFn: func(_ context.Context, profile *aggregate.UserProfile) error {
			if profile.UserId.String() != "new-user" {
				t.Errorf("expected new-user, got %s", profile.UserId.String())
			}
			if profile.DisplayName != "Name" || profile.AvatarUrl != "avatar" || !profile.IsPublic {
				t.Errorf("unexpected profile: %+v", profile)
			}
			return nil
		},
	}

	uc := NewUpdateProfileUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), UpdateProfileInput{
		UserId:      valueobject.NewUserId("new-user"),
		DisplayName: "Name",
		AvatarUrl:   "avatar",
		IsPublic:    true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Profile.UserId.String() != "new-user" {
		t.Fatalf("expected created profile, got %+v", result.Profile)
	}
}

func TestUpdateProfileUseCase_GetProfileUnexpectedError(t *testing.T) {
	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, uid valueobject.UserId) (*aggregate.UserProfile, error) {
			return nil, fmt.Errorf("db failed")
		},
	}

	uc := NewUpdateProfileUseCase(mockRepo)
	_, err := uc.Execute(context.Background(), UpdateProfileInput{
		UserId:      valueobject.NewUserId("user-1"),
		DisplayName: "Name",
		AvatarUrl:   "avatar",
		IsPublic:    true,
	})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}
