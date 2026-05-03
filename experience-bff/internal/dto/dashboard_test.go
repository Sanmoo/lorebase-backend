package dto

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDashboardResponse_JSON(t *testing.T) {
	d := DashboardResponse{
		Watching:    ListSection{Items: []SeriesSummary{}, Total: 0, HasMore: false},
		WantToWatch: ListSection{Items: []SeriesSummary{{SeriesID: "s-1", Title: "Show", Status: "WANT_TO_WATCH", SeasonCount: 3, AddedAt: "2026-01-01T00:00:00Z"}}, Total: 1},
		Completed:   ListSection{Items: []SeriesSummary{}, Total: 0},
		Dropped:     ListSection{Items: []SeriesSummary{}, Total: 0},
		Stats:       DashboardStats{WatchingCount: 0, WantToWatchCount: 1, CompletedCount: 0, DroppedCount: 0, TotalTracked: 1},
	}
	body, err := json.Marshal(d)
	require.NoError(t, err)
	var parsed DashboardResponse
	require.NoError(t, json.Unmarshal(body, &parsed))
	assert.Len(t, parsed.WantToWatch.Items, 1)
	assert.Equal(t, "Show", parsed.WantToWatch.Items[0].Title)
}

func TestSeriesSummary_OmitEmpty(t *testing.T) {
	s := SeriesSummary{SeriesID: "s-1", Title: "No Extra Fields", Status: "COMPLETED"}
	body, _ := json.Marshal(s)
	assert.Contains(t, string(body), "seriesId")
	assert.NotContains(t, string(body), "posterPath")
	assert.NotContains(t, string(body), "trackingRating")
}

func TestDashboardStats_Empty(t *testing.T) {
	s := DashboardStats{}
	assert.Equal(t, 0, s.TotalTracked)
}

func TestListSection_HasMore(t *testing.T) {
	s := ListSection{Total: 50, HasMore: true}
	assert.True(t, s.HasMore)
}
