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
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	return &TrackingActionCompleted{
		eventId:      uuid.New().String(),
		UserId:       userId,
		ActivityType: activityType,
		MediaId:      mediaId,
		MediaType:    mediaType,
		MediaTitle:   mediaTitle,
		Metadata:     metadata,
		OccurredAt:   time.Now().UTC(),
	}
}

func (e *TrackingActionCompleted) EventId() string       { return e.eventId }
func (e *TrackingActionCompleted) OccurredOn() time.Time { return e.OccurredAt }
