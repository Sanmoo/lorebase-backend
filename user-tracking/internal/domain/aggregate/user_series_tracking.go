package aggregate

import (
    "github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
    "github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

// UserSeriesTracking is the aggregate root for user tracking domain.
// It encapsulates all series tracked by a specific user.
type UserSeriesTracking struct {
    UserId   valueobject.UserId
    Tracking []entity.TrackedSeries
}

// NewUserSeriesTracking creates a new aggregate root for a user
func NewUserSeriesTracking(userId valueobject.UserId) *UserSeriesTracking {
    return &UserSeriesTracking{
        UserId:   userId,
        Tracking: []entity.TrackedSeries{},
    }
}

// AddTracking adds a tracked series to this user's tracking list
func (u *UserSeriesTracking) AddTracking(series entity.TrackedSeries) {
    u.Tracking = append(u.Tracking, series)
}

// GetTrackingBySeriesId finds a tracked series by series ID
func (u *UserSeriesTracking) GetTrackingBySeriesId(seriesId valueobject.SeriesId) *entity.TrackedSeries {
    for i := range u.Tracking {
        if u.Tracking[i].SeriesId.String() == seriesId.String() {
            return &u.Tracking[i]
        }
    }
    return nil
}

// GetTrackingById finds a tracked series by tracking ID
func (u *UserSeriesTracking) GetTrackingById(trackingId valueobject.TrackingId) *entity.TrackedSeries {
    for i := range u.Tracking {
        if u.Tracking[i].TrackingId.String() == trackingId.String() {
            return &u.Tracking[i]
        }
    }
    return nil
}

// GetAllTracking returns all tracked series for this user
func (u *UserSeriesTracking) GetAllTracking() []entity.TrackedSeries {
    result := make([]entity.TrackedSeries, len(u.Tracking))
    copy(result, u.Tracking)
    return result
}

// GetTrackingCount returns the number of tracked series
func (u *UserSeriesTracking) GetTrackingCount() int {
    return len(u.Tracking)
}
