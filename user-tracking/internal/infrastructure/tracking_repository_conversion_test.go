package infrastructure

import (
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/stretchr/testify/assert"
)

func TestTrackingToRecord(t *testing.T) {
	now := time.Now().UTC()
	rating := 8

	t.Run("full data", func(t *testing.T) {
		r := &TrackingDynamoRepository{}
		tracking := &entity.TrackedMedia{
			TrackingId: valueobject.NewTrackingId("track-1"),
			UserId:     valueobject.NewUserId("user-1"),
			MediaId:    valueobject.NewMediaId("series-1"),
			MediaType:  valueobject.MediaTypeSeries,
			Status:     domain.TrackingStatusWatching,
			Rating:     &rating,
			Review:     "Great show!",
			SeasonRatings: []valueobject.SeasonRating{
				{SeasonNumber: 1, Rating: 8, RatedAt: now},
				{SeasonNumber: 2, Rating: 7, RatedAt: now},
			},
			AddedAt:     now,
			LastUpdated: now,
		}

		record := r.toRecord(tracking)

		assert.Equal(t, "USER#user-1", record.PK)
		assert.Equal(t, "TRACKING#SERIES#series-1", record.SK)
		assert.Equal(t, "MEDIA#series-1", record.GSI1PK)
		assert.Equal(t, "USER#user-1", record.GSI1SK)
		assert.Equal(t, "STATUS#WATCHING", record.GSI2PK)
		assert.Equal(t, "MEDIA_TYPE#SERIES#USER#user-1#MEDIA#series-1", record.GSI2SK)
		assert.Equal(t, "track-1", record.TrackingId)
		assert.Equal(t, "user-1", record.UserId)
		assert.Equal(t, "series-1", record.MediaId)
		assert.Equal(t, "SERIES", record.MediaType)
		assert.Equal(t, "WATCHING", record.Status)
		assert.Equal(t, &rating, record.Rating)
		assert.Equal(t, "Great show!", record.Review)
		assert.Len(t, record.SeasonRatings, 2)
		assert.Equal(t, 1, record.SeasonRatings[0].SeasonNumber)
		assert.Equal(t, 8, record.SeasonRatings[0].Rating)
		assert.Equal(t, 2, record.SeasonRatings[1].SeasonNumber)
		assert.Equal(t, 7, record.SeasonRatings[1].Rating)
		assert.WithinDuration(t, now, record.AddedAt, time.Second)
		assert.WithinDuration(t, now, record.LastUpdated, time.Second)
	})

	t.Run("empty optional fields", func(t *testing.T) {
		r := &TrackingDynamoRepository{}
		tracking := &entity.TrackedMedia{
			TrackingId:    valueobject.NewTrackingId("track-2"),
			UserId:        valueobject.NewUserId("user-2"),
			MediaId:       valueobject.NewMediaId("series-2"),
			MediaType:     valueobject.MediaTypeSeries,
			Status:        domain.TrackingStatusWantToWatch,
			Rating:        nil,
			Review:        "",
			SeasonRatings: []valueobject.SeasonRating{},
			AddedAt:       now,
			LastUpdated:   now,
		}

		record := r.toRecord(tracking)

		assert.Equal(t, "USER#user-2", record.PK)
		assert.Equal(t, "TRACKING#SERIES#series-2", record.SK)
		assert.Equal(t, "WANT_TO_WATCH", record.Status)
		assert.Nil(t, record.Rating)
		assert.Equal(t, "", record.Review)
		assert.Empty(t, record.SeasonRatings)
	})
}

func TestTrackingToDomain(t *testing.T) {
	now := time.Now().UTC()

	t.Run("full record", func(t *testing.T) {
		r := &TrackingDynamoRepository{}
		rating := 8
		record := trackingRecord{
			PK:         "USER#user-1",
			SK:         "TRACKING#series-1",
			TrackingId: "track-1",
			UserId:     "user-1",
			MediaId:    "series-1",
			MediaType:  "SERIES",
			Status:     "WATCHING",
			Rating:     &rating,
			Review:     "Great show!",
			SeasonRatings: []seasonRatingRecord{
				{SeasonNumber: 1, Rating: 8, RatedAt: now},
			},
			AddedAt:     now,
			LastUpdated: now,
		}

		tracking := r.toDomain(record)

		assert.Equal(t, "track-1", tracking.TrackingId.String())
		assert.Equal(t, "user-1", tracking.UserId.String())
		assert.Equal(t, "series-1", tracking.MediaId.String())
		assert.Equal(t, valueobject.MediaTypeSeries, tracking.MediaType)
		assert.Equal(t, domain.TrackingStatusWatching, tracking.Status)
		assert.Equal(t, &rating, tracking.Rating)
		assert.Equal(t, "Great show!", tracking.Review)
		assert.Len(t, tracking.SeasonRatings, 1)
		assert.Equal(t, 1, tracking.SeasonRatings[0].SeasonNumber)
		assert.Equal(t, 8, tracking.SeasonRatings[0].Rating)
		assert.WithinDuration(t, now, tracking.AddedAt, time.Second)
		assert.WithinDuration(t, now, tracking.LastUpdated, time.Second)
	})

	t.Run("nil rating", func(t *testing.T) {
		r := &TrackingDynamoRepository{}
		record := trackingRecord{
			PK:            "USER#user-2",
			SK:            "TRACKING#series-2",
			TrackingId:    "track-2",
			UserId:        "user-2",
			MediaId:       "series-2",
			MediaType:     "SERIES",
			Status:        "COMPLETED",
			Rating:        nil,
			Review:        "",
			SeasonRatings: []seasonRatingRecord{},
			AddedAt:       now,
			LastUpdated:   now,
		}

		tracking := r.toDomain(record)

		assert.Equal(t, domain.TrackingStatusCompleted, tracking.Status)
		assert.Equal(t, valueobject.MediaTypeSeries, tracking.MediaType)
		assert.Nil(t, tracking.Rating)
		assert.Equal(t, "", tracking.Review)
		assert.Empty(t, tracking.SeasonRatings)
	})

	t.Run("invalid status preserved", func(t *testing.T) {
		r := &TrackingDynamoRepository{}
		record := trackingRecord{
			PK:            "USER#user-3",
			SK:            "TRACKING#series-3",
			TrackingId:    "track-3",
			UserId:        "user-3",
			MediaId:       "series-3",
			MediaType:     "SERIES",
			Status:        "UNKNOWN",
			Rating:        nil,
			SeasonRatings: []seasonRatingRecord{},
			AddedAt:       now,
			LastUpdated:   now,
		}

		tracking := r.toDomain(record)

		assert.Equal(t, domain.TrackingStatus("UNKNOWN"), tracking.Status)
	})
}

func TestTrackingRecord_StoresGameFields(t *testing.T) {
	r := &TrackingDynamoRepository{}
	hours := 12.5
	tracking := entity.NewTrackedMedia(valueobject.NewTrackingId("track-game"), valueobject.NewUserId("user-1"), valueobject.NewMediaId("1020"), valueobject.MediaTypeGame, domain.TrackingStatusPlaying)
	tracking.SelectedPlatform = "PC"
	tracking.HoursPlayed = &hours

	record := r.toRecord(tracking)
	assert.Equal(t, "TRACKING#GAME#1020", record.SK)
	assert.Equal(t, "PC", record.SelectedPlatform)
	assert.Equal(t, &hours, record.HoursPlayed)

	roundTrip := r.toDomain(record)
	assert.Equal(t, "PC", roundTrip.SelectedPlatform)
	assert.Equal(t, &hours, roundTrip.HoursPlayed)
}

func TestTrackingRecord_UsesMediaTypeAwareSK(t *testing.T) {
	r := &TrackingDynamoRepository{}
	tracking := entity.NewTrackedMedia(valueobject.NewTrackingId("track-game"), valueobject.NewUserId("user-1"), valueobject.NewMediaId("1020"), valueobject.MediaTypeGame, domain.TrackingStatusPlaying)
	assert.Equal(t, "TRACKING#GAME#1020", r.toRecord(tracking).SK)
}
