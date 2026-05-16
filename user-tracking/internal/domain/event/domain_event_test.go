package event

import (
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/stretchr/testify/assert"
)

func TestDomainEventInterface(t *testing.T) {
	// Verify that TrackingActionCompleted satisfies the DomainEvent interface
	var _ DomainEvent = (*TrackingActionCompleted)(nil)
}

func TestNewTrackingActionCompleted(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	activityType := ActivityTypeStartedWatching
	mediaId := valueobject.NewMediaId("media-456")
	mediaType := valueobject.MediaTypeSeries
	mediaTitle := "Test Series"
	metadata := map[string]interface{}{
		"status": "WATCHING",
		"extra":  "value",
	}

	event := NewTrackingActionCompleted(userId, activityType, mediaId, mediaType, mediaTitle, metadata)

	assert.NotEmpty(t, event.EventId())
	assert.Equal(t, userId, event.UserId)
	assert.Equal(t, activityType, event.ActivityType)
	assert.Equal(t, mediaId, event.MediaId)
	assert.Equal(t, mediaType, event.MediaType)
	assert.Equal(t, mediaTitle, event.MediaTitle)
	assert.Equal(t, metadata, event.Metadata)
	assert.WithinDuration(t, time.Now().UTC(), event.OccurredOn(), time.Second)
}

func TestNewTrackingActionCompleted_NilMetadata(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	activityType := ActivityTypeCompleted
	mediaId := valueobject.NewMediaId("media-456")
	mediaType := valueobject.MediaTypeMovie
	mediaTitle := "Test Movie"

	event := NewTrackingActionCompleted(userId, activityType, mediaId, mediaType, mediaTitle, nil)

	assert.NotNil(t, event.Metadata)
	assert.Empty(t, event.Metadata)
}

func TestNewTrackingActionCompleted_UniqueEventIds(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("media-456")

	e1 := NewTrackingActionCompleted(userId, ActivityTypeStartedWatching, mediaId, valueobject.MediaTypeSeries, "Title", nil)
	e2 := NewTrackingActionCompleted(userId, ActivityTypeRated, mediaId, valueobject.MediaTypeSeries, "Title", nil)

	assert.NotEqual(t, e1.EventId(), e2.EventId())
}

func TestTrackingActionCompleted_OccurredOn(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("media-456")

	before := time.Now().UTC()
	event := NewTrackingActionCompleted(userId, ActivityTypeReviewed, mediaId, valueobject.MediaTypeSeries, "Title", nil)
	after := time.Now().UTC()

	assert.True(t, event.OccurredOn().After(before) || event.OccurredOn().Equal(before))
	assert.True(t, event.OccurredOn().Before(after) || event.OccurredOn().Equal(after))
}

func TestAllActivityTypes(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	mediaId := valueobject.NewMediaId("media-456")

	types := []ActivityType{
		ActivityTypeStartedWatching,
		ActivityTypeRated,
		ActivityTypeReviewed,
		ActivityTypeCompleted,
		ActivityTypeDropped,
		ActivityTypeAddedToList,
	}

	for _, at := range types {
		event := NewTrackingActionCompleted(userId, at, mediaId, valueobject.MediaTypeSeries, "Title", nil)
		assert.Equal(t, at, event.ActivityType)
	}
}
