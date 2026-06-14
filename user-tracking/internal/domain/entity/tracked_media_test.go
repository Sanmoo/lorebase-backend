package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

func TestNewTrackedMedia_ValidInput(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	mediaId := valueobject.NewMediaId("media-789")
	mediaType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWantToWatch

	trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)

	assert.NotNil(t, trackedMedia)
	assert.Equal(t, "tracking-123", trackedMedia.TrackingId.String())
	assert.Equal(t, "user-456", trackedMedia.UserId.String())
	assert.Equal(t, "media-789", trackedMedia.MediaId.String())
	assert.Equal(t, valueobject.MediaTypeSeries, trackedMedia.MediaType)
	assert.Equal(t, domain.TrackingStatusWantToWatch, trackedMedia.Status)
	assert.NotNil(t, trackedMedia.SeasonRatings)
	assert.Empty(t, trackedMedia.SeasonRatings)
	assert.Nil(t, trackedMedia.Rating)
	assert.Empty(t, trackedMedia.Review)
	assert.False(t, trackedMedia.AddedAt.IsZero())
	assert.False(t, trackedMedia.LastUpdated.IsZero())
}

func TestNewTrackedMedia_AllValidStatuses(t *testing.T) {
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
			mediaId := valueobject.NewMediaId("media-789")
			mediaType := valueobject.MediaTypeSeries

			trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)

			assert.Equal(t, status, trackedMedia.Status)
		})
	}
}

func TestNewTrackedMedia_ValidMediaTypes(t *testing.T) {
	mediaTypes := []valueobject.MediaType{
		valueobject.MediaTypeSeries,
		valueobject.MediaTypeMovie,
	}

	for _, mt := range mediaTypes {
		t.Run(mt.String(), func(t *testing.T) {
			trackingId := valueobject.NewTrackingId("tracking-123")
			userId := valueobject.NewUserId("user-456")
			mediaId := valueobject.NewMediaId("media-789")
			status := domain.TrackingStatusWantToWatch

			trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mt, status)

			assert.Equal(t, mt, trackedMedia.MediaType)
		})
	}
}

func TestTrackedMedia_UpdateStatus_ValidStatus(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	mediaId := valueobject.NewMediaId("media-789")
	mediaType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWantToWatch

	trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)
	originalUpdated := trackedMedia.LastUpdated

	err := trackedMedia.UpdateStatus(domain.TrackingStatusWatching)

	assert.NoError(t, err)
	assert.Equal(t, domain.TrackingStatusWatching, trackedMedia.Status)
	assert.True(t, trackedMedia.LastUpdated.After(originalUpdated) || trackedMedia.LastUpdated.Equal(originalUpdated))
}

func TestTrackedMedia_UpdateStatus_InvalidStatus(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	mediaId := valueobject.NewMediaId("media-789")
	mediaType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWantToWatch

	trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)
	originalStatus := trackedMedia.Status

	err := trackedMedia.UpdateStatus(domain.TrackingStatus("INVALID"))

	assert.Error(t, err)
	assert.Equal(t, originalStatus, trackedMedia.Status)
	assert.Contains(t, err.Error(), "invalid tracking status")
}

func TestTrackedMedia_UpdateRating_ValidRating(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	mediaId := valueobject.NewMediaId("media-789")
	mediaType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWantToWatch

	trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)
	originalUpdated := trackedMedia.LastUpdated

	rating := 8
	err := trackedMedia.UpdateRating(rating)

	assert.NoError(t, err)
	assert.NotNil(t, trackedMedia.Rating)
	assert.Equal(t, 8, *trackedMedia.Rating)
	assert.True(t, trackedMedia.LastUpdated.After(originalUpdated) || trackedMedia.LastUpdated.Equal(originalUpdated))
}

func TestTrackedMedia_UpdateRating_BoundaryValues(t *testing.T) {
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
			mediaId := valueobject.NewMediaId("media-789")
			mediaType := valueobject.MediaTypeSeries
			status := domain.TrackingStatusWantToWatch

			trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)

			err := trackedMedia.UpdateRating(tc.rating)

			if tc.valid {
				assert.NoError(t, err)
				assert.Equal(t, tc.rating, *trackedMedia.Rating)
			} else {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "rating")
			}
		})
	}
}

func TestTrackedMedia_UpdateReview(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	mediaId := valueobject.NewMediaId("media-789")
	mediaType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWantToWatch

	trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)
	originalUpdated := trackedMedia.LastUpdated

	review := "This is an amazing series! Highly recommended."
	trackedMedia.UpdateReview(review)

	assert.Equal(t, review, trackedMedia.Review)
	assert.True(t, trackedMedia.LastUpdated.After(originalUpdated) || trackedMedia.LastUpdated.Equal(originalUpdated))
}

func TestTrackedMedia_UpdateReview_EmptyString(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	mediaId := valueobject.NewMediaId("media-789")
	mediaType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWantToWatch

	trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)

	trackedMedia.UpdateReview("")

	assert.Equal(t, "", trackedMedia.Review)
}

func TestTrackedMedia_AddSeasonRating_NewRating(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	mediaId := valueobject.NewMediaId("media-789")
	mediaType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWantToWatch

	trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)

	seasonRating, _ := valueobject.NewSeasonRating(1, 8)
	trackedMedia.AddSeasonRating(*seasonRating)

	assert.Len(t, trackedMedia.SeasonRatings, 1)
	assert.Equal(t, 1, trackedMedia.SeasonRatings[0].SeasonNumber)
	assert.Equal(t, 8, trackedMedia.SeasonRatings[0].Rating)
}

func TestTrackedMedia_AddSeasonRating_ReplaceExisting(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	mediaId := valueobject.NewMediaId("media-789")
	mediaType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWantToWatch

	trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)

	seasonRating1, _ := valueobject.NewSeasonRating(1, 7)
	trackedMedia.AddSeasonRating(*seasonRating1)

	seasonRating2, _ := valueobject.NewSeasonRating(1, 9)
	trackedMedia.AddSeasonRating(*seasonRating2)

	assert.Len(t, trackedMedia.SeasonRatings, 1)
	assert.Equal(t, 1, trackedMedia.SeasonRatings[0].SeasonNumber)
	assert.Equal(t, 9, trackedMedia.SeasonRatings[0].Rating)
}

func TestTrackedMedia_AddSeasonRating_MultipleSeasons(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	mediaId := valueobject.NewMediaId("media-789")
	mediaType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWantToWatch

	trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)

	season1, _ := valueobject.NewSeasonRating(1, 8)
	season2, _ := valueobject.NewSeasonRating(2, 9)
	season3, _ := valueobject.NewSeasonRating(3, 7)

	trackedMedia.AddSeasonRating(*season1)
	trackedMedia.AddSeasonRating(*season2)
	trackedMedia.AddSeasonRating(*season3)

	assert.Len(t, trackedMedia.SeasonRatings, 3)
}

func TestTrackedMedia_AddSeasonRating_UpdatesTimestamp(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	mediaId := valueobject.NewMediaId("media-789")
	mediaType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWantToWatch

	trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)
	originalUpdated := trackedMedia.LastUpdated

	seasonRating, _ := valueobject.NewSeasonRating(1, 8)
	trackedMedia.AddSeasonRating(*seasonRating)

	assert.True(t, trackedMedia.LastUpdated.After(originalUpdated) || trackedMedia.LastUpdated.Equal(originalUpdated))
}

func TestTrackedMedia_MultipleOperations(t *testing.T) {
	trackingId := valueobject.NewTrackingId("tracking-123")
	userId := valueobject.NewUserId("user-456")
	mediaId := valueobject.NewMediaId("media-789")
	mediaType := valueobject.MediaTypeSeries
	status := domain.TrackingStatusWantToWatch

	trackedMedia := NewTrackedMedia(trackingId, userId, mediaId, mediaType, status)

	err := trackedMedia.UpdateStatus(domain.TrackingStatusWatching)
	assert.NoError(t, err)
	assert.Equal(t, domain.TrackingStatusWatching, trackedMedia.Status)

	err = trackedMedia.UpdateRating(9)
	assert.NoError(t, err)
	assert.Equal(t, 9, *trackedMedia.Rating)

	trackedMedia.UpdateReview("Great series!")
	assert.Equal(t, "Great series!", trackedMedia.Review)

	season1, _ := valueobject.NewSeasonRating(1, 8)
	season2, _ := valueobject.NewSeasonRating(2, 9)
	trackedMedia.AddSeasonRating(*season1)
	trackedMedia.AddSeasonRating(*season2)

	assert.Len(t, trackedMedia.SeasonRatings, 2)

	err = trackedMedia.UpdateStatus(domain.TrackingStatusCompleted)
	assert.NoError(t, err)
	assert.Equal(t, domain.TrackingStatusCompleted, trackedMedia.Status)
}

func TestTrackedMedia_MediaAwareStatusPolicy(t *testing.T) {
	assert.True(t, domain.TrackingStatusWantToWatch.IsValidForMediaType(valueobject.MediaTypeSeries))
	assert.True(t, domain.TrackingStatusWatching.IsValidForMediaType(valueobject.MediaTypeSeries))
	assert.True(t, domain.TrackingStatusCompleted.IsValidForMediaType(valueobject.MediaTypeSeries))
	assert.True(t, domain.TrackingStatusDropped.IsValidForMediaType(valueobject.MediaTypeSeries))
	assert.False(t, domain.TrackingStatusWantToPlay.IsValidForMediaType(valueobject.MediaTypeSeries))
	assert.False(t, domain.TrackingStatusPlaying.IsValidForMediaType(valueobject.MediaTypeSeries))

	assert.True(t, domain.TrackingStatusWantToWatch.IsValidForMediaType(valueobject.MediaTypeMovie))
	assert.True(t, domain.TrackingStatusWatching.IsValidForMediaType(valueobject.MediaTypeMovie))
	assert.True(t, domain.TrackingStatusCompleted.IsValidForMediaType(valueobject.MediaTypeMovie))
	assert.True(t, domain.TrackingStatusDropped.IsValidForMediaType(valueobject.MediaTypeMovie))
	assert.False(t, domain.TrackingStatusWantToPlay.IsValidForMediaType(valueobject.MediaTypeMovie))
	assert.False(t, domain.TrackingStatusPlaying.IsValidForMediaType(valueobject.MediaTypeMovie))

	assert.True(t, domain.TrackingStatusWantToPlay.IsValidForMediaType(valueobject.MediaTypeGame))
	assert.True(t, domain.TrackingStatusPlaying.IsValidForMediaType(valueobject.MediaTypeGame))
	assert.True(t, domain.TrackingStatusCompleted.IsValidForMediaType(valueobject.MediaTypeGame))
	assert.True(t, domain.TrackingStatusDropped.IsValidForMediaType(valueobject.MediaTypeGame))
	assert.False(t, domain.TrackingStatusWantToWatch.IsValidForMediaType(valueobject.MediaTypeGame))
	assert.False(t, domain.TrackingStatusWatching.IsValidForMediaType(valueobject.MediaTypeGame))
}

func TestNewTrackedMedia_InitializesSelectedPlatformEmptyAndHoursPlayedNil(t *testing.T) {
	trackedMedia := NewTrackedMedia(valueobject.NewTrackingId("tracking-123"), valueobject.NewUserId("user-456"), valueobject.NewMediaId("game-789"), valueobject.MediaTypeGame, domain.TrackingStatusWantToPlay)

	assert.Empty(t, trackedMedia.SelectedPlatform)
	assert.Nil(t, trackedMedia.HoursPlayed)
}

func TestTrackedMedia_UpdateSelectedPlatform_StoresPlatform(t *testing.T) {
	trackedMedia := NewTrackedMedia(valueobject.NewTrackingId("tracking-123"), valueobject.NewUserId("user-456"), valueobject.NewMediaId("game-789"), valueobject.MediaTypeGame, domain.TrackingStatusWantToPlay)

	trackedMedia.UpdateSelectedPlatform("Nintendo Switch")

	assert.Equal(t, "Nintendo Switch", trackedMedia.SelectedPlatform)
}

func TestTrackedMedia_UpdateHoursPlayed_StoresPositiveValue(t *testing.T) {
	trackedMedia := NewTrackedMedia(valueobject.NewTrackingId("tracking-123"), valueobject.NewUserId("user-456"), valueobject.NewMediaId("game-789"), valueobject.MediaTypeGame, domain.TrackingStatusPlaying)

	err := trackedMedia.UpdateHoursPlayed(12.5)

	assert.NoError(t, err)
	assert.NotNil(t, trackedMedia.HoursPlayed)
	assert.Equal(t, 12.5, *trackedMedia.HoursPlayed)
}

func TestTrackedMedia_UpdateHoursPlayed_RejectsNegative(t *testing.T) {
	trackedMedia := NewTrackedMedia(valueobject.NewTrackingId("tracking-123"), valueobject.NewUserId("user-456"), valueobject.NewMediaId("game-789"), valueobject.MediaTypeGame, domain.TrackingStatusPlaying)

	err := trackedMedia.UpdateHoursPlayed(-0.1)

	assert.Error(t, err)
	assert.Nil(t, trackedMedia.HoursPlayed)
}
