package domain

import "errors"

var (
	ErrInvalidStatus   = errors.New("invalid tracking status")
	ErrInvalidMediaType = errors.New("invalid media type")
	ErrTrackingNotFound = errors.New("tracking not found")
)

type TrackingStatus string

const (
    TrackingStatusWantToWatch TrackingStatus = "WANT_TO_WATCH"
    TrackingStatusWatching    TrackingStatus = "WATCHING"
    TrackingStatusCompleted   TrackingStatus = "COMPLETED"
    TrackingStatusDropped     TrackingStatus = "DROPPED"
)

func (t TrackingStatus) IsValid() bool {
    switch t {
    case TrackingStatusWantToWatch, TrackingStatusWatching, 
         TrackingStatusCompleted, TrackingStatusDropped:
        return true
    }
    return false
}
