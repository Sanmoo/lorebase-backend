package application

import (
	"context"
	"fmt"
	"time"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type IngestActivityInput struct {
	UserId       valueobject.UserId
	ActivityType valueobject.ActivityType
	MediaId      valueobject.MediaId
	MediaType    valueobject.MediaType
	MediaTitle   string
	Metadata     map[string]interface{}
	// EventId and OccurredAt are optional idempotency keys: when provided they
	// are persisted as-is so that republishing the same event (outbox replay)
	// overwrites the existing record instead of duplicating it.
	EventId    string
	OccurredAt *time.Time
}

type IngestActivityUseCase struct {
	repo ports.SocialRepository
}

func NewIngestActivityUseCase(repo ports.SocialRepository) *IngestActivityUseCase {
	return &IngestActivityUseCase{repo: repo}
}

func (uc *IngestActivityUseCase) Execute(ctx context.Context, input IngestActivityInput) error {
	if !input.ActivityType.IsValid() {
		return fmt.Errorf("invalid activity type: %s", input.ActivityType)
	}
	eventID := valueobject.NewEventId()
	if input.EventId != "" {
		eventID = valueobject.NewEventIdFromString(input.EventId)
	}
	event, err := entity.NewActivityEvent(eventID, input.UserId, input.ActivityType,
		input.MediaId, input.MediaType, input.MediaTitle, input.Metadata)
	if err != nil {
		return err
	}
	if input.OccurredAt != nil {
		event.CreatedAt = *input.OccurredAt
	}
	return uc.repo.SaveActivityEvent(ctx, event)
}
