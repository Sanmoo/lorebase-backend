package application

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

func TestIngestActivityUseCase_Valid(t *testing.T) {
	userId := valueobject.NewUserId("user-1")
	mediaId := valueobject.NewMediaId("tt0903747")

	mockRepo := &mockSocialRepository{
		saveActivityEventFn: func(_ context.Context, event *entity.ActivityEvent) error {
			if event.UserId.String() != "user-1" {
				t.Errorf("expected userId 'user-1', got '%s'", event.UserId.String())
			}
			if event.ActivityType != valueobject.ActivityTypeRated {
				t.Errorf("expected RATED, got '%s'", event.ActivityType)
			}
			if event.MediaId.String() != "tt0903747" {
				t.Errorf("expected mediaId 'tt0903747', got '%s'", event.MediaId.String())
			}
			if event.MediaTitle != "Breaking Bad" {
				t.Errorf("expected 'Breaking Bad', got '%s'", event.MediaTitle)
			}
			if event.MediaType != valueobject.MediaTypeSeries {
				t.Errorf("expected SERIES, got '%s'", event.MediaType)
			}
			return nil
		},
	}

	uc := NewIngestActivityUseCase(mockRepo)
	err := uc.Execute(context.Background(), IngestActivityInput{
		UserId:       userId,
		ActivityType: valueobject.ActivityTypeRated,
		MediaId:      mediaId,
		MediaType:    valueobject.MediaTypeSeries,
		MediaTitle:   "Breaking Bad",
		Metadata:     map[string]interface{}{"rating": 9},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestIngestActivityUseCase_InvalidActivityType(t *testing.T) {
	userId := valueobject.NewUserId("user-1")
	mediaId := valueobject.NewMediaId("tt0903747")

	mockRepo := &mockSocialRepository{
		saveActivityEventFn: func(_ context.Context, event *entity.ActivityEvent) error {
			t.Error("save should not be called for invalid activity type")
			return nil
		},
	}

	uc := NewIngestActivityUseCase(mockRepo)
	err := uc.Execute(context.Background(), IngestActivityInput{
		UserId:       userId,
		ActivityType: valueobject.ActivityType("INVALID"),
		MediaId:      mediaId,
		MediaType:    valueobject.MediaTypeSeries,
		MediaTitle:   "Test",
		Metadata:     nil,
	})
	if err == nil {
		t.Fatal("expected error for invalid activity type, got nil")
	}
}
