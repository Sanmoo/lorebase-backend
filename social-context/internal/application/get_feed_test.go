package application

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

func TestGetFeedUseCase_WithFollows(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int) ([]*entity.FollowRelationship, error) {
			return []*entity.FollowRelationship{
				{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")},
				{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-2")},
			}, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			if len(followedIds) != 2 {
				t.Errorf("expected 2 followed ids, got %d", len(followedIds))
			}
			return []*entity.ActivityEvent{
				{EventId: valueobject.NewEventId(), UserId: valueobject.NewUserId("followed-1")},
				{EventId: valueobject.NewEventId(), UserId: valueobject.NewUserId("followed-2")},
			}, nil
		},
	}

	uc := NewGetFeedUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 2 {
		t.Errorf("expected 2 feed items, got %d", len(result.Items))
	}
	if !result.HasMore {
		t.Error("expected HasMore to be true when returned items >= limit")
	}
}

func TestGetFeedUseCase_NoFollows(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int) ([]*entity.FollowRelationship, error) {
			return []*entity.FollowRelationship{}, nil
		},
	}

	uc := NewGetFeedUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 20})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 0 {
		t.Errorf("expected 0 feed items, got %d", len(result.Items))
	}
	if result.HasMore {
		t.Error("expected HasMore to be false for empty feed")
	}
}

func TestGetFeedUseCase_DefaultLimit(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int) ([]*entity.FollowRelationship, error) {
			return []*entity.FollowRelationship{}, nil
		},
	}

	uc := NewGetFeedUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Items == nil {
		t.Error("expected non-nil items slice")
	}
}
