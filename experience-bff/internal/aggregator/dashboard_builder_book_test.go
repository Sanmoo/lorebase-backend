package aggregator

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestDashboardBuilder_Build_BookStatuses(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	// Book media type uses READING / WANT_TO_READ instead of WATCHING / WANT_TO_WATCH
	for _, status := range []string{"READING", "WANT_TO_READ", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, "BOOK", 1, 1000, "token", "pt-BR").
			Return(&clients.ListTrackingResponse{
				Items: []clients.TrackedMedia{
					{
						TrackingId: "t-1",
						MediaId:    "b-" + status,
						MediaType:  "BOOK",
						Status:     status,
						MediaInfo: &clients.MediaInfo{
							Title: "Book " + status,
						},
					},
				},
				TotalCount: intPtr(1),
			}, nil).Once()
	}

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 1000, "token", "pt-BR", "BOOK")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	// READING maps to the watching section, WANT_TO_READ maps to wantToWatch
	assert.Equal(t, 1, result.Watching.Total)
	assert.Equal(t, 1, result.WantToWatch.Total)
	assert.Equal(t, 1, result.Completed.Total)
	assert.Equal(t, 1, result.Dropped.Total)
	assert.Equal(t, "Book READING", result.Watching.Items[0].Title)
	assert.Equal(t, "Book WANT_TO_READ", result.WantToWatch.Items[0].Title)
	assert.Equal(t, "READING", result.Watching.Items[0].Status)
	assert.Equal(t, "WANT_TO_READ", result.WantToWatch.Items[0].Status)
}

func TestDashboardBuilder_Build_BookStatuses_CaseInsensitive(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	for _, status := range []string{"READING", "WANT_TO_READ", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, "book", 1, 1000, "", "pt-BR").
			Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: intPtr(0)}, nil).Once()
	}

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 1000, "", "pt-BR", "book")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 0, result.Watching.Total)
	assert.Equal(t, 0, result.WantToWatch.Total)
	assert.Equal(t, 0, result.Completed.Total)
	assert.Equal(t, 0, result.Dropped.Total)
}

func TestDashboardBuilder_Build_Book_FilterOnlyReturnsBookTracking(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	// The media-type filter must flow the book filter to the tracking lister
	// for every section status so only the user's book tracking is returned.
	mockTracking.On("ListTracking", mock.Anything, "user-1", mock.Anything, "book", 1, 1000, "", "pt-BR").
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: intPtr(0)}, nil)

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 1000, "", "pt-BR", "book")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockTracking.AssertNumberOfCalls(t, "ListTracking", 4)
	mockTracking.AssertCalled(t, "ListTracking", mock.Anything, "user-1", "READING", "book", 1, 1000, "", "pt-BR")
	mockTracking.AssertCalled(t, "ListTracking", mock.Anything, "user-1", "WANT_TO_READ", "book", 1, 1000, "", "pt-BR")
	mockTracking.AssertCalled(t, "ListTracking", mock.Anything, "user-1", "COMPLETED", "book", 1, 1000, "", "pt-BR")
	mockTracking.AssertCalled(t, "ListTracking", mock.Anything, "user-1", "DROPPED", "book", 1, 1000, "", "pt-BR")
}

func TestDashboardBuilder_Build_BookMissingFromCatalog_DegradesGracefully(t *testing.T) {
	mockTracking := new(MockTrackingLister)

	// A book that no longer exists in the catalog comes back without media
	// info; the section must keep the item with empty display fields instead
	// of failing the whole dashboard.
	for _, status := range []string{"READING", "WANT_TO_READ", "COMPLETED", "DROPPED"} {
		mockTracking.On("ListTracking", mock.Anything, "user-1", status, "book", 1, 1000, "", "pt-BR").
			Return(&clients.ListTrackingResponse{
				Items: []clients.TrackedMedia{
					{
						TrackingId: "t-1",
						MediaId:    "b-missing",
						MediaType:  "BOOK",
						Status:     status,
						MediaInfo:  nil,
					},
				},
				TotalCount: intPtr(1),
			}, nil).Once()
	}

	builder := NewDashboardBuilderWithInterfaces(mockTracking, nil)

	result, err := builder.Build(context.Background(), "user-1", 1000, "", "pt-BR", "book")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, result.Watching.Total)
	assert.Equal(t, "b-missing", result.Watching.Items[0].MediaId)
	assert.Equal(t, "BOOK", result.Watching.Items[0].MediaType)
	assert.Equal(t, "READING", result.Watching.Items[0].Status)
	assert.Empty(t, result.Watching.Items[0].Title)
	assert.Equal(t, 1, result.WantToWatch.Total)
	assert.Empty(t, result.WantToWatch.Items[0].Title)
}
