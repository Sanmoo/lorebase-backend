package event

import (
	"time"

	"github.com/google/uuid"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

type ActivityType string

const (
	ActivityTypeStartedWatching ActivityType = "STARTED_WATCHING"
	ActivityTypeStartedPlaying  ActivityType = "STARTED_PLAYING"
	ActivityTypeStartedReading  ActivityType = "STARTED_READING"
	ActivityTypeRated           ActivityType = "RATED"
	ActivityTypeReviewed        ActivityType = "REVIEWED"
	ActivityTypeCompleted       ActivityType = "COMPLETED"
	ActivityTypeDropped         ActivityType = "DROPPED"
	ActivityTypeAddedToList     ActivityType = "ADDED_TO_LIST"
)

type TrackingActionCompleted struct {
	eventId      string
	UserId       valueobject.UserId
	ActivityType ActivityType
	MediaId      valueobject.MediaId
	MediaType    valueobject.MediaType
	MediaTitle   string
	Metadata     map[string]interface{}
	OccurredAt   time.Time
}

func NewTrackingActionCompleted(userId valueobject.UserId, activityType ActivityType,
	mediaId valueobject.MediaId, mediaType valueobject.MediaType,
	mediaTitle string, metadata map[string]interface{}) *TrackingActionCompleted {
	return NewTrackingActionCompletedWithID(
		uuid.New().String(),
		time.Now().UTC(),
		userId,
		activityType,
		mediaId,
		mediaType,
		mediaTitle,
		metadata,
	)
}

// NewTrackingActionCompletedWithID reconstructs an event with a fixed event ID
// and occurrence time, used when replaying events from the outbox so retries
// are idempotent downstream.
func NewTrackingActionCompletedWithID(eventID string, occurredAt time.Time, userId valueobject.UserId, activityType ActivityType,
	mediaId valueobject.MediaId, mediaType valueobject.MediaType,
	mediaTitle string, metadata map[string]interface{}) *TrackingActionCompleted {
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	return &TrackingActionCompleted{
		eventId:      eventID,
		UserId:       userId,
		ActivityType: activityType,
		MediaId:      mediaId,
		MediaType:    mediaType,
		MediaTitle:   mediaTitle,
		Metadata:     metadata,
		OccurredAt:   occurredAt,
	}
}

func (e *TrackingActionCompleted) EventId() string       { return e.eventId }
func (e *TrackingActionCompleted) OccurredOn() time.Time { return e.OccurredAt }

// IsValid reports whether the activity type is a known domain activity type.
func (t ActivityType) IsValid() bool {
	switch t {
	case ActivityTypeStartedWatching,
		ActivityTypeStartedPlaying,
		ActivityTypeStartedReading,
		ActivityTypeRated,
		ActivityTypeReviewed,
		ActivityTypeCompleted,
		ActivityTypeDropped,
		ActivityTypeAddedToList:
		return true
	}
	return false
}
