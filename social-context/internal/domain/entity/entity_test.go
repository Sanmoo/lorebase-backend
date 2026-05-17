package entity

import (
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

func TestNewFollowRelationship(t *testing.T) {
	follower := valueobject.NewUserId("follower-1")
	followed := valueobject.NewUserId("followed-2")
	rel, err := NewFollowRelationship(follower, followed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if rel.FollowerId.String() != "follower-1" {
		t.Errorf("expected follower 'follower-1', got '%s'", rel.FollowerId.String())
	}
	if rel.FollowedId.String() != "followed-2" {
		t.Errorf("expected followed 'followed-2', got '%s'", rel.FollowedId.String())
	}
	if rel.FollowedAt.IsZero() {
		t.Error("expected FollowedAt to be set")
	}
}

func TestNewFollowRelationship_CannotFollowSelf(t *testing.T) {
	uid := valueobject.NewUserId("same-user")
	_, err := NewFollowRelationship(uid, uid)
	if err == nil {
		t.Error("expected error when following self, got nil")
	}
}

func TestNewActivityEvent(t *testing.T) {
	eid := valueobject.NewEventId()
	uid := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("tt0903747")

	event, err := NewActivityEvent(
		eid,
		uid,
		valueobject.ActivityTypeRated,
		mediaId,
		valueobject.MediaTypeSeries,
		"Breaking Bad",
		map[string]interface{}{"rating": 9},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if event.EventId.String() != eid.String() {
		t.Error("event ID mismatch")
	}
	if event.ActivityType != valueobject.ActivityTypeRated {
		t.Errorf("expected RATED, got %s", event.ActivityType)
	}
	if event.MediaTitle != "Breaking Bad" {
		t.Errorf("expected 'Breaking Bad', got '%s'", event.MediaTitle)
	}
	if event.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
	rating, ok := event.Metadata["rating"].(int)
	if !ok || rating != 9 {
		t.Error("metadata rating mismatch")
	}
}

func TestNewActivityEvent_EmptyMetadata(t *testing.T) {
	event, err := NewActivityEvent(
		valueobject.NewEventId(),
		valueobject.NewUserId("user-1"),
		valueobject.ActivityTypeAddedToList,
		valueobject.NewMediaId("tt123"),
		valueobject.MediaTypeMovie,
		"Inception",
		nil,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if event.Metadata == nil {
		t.Error("metadata should be empty map, not nil")
	}
}

func TestNewActivityEvent_InvalidActivityType(t *testing.T) {
	_, err := NewActivityEvent(
		valueobject.NewEventId(),
		valueobject.NewUserId("user-1"),
		valueobject.ActivityType("INVALID"),
		valueobject.NewMediaId("tt1"),
		valueobject.MediaTypeSeries,
		"Test",
		nil,
	)
	if err == nil {
		t.Error("expected error for invalid activity type, got nil")
	}
}

func TestNewActivityEvent_InvalidMediaType(t *testing.T) {
	_, err := NewActivityEvent(
		valueobject.NewEventId(),
		valueobject.NewUserId("user-1"),
		valueobject.ActivityTypeRated,
		valueobject.NewMediaId("tt1"),
		valueobject.MediaType("INVALID"),
		"Test",
		nil,
	)
	if err == nil {
		t.Error("expected error for invalid media type, got nil")
	}
}
