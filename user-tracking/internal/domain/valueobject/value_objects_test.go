package valueobject

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewUserId(t *testing.T) {
	id := NewUserId("user-123")
	assert.Equal(t, "user-123", id.String())
}

func TestNewTrackingId(t *testing.T) {
	id := NewTrackingId("tracking-123")
	assert.Equal(t, "tracking-123", id.String())
}

func TestNewSeriesId(t *testing.T) {
	id := NewSeriesId("series-123")
	assert.Equal(t, "series-123", id.String())
}

func TestNewSeasonRating_Success(t *testing.T) {
	sr, err := NewSeasonRating(1, 8)
	assert.NoError(t, err)
	assert.NotNil(t, sr)
	assert.Equal(t, 1, sr.SeasonNumber)
	assert.Equal(t, 8, sr.Rating)
	assert.False(t, sr.RatedAt.IsZero())
}

func TestNewSeasonRating_InvalidSeasonNumber(t *testing.T) {
	tests := []struct {
		name         string
		seasonNumber int
	}{
		{"zero", 0},
		{"negative", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sr, err := NewSeasonRating(tt.seasonNumber, 5)
			assert.Error(t, err)
			assert.Nil(t, sr)
			assert.Contains(t, err.Error(), "seasonNumber")
		})
	}
}

func TestNewSeasonRating_InvalidRating(t *testing.T) {
	tests := []struct {
		name   string
		rating int
	}{
		{"zero", 0},
		{"below minimum", -1},
		{"above maximum", 11},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sr, err := NewSeasonRating(1, tt.rating)
			assert.Error(t, err)
			assert.Nil(t, sr)
			assert.Contains(t, err.Error(), "rating")
		})
	}
}

func TestNewSeasonRating_BoundaryValues(t *testing.T) {
	tests := []struct {
		name         string
		seasonNumber int
		rating       int
		valid        bool
	}{
		{"minimum valid season", 1, 5, true},
		{"minimum valid rating", 2, 1, true},
		{"maximum valid rating", 3, 10, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sr, err := NewSeasonRating(tt.seasonNumber, tt.rating)
			if tt.valid {
				assert.NoError(t, err)
				assert.NotNil(t, sr)
				assert.Equal(t, tt.seasonNumber, sr.SeasonNumber)
				assert.Equal(t, tt.rating, sr.Rating)
			} else {
				assert.Error(t, err)
				assert.Nil(t, sr)
			}
		})
	}
}
