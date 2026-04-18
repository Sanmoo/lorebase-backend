package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

func TestNewTrackedSeries_ValidInput(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	status := domain.TrackingStatusWantToWatch

	trackedSeries, err := NewTrackedSeries(trackingId, userId, seriesId, status)

	assert.NoError(t, err)
	assert.NotNil(t, trackedSeries)
	assert.Equal(t, "tracking-123", trackedSeries.TrackingId.String())
	assert.Equal(t, "user-456", trackedSeries.UserId.String())
	assert.Equal(t, "series-789", trackedSeries.SeriesId.String())
	assert.Equal(t, domain.TrackingStatusWantToWatch, trackedSeries.Status)
	assert.NotNil(t, trackedSeries.SeasonRatings)
	assert.Empty(t, trackedSeries.SeasonRatings)
	assert.Nil(t, trackedSeries.SeriesRating)
	assert.Empty(t, trackedSeries.SeriesReview)
	assert.False(t, trackedSeries.AddedAt.IsZero())
	assert.False(t, trackedSeries.LastUpdated.IsZero())
}

func TestNewTrackedSeries_AllValidStatuses(t *testing.T) {
	statuses := []domain.TrackingStatus{
		domain.TrackingStatusWantToWatch,
		domain.TrackingStatusWatching,
		domain.TrackingStatusCompleted,
		domain.TrackingStatusDropped,
	}

	for _, status := range statuses {
		t.Run(string(status), func(t *testing.T) {
			trackingId := valueobject.NewTrackingId("tracking-123")
			userId := valueobject.NewUserId("user-456")
			seriesId := valueobject.NewSeriesId("series-789")

			trackedSeries, err := NewTrackedSeries(trackingId, userId, seriesId, status)

			assert.NoError(t, err)
			assert.Equal(t, status, trackedSeries.Status)
		})
	}
}

func TestNewTrackedSeries_InvalidStatus(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	invalidStatus := domain.TrackingStatus("INVALID_STATUS")

	trackedSeries, err := NewTrackedSeries(trackingId, userId, seriesId, invalidStatus)

	assert.Error(t, err)
	assert.Nil(t, trackedSeries)
	assert.Contains(t, err.Error(), "status")
	assert.Contains(t, err.Error(), "invalid")
}

func TestTrackedSeries_UpdateStatus_ValidStatus(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	status := domain.TrackingStatusWantToWatch

	trackedSeries, _ := NewTrackedSeries(trackingId, userId, seriesId, status)
	originalUpdated := trackedSeries.LastUpdated

	err := trackedSeries.UpdateStatus(domain.TrackingStatusWatching)

	assert.NoError(t, err)
	assert.Equal(t, domain.TrackingStatusWatching, trackedSeries.Status)
	assert.True(t, trackedSeries.LastUpdated.After(originalUpdated) || trackedSeries.LastUpdated.Equal(originalUpdated))
}

func TestTrackedSeries_UpdateStatus_InvalidStatus(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	status := domain.TrackingStatusWantToWatch

	trackedSeries, _ := NewTrackedSeries(trackingId, userId, seriesId, status)
	originalStatus := trackedSeries.Status

	err := trackedSeries.UpdateStatus(domain.TrackingStatus("INVALID"))

	assert.Error(t, err)
	assert.Equal(t, originalStatus, trackedSeries.Status)
	assert.Contains(t, err.Error(), "invalid tracking status")
}

func TestTrackedSeries_UpdateRating_ValidRating(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	status := domain.TrackingStatusWantToWatch

	trackedSeries, _ := NewTrackedSeries(trackingId, userId, seriesId, status)
	originalUpdated := trackedSeries.LastUpdated

	rating := 8
	err := trackedSeries.UpdateRating(rating)

	assert.NoError(t, err)
	assert.NotNil(t, trackedSeries.SeriesRating)
	assert.Equal(t, 8, *trackedSeries.SeriesRating)
	assert.True(t, trackedSeries.LastUpdated.After(originalUpdated) || trackedSeries.LastUpdated.Equal(originalUpdated))
}

func TestTrackedSeries_UpdateRating_BoundaryValues(t *testing.T) {
	testCases := []struct {
		name   string
		rating int
		valid  bool
	}{
		{"minimum valid", 1, true},
		{"maximum valid", 10, true},
		{"zero", 0, false},
		{"negative", -1, false},
		{"eleven", 11, false},
		{"hundred", 100, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			trackingId := valueobject.NewTrackingId("tracking-123")
			userId := valueobject.NewUserId("user-456")
			seriesId := valueobject.NewSeriesId("series-789")
			status := domain.TrackingStatusWantToWatch

			trackedSeries, _ := NewTrackedSeries(trackingId, userId, seriesId, status)

			err := trackedSeries.UpdateRating(tc.rating)

			if tc.valid {
				assert.NoError(t, err)
				assert.Equal(t, tc.rating, *trackedSeries.SeriesRating)
			} else {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "rating")
			}
		})
	}
}

func TestTrackedSeries_UpdateReview(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	status := domain.TrackingStatusWantToWatch

	trackedSeries, _ := NewTrackedSeries(trackingId, userId, seriesId, status)
	originalUpdated := trackedSeries.LastUpdated

	review := "This is an amazing series! Highly recommended."
	trackedSeries.UpdateReview(review)

	assert.Equal(t, review, trackedSeries.SeriesReview)
	assert.True(t, trackedSeries.LastUpdated.After(originalUpdated) || trackedSeries.LastUpdated.Equal(originalUpdated))
}

func TestTrackedSeries_UpdateReview_EmptyString(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	status := domain.TrackingStatusWantToWatch

	trackedSeries, _ := NewTrackedSeries(trackingId, userId, seriesId, status)

	trackedSeries.UpdateReview("")

	assert.Equal(t, "", trackedSeries.SeriesReview)
}

func TestTrackedSeries_AddSeasonRating_NewRating(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	status := domain.TrackingStatusWantToWatch

	trackedSeries, _ := NewTrackedSeries(trackingId, userId, seriesId, status)

	seasonRating, _ := valueobject.NewSeasonRating(1, 8)
	trackedSeries.AddSeasonRating(*seasonRating)

	assert.Len(t, trackedSeries.SeasonRatings, 1)
	assert.Equal(t, 1, trackedSeries.SeasonRatings[0].SeasonNumber)
	assert.Equal(t, 8, trackedSeries.SeasonRatings[0].Rating)
}

func TestTrackedSeries_AddSeasonRating_ReplaceExisting(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	status := domain.TrackingStatusWantToWatch

	trackedSeries, _ := NewTrackedSeries(trackingId, userId, seriesId, status)

	// Add initial rating for season 1
	seasonRating1, _ := valueobject.NewSeasonRating(1, 7)
	trackedSeries.AddSeasonRating(*seasonRating1)

	// Update rating for season 1
	seasonRating2, _ := valueobject.NewSeasonRating(1, 9)
	trackedSeries.AddSeasonRating(*seasonRating2)

	assert.Len(t, trackedSeries.SeasonRatings, 1)
	assert.Equal(t, 1, trackedSeries.SeasonRatings[0].SeasonNumber)
	assert.Equal(t, 9, trackedSeries.SeasonRatings[0].Rating)
}

func TestTrackedSeries_AddSeasonRating_MultipleSeasons(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	status := domain.TrackingStatusWantToWatch

	trackedSeries, _ := NewTrackedSeries(trackingId, userId, seriesId, status)

	// Add ratings for multiple seasons
	season1, _ := valueobject.NewSeasonRating(1, 8)
	season2, _ := valueobject.NewSeasonRating(2, 9)
	season3, _ := valueobject.NewSeasonRating(3, 7)

	trackedSeries.AddSeasonRating(*season1)
	trackedSeries.AddSeasonRating(*season2)
	trackedSeries.AddSeasonRating(*season3)

	assert.Len(t, trackedSeries.SeasonRatings, 3)
}

func TestTrackedSeries_AddSeasonRating_UpdatesTimestamp(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	status := domain.TrackingStatusWantToWatch

	trackedSeries, _ := NewTrackedSeries(trackingId, userId, seriesId, status)
	originalUpdated := trackedSeries.LastUpdated

	seasonRating, _ := valueobject.NewSeasonRating(1, 8)
	trackedSeries.AddSeasonRating(*seasonRating)

	assert.True(t, trackedSeries.LastUpdated.After(originalUpdated) || trackedSeries.LastUpdated.Equal(originalUpdated))
}

func TestTrackedSeries_MultipleOperations(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	seriesId := valueobject.NewSeriesId("series-789")
	status := domain.TrackingStatusWantToWatch

	trackedSeries, err := NewTrackedSeries(trackingId, userId, seriesId, status)
	assert.NoError(t, err)

	// Update status
	err = trackedSeries.UpdateStatus(domain.TrackingStatusWatching)
	assert.NoError(t, err)
	assert.Equal(t, domain.TrackingStatusWatching, trackedSeries.Status)

	// Add series rating
	err = trackedSeries.UpdateRating(9)
	assert.NoError(t, err)
	assert.Equal(t, 9, *trackedSeries.SeriesRating)

	// Add review
	trackedSeries.UpdateReview("Great series!")
	assert.Equal(t, "Great series!", trackedSeries.SeriesReview)

	// Add season ratings
	season1, _ := valueobject.NewSeasonRating(1, 8)
	season2, _ := valueobject.NewSeasonRating(2, 9)
	trackedSeries.AddSeasonRating(*season1)
	trackedSeries.AddSeasonRating(*season2)

	assert.Len(t, trackedSeries.SeasonRatings, 2)

	// Complete watching
	err = trackedSeries.UpdateStatus(domain.TrackingStatusCompleted)
	assert.NoError(t, err)
	assert.Equal(t, domain.TrackingStatusCompleted, trackedSeries.Status)
}
