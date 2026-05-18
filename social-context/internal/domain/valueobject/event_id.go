package valueobject

import "github.com/google/uuid"

type EventId struct {
	value string
}

func NewEventId() EventId {
	return EventId{value: uuid.New().String()}
}

func NewEventIdFromString(value string) EventId {
	return EventId{value: value}
}

func (e EventId) String() string {
	return e.value
}
