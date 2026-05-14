package entity

import (
    "time"
    "github.com/lorebase/lorebase-backend/shared/pkg/errors"
    "github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
    "github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

type TrackedMedia struct {
    TrackingId    valueobject.TrackingId
    UserId        valueobject.UserId
    MediaId       valueobject.MediaId
    MediaType     valueobject.MediaType
    Status        domain.TrackingStatus
    Rating        *int                    // Optional, 1-10
    Review        string
    SeasonRatings []valueobject.SeasonRating
    AddedAt       time.Time
    LastUpdated   time.Time
}

func NewTrackedMedia(trackingId valueobject.TrackingId, userId valueobject.UserId,
    mediaId valueobject.MediaId, mediaType valueobject.MediaType, status domain.TrackingStatus) (*TrackedMedia, error) {

    if !status.IsValid() {
        return nil, errors.NewValidation("status", "invalid tracking status")
    }
    if !mediaType.IsValid() {
        return nil, errors.NewValidation("mediaType", "invalid media type")
    }

    now := time.Now().UTC()
    return &TrackedMedia{
        TrackingId:    trackingId,
        UserId:        userId,
        MediaId:       mediaId,
        MediaType:     mediaType,
        Status:        status,
        SeasonRatings: []valueobject.SeasonRating{},
        AddedAt:       now,
        LastUpdated:   now,
    }, nil
}

func (t *TrackedMedia) UpdateStatus(status domain.TrackingStatus) error {
    if !status.IsValid() {
        return errors.NewValidation("status", "invalid tracking status")
    }

    t.Status = status
    t.LastUpdated = time.Now().UTC()
    return nil
}

func (t *TrackedMedia) UpdateRating(rating int) error {
    if rating < 1 || rating > 10 {
        return errors.NewValidation("rating", "must be between 1 and 10")
    }

    t.Rating = &rating
    t.LastUpdated = time.Now().UTC()
    return nil
}

func (t *TrackedMedia) UpdateReview(review string) {
    t.Review = review
    t.LastUpdated = time.Now().UTC()
}

func (t *TrackedMedia) AddSeasonRating(rating valueobject.SeasonRating) {
    for i, sr := range t.SeasonRatings {
        if sr.SeasonNumber == rating.SeasonNumber {
            t.SeasonRatings[i] = rating
            t.LastUpdated = time.Now().UTC()
            return
        }
    }

    t.SeasonRatings = append(t.SeasonRatings, rating)
    t.LastUpdated = time.Now().UTC()
}
