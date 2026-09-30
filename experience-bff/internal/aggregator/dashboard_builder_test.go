package aggregator

import (
	"context"
	"fmt"
	"testing"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// intPtr returns a pointer to v for optional numeric response fields.
func intPtr(v int) *int { return &v }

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
				TotalCount: intPtr(1),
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
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: intPtr(0)}, nil)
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
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: intPtr(0)}, nil)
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
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: intPtr(0)}, nil)

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	section, err := builder.BuildPaginated(context.Background(), "user-1", "WATCHING", 2, 5, "", "pt-BR", "")
	assert.NoError(t, err)
	assert.NotNil(t, section)
}

func TestDashboardBuilder_BuildPaginated_Defaults(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	mockTracking.On("ListTracking", mock.Anything, "user-1", "WATCHING", "", 1, 10, "", "pt-BR").
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: intPtr(0)}, nil)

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

func TestDashboardBuilder_Build_RepeatedCallsKeepStatsConsistent(t *testing.T) {
	statusTotals := map[string]int{
		"WATCHING":      6,
		"WANT_TO_WATCH": 33,
		"COMPLETED":     80,
		"DROPPED":       18,
	}

	for run := 0; run < 25; run++ {
		mockTracking := new(MockTrackingLister)
		for status, total := range statusTotals {
			items := make([]clients.TrackedMedia, 0, total)
			for i := 0; i < total; i++ {
				items = append(items, clients.TrackedMedia{
					TrackingId: fmt.Sprintf("%s-%d", status, i),
					MediaId:    fmt.Sprintf("series-%s-%d", status, i),
					MediaType:  "SERIES",
					Status:     status,
				})
			}
			mockTracking.On("ListTracking", mock.Anything, "user-1", status, "SERIES", 1, 1000, "token", "pt-BR").
				Return(&clients.ListTrackingResponse{Items: items, TotalCount: intPtr(total)}, nil).Once()
		}

		builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)
		result, err := builder.Build(context.Background(), "user-1", 1000, "token", "pt-BR", "SERIES")

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, 6, result.Watching.Total)
		assert.Equal(t, 33, result.WantToWatch.Total)
		assert.Equal(t, 80, result.Completed.Total)
		assert.Equal(t, 18, result.Dropped.Total)
		assert.Len(t, result.Watching.Items, 6)
		assert.Len(t, result.WantToWatch.Items, 33)
		assert.Len(t, result.Completed.Items, 80)
		assert.Len(t, result.Dropped.Items, 18)
		assert.Equal(t, result.Watching.Total, result.Stats.WatchingCount)
		assert.Equal(t, result.WantToWatch.Total, result.Stats.WantToWatchCount)
		assert.Equal(t, result.Completed.Total, result.Stats.CompletedCount)
		assert.Equal(t, result.Dropped.Total, result.Stats.DroppedCount)
		assert.Equal(t, 137, result.Stats.TotalTracked)
		mockTracking.AssertExpectations(t)
	}
}

// A cursor page omits totalCount, and the dashboard must not read a nil count as
// a failure or as "no items".
func TestDashboardBuilder_BuildPaginated_WithoutTotalCount(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	mockTracking.On("ListTracking", mock.Anything, "user-1", "WATCHING", "", 1, 10, "", "pt-BR").
		Return(&clients.ListTrackingResponse{
			Items: []clients.TrackedMedia{{TrackingId: "t-1", MediaId: "m-1", Status: "WATCHING"}},
			Page:  1, PageSize: 10,
		}, nil)

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	section, err := builder.BuildPaginated(context.Background(), "user-1", "WATCHING", 1, 10, "", "pt-BR", "")

	require.NoError(t, err)
	assert.Len(t, section.Items, 1)
	assert.Equal(t, 0, section.Total)
	assert.False(t, section.HasMore)
	mockTracking.AssertExpectations(t)
}
