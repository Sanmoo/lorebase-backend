package aggregator

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestDashboardBuilder_Build_Success(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	for _, status := range []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, "", 1, 1000, "token", "pt-BR").
			Return(&clients.ListTrackingResponse{
				Items: []clients.TrackedMedia{
					{
						TrackingId: "t-1",
						MediaId:    "s-" + status,
						MediaType:  "SERIES",
						Status:     status,
						MediaInfo: &clients.MediaInfo{
							Title:       "Series " + status,
							SeasonCount: 5,
							Runtime:     120,
						},
					},
				},
				TotalCount: 1,
			}, nil)
	}

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 1000, "token", "pt-BR", "")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, result.Watching.Total)
	assert.Equal(t, 1, result.WantToWatch.Total)
	assert.Equal(t, 1, result.Completed.Total)
	assert.Equal(t, 1, result.Dropped.Total)
	assert.Equal(t, 1, result.Stats.WatchingCount)
	assert.Equal(t, 1, result.Stats.WantToWatchCount)
	assert.Equal(t, 1, result.Stats.CompletedCount)
	assert.Equal(t, 1, result.Stats.DroppedCount)
	assert.Equal(t, 4, result.Stats.TotalTracked)
	assert.Equal(t, 120, result.Watching.Items[0].Runtime)

	mockTracking.AssertExpectations(t)
}

func TestDashboardBuilder_Build_DefaultPageSize(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	for _, status := range []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, "", 1, 1000, "", "pt-BR").
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: 0}, nil)
	}

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 0, "", "pt-BR", "")
	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func TestDashboardBuilder_Build_OneFails(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	for _, status := range []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, "", 1, 1000, "", "pt-BR").
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: 0}, nil)
	}
	mockTracking.On("ListTracking", mock.Anything, "user-1", "DROPPED", "", 1, 1000, "", "pt-BR").
		Return(nil, assert.AnError)

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 1000, "", "pt-BR", "")
	require.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorContains(t, err, "failed to build dashboard")
	assert.ErrorContains(t, err, "DROPPED")

	mockTracking.AssertExpectations(t)
}

func TestNewDashboardBuilder(t *testing.T) {
	builder := NewDashboardBuilder(nil, nil)
	assert.NotNil(t, builder)
}

func TestDashboardBuilder_BuildPaginated(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	mockTracking.On("ListTracking", mock.Anything, "user-1", "WATCHING", "", 2, 5, "", "pt-BR").
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: 0}, nil)

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	section, err := builder.BuildPaginated(context.Background(), "user-1", "WATCHING", 2, 5, "", "pt-BR", "")
	assert.NoError(t, err)
	assert.NotNil(t, section)
}

func TestDashboardBuilder_BuildPaginated_Defaults(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	mockTracking.On("ListTracking", mock.Anything, "user-1", "WATCHING", "", 1, 10, "", "pt-BR").
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: 0}, nil)

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	section, err := builder.BuildPaginated(context.Background(), "user-1", "WATCHING", 0, 0, "", "pt-BR", "")
	assert.NoError(t, err)
	assert.NotNil(t, section)
}

func TestDashboardBuilder_BuildPaginated_Error(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	mockTracking.On("ListTracking", mock.Anything, "user-1", "WATCHING", "", 1, 10, "", "pt-BR").
		Return(nil, assert.AnError)

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	_, err := builder.BuildPaginated(context.Background(), "user-1", "WATCHING", 1, 10, "", "pt-BR", "")
	assert.Error(t, err)
}
