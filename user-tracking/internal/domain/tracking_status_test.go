package domain

import (
	"testing"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/stretchr/testify/assert"
)

func TestMediaType_GameAllowsWantToPlayPlaying(t *testing.T) {
	assert.True(t, TrackingStatusWantToPlay.IsValidForMediaType(valueobject.MediaTypeGame))
	assert.True(t, TrackingStatusPlaying.IsValidForMediaType(valueobject.MediaTypeGame))
}

func TestMediaType_GameRejectsWantToWatchWatching(t *testing.T) {
	assert.False(t, TrackingStatusWantToWatch.IsValidForMediaType(valueobject.MediaTypeGame))
	assert.False(t, TrackingStatusWatching.IsValidForMediaType(valueobject.MediaTypeGame))
}

func TestMediaType_SeriesAllowsWantToWatchWatching(t *testing.T) {
	assert.True(t, TrackingStatusWantToWatch.IsValidForMediaType(valueobject.MediaTypeSeries))
	assert.True(t, TrackingStatusWatching.IsValidForMediaType(valueobject.MediaTypeSeries))
}

func TestMediaType_SeriesRejectsWantToPlayPlaying(t *testing.T) {
	assert.False(t, TrackingStatusWantToPlay.IsValidForMediaType(valueobject.MediaTypeSeries))
	assert.False(t, TrackingStatusPlaying.IsValidForMediaType(valueobject.MediaTypeSeries))
}

func TestMediaType_MovieAllowsWantToWatchWatchingCompletedDropped(t *testing.T) {
	assert.True(t, TrackingStatusWantToWatch.IsValidForMediaType(valueobject.MediaTypeMovie))
	assert.True(t, TrackingStatusWatching.IsValidForMediaType(valueobject.MediaTypeMovie))
	assert.True(t, TrackingStatusCompleted.IsValidForMediaType(valueobject.MediaTypeMovie))
	assert.True(t, TrackingStatusDropped.IsValidForMediaType(valueobject.MediaTypeMovie))
}

func TestMediaType_MovieRejectsWantToPlayPlaying(t *testing.T) {
	assert.False(t, TrackingStatusWantToPlay.IsValidForMediaType(valueobject.MediaTypeMovie))
	assert.False(t, TrackingStatusPlaying.IsValidForMediaType(valueobject.MediaTypeMovie))
}

func TestMediaType_UnknownRejectsAll(t *testing.T) {
	assert.False(t, TrackingStatusCompleted.IsValidForMediaType(valueobject.MediaType("BOOK")))
	assert.False(t, TrackingStatusWantToPlay.IsValidForMediaType(valueobject.MediaType("")))
}

func TestParseMediaType_TrimsAndUppercases(t *testing.T) {
	mt, ok := valueobject.ParseMediaType(" game ")
	assert.True(t, ok)
	assert.Equal(t, valueobject.MediaTypeGame, mt)
}

func TestParseMediaType_Invalid(t *testing.T) {
	mt, ok := valueobject.ParseMediaType(" book ")
	assert.False(t, ok)
	assert.Empty(t, mt)
}

func TestTrackingStatus_IsValidIncludesGameStatuses(t *testing.T) {
	assert.True(t, TrackingStatusWantToPlay.IsValid())
	assert.True(t, TrackingStatusPlaying.IsValid())
	assert.False(t, TrackingStatus("UNKNOWN").IsValid())
}
