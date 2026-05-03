package aggregate

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

func createTrackedSeries(t *testing.T, trackingId, userId, seriesId string, status domain.TrackingStatus) entity.TrackedSeries {
	t.Helper()
	ts, err := entity.NewTrackedSeries(
		valueobject.NewTrackingId(trackingId),
		valueobject.NewUserId(userId),
		valueobject.NewSeriesId(seriesId),
		status,
	)
	assert.NoError(t, err)
	return *ts
}

func TestNewUserSeriesTracking(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserSeriesTracking(userId)

	assert.Equal(t, userId, agg.UserId)
	assert.Empty(t, agg.Tracking)
	assert.Equal(t, 0, agg.GetTrackingCount())
}

func TestAddTracking(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserSeriesTracking(userId)

	ts := createTrackedSeries(t, "track-1", "user-123", "series-1", domain.TrackingStatusWantToWatch)
	agg.AddTracking(ts)

	assert.Equal(t, 1, agg.GetTrackingCount())
}

func TestAddTracking_Multiple(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserSeriesTracking(userId)

	agg.AddTracking(createTrackedSeries(t, "track-1", "user-123", "series-1", domain.TrackingStatusWantToWatch))
	agg.AddTracking(createTrackedSeries(t, "track-2", "user-123", "series-2", domain.TrackingStatusWatching))
	agg.AddTracking(createTrackedSeries(t, "track-3", "user-123", "series-3", domain.TrackingStatusCompleted))

	assert.Equal(t, 3, agg.GetTrackingCount())
}

func TestGetTrackingBySeriesId_Found(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserSeriesTracking(userId)

	agg.AddTracking(createTrackedSeries(t, "track-1", "user-123", "series-1", domain.TrackingStatusWantToWatch))
	agg.AddTracking(createTrackedSeries(t, "track-2", "user-123", "series-2", domain.TrackingStatusWatching))

	found := agg.GetTrackingBySeriesId(valueobject.NewSeriesId("series-2"))
	assert.NotNil(t, found)
	assert.Equal(t, "track-2", found.TrackingId.String())
	assert.Equal(t, domain.TrackingStatusWatching, found.Status)
}

func TestGetTrackingBySeriesId_NotFound(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserSeriesTracking(userId)

	agg.AddTracking(createTrackedSeries(t, "track-1", "user-123", "series-1", domain.TrackingStatusWantToWatch))

	found := agg.GetTrackingBySeriesId(valueobject.NewSeriesId("nonexistent"))
	assert.Nil(t, found)
}

func TestGetTrackingById_Found(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserSeriesTracking(userId)

	agg.AddTracking(createTrackedSeries(t, "track-1", "user-123", "series-1", domain.TrackingStatusWantToWatch))
	agg.AddTracking(createTrackedSeries(t, "track-2", "user-123", "series-2", domain.TrackingStatusWatching))

	found := agg.GetTrackingById(valueobject.NewTrackingId("track-1"))
	assert.NotNil(t, found)
	assert.Equal(t, "series-1", found.SeriesId.String())
	assert.Equal(t, domain.TrackingStatusWantToWatch, found.Status)
}

func TestGetTrackingById_NotFound(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserSeriesTracking(userId)

	agg.AddTracking(createTrackedSeries(t, "track-1", "user-123", "series-1", domain.TrackingStatusWantToWatch))

	found := agg.GetTrackingById(valueobject.NewTrackingId("nonexistent"))
	assert.Nil(t, found)
}

func TestGetAllTracking_ReturnsCopy(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserSeriesTracking(userId)

	agg.AddTracking(createTrackedSeries(t, "track-1", "user-123", "series-1", domain.TrackingStatusWantToWatch))
	agg.AddTracking(createTrackedSeries(t, "track-2", "user-123", "series-2", domain.TrackingStatusWatching))

	allTracking := agg.GetAllTracking()
	assert.Len(t, allTracking, 2)

	allTracking[0].Status = domain.TrackingStatusCompleted
	assert.Equal(t, domain.TrackingStatusWantToWatch, agg.Tracking[0].Status)
}

func TestGetAllTracking_Empty(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserSeriesTracking(userId)

	allTracking := agg.GetAllTracking()
	assert.Empty(t, allTracking)
}

func TestGetTrackingCount_Empty(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserSeriesTracking(userId)

	assert.Equal(t, 0, agg.GetTrackingCount())
}

func TestGetTrackingCount_AfterAdding(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserSeriesTracking(userId)

	agg.AddTracking(createTrackedSeries(t, "track-1", "user-123", "series-1", domain.TrackingStatusWantToWatch))
	assert.Equal(t, 1, agg.GetTrackingCount())

	agg.AddTracking(createTrackedSeries(t, "track-2", "user-123", "series-2", domain.TrackingStatusWatching))
	assert.Equal(t, 2, agg.GetTrackingCount())
}
