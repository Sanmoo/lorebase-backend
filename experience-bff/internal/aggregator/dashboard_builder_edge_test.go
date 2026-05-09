package aggregator

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func Test_buildSeriesSummary_NilSeries(t *testing.T) {
	builder := &DashboardBuilder{}

	tracked := clients.TrackedSeries{SeriesID: "s-1", Status: "WATCHING", AddedAt: "now"}
	summary := builder.buildSeriesSummary(context.Background(), tracked)
	assert.Equal(t, "s-1", summary.SeriesID)
	assert.Empty(t, summary.Title)
}

func Test_buildSeriesSummary_WithSeriesData(t *testing.T) {
	builder := &DashboardBuilder{}

	tracked := clients.TrackedSeries{
		SeriesID: "s-1",
		Status:   "WATCHING",
		AddedAt:  "now",
		Series: &clients.SeriesInfo{
			Title:       "Test Series",
			PosterPath:  "/poster.jpg",
			SeasonCount: 3,
		},
	}
	summary := builder.buildSeriesSummary(context.Background(), tracked)
	assert.Equal(t, "s-1", summary.SeriesID)
	assert.Equal(t, "Test Series", summary.Title)
	assert.Equal(t, "/poster.jpg", summary.PosterPath)
	assert.Equal(t, 3, summary.SeasonCount)
}

func Test_fetchSection_WithSeriesEnrichment(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	mockTracking.On("ListTracking", mock.Anything, "u1", "WATCHING", 1, 1000, "tok", "pt-BR").
		Return(&clients.ListTrackingResponse{
			Items: []clients.TrackedSeries{
				{
					TrackingID: "t-1",
					SeriesID:   "s-1",
					Status:     "WATCHING",
					Series: &clients.SeriesInfo{
						Title:       "Series One",
						PosterPath:  "/one.jpg",
						SeasonCount: 1,
					},
				},
				{
					TrackingID: "t-2",
					SeriesID:   "s-2",
					Status:     "WATCHING",
					Series:     nil,
				},
			},
			TotalCount: 2,
		}, nil)

	builder := &DashboardBuilder{trackingLister: mockTracking}

	section, err := builder.fetchSection(context.Background(), "u1", "WATCHING", 1, 1000, "tok", "pt-BR")
	assert.NoError(t, err)
	assert.Equal(t, 2, section.Total)
	assert.Len(t, section.Items, 2)
	assert.Equal(t, "Series One", section.Items[0].Title)
	assert.Equal(t, "/one.jpg", section.Items[0].PosterPath)
	assert.Equal(t, 1, section.Items[0].SeasonCount)
	assert.Equal(t, "s-2", section.Items[1].SeriesID)
	assert.Empty(t, section.Items[1].Title)
}
