package entity

import (
    "time"
    "github.com/lorebase/lorebase-backend/shared/pkg/errors"
    "github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
    "github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

type TrackedSeries struct {
    TrackingId    valueobject.TrackingId
    UserId        valueobject.UserId
    SeriesId      valueobject.SeriesId
    Status        domain.TrackingStatus
    SeriesRating  *int                    // Optional, 1-10
    SeriesReview  string
    SeasonRatings []valueobject.SeasonRating
    AddedAt       time.Time
    LastUpdated   time.Time
}

func NewTrackedSeries(trackingId valueobject.TrackingId, userId valueobject.UserId, 
    seriesId valueobject.SeriesId, status domain.TrackingStatus) (*TrackedSeries, error) {
    
    if !status.IsValid() {
        return nil, errors.NewValidation("status", "invalid tracking status")
    }

    now := time.Now().UTC()
    return &TrackedSeries{
        TrackingId:      trackingId,
        UserId:          userId,
        SeriesId:        seriesId,
        Status:          status,
        SeasonRatings:   []valueobject.SeasonRating{},
        AddedAt:         now,
        LastUpdated:     now,
    }, nil
}

func (t *TrackedSeries) UpdateStatus(status domain.TrackingStatus) error {
    if !status.IsValid() {
        return errors.NewValidation("status", "invalid tracking status")
    }
    
    t.Status = status
    t.LastUpdated = time.Now().UTC()
    return nil
}

func (t *TrackedSeries) UpdateRating(rating int) error {
    if rating < 1 || rating > 10 {
        return errors.NewValidation("rating", "must be between 1 and 10")
    }
    
    t.SeriesRating = &rating
    t.LastUpdated = time.Now().UTC()
    return nil
}

func (t *TrackedSeries) UpdateReview(review string) {
    t.SeriesReview = review
    t.LastUpdated = time.Now().UTC()
}

func (t *TrackedSeries) AddSeasonRating(rating valueobject.SeasonRating) {
    // Replace if exists
    for i, sr := range t.SeasonRatings {
        if sr.SeasonNumber == rating.SeasonNumber {
            t.SeasonRatings[i] = rating
            t.LastUpdated = time.Now().UTC()
            return
        }
    }
    
    // Add new
    t.SeasonRatings = append(t.SeasonRatings, rating)
    t.LastUpdated = time.Now().UTC()
}
