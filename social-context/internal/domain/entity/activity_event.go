package entity

import (
	"time"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

type ActivityEvent struct {
	EventId      valueobject.EventId
	UserId       valueobject.UserId
	ActivityType valueobject.ActivityType
	MediaId      valueobject.MediaId
	MediaType    valueobject.MediaType
	MediaTitle   string
	Metadata     map[string]interface{}
	CreatedAt    time.Time
}

func NewActivityEvent(
	eventId valueobject.EventId,
	userId valueobject.UserId,
	activityType valueobject.ActivityType,
	mediaId valueobject.MediaId,
	mediaType valueobject.MediaType,
	mediaTitle string,
	metadata map[string]interface{},
) *ActivityEvent {
	if !activityType.IsValid() {
		panic("invalid activity type: " + string(activityType))
	}
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	return &ActivityEvent{
		EventId:      eventId,
		UserId:       userId,
		ActivityType: activityType,
		MediaId:      mediaId,
		MediaType:    mediaType,
		MediaTitle:   mediaTitle,
		Metadata:     metadata,
		CreatedAt:    time.Now().UTC(),
	}
}
