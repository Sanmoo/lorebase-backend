package aggregator

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestDashboardBuilder_Build_GameStatuses(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	// Game media type uses PLAYING / WANT_TO_PLAY instead of WATCHING / WANT_TO_WATCH
	for _, status := range []string{"PLAYING", "WANT_TO_PLAY", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, "GAME", 1, 1000, "token", "pt-BR").
			Return(&clients.ListTrackingResponse{
				Items: []clients.TrackedMedia{
					{
						TrackingId: "t-1",
						MediaId:    "g-" + status,
						MediaType:  "GAME",
						Status:     status,
						MediaInfo: &clients.MediaInfo{
							Title: "Game " + status,
						},
					},
				},
				TotalCount: intPtr(1),
			}, nil).Once()
	}

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 1000, "token", "pt-BR", "GAME")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	// PLAYING maps to the watching section, WANT_TO_PLAY maps to wantToWatch
	assert.Equal(t, 1, result.Watching.Total)
	assert.Equal(t, 1, result.WantToWatch.Total)
	assert.Equal(t, 1, result.Completed.Total)
	assert.Equal(t, 1, result.Dropped.Total)
	assert.Equal(t, "Game PLAYING", result.Watching.Items[0].Title)
	assert.Equal(t, "Game WANT_TO_PLAY", result.WantToWatch.Items[0].Title)
}

func TestDashboardBuilder_Build_GameStatuses_CaseInsensitive(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	for _, status := range []string{"PLAYING", "WANT_TO_PLAY", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, "game", 1, 1000, "", "pt-BR").
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: intPtr(0)}, nil).Once()
	}

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 1000, "", "pt-BR", "game")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	// All four sections should exist with totals set (mapped to game statuses)
	assert.Equal(t, 0, result.Watching.Total)
	assert.Equal(t, 0, result.WantToWatch.Total)
	assert.Equal(t, 0, result.Completed.Total)
	assert.Equal(t, 0, result.Dropped.Total)
}

func TestDashboardBuilder_Build_SeriesStatuses_Unchanged(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	for _, status := range []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, "SERIES", 1, 1000, "", "pt-BR").
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: intPtr(0)}, nil).Once()
	}

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)
	result, err := builder.Build(context.Background(), "user-1", 1000, "", "pt-BR", "SERIES")
	assert.NoError(t, err)
	assert.NotNil(t, result)
}
