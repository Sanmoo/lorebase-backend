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
	assert.False(t, TrackingStatusCompleted.IsValidForMediaType(valueobject.MediaType("ALBUM")))
	assert.False(t, TrackingStatusWantToPlay.IsValidForMediaType(valueobject.MediaType("")))
}

func TestMediaType_BookAllowsReadingStatuses(t *testing.T) {
	assert.True(t, TrackingStatusWantToRead.IsValidForMediaType(valueobject.MediaTypeBook))
	assert.True(t, TrackingStatusReading.IsValidForMediaType(valueobject.MediaTypeBook))
	assert.True(t, TrackingStatusCompleted.IsValidForMediaType(valueobject.MediaTypeBook))
	assert.True(t, TrackingStatusDropped.IsValidForMediaType(valueobject.MediaTypeBook))
}

func TestMediaType_BookRejectsWatchPlayStatuses(t *testing.T) {
	assert.False(t, TrackingStatusWantToWatch.IsValidForMediaType(valueobject.MediaTypeBook))
	assert.False(t, TrackingStatusWatching.IsValidForMediaType(valueobject.MediaTypeBook))
	assert.False(t, TrackingStatusWantToPlay.IsValidForMediaType(valueobject.MediaTypeBook))
	assert.False(t, TrackingStatusPlaying.IsValidForMediaType(valueobject.MediaTypeBook))
}

func TestMediaType_SeriesMovieGameRejectReadingStatuses(t *testing.T) {
	for _, m := range []valueobject.MediaType{valueobject.MediaTypeSeries, valueobject.MediaTypeMovie, valueobject.MediaTypeGame} {
		assert.False(t, TrackingStatusWantToRead.IsValidForMediaType(m), "WANT_TO_READ invalid for %s", m)
		assert.False(t, TrackingStatusReading.IsValidForMediaType(m), "READING invalid for %s", m)
	}
}

func TestParseMediaType_TrimsAndUppercases(t *testing.T) {
	mt, ok := valueobject.ParseMediaType(" game ")
	assert.True(t, ok)
	assert.Equal(t, valueobject.MediaTypeGame, mt)
}

func TestParseMediaType_AcceptsBook(t *testing.T) {
	mt, ok := valueobject.ParseMediaType("book")
	assert.True(t, ok)
	assert.Equal(t, valueobject.MediaTypeBook, mt)

	mt, ok = valueobject.ParseMediaType(" BOOK ")
	assert.True(t, ok)
	assert.Equal(t, valueobject.MediaTypeBook, mt)

	mt, ok = valueobject.ParseMediaType("Book")
	assert.True(t, ok)
	assert.Equal(t, valueobject.MediaTypeBook, mt)
}

func TestParseMediaType_Invalid(t *testing.T) {
	mt, ok := valueobject.ParseMediaType(" album ")
	assert.False(t, ok)
	assert.Empty(t, mt)
}

func TestMediaTypeBook_IsValid(t *testing.T) {
	assert.True(t, valueobject.MediaTypeBook.IsValid())
}

func TestTrackingStatus_IsValidIncludesGameStatuses(t *testing.T) {
	assert.True(t, TrackingStatusWantToPlay.IsValid())
	assert.True(t, TrackingStatusPlaying.IsValid())
	assert.False(t, TrackingStatus("UNKNOWN").IsValid())
}

func TestTrackingStatus_IsValidIncludesReadingStatuses(t *testing.T) {
	assert.True(t, TrackingStatusWantToRead.IsValid())
	assert.True(t, TrackingStatusReading.IsValid())
}
