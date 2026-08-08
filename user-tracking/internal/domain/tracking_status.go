package domain

import (
	"errors"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

var (
	ErrInvalidStatus    = errors.New("invalid tracking status")
	ErrInvalidMediaType = errors.New("invalid media type")
	ErrTrackingNotFound = errors.New("tracking not found")
)

type TrackingStatus string

const (
	TrackingStatusWantToWatch TrackingStatus = "WANT_TO_WATCH"
	TrackingStatusWatching    TrackingStatus = "WATCHING"
	TrackingStatusWantToPlay  TrackingStatus = "WANT_TO_PLAY"
	TrackingStatusPlaying     TrackingStatus = "PLAYING"
	TrackingStatusWantToRead  TrackingStatus = "WANT_TO_READ"
	TrackingStatusReading     TrackingStatus = "READING"
	TrackingStatusCompleted   TrackingStatus = "COMPLETED"
	TrackingStatusDropped     TrackingStatus = "DROPPED"
)

func (t TrackingStatus) IsValid() bool {
	switch t {
	case TrackingStatusWantToWatch, TrackingStatusWatching,
		TrackingStatusWantToPlay, TrackingStatusPlaying,
		TrackingStatusWantToRead, TrackingStatusReading,
		TrackingStatusCompleted, TrackingStatusDropped:
		return true
	}
	return false
}

func (t TrackingStatus) IsValidForMediaType(m valueobject.MediaType) bool {
	switch m {
	case valueobject.MediaTypeSeries, valueobject.MediaTypeMovie:
		switch t {
		case TrackingStatusWantToWatch, TrackingStatusWatching, TrackingStatusCompleted, TrackingStatusDropped:
			return true
		}
	case valueobject.MediaTypeGame:
		switch t {
		case TrackingStatusWantToPlay, TrackingStatusPlaying, TrackingStatusCompleted, TrackingStatusDropped:
			return true
		}
	case valueobject.MediaTypeBook:
		switch t {
		case TrackingStatusWantToRead, TrackingStatusReading, TrackingStatusCompleted, TrackingStatusDropped:
			return true
		}
	}
	return false
}
