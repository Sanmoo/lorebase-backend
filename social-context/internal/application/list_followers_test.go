package application

import (
	"context"
	"fmt"
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

func TestListFollowersUseCase_Execute_ReturnsPaginatedPage(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowersFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			if uid.String() != "user-1" || limit != 10 || cursor != "cursor-1" {
				t.Fatalf("unexpected args uid=%s limit=%d cursor=%q", uid.String(), limit, cursor)
			}
			return &ports.FollowPage{
				Items: []*entity.FollowRelationship{
					{FollowerId: valueobject.NewUserId("follower-1"), FollowedId: userId},
				},
				NextCursor: "cursor-2",
				HasMore:    true,
			}, nil
		},
	}

	uc := NewListFollowersUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), ListFollowersInput{UserId: userId, Limit: 10, Cursor: "cursor-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 1 || result.NextCursor != "cursor-2" || !result.HasMore {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestListFollowersUseCase_RepoError(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowersFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	uc := NewListFollowersUseCase(mockRepo)
	_, err := uc.Execute(context.Background(), ListFollowersInput{UserId: userId, Limit: 10})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestListFollowersUseCase_NilPageReturnsEmptyOutput(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowersFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return nil, nil
		},
	}

	uc := NewListFollowersUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), ListFollowersInput{UserId: userId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil || result.Items == nil || len(result.Items) != 0 || result.NextCursor != "" || result.HasMore {
		t.Fatalf("unexpected result: %#v", result)
	}
}
