package application

import (
	"context"
	"fmt"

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
	event, err := entity.NewActivityEvent(valueobject.NewEventId(), input.UserId, input.ActivityType,
		input.MediaId, input.MediaType, input.MediaTitle, input.Metadata)
	if err != nil {
		return err
	}
	return uc.repo.SaveActivityEvent(ctx, event)
}
