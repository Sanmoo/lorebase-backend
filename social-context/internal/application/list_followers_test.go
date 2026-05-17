package application

import (
	"context"
	"fmt"
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

func TestListFollowersUseCase_Execute(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowersFn: func(_ context.Context, uid valueobject.UserId, limit int) ([]*entity.FollowRelationship, error) {
			if uid.String() != "user-1" {
				t.Errorf("expected userId 'user-1', got '%s'", uid.String())
			}
			if limit != 10 {
				t.Errorf("expected limit 10, got %d", limit)
			}
			return []*entity.FollowRelationship{
				{FollowerId: valueobject.NewUserId("follower-1"), FollowedId: userId},
				{FollowerId: valueobject.NewUserId("follower-2"), FollowedId: userId},
			}, nil
		},
	}

	uc := NewListFollowersUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), ListFollowersInput{UserId: userId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 2 {
		t.Errorf("expected 2 items, got %d", len(result.Items))
	}
}

func TestListFollowersUseCase_RepoError(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowersFn: func(_ context.Context, uid valueobject.UserId, limit int) ([]*entity.FollowRelationship, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	uc := NewListFollowersUseCase(mockRepo)
	_, err := uc.Execute(context.Background(), ListFollowersInput{UserId: userId, Limit: 10})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
