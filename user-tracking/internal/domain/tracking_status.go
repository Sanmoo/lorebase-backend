package domain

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
