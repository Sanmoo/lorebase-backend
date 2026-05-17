package application

import (
	"context"
	"fmt"
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

func TestListFollowingUseCase_Execute(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int) ([]*entity.FollowRelationship, error) {
			if uid.String() != "user-1" {
				t.Errorf("expected userId 'user-1', got '%s'", uid.String())
			}
			if limit != 10 {
				t.Errorf("expected limit 10, got %d", limit)
			}
			return []*entity.FollowRelationship{
				{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")},
				{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-2")},
			}, nil
		},
	}

	uc := NewListFollowingUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), ListFollowingInput{UserId: userId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 2 {
		t.Errorf("expected 2 items, got %d", len(result.Items))
	}
}

func TestListFollowingUseCase_RepoError(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int) ([]*entity.FollowRelationship, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	uc := NewListFollowingUseCase(mockRepo)
	_, err := uc.Execute(context.Background(), ListFollowingInput{UserId: userId, Limit: 10})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
