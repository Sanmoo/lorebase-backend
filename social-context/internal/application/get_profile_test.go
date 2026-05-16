package application

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

func TestGetProfileUseCase_Success(t *testing.T) {
	expectedProfile := aggregate.NewUserProfile(
		valueobject.NewUserId("user-1"),
		"Alice",
		"https://example.com/avatar.jpg",
		true,
	)

	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			if userId.String() != "user-1" {
				t.Errorf("expected userId 'user-1', got '%s'", userId.String())
			}
			return expectedProfile, nil
		},
	}

	uc := NewGetProfileUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), valueobject.NewUserId("user-1"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Profile != expectedProfile {
		t.Error("expected the same profile instance")
	}
}

func TestGetProfileUseCase_NotFound(t *testing.T) {
	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			return nil, sharederrors.NewNotFound("UserProfile")
		},
	}

	uc := NewGetProfileUseCase(mockRepo)
	_, err := uc.Execute(context.Background(), valueobject.NewUserId("nonexistent"))
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}
