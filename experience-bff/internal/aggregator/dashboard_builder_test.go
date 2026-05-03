package aggregator

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/dto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestDashboardBuilder_Build_Success(t *testing.T) {
	mockTracking := new(MockTrackingLister)
	mockSeries := new(MockSeriesGetter)

	for _, status := range []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, 1, 10, "token").
			Return(&clients.ListTrackingResponse{
				Items: []clients.TrackedSeries{
					{TrackingID: "t-1", SeriesID: "s-" + status, Status: status},
				},
				TotalCount: 1,
			}, nil)
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, 1, 1, "token").
			Return(&clients.ListTrackingResponse{
				Items:      []clients.TrackedSeries{},
				TotalCount: 1,
			}, nil)
	}

	mockSeries.On("Get", mock.Anything, mock.Anything).Return(&clients.Series{
		SeriesID: "s-mock", Title: "Mock Series",
	}, nil)

	builder := NewDashboardBuilderWithInterfaces(mockSeries, mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 10, "token")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, result.Watching.Total)
	assert.Equal(t, 1, result.WantToWatch.Total)
	assert.Equal(t, 1, result.Completed.Total)
	assert.Equal(t, 1, result.Dropped.Total)

	mockTracking.AssertExpectations(t)
	mockSeries.AssertExpectations(t)
}

func TestDashboardBuilder_Build_DefaultPageSize(t *testing.T) {
	mockTracking := new(MockTrackingLister)
	mockSeries := new(MockSeriesGetter)

	for _, status := range []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, 1, 10, "").
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedSeries{}, TotalCount: 0}, nil)
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, 1, 1, "").
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedSeries{}, TotalCount: 0}, nil)
	}

	builder := NewDashboardBuilderWithInterfaces(mockSeries, mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 0, "")
	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func TestDashboardBuilder_Build_OneFails(t *testing.T) {
	mockTracking := new(MockTrackingLister)
	mockSeries := new(MockSeriesGetter)

	for _, status := range []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, 1, 10, "").
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedSeries{}, TotalCount: 0}, nil)
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, 1, 1, "").
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedSeries{}, TotalCount: 0}, nil)
	}
	mockTracking.On("ListTracking", mock.Anything, "user-1", "DROPPED", 1, 10, "").
		Return(nil, assert.AnError)
	mockTracking.On("ListTracking", mock.Anything, "user-1", "DROPPED", 1, 1, "").
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedSeries{}, TotalCount: 0}, nil)

	builder := NewDashboardBuilderWithInterfaces(mockSeries, mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 10, "")
	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func Test_calculateApproximateStats(t *testing.T) {
	builder := &DashboardBuilder{}
	result := builder.calculateApproximateStats(&dto.DashboardResponse{
		Watching:    dto.ListSection{Total: 5},
		WantToWatch: dto.ListSection{Total: 10},
		Completed:   dto.ListSection{Total: 3},
		Dropped:     dto.ListSection{Total: 2},
	})
	assert.Equal(t, 5, result.WatchingCount)
	assert.Equal(t, 10, result.WantToWatchCount)
	assert.Equal(t, 3, result.CompletedCount)
	assert.Equal(t, 2, result.DroppedCount)
	assert.Equal(t, 20, result.TotalTracked)
}

func TestNewDashboardBuilder(t *testing.T) {
	builder := NewDashboardBuilder(nil, nil, nil)
	assert.NotNil(t, builder)
}

func TestDashboardBuilder_BuildPaginated(t *testing.T) {
	mockTracking := new(MockTrackingLister)
	mockSeries := new(MockSeriesGetter)

	mockTracking.On("ListTracking", mock.Anything, "user-1", "WATCHING", 2, 5, "").
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedSeries{}, TotalCount: 0}, nil)

	builder := NewDashboardBuilderWithInterfaces(mockSeries, mockTracking, nil)

	section, err := builder.BuildPaginated(context.Background(), "user-1", "WATCHING", 2, 5, "")
	assert.NoError(t, err)
	assert.NotNil(t, section)
}

func TestDashboardBuilder_BuildPaginated_Defaults(t *testing.T) {
	mockTracking := new(MockTrackingLister)
	mockSeries := new(MockSeriesGetter)

	mockTracking.On("ListTracking", mock.Anything, "user-1", "WATCHING", 1, 10, "").
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedSeries{}, TotalCount: 0}, nil)

	builder := NewDashboardBuilderWithInterfaces(mockSeries, mockTracking, nil)

	section, err := builder.BuildPaginated(context.Background(), "user-1", "WATCHING", 0, 0, "")
	assert.NoError(t, err)
	assert.NotNil(t, section)
}

func TestDashboardBuilder_BuildPaginated_Error(t *testing.T) {
	mockTracking := new(MockTrackingLister)
	mockSeries := new(MockSeriesGetter)

	mockTracking.On("ListTracking", mock.Anything, "user-1", "WATCHING", 1, 10, "").
		Return(nil, assert.AnError)

	builder := NewDashboardBuilderWithInterfaces(mockSeries, mockTracking, nil)

	_, err := builder.BuildPaginated(context.Background(), "user-1", "WATCHING", 1, 10, "")
	assert.Error(t, err)
}
