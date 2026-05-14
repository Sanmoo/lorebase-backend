package aggregate

import (
    "github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
    "github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

// UserMediaTracking is the aggregate root for user tracking domain.
// It encapsulates all media tracked by a specific user.
type UserMediaTracking struct {
    UserId   valueobject.UserId
    Tracking []entity.TrackedMedia
}

// NewUserMediaTracking creates a new aggregate root for a user
func NewUserMediaTracking(userId valueobject.UserId) *UserMediaTracking {
    return &UserMediaTracking{
        UserId:   userId,
        Tracking: []entity.TrackedMedia{},
    }
}

// AddTracking adds a tracked media to this user's tracking list
func (u *UserMediaTracking) AddTracking(media entity.TrackedMedia) {
    u.Tracking = append(u.Tracking, media)
}

// GetTrackingByMediaId finds a tracked media by media ID
func (u *UserMediaTracking) GetTrackingByMediaId(mediaId valueobject.MediaId) *entity.TrackedMedia {
    for i := range u.Tracking {
        if u.Tracking[i].MediaId.String() == mediaId.String() {
            return &u.Tracking[i]
        }
    }
    return nil
}

// GetTrackingById finds a tracked media by tracking ID
func (u *UserMediaTracking) GetTrackingById(trackingId valueobject.TrackingId) *entity.TrackedMedia {
    for i := range u.Tracking {
        if u.Tracking[i].TrackingId.String() == trackingId.String() {
            return &u.Tracking[i]
        }
    }
    return nil
}

// GetAllTracking returns all tracked media for this user
func (u *UserMediaTracking) GetAllTracking() []entity.TrackedMedia {
    result := make([]entity.TrackedMedia, len(u.Tracking))
    copy(result, u.Tracking)
    return result
}

// GetTrackingCount returns the number of tracked media
func (u *UserMediaTracking) GetTrackingCount() int {
    return len(u.Tracking)
}
