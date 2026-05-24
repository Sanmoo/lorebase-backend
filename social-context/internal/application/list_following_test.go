package application

import (
	"context"
	"fmt"
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

func TestListFollowingUseCase_Execute_ReturnsPaginatedPage(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			if uid.String() != "user-1" || limit != 10 || cursor != "cursor-1" {
				t.Fatalf("unexpected args uid=%s limit=%d cursor=%q", uid.String(), limit, cursor)
			}
			return &ports.FollowPage{
				Items: []*entity.FollowRelationship{
					{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")},
				},
				NextCursor: "cursor-2",
				HasMore:    true,
			}, nil
		},
	}

	uc := NewListFollowingUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), ListFollowingInput{UserId: userId, Limit: 10, Cursor: "cursor-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 1 || result.NextCursor != "cursor-2" || !result.HasMore {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestListFollowingUseCase_RepoError(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	uc := NewListFollowingUseCase(mockRepo)
	_, err := uc.Execute(context.Background(), ListFollowingInput{UserId: userId, Limit: 10})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestListFollowingUseCase_NilPageReturnsEmptyOutput(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return nil, nil
		},
	}

	uc := NewListFollowingUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), ListFollowingInput{UserId: userId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil || result.Items == nil || len(result.Items) != 0 || result.NextCursor != "" || result.HasMore {
		t.Fatalf("unexpected result: %#v", result)
	}
}
