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
		tracking := &entity.TrackedSeries{
			TrackingId:   valueobject.NewTrackingId("track-1"),
			UserId:       valueobject.NewUserId("user-1"),
			SeriesId:     valueobject.NewSeriesId("series-1"),
			Status:       domain.TrackingStatusWatching,
			SeriesRating: &rating,
			SeriesReview: "Great show!",
			SeasonRatings: []valueobject.SeasonRating{
				{SeasonNumber: 1, Rating: 8, RatedAt: now},
				{SeasonNumber: 2, Rating: 7, RatedAt: now},
			},
			AddedAt:     now,
			LastUpdated: now,
		}

		record := r.toRecord(tracking)

		assert.Equal(t, "USER#user-1", record.PK)
		assert.Equal(t, "TRACKING#series-1", record.SK)
		assert.Equal(t, "SERIES#series-1", record.GSI1PK)
		assert.Equal(t, "USER#user-1", record.GSI1SK)
		assert.Equal(t, "STATUS#WATCHING", record.GSI2PK)
		assert.Equal(t, "USER#user-1#SERIES#series-1", record.GSI2SK)
		assert.Equal(t, "track-1", record.TrackingId)
		assert.Equal(t, "user-1", record.UserId)
		assert.Equal(t, "series-1", record.SeriesId)
		assert.Equal(t, "WATCHING", record.Status)
		assert.Equal(t, &rating, record.SeriesRating)
		assert.Equal(t, "Great show!", record.SeriesReview)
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
		tracking := &entity.TrackedSeries{
			TrackingId:    valueobject.NewTrackingId("track-2"),
			UserId:        valueobject.NewUserId("user-2"),
			SeriesId:      valueobject.NewSeriesId("series-2"),
			Status:        domain.TrackingStatusWantToWatch,
			SeriesRating:  nil,
			SeriesReview:  "",
			SeasonRatings: []valueobject.SeasonRating{},
			AddedAt:       now,
			LastUpdated:   now,
		}

		record := r.toRecord(tracking)

		assert.Equal(t, "USER#user-2", record.PK)
		assert.Equal(t, "TRACKING#series-2", record.SK)
		assert.Equal(t, "WANT_TO_WATCH", record.Status)
		assert.Nil(t, record.SeriesRating)
		assert.Equal(t, "", record.SeriesReview)
		assert.Empty(t, record.SeasonRatings)
	})
}

func TestTrackingToDomain(t *testing.T) {
	now := time.Now().UTC()

	t.Run("full record", func(t *testing.T) {
		r := &TrackingDynamoRepository{}
		rating := 8
		record := trackingRecord{
			PK:           "USER#user-1",
			SK:           "TRACKING#series-1",
			TrackingId:   "track-1",
			UserId:       "user-1",
			SeriesId:     "series-1",
			Status:       "WATCHING",
			SeriesRating: &rating,
			SeriesReview: "Great show!",
			SeasonRatings: []seasonRatingRecord{
				{SeasonNumber: 1, Rating: 8, RatedAt: now},
			},
			AddedAt:     now,
			LastUpdated: now,
		}

		tracking := r.toDomain(record)

		assert.Equal(t, "track-1", tracking.TrackingId.String())
		assert.Equal(t, "user-1", tracking.UserId.String())
		assert.Equal(t, "series-1", tracking.SeriesId.String())
		assert.Equal(t, domain.TrackingStatusWatching, tracking.Status)
		assert.Equal(t, &rating, tracking.SeriesRating)
		assert.Equal(t, "Great show!", tracking.SeriesReview)
		assert.Len(t, tracking.SeasonRatings, 1)
		assert.Equal(t, 1, tracking.SeasonRatings[0].SeasonNumber)
		assert.Equal(t, 8, tracking.SeasonRatings[0].Rating)
		assert.WithinDuration(t, now, tracking.AddedAt, time.Second)
		assert.WithinDuration(t, now, tracking.LastUpdated, time.Second)
	})

	t.Run("nil series rating", func(t *testing.T) {
		r := &TrackingDynamoRepository{}
		record := trackingRecord{
			PK:            "USER#user-2",
			SK:            "TRACKING#series-2",
			TrackingId:    "track-2",
			UserId:        "user-2",
			SeriesId:      "series-2",
			Status:        "COMPLETED",
			SeriesRating:  nil,
			SeriesReview:  "",
			SeasonRatings: []seasonRatingRecord{},
			AddedAt:       now,
			LastUpdated:   now,
		}

		tracking := r.toDomain(record)

		assert.Equal(t, domain.TrackingStatusCompleted, tracking.Status)
		assert.Nil(t, tracking.SeriesRating)
		assert.Equal(t, "", tracking.SeriesReview)
		assert.Empty(t, tracking.SeasonRatings)
	})

	t.Run("invalid status preserved", func(t *testing.T) {
		r := &TrackingDynamoRepository{}
		record := trackingRecord{
			PK:            "USER#user-3",
			SK:            "TRACKING#series-3",
			TrackingId:    "track-3",
			UserId:        "user-3",
			SeriesId:      "series-3",
			Status:        "UNKNOWN",
			SeriesRating:  nil,
			SeasonRatings: []seasonRatingRecord{},
			AddedAt:       now,
			LastUpdated:   now,
		}

		tracking := r.toDomain(record)

		assert.Equal(t, domain.TrackingStatus("UNKNOWN"), tracking.Status)
	})
}
