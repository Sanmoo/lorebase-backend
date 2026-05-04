package aggregator

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func Test_buildSeriesSummary_CatalogError(t *testing.T) {
	mockSeries := new(MockSeriesGetter)
	mockSeries.On("Get", mock.Anything, "s-1").Return(nil, assert.AnError)

	builder := &DashboardBuilder{seriesGetter: mockSeries}

	tracked := clients.TrackedSeries{SeriesID: "s-1", Status: "WATCHING", AddedAt: "now"}
	summary, err := builder.buildSeriesSummary(context.Background(), tracked)
	assert.NoError(t, err)
	assert.Equal(t, "s-1", summary.SeriesID)
	assert.Empty(t, summary.Title)
}

func Test_fetchSection_SummaryError(t *testing.T) {
	mockTracking := new(MockTrackingLister)
	mockSeries := new(MockSeriesGetter)

	mockTracking.On("ListTracking", mock.Anything, "u1", "WATCHING", 1, 10, "tok").
		Return(&clients.ListTrackingResponse{
			Items: []clients.TrackedSeries{
				{TrackingID: "t-1", SeriesID: "s-1", Status: "WATCHING"},
				{TrackingID: "t-2", SeriesID: "s-2", Status: "WATCHING"},
			},
			TotalCount: 2,
		}, nil)

	mockSeries.On("Get", mock.Anything, "s-1").Return(&clients.Series{SeriesID: "s-1", Title: "OK"}, nil)
	mockSeries.On("Get", mock.Anything, "s-2").Return(nil, assert.AnError)

	builder := &DashboardBuilder{seriesGetter: mockSeries, trackingLister: mockTracking}

	section, err := builder.fetchSection(context.Background(), "u1", "WATCHING", 1, 10, "tok")
	assert.NoError(t, err)
	assert.Equal(t, 2, len(section.Items))
	assert.Equal(t, "OK", section.Items[0].Title)
	assert.Equal(t, "s-2", section.Items[1].SeriesID)
	assert.Empty(t, section.Items[1].Title)
}

func Test_fetchStats_OneFails(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	for _, status := range []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED"} {
		mockTracking.On("ListTracking", mock.Anything, "u1", status, 1, 1, "tok").
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedSeries{}, TotalCount: 5}, nil)
	}
	mockTracking.On("ListTracking", mock.Anything, "u1", "DROPPED", 1, 1, "tok").
		Return(nil, assert.AnError)

	builder := &DashboardBuilder{trackingLister: mockTracking}

	stats, err := builder.fetchStats(context.Background(), "u1", "tok")
	assert.Error(t, err)
	assert.Equal(t, 15, stats.TotalTracked)
}

func TestBuild_StatsFail_TriggersApproximate(t *testing.T) {
	mockTracking := new(MockTrackingLister)
	mockSeries := new(MockSeriesGetter)

	for _, status := range []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "u1", status, 1, 10, "").
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedSeries{}, TotalCount: 0}, nil)
	}

	for _, status := range []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "u1", status, 1, 1, "").
			Return(nil, assert.AnError)
	}

	builder := NewDashboardBuilderWithInterfaces(mockSeries, mockTracking, nil)
	result, err := builder.Build(context.Background(), "u1", 10, "")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 0, result.Stats.TotalTracked)
}
