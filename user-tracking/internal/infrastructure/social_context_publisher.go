package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/event"
)

type SocialContextPublisher struct {
	lambdaClient *sharedaws.LambdaClient
	serviceURL   string
}

func NewSocialContextPublisher(lambdaClient *sharedaws.LambdaClient, serviceURL string) *SocialContextPublisher {
	return &SocialContextPublisher{lambdaClient: lambdaClient, serviceURL: serviceURL}
}

func (p *SocialContextPublisher) PublishTrackingActionCompleted(ctx context.Context, evt *event.TrackingActionCompleted) error {
	if p == nil || p.lambdaClient == nil || p.serviceURL == "" || evt == nil {
		return nil
	}

	body, err := json.Marshal(map[string]interface{}{
		"userId":       evt.UserId.String(),
		"activityType": string(evt.ActivityType),
		"mediaId":      evt.MediaId.String(),
		"mediaType":    string(evt.MediaType),
		"mediaTitle":   evt.MediaTitle,
		"metadata":     evt.Metadata,
		"eventId":      evt.EventId(),
		"occurredAt":   evt.OccurredOn().Format(time.RFC3339Nano),
	})
	if err != nil {
		return fmt.Errorf("marshal tracking action: %w", err)
	}

	_, err = p.lambdaClient.Invoke(ctx, p.serviceURL, http.MethodPost, "/internal/events/tracking-action-completed", nil, body, nil)
	if err != nil {
		return fmt.Errorf("publish tracking action to social-context: %w", err)
	}
	return nil
}
