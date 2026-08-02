package infrastructure

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/event"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSocialContextPublisher_PublishTrackingActionCompleted(t *testing.T) {
	var gotPath, gotMethod string
	var gotBody map[string]interface{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		require.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	publisher := NewSocialContextPublisher(sharedaws.NewLambdaClientWithHTTP(server.Client(), false), server.URL)
	evt := event.NewTrackingActionCompleted(
		valueobject.NewUserId("user-1"),
		event.ActivityTypeAddedToList,
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		"Series Title",
		map[string]interface{}{"status": "WANT_TO_WATCH", "listName": "Quero assistir"},
	)

	err := publisher.PublishTrackingActionCompleted(context.Background(), evt)

	require.NoError(t, err)
	assert.Equal(t, "/internal/events/tracking-action-completed", gotPath)
	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, "user-1", gotBody["userId"])
	assert.Equal(t, "ADDED_TO_LIST", gotBody["activityType"])
	assert.Equal(t, "media-1", gotBody["mediaId"])
	assert.Equal(t, "SERIES", gotBody["mediaType"])
	assert.Equal(t, "Series Title", gotBody["mediaTitle"])
	assert.Equal(t, evt.EventId(), gotBody["eventId"])
	assert.Equal(t, evt.OccurredOn().Format(time.RFC3339Nano), gotBody["occurredAt"])
	metadata, ok := gotBody["metadata"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "WANT_TO_WATCH", metadata["status"])
	assert.Equal(t, "Quero assistir", metadata["listName"])
}

func TestSocialContextPublisher_NoopsWhenUnconfigured(t *testing.T) {
	evt := event.NewTrackingActionCompleted(valueobject.NewUserId("user-1"), event.ActivityTypeCompleted, valueobject.NewMediaId("media-1"), valueobject.MediaTypeSeries, "Series", nil)
	var nilPublisher *SocialContextPublisher
	assert.NoError(t, nilPublisher.PublishTrackingActionCompleted(context.Background(), evt))
	assert.NoError(t, NewSocialContextPublisher(nil, "http://social").PublishTrackingActionCompleted(context.Background(), evt))
	assert.NoError(t, NewSocialContextPublisher(sharedaws.NewLambdaClientWithHTTP(http.DefaultClient, false), "").PublishTrackingActionCompleted(context.Background(), evt))
	assert.NoError(t, NewSocialContextPublisher(sharedaws.NewLambdaClientWithHTTP(http.DefaultClient, false), "http://social").PublishTrackingActionCompleted(context.Background(), nil))
}

func TestSocialContextPublisher_ReturnsMarshalError(t *testing.T) {
	publisher := NewSocialContextPublisher(sharedaws.NewLambdaClientWithHTTP(http.DefaultClient, false), "http://social")
	evt := event.NewTrackingActionCompleted(valueobject.NewUserId("user-1"), event.ActivityTypeCompleted, valueobject.NewMediaId("media-1"), valueobject.MediaTypeSeries, "Series", map[string]interface{}{"bad": make(chan int)})

	err := publisher.PublishTrackingActionCompleted(context.Background(), evt)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "marshal tracking action")
}

func TestSocialContextPublisher_ReturnsInvokeError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	defer server.Close()

	publisher := NewSocialContextPublisher(sharedaws.NewLambdaClientWithHTTP(server.Client(), false), server.URL)
	evt := event.NewTrackingActionCompleted(valueobject.NewUserId("user-1"), event.ActivityTypeCompleted, valueobject.NewMediaId("media-1"), valueobject.MediaTypeSeries, "Series", nil)

	err := publisher.PublishTrackingActionCompleted(context.Background(), evt)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "publish tracking action to social-context")
}
