package aggregate

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

func createTrackedMedia(t *testing.T, trackingId, userId, mediaId string, mediaType valueobject.MediaType, status domain.TrackingStatus) entity.TrackedMedia {
	t.Helper()
	tm, err := entity.NewTrackedMedia(
		valueobject.NewTrackingId(trackingId),
		valueobject.NewUserId(userId),
		valueobject.NewMediaId(mediaId),
		mediaType,
		status,
	)
	assert.NoError(t, err)
	return *tm
}

func TestNewUserMediaTracking(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	assert.Equal(t, userId, agg.UserId)
	assert.Empty(t, agg.Tracking)
	assert.Equal(t, 0, agg.GetTrackingCount())
}

func TestAddTracking(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	tm := createTrackedMedia(t, "track-1", "user-123", "media-1", valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch)
	agg.AddTracking(tm)

	assert.Equal(t, 1, agg.GetTrackingCount())
}

func TestAddTracking_Multiple(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.AddTracking(createTrackedMedia(t, "track-1", "user-123", "media-1", valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch))
	agg.AddTracking(createTrackedMedia(t, "track-2", "user-123", "media-2", valueobject.MediaTypeMovie, domain.TrackingStatusWatching))
	agg.AddTracking(createTrackedMedia(t, "track-3", "user-123", "media-3", valueobject.MediaTypeSeries, domain.TrackingStatusCompleted))

	assert.Equal(t, 3, agg.GetTrackingCount())
}

func TestGetTrackingByMediaId_Found(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.AddTracking(createTrackedMedia(t, "track-1", "user-123", "media-1", valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch))
	agg.AddTracking(createTrackedMedia(t, "track-2", "user-123", "media-2", valueobject.MediaTypeMovie, domain.TrackingStatusWatching))

	found := agg.GetTrackingByMediaId(valueobject.NewMediaId("media-2"))
	assert.NotNil(t, found)
	assert.Equal(t, "track-2", found.TrackingId.String())
	assert.Equal(t, domain.TrackingStatusWatching, found.Status)
}

func TestGetTrackingByMediaId_NotFound(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.AddTracking(createTrackedMedia(t, "track-1", "user-123", "media-1", valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch))

	found := agg.GetTrackingByMediaId(valueobject.NewMediaId("nonexistent"))
	assert.Nil(t, found)
}

func TestGetTrackingById_Found(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.AddTracking(createTrackedMedia(t, "track-1", "user-123", "media-1", valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch))
	agg.AddTracking(createTrackedMedia(t, "track-2", "user-123", "media-2", valueobject.MediaTypeMovie, domain.TrackingStatusWatching))

	found := agg.GetTrackingById(valueobject.NewTrackingId("track-1"))
	assert.NotNil(t, found)
	assert.Equal(t, "media-1", found.MediaId.String())
	assert.Equal(t, domain.TrackingStatusWantToWatch, found.Status)
}

func TestGetTrackingById_NotFound(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.AddTracking(createTrackedMedia(t, "track-1", "user-123", "media-1", valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch))

	found := agg.GetTrackingById(valueobject.NewTrackingId("nonexistent"))
	assert.Nil(t, found)
}

func TestGetAllTracking_ReturnsCopy(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.AddTracking(createTrackedMedia(t, "track-1", "user-123", "media-1", valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch))
	agg.AddTracking(createTrackedMedia(t, "track-2", "user-123", "media-2", valueobject.MediaTypeMovie, domain.TrackingStatusWatching))

	allTracking := agg.GetAllTracking()
	assert.Len(t, allTracking, 2)

	allTracking[0].Status = domain.TrackingStatusCompleted
	assert.Equal(t, domain.TrackingStatusWantToWatch, agg.Tracking[0].Status)
}

func TestGetAllTracking_Empty(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	allTracking := agg.GetAllTracking()
	assert.Empty(t, allTracking)
}

func TestGetTrackingCount_Empty(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	assert.Equal(t, 0, agg.GetTrackingCount())
}

func TestGetTrackingCount_AfterAdding(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.AddTracking(createTrackedMedia(t, "track-1", "user-123", "media-1", valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch))
	assert.Equal(t, 1, agg.GetTrackingCount())

	agg.AddTracking(createTrackedMedia(t, "track-2", "user-123", "media-2", valueobject.MediaTypeMovie, domain.TrackingStatusWatching))
	assert.Equal(t, 2, agg.GetTrackingCount())
}
