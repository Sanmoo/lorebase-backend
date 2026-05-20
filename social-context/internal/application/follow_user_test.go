package application

import (
	"context"
	"fmt"
	"testing"

	sharperrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

func TestFollowUserUseCase_Follow(t *testing.T) {
	followerId := valueobject.NewUserId("follower-1")
	followedId := valueobject.NewUserId("followed-1")

	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, uid valueobject.UserId) (*aggregate.UserProfile, error) {
			return aggregate.NewUserProfile(uid, "Target", "", true), nil
		},
		isFollowingFn: func(_ context.Context, fid, _ valueobject.UserId) (bool, error) {
			if fid.String() != "follower-1" {
				t.Errorf("expected follower 'follower-1', got '%s'", fid.String())
			}
			return false, nil
		},
		followFn: func(_ context.Context, rel *entity.FollowRelationship) error {
			if rel.FollowerId.String() != "follower-1" {
				t.Errorf("expected follower 'follower-1', got '%s'", rel.FollowerId.String())
			}
			if rel.FollowedId.String() != "followed-1" {
				t.Errorf("expected followed 'followed-1', got '%s'", rel.FollowedId.String())
			}
			return nil
		},
	}

	uc := NewFollowUserUseCase(mockRepo)
	err := uc.Execute(context.Background(), FollowUserInput{
		FollowerId: followerId,
		FollowedId: followedId,
		Unfollow:   false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFollowUserUseCase_AlreadyFollowing(t *testing.T) {
	followerId := valueobject.NewUserId("follower-1")
	followedId := valueobject.NewUserId("followed-1")

	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, uid valueobject.UserId) (*aggregate.UserProfile, error) {
			return aggregate.NewUserProfile(uid, "Target", "", true), nil
		},
		isFollowingFn: func(_ context.Context, _, _ valueobject.UserId) (bool, error) {
			return true, nil
		},
	}

	uc := NewFollowUserUseCase(mockRepo)
	err := uc.Execute(context.Background(), FollowUserInput{
		FollowerId: followerId,
		FollowedId: followedId,
		Unfollow:   false,
	})
	if err == nil {
		t.Fatal("expected error for already following, got nil")
	}
}

func TestFollowUserUseCase_Unfollow(t *testing.T) {
	followerId := valueobject.NewUserId("follower-1")
	followedId := valueobject.NewUserId("followed-1")

	mockRepo := &mockSocialRepository{
		isFollowingFn: func(_ context.Context, _, _ valueobject.UserId) (bool, error) {
			return true, nil
		},
		unfollowFn: func(_ context.Context, fid, folId valueobject.UserId) error {
			if fid.String() != "follower-1" {
				t.Errorf("expected follower 'follower-1', got '%s'", fid.String())
			}
			if folId.String() != "followed-1" {
				t.Errorf("expected followed 'followed-1', got '%s'", folId.String())
			}
			return nil
		},
	}

	uc := NewFollowUserUseCase(mockRepo)
	err := uc.Execute(context.Background(), FollowUserInput{
		FollowerId: followerId,
		FollowedId: followedId,
		Unfollow:   true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFollowUserUseCase_UnfollowNotFollowing(t *testing.T) {
	followerId := valueobject.NewUserId("follower-1")
	followedId := valueobject.NewUserId("followed-1")

	mockRepo := &mockSocialRepository{
		isFollowingFn: func(_ context.Context, _, _ valueobject.UserId) (bool, error) {
			return false, nil
		},
	}

	uc := NewFollowUserUseCase(mockRepo)
	err := uc.Execute(context.Background(), FollowUserInput{
		FollowerId: followerId,
		FollowedId: followedId,
		Unfollow:   true,
	})
	if err == nil {
		t.Fatal("expected error for unfollow not following, got nil")
	}
}

func TestFollowUserUseCase_GetProfileError(t *testing.T) {
	followerId := valueobject.NewUserId("follower-1")
	followedId := valueobject.NewUserId("followed-1")

	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, uid valueobject.UserId) (*aggregate.UserProfile, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	uc := NewFollowUserUseCase(mockRepo)
	err := uc.Execute(context.Background(), FollowUserInput{
		FollowerId: followerId,
		FollowedId: followedId,
		Unfollow:   false,
	})
	if err == nil {
		t.Fatal("expected error when GetProfile fails, got nil")
	}
}

func TestFollowUserUseCase_GetProfileNotFound(t *testing.T) {
	followerId := valueobject.NewUserId("follower-1")
	followedId := valueobject.NewUserId("followed-1")

	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, uid valueobject.UserId) (*aggregate.UserProfile, error) {
			return nil, sharperrors.NewNotFound("target profile")
		},
	}

	uc := NewFollowUserUseCase(mockRepo)
	err := uc.Execute(context.Background(), FollowUserInput{
		FollowerId: followerId,
		FollowedId: followedId,
		Unfollow:   false,
	})
	if err == nil {
		t.Fatal("expected error when target profile is not found, got nil")
	}
}

func TestFollowUserUseCase_IsFollowingError(t *testing.T) {
	followerId := valueobject.NewUserId("follower-1")
	followedId := valueobject.NewUserId("followed-1")

	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, uid valueobject.UserId) (*aggregate.UserProfile, error) {
			return aggregate.NewUserProfile(uid, "Target", "", true), nil
		},
		isFollowingFn: func(_ context.Context, _, _ valueobject.UserId) (bool, error) {
			return false, fmt.Errorf("db error")
		},
	}

	uc := NewFollowUserUseCase(mockRepo)
	err := uc.Execute(context.Background(), FollowUserInput{
		FollowerId: followerId,
		FollowedId: followedId,
		Unfollow:   false,
	})
	if err == nil {
		t.Fatal("expected error when IsFollowing fails, got nil")
	}
}

func TestFollowUserUseCase_UnfollowError(t *testing.T) {
	followerId := valueobject.NewUserId("follower-1")
	followedId := valueobject.NewUserId("followed-1")

	mockRepo := &mockSocialRepository{
		isFollowingFn: func(_ context.Context, _, _ valueobject.UserId) (bool, error) {
			return true, nil
		},
		unfollowFn: func(_ context.Context, _, _ valueobject.UserId) error {
			return fmt.Errorf("db error")
		},
	}

	uc := NewFollowUserUseCase(mockRepo)
	err := uc.Execute(context.Background(), FollowUserInput{
		FollowerId: followerId,
		FollowedId: followedId,
		Unfollow:   true,
	})
	if err == nil {
		t.Fatal("expected error when Unfollow fails, got nil")
	}
}

func TestFollowUserUseCase_FollowPrivateProfile(t *testing.T) {
	followerId := valueobject.NewUserId("follower-1")
	followedId := valueobject.NewUserId("followed-1")

	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, uid valueobject.UserId) (*aggregate.UserProfile, error) {
			return aggregate.NewUserProfile(uid, "Private", "", false), nil
		},
	}

	uc := NewFollowUserUseCase(mockRepo)
	err := uc.Execute(context.Background(), FollowUserInput{
		FollowerId: followerId,
		FollowedId: followedId,
		Unfollow:   false,
	})
	if err == nil {
		t.Fatal("expected error for following private profile, got nil")
	}
}

func TestFollowUserUseCase_FollowSelf(t *testing.T) {
	userId := valueobject.NewUserId("same-user")

	mockRepo := &mockSocialRepository{
		getProfileFn: func(_ context.Context, uid valueobject.UserId) (*aggregate.UserProfile, error) {
			return aggregate.NewUserProfile(uid, "Self", "", true), nil
		},
		isFollowingFn: func(_ context.Context, _, _ valueobject.UserId) (bool, error) {
			return false, nil
		},
	}

	uc := NewFollowUserUseCase(mockRepo)
	err := uc.Execute(context.Background(), FollowUserInput{
		FollowerId: userId,
		FollowedId: userId,
		Unfollow:   false,
	})
	if err == nil {
		t.Fatal("expected error for following self, got nil")
	}
}
