package aggregator

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func Test_buildMediaSummary_NilMediaInfo(t *testing.T) {
	tracked := clients.TrackedMedia{MediaId: "s-1", MediaType: "SERIES", Status: "WATCHING", AddedAt: "now"}
	summary := buildMediaSummary(tracked)
	assert.Equal(t, "s-1", summary.MediaId)
	assert.Equal(t, "SERIES", summary.MediaType)
	assert.Empty(t, summary.Title)
}

func Test_buildMediaSummary_WithSeriesData(t *testing.T) {
	tracked := clients.TrackedMedia{
		MediaId:   "s-1",
		MediaType: "SERIES",
		Status:    "WATCHING",
		AddedAt:   "now",
		MediaInfo: &clients.MediaInfo{
			Title:       "Test Series",
			PosterPath:  "/poster.jpg",
			SeasonCount: 3,
		},
	}
	summary := buildMediaSummary(tracked)
	assert.Equal(t, "s-1", summary.MediaId)
	assert.Equal(t, "SERIES", summary.MediaType)
	assert.Equal(t, "Test Series", summary.Title)
	assert.Equal(t, "/poster.jpg", summary.PosterPath)
	assert.Equal(t, 3, summary.SeasonCount)
}

func Test_fetchSection_WithSeriesEnrichment(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	mockTracking.On("ListTracking", mock.Anything, "u1", "WATCHING", "", 1, 1000, "tok", "pt-BR").
		Return(&clients.ListTrackingResponse{
			Items: []clients.TrackedMedia{
				{
					TrackingId: "t-1",
					MediaId:    "s-1",
					MediaType:  "SERIES",
					Status:     "WATCHING",
					MediaInfo: &clients.MediaInfo{
						Title:       "Series One",
						PosterPath:  "/one.jpg",
						SeasonCount: 1,
					},
				},
				{
					TrackingId: "t-2",
					MediaId:    "s-2",
					MediaType:  "SERIES",
					Status:     "WATCHING",
					MediaInfo:  nil,
				},
			},
			TotalCount: intPtr(2),
		}, nil)

	builder := &DashboardBuilder{trackingLister: mockTracking}

	section, err := builder.fetchSection(context.Background(), "u1", "WATCHING", "", 1, 1000, "tok", "pt-BR")
	assert.NoError(t, err)
	assert.Equal(t, 2, section.Total)
	assert.Len(t, section.Items, 2)
	assert.Equal(t, "Series One", section.Items[0].Title)
	assert.Equal(t, "/one.jpg", section.Items[0].PosterPath)
	assert.Equal(t, 1, section.Items[0].SeasonCount)
	assert.Equal(t, "s-2", section.Items[1].MediaId)
	assert.Empty(t, section.Items[1].Title)
}
