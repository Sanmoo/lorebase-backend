package application

import (
	"context"
	"fmt"
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

func TestGetFeedUseCase_WithFollows(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			if limit != 1000 {
				t.Errorf("expected ListFollowing limit 1000, got %d", limit)
			}
			return &ports.FollowPage{Items: []*entity.FollowRelationship{
				{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")},
				{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-2")},
			}}, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			if len(followedIds) == 0 {
				t.Error("expected non-empty followedIds")
			}
			if len(followedIds) != 2 {
				t.Errorf("expected 2 followed ids, got %d", len(followedIds))
			}
			// Verify all followedIds are non-zero (catches break insertion mutation)
			for _, id := range followedIds {
				if id.String() == "" {
					t.Error("expected non-empty UserId in followedIds")
				}
			}
			return []*entity.ActivityEvent{
				{EventId: valueobject.NewEventId(), UserId: valueobject.NewUserId("followed-1")},
				{EventId: valueobject.NewEventId(), UserId: valueobject.NewUserId("followed-2")},
			}, nil
		},
	}

	uc := NewGetFeedUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 2})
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
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			if limit != 1000 {
				t.Errorf("expected ListFollowing limit 1000, got %d", limit)
			}
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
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

func TestGetFeedUseCase_NilFollowingPageTreatsAsNoFollows(t *testing.T) {
	userId := valueobject.NewUserId("user-1")
	getFeedCalled := false

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			if limit != 1000 {
				t.Errorf("expected ListFollowing limit 1000, got %d", limit)
			}
			return nil, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			getFeedCalled = true
			return nil, nil
		},
	}

	uc := NewGetFeedUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 20})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if getFeedCalled {
		t.Error("expected GetFeed not to be called when following page is nil")
	}
	if result.Items == nil {
		t.Error("expected non-nil Items")
	}
	if len(result.Items) != 0 {
		t.Errorf("expected 0 feed items, got %d", len(result.Items))
	}
	if result.HasMore {
		t.Error("expected HasMore to be false for nil following page")
	}
}

func TestGetFeedUseCase_ListFollowingError(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	uc := NewGetFeedUseCase(mockRepo)
	_, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 20})
	if err == nil {
		t.Fatal("expected error when ListFollowing fails, got nil")
	}
}

func TestGetFeedUseCase_GetFeedError(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{
				{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")},
			}}, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	uc := NewGetFeedUseCase(mockRepo)
	_, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 20})
	if err == nil {
		t.Fatal("expected error when GetFeed fails, got nil")
	}
}

func TestGetFeedUseCase_NilEvents(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{
				{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")},
			}}, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			return nil, nil
		},
	}

	uc := NewGetFeedUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 20})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Items == nil {
		t.Error("expected non-nil Items when GetFeed returns nil")
	}
	if len(result.Items) != 0 {
		t.Errorf("expected 0 items, got %d", len(result.Items))
	}
}

func TestGetFeedUseCase_DefaultLimit(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			if limit != 1000 {
				t.Errorf("expected ListFollowing limit 1000, got %d", limit)
			}
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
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

func TestGetFeedUseCase_DefaultLimitWithManyEvents(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			if limit != 1000 {
				t.Errorf("expected ListFollowing limit 1000, got %d", limit)
			}
			return &ports.FollowPage{Items: []*entity.FollowRelationship{
				{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")},
			}}, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			if len(followedIds) == 0 {
				t.Error("expected non-empty followedIds")
			}
			// Return 22 events — more than the default limit of 20
			events := make([]*entity.ActivityEvent, 22)
			for i := range events {
				events[i] = &entity.ActivityEvent{
					EventId: valueobject.NewEventId(),
					UserId:  valueobject.NewUserId(fmt.Sprintf("followed-%d", i)),
				}
			}
			return events, nil
		},
	}

	uc := NewGetFeedUseCase(mockRepo)
	// Limit: 0 exercises the default limit (20)
	result, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 20 {
		t.Errorf("expected 20 items (default limit), got %d", len(result.Items))
	}
	if !result.HasMore {
		t.Error("expected HasMore to be true (22 events > 20)")
	}
}

func TestGetFeedUseCase_HasMoreExactLimit(t *testing.T) {
	userId := valueobject.NewUserId("user-1")

	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{
				{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")},
			}}, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			// Return exactly `limit` events
			events := make([]*entity.ActivityEvent, limit)
			for i := range events {
				events[i] = &entity.ActivityEvent{
					EventId: valueobject.NewEventId(),
					UserId:  valueobject.NewUserId("followed-1"),
				}
			}
			return events, nil
		},
	}

	uc := NewGetFeedUseCase(mockRepo)
	// With len(events) == Limit exactly, HasMore should be true (>=)
	result, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 5 {
		t.Errorf("expected 5 items, got %d", len(result.Items))
	}
	if !result.HasMore {
		t.Error("expected HasMore to be true (5 >= 5)")
	}
}

func TestGetFeedUseCase_OffsetBeyondEvents(t *testing.T) {
	userId := valueobject.NewUserId("user-1")
	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")}}}, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			return []*entity.ActivityEvent{{EventId: valueobject.NewEventId(), UserId: valueobject.NewUserId("followed-1")}}, nil
		},
	}
	uc := NewGetFeedUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 1, Offset: 5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 0 || result.HasMore {
		t.Fatalf("expected empty final page, got %#v", result)
	}
}

func TestGetFeedUseCase_OffsetSlicesEvents(t *testing.T) {
	userId := valueobject.NewUserId("user-1")
	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")}}}, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			return []*entity.ActivityEvent{
				{EventId: valueobject.NewEventId(), UserId: valueobject.NewUserId("followed-1")},
				{EventId: valueobject.NewEventId(), UserId: valueobject.NewUserId("followed-2")},
			}, nil
		},
	}
	uc := NewGetFeedUseCase(mockRepo)
	result, err := uc.Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected one item, got %#v", result.Items)
	}
}

func TestGetFeedUseCase_UsesLimitPlusOffsetPlusOneFetchLimit(t *testing.T) {
	userId := valueobject.NewUserId("user-fetch-limit")
	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")}}}, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			if limit != 5 {
				t.Fatalf("expected fetch limit 5 (limit 2 + offset 2 + lookahead 1), got %d", limit)
			}
			return []*entity.ActivityEvent{
				{EventId: valueobject.NewEventIdFromString("event-0"), UserId: valueobject.NewUserId("followed-1")},
				{EventId: valueobject.NewEventIdFromString("event-1"), UserId: valueobject.NewUserId("followed-1")},
				{EventId: valueobject.NewEventIdFromString("event-2"), UserId: valueobject.NewUserId("followed-1")},
				{EventId: valueobject.NewEventIdFromString("event-3"), UserId: valueobject.NewUserId("followed-1")},
				{EventId: valueobject.NewEventIdFromString("event-4"), UserId: valueobject.NewUserId("followed-1")},
			}, nil
		},
	}

	result, err := NewGetFeedUseCase(mockRepo).Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 2, Offset: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 2 {
		t.Fatalf("expected 2 items after slicing/trimming, got %d", len(result.Items))
	}
	if result.Items[0].EventId.String() != "event-2" || result.Items[1].EventId.String() != "event-3" {
		t.Fatalf("expected offset page [event-2,event-3], got [%s,%s]", result.Items[0].EventId.String(), result.Items[1].EventId.String())
	}
	if !result.HasMore {
		t.Fatal("expected hasMore when lookahead event remains after offset page")
	}
}

func TestGetFeedUseCase_OffsetPageExactLimitIsFinalPage(t *testing.T) {
	userId := valueobject.NewUserId("user-offset-final")
	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")}}}, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			return []*entity.ActivityEvent{
				{EventId: valueobject.NewEventIdFromString("event-0"), UserId: valueobject.NewUserId("followed-1")},
				{EventId: valueobject.NewEventIdFromString("event-1"), UserId: valueobject.NewUserId("followed-1")},
			}, nil
		},
	}

	result, err := NewGetFeedUseCase(mockRepo).Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].EventId.String() != "event-1" {
		t.Fatalf("expected final offset item event-1, got %#v", result.Items)
	}
	if result.HasMore {
		t.Fatal("expected no hasMore when offset page has exactly limit items")
	}
}

func TestGetFeedUseCase_OffsetEqualEventCountReturnsEmpty(t *testing.T) {
	userId := valueobject.NewUserId("user-offset-equal")
	mockRepo := &mockSocialRepository{
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{{FollowerId: userId, FollowedId: valueobject.NewUserId("followed-1")}}}, nil
		},
		getFeedFn: func(_ context.Context, followedIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
			return []*entity.ActivityEvent{
				{EventId: valueobject.NewEventIdFromString("event-0"), UserId: valueobject.NewUserId("followed-1")},
				{EventId: valueobject.NewEventIdFromString("event-1"), UserId: valueobject.NewUserId("followed-1")},
			}, nil
		},
	}

	result, err := NewGetFeedUseCase(mockRepo).Execute(context.Background(), GetFeedInput{UserId: userId, Limit: 1, Offset: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 0 || result.HasMore {
		t.Fatalf("expected empty page without hasMore when offset equals event count, got %#v", result)
	}
}
