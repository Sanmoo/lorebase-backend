package event

import "time"

type DomainEvent interface {
	EventId() string
	OccurredOn() time.Time
}
