package aggregate

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/event"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

func createTrackedMedia(t *testing.T, trackingId, userId, mediaId string, mediaType valueobject.MediaType, status domain.TrackingStatus) entity.TrackedMedia {
	t.Helper()
	tm := entity.NewTrackedMedia(
		valueobject.NewTrackingId(trackingId),
		valueobject.NewUserId(userId),
		valueobject.NewMediaId(mediaId),
		mediaType,
		status,
	)
	return *tm
}

func TestMapTrackingStatusToActivityType_InvalidStatus(t *testing.T) {
	result := mapTrackingStatusToActivityType(domain.TrackingStatus("INVALID"))
	assert.Equal(t, event.ActivityTypeAddedToList, result)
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

func TestDomainEvents_EmptyInitially(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	assert.Empty(t, agg.DomainEvents())
}

func TestStartTracking_ProducesDomainEvent(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	tm := agg.StartTracking(
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWatching,
		"Test Series",
	)

	assert.NotNil(t, tm)
	assert.Equal(t, 1, agg.GetTrackingCount())

	events := agg.DomainEvents()
	assert.Len(t, events, 1)

	evt, ok := events[0].(*event.TrackingActionCompleted)
	assert.True(t, ok)
	assert.Equal(t, userId, evt.UserId)
	assert.Equal(t, event.ActivityTypeStartedWatching, evt.ActivityType)
	assert.Equal(t, valueobject.NewMediaId("media-1"), evt.MediaId)
	assert.Equal(t, valueobject.MediaTypeSeries, evt.MediaType)
	assert.Equal(t, "Test Series", evt.MediaTitle)
	assert.Equal(t, "WATCHING", evt.Metadata["status"])
}

func TestStartTracking_AddedToListIncludesListNameMetadata(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.StartTracking(
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWantToWatch,
		"Test Series",
	)

	events := agg.DomainEvents()
	assert.Len(t, events, 1)
	evt, ok := events[0].(*event.TrackingActionCompleted)
	assert.True(t, ok)
	assert.Equal(t, event.ActivityTypeAddedToList, evt.ActivityType)
	assert.Equal(t, "WANT_TO_WATCH", evt.Metadata["status"])
	assert.Equal(t, "Quero assistir", evt.Metadata["listName"])
}

func TestStartTracking_AllStatuses(t *testing.T) {
	statuses := []struct {
		status       domain.TrackingStatus
		expectedType event.ActivityType
	}{
		{domain.TrackingStatusWantToWatch, event.ActivityTypeAddedToList},
		{domain.TrackingStatusWatching, event.ActivityTypeStartedWatching},
		{domain.TrackingStatusCompleted, event.ActivityTypeCompleted},
		{domain.TrackingStatusDropped, event.ActivityTypeDropped},
	}

	for _, s := range statuses {
		t.Run(string(s.status), func(t *testing.T) {
			userId := valueobject.NewUserId("user-123")
			agg := NewUserMediaTracking(userId)

			agg.StartTracking(
				valueobject.NewMediaId("media-1"),
				valueobject.MediaTypeSeries,
				s.status,
				"Test",
			)

			events := agg.DomainEvents()
			assert.Len(t, events, 1)
			evt, ok := events[0].(*event.TrackingActionCompleted)
			assert.True(t, ok)
			assert.Equal(t, s.expectedType, evt.ActivityType)
		})
	}
}

func TestStartTracking_BookWantToRead_EmitsAddedToListWithListName(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.StartTracking(
		valueobject.NewMediaId("book-1"),
		valueobject.MediaTypeBook,
		domain.TrackingStatusWantToRead,
		"Test Book",
	)

	events := agg.DomainEvents()
	assert.Len(t, events, 1)
	evt, ok := events[0].(*event.TrackingActionCompleted)
	assert.True(t, ok)
	assert.Equal(t, event.ActivityTypeAddedToList, evt.ActivityType)
	assert.Equal(t, valueobject.MediaTypeBook, evt.MediaType)
	assert.Equal(t, "WANT_TO_READ", evt.Metadata["status"])
	assert.Equal(t, "Quero ler", evt.Metadata["listName"])
}

func TestStartTracking_BookReading_EmitsStartedReading(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.StartTracking(
		valueobject.NewMediaId("book-1"),
		valueobject.MediaTypeBook,
		domain.TrackingStatusReading,
		"Test Book",
	)

	events := agg.DomainEvents()
	assert.Len(t, events, 1)
	evt, ok := events[0].(*event.TrackingActionCompleted)
	assert.True(t, ok)
	assert.Equal(t, event.ActivityTypeStartedReading, evt.ActivityType)
	assert.Equal(t, "READING", evt.Metadata["status"])
}

func TestUpdateStatus_BookReading_EmitsStartedReading(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.StartTracking(
		valueobject.NewMediaId("book-1"),
		valueobject.MediaTypeBook,
		domain.TrackingStatusWantToRead,
		"Test Book",
	)

	err := agg.UpdateStatus(valueobject.NewMediaId("book-1"), domain.TrackingStatusReading, "Test Book")
	assert.NoError(t, err)

	events := agg.DomainEvents()
	assert.Len(t, events, 2)
	evt, ok := events[1].(*event.TrackingActionCompleted)
	assert.True(t, ok)
	assert.Equal(t, event.ActivityTypeStartedReading, evt.ActivityType)
	assert.Equal(t, "READING", evt.Metadata["status"])
}

func TestUpdateStatus_ProducesDomainEvent(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.StartTracking(
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWatching,
		"Test Series",
	)
	assert.Len(t, agg.DomainEvents(), 1) // event from StartTracking

	err := agg.UpdateStatus(valueobject.NewMediaId("media-1"), domain.TrackingStatusCompleted, "Test Series")
	assert.NoError(t, err)

	events := agg.DomainEvents()
	assert.Len(t, events, 2)

	evt, ok := events[1].(*event.TrackingActionCompleted)
	assert.True(t, ok)
	assert.Equal(t, event.ActivityTypeCompleted, evt.ActivityType)
	assert.Equal(t, "COMPLETED", evt.Metadata["status"])
}

func TestUpdateStatus_AddedToListIncludesListNameMetadata(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.StartTracking(
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWatching,
		"Test Series",
	)

	err := agg.UpdateStatus(valueobject.NewMediaId("media-1"), domain.TrackingStatusWantToWatch, "Test Series")
	assert.NoError(t, err)

	events := agg.DomainEvents()
	assert.Len(t, events, 2)
	evt, ok := events[1].(*event.TrackingActionCompleted)
	assert.True(t, ok)
	assert.Equal(t, event.ActivityTypeAddedToList, evt.ActivityType)
	assert.Equal(t, "WANT_TO_WATCH", evt.Metadata["status"])
	assert.Equal(t, "Quero assistir", evt.Metadata["listName"])
}

func TestUpdateStatus_NotFound(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	err := agg.UpdateStatus(valueobject.NewMediaId("nonexistent"), domain.TrackingStatusCompleted, "Test")
	assert.Error(t, err)
	assert.Empty(t, agg.DomainEvents())
}

func TestUpdateStatus_InvalidStatus(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.StartTracking(
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWatching,
		"Test Series",
	)

	err := agg.UpdateStatus(valueobject.NewMediaId("media-1"), domain.TrackingStatus("INVALID"), "Test")
	assert.Error(t, err)
	assert.Len(t, agg.DomainEvents(), 1) // only the StartTracking event
}

func TestRateMedia_ProducesDomainEvent(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.StartTracking(
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWatching,
		"Test Series",
	)

	err := agg.RateMedia(valueobject.NewMediaId("media-1"), 8, "Test Series")
	assert.NoError(t, err)

	events := agg.DomainEvents()
	assert.Len(t, events, 2)

	evt, ok := events[1].(*event.TrackingActionCompleted)
	assert.True(t, ok)
	assert.Equal(t, event.ActivityTypeRated, evt.ActivityType)
	assert.Equal(t, 8, evt.Metadata["rating"])
}

func TestRateMedia_NotFound(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	err := agg.RateMedia(valueobject.NewMediaId("nonexistent"), 8, "Test")
	assert.Error(t, err)
	assert.Empty(t, agg.DomainEvents())
}

func TestReviewMedia_ProducesDomainEvent(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.StartTracking(
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWatching,
		"Test Series",
	)

	agg.ReviewMedia(valueobject.NewMediaId("media-1"), "Great series!", "Test Series")

	events := agg.DomainEvents()
	assert.Len(t, events, 2)

	evt, ok := events[1].(*event.TrackingActionCompleted)
	assert.True(t, ok)
	assert.Equal(t, event.ActivityTypeReviewed, evt.ActivityType)
	assert.Equal(t, "Great series!", evt.Metadata["review"])
}

func TestAddSeasonRating_ProducesDomainEvent(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.StartTracking(
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWatching,
		"Test Series",
	)

	sr, _ := valueobject.NewSeasonRating(1, 8)
	agg.AddSeasonRating(valueobject.NewMediaId("media-1"), *sr, "Test Series")

	events := agg.DomainEvents()
	assert.Len(t, events, 2)

	evt, ok := events[1].(*event.TrackingActionCompleted)
	assert.True(t, ok)
	assert.Equal(t, event.ActivityTypeRated, evt.ActivityType)
	assert.Equal(t, 1, evt.Metadata["seasonNumber"])
	assert.Equal(t, 8, evt.Metadata["rating"])
}

func TestMultipleCommands_AccumulatesEvents(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	// Start tracking
	agg.StartTracking(
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWantToWatch,
		"Test Series",
	)

	// Update status
	assert.NoError(t, agg.UpdateStatus(valueobject.NewMediaId("media-1"), domain.TrackingStatusWatching, "Test Series"))

	// Rate
	assert.NoError(t, agg.RateMedia(valueobject.NewMediaId("media-1"), 9, "Test Series"))

	// Review
	agg.ReviewMedia(valueobject.NewMediaId("media-1"), "Amazing!", "Test Series")

	events := agg.DomainEvents()
	assert.Len(t, events, 4)
	assert.Equal(t, event.ActivityTypeAddedToList, events[0].(*event.TrackingActionCompleted).ActivityType)
	assert.Equal(t, event.ActivityTypeStartedWatching, events[1].(*event.TrackingActionCompleted).ActivityType)
	assert.Equal(t, event.ActivityTypeRated, events[2].(*event.TrackingActionCompleted).ActivityType)
	assert.Equal(t, event.ActivityTypeReviewed, events[3].(*event.TrackingActionCompleted).ActivityType)
}

func TestDomainEvents_NotExported(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	// Verify the domainEvents field is not accessible from outside the package
	// by checking that DomainEvents() returns a copy/slice (empty)
	assert.Empty(t, agg.DomainEvents())

	// Start tracking to produce events
	agg.StartTracking(
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWatching,
		"Test",
	)

	// Verify events are accessible via DomainEvents()
	assert.Len(t, agg.DomainEvents(), 1)
}

func TestStartTracking_MultipleMedia_ProducesEvents(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.StartTracking(
		valueobject.NewMediaId("media-1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWantToWatch,
		"Series 1",
	)

	agg.StartTracking(
		valueobject.NewMediaId("media-2"),
		valueobject.MediaTypeMovie,
		domain.TrackingStatusWatching,
		"Movie 1",
	)

	events := agg.DomainEvents()
	assert.Len(t, events, 2)
	assert.Equal(t, "media-1", events[0].(*event.TrackingActionCompleted).MediaId.String())
	assert.Equal(t, "media-2", events[1].(*event.TrackingActionCompleted).MediaId.String())
}

func TestReviewMedia_MissingMediaNoOp(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	// Should not panic and should not produce events
	agg.ReviewMedia(valueobject.NewMediaId("missing"), "review", "title")
	assert.Empty(t, agg.DomainEvents())
}

func TestAddSeasonRating_MissingMediaNoOp(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	sr, _ := valueobject.NewSeasonRating(1, 8)
	// Should not panic and should not produce events
	agg.AddSeasonRating(valueobject.NewMediaId("missing"), *sr, "title")
	assert.Empty(t, agg.DomainEvents())
}

func TestAddTracking_DoesNotProduceEvent(t *testing.T) {
	// AddTracking is a low-level method that should NOT produce domain events
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)

	agg.AddTracking(createTrackedMedia(t, "track-1", "user-123", "media-1", valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch))

	assert.Empty(t, agg.DomainEvents())
}

func TestUpdateGameFields_AppliesPlatformAndHours(t *testing.T) {
	userId := valueobject.NewUserId("user-123")
	agg := NewUserMediaTracking(userId)
	agg.AddTracking(createTrackedMedia(t, "track-1", "user-123", "game-1", valueobject.MediaTypeGame, domain.TrackingStatusPlaying))
	platform := "PC"
	hours := 33.5

	err := agg.UpdateGameFields(valueobject.NewMediaId("game-1"), &platform, &hours, "Test Game")

	assert.NoError(t, err)
	found := agg.GetTrackingByMediaId(valueobject.NewMediaId("game-1"))
	assert.Equal(t, "PC", found.SelectedPlatform)
	assert.NotNil(t, found.HoursPlayed)
	assert.Equal(t, 33.5, *found.HoursPlayed)
	assert.Len(t, agg.DomainEvents(), 1)
	assert.Equal(t, event.ActivityTypeReviewed, agg.DomainEvents()[0].(*event.TrackingActionCompleted).ActivityType)
}

func TestUpdateGameFields_RejectsNonGameMediaType(t *testing.T) {
	agg := NewUserMediaTracking(valueobject.NewUserId("user-123"))
	agg.AddTracking(createTrackedMedia(t, "track-1", "user-123", "series-1", valueobject.MediaTypeSeries, domain.TrackingStatusWatching))
	platform := "PC"

	err := agg.UpdateGameFields(valueobject.NewMediaId("series-1"), &platform, nil, "Test Series")

	assert.ErrorIs(t, err, domain.ErrInvalidMediaType)
	assert.Empty(t, agg.DomainEvents())
}

func TestUpdateGameFields_NilPointersAreNoOps(t *testing.T) {
	agg := NewUserMediaTracking(valueobject.NewUserId("user-123"))
	media := createTrackedMedia(t, "track-1", "user-123", "game-1", valueobject.MediaTypeGame, domain.TrackingStatusPlaying)
	media.SelectedPlatform = "PS5"
	hours := 10.0
	media.HoursPlayed = &hours
	agg.AddTracking(media)

	err := agg.UpdateGameFields(valueobject.NewMediaId("game-1"), nil, nil, "Test Game")

	assert.NoError(t, err)
	found := agg.GetTrackingByMediaId(valueobject.NewMediaId("game-1"))
	assert.Equal(t, "PS5", found.SelectedPlatform)
	assert.Equal(t, 10.0, *found.HoursPlayed)
}

func TestGameStatusMappings(t *testing.T) {
	assert.Equal(t, event.ActivityTypeStartedPlaying, mapTrackingStatusToActivityType(domain.TrackingStatusPlaying))
	assert.Equal(t, event.ActivityTypeAddedToList, mapTrackingStatusToActivityType(domain.TrackingStatusWantToPlay))
	assert.Equal(t, "Quero jogar", metadataForTrackingStatus(domain.TrackingStatusWantToPlay)["listName"])
}

func TestUpdateGameFields_NotFound(t *testing.T) {
	agg := NewUserMediaTracking(valueobject.NewUserId("user-123"))
	err := agg.UpdateGameFields(valueobject.NewMediaId("missing"), nil, nil, "Missing")
	assert.ErrorIs(t, err, domain.ErrTrackingNotFound)
}

func TestUpdateGameFields_RejectsNegativeHours(t *testing.T) {
	agg := NewUserMediaTracking(valueobject.NewUserId("user-123"))
	agg.AddTracking(createTrackedMedia(t, "track-1", "user-123", "game-1", valueobject.MediaTypeGame, domain.TrackingStatusPlaying))
	hours := -1.0
	err := agg.UpdateGameFields(valueobject.NewMediaId("game-1"), nil, &hours, "Test Game")
	assert.Error(t, err)
	assert.Empty(t, agg.DomainEvents())
}
