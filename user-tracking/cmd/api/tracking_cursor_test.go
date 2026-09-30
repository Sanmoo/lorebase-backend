package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/application"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/infrastructure"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// withTrackingListHandler wires the handler to a mock repository and returns the
// mock, restoring the process globals when the test finishes.
func withTrackingListHandler(t *testing.T) *mockTrackingRepository {
	t.Helper()

	previousUseCase := listTrackingUseCase
	previousCache := trackingCache
	previousRepo := trackingRepo
	previousSeriesClient := seriesCatalogClient
	t.Cleanup(func() {
		listTrackingUseCase = previousUseCase
		trackingCache = previousCache
		trackingRepo = previousRepo
		seriesCatalogClient = previousSeriesClient
	})

	repo := new(mockTrackingRepository)
	trackingRepo = repo
	listTrackingUseCase = application.NewListTrackingUseCase(repo)
	trackingCache = infrastructure.NewTrackingCache()
	seriesCatalogClient = nil
	return repo
}

func TestHandleListTracking_ForwardsCursorAndReturnsNextCursor(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "")
	repo := withTrackingListHandler(t)

	item := makeTrackedMedia(t, "track-2", "user-123", "series-2", domain.TrackingStatusWatching)
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("user-123"), domain.TrackingStatusWatching, (*valueobject.MediaType)(nil), 2, "token-1").
		Return(&ports.TrackingRepositoryPage{Items: []*entity.TrackedMedia{item}, NextCursor: "token-2"}, nil).
		Once()

	response, err := handleListTracking(context.Background(), "user-123", events.APIGatewayV2HTTPRequest{
		RawQueryString: "status=WATCHING&pageSize=2&cursor=token-1",
	})

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Contains(t, response.Body, `"mediaId":"series-2"`)
	assert.Contains(t, response.Body, `"pageSize":2,"nextCursor":"token-2"`)
	// A cursor page does not pay for the partition-wide count.
	assert.NotContains(t, response.Body, "totalCount")
	repo.AssertNotCalled(t, "CountByUserAndStatus", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestHandleListTracking_FirstPageCarriesTotalCountAndNextCursor(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "")
	repo := withTrackingListHandler(t)

	items := []*entity.TrackedMedia{makeTrackedMedia(t, "track-1", "user-123", "series-1", domain.TrackingStatusWatching)}
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("user-123"), domain.TrackingStatusWatching, (*valueobject.MediaType)(nil), 1, "").
		Return(&ports.TrackingRepositoryPage{Items: items, NextCursor: "token-1"}, nil).
		Once()
	repo.On("CountByUserAndStatus", mock.Anything, valueobject.NewUserId("user-123"), domain.TrackingStatusWatching, (*valueobject.MediaType)(nil)).Return(3, nil).Once()

	response, err := handleListTracking(context.Background(), "user-123", events.APIGatewayV2HTTPRequest{
		RawQueryString: "status=WATCHING&pageSize=1",
	})

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)

	var body struct {
		Items      []map[string]interface{} `json:"items"`
		TotalCount *int                     `json:"totalCount"`
		NextCursor string                   `json:"nextCursor"`
		Page       int                      `json:"page"`
		PageSize   int                      `json:"pageSize"`
	}
	require.NoError(t, json.Unmarshal([]byte(response.Body), &body))
	assert.Len(t, body.Items, 1)
	require.NotNil(t, body.TotalCount)
	assert.Equal(t, 3, *body.TotalCount)
	assert.Equal(t, "token-1", body.NextCursor)
	assert.Equal(t, 1, body.Page)
	assert.Equal(t, 1, body.PageSize)
	// First-page field order stays byte-compatible with the pre-cursor response.
	assert.Contains(t, response.Body, `"pageSize":1,"totalCount":3,"nextCursor":"token-1"`)
	repo.AssertExpectations(t)
}

func TestHandleListTracking_InvalidCursorReturnsBadRequest(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "")
	repo := withTrackingListHandler(t)

	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("user-123"), domain.TrackingStatusWatching, (*valueobject.MediaType)(nil), 20, "token-from-another-list").
		Return(nil, errors.NewValidation("cursor", "invalid cursor")).
		Once()

	response, err := handleListTracking(context.Background(), "user-123", events.APIGatewayV2HTTPRequest{
		RawQueryString: "status=WATCHING&cursor=token-from-another-list",
	})

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, response.StatusCode)
	assert.Contains(t, response.Body, `"code":"VALIDATION_ERROR"`)
	repo.AssertExpectations(t)
}

func TestHandleListTracking_DeprecatedPageIsAcceptedAndIgnored(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "")
	repo := withTrackingListHandler(t)

	// page=2 without a cursor must still read from the start of the list.
	repo.On("ListByUser", mock.Anything, valueobject.NewUserId("user-123"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 20, "").
		Return(&ports.TrackingRepositoryPage{}, nil).
		Once()
	repo.On("CountByUserAndStatus", mock.Anything, valueobject.NewUserId("user-123"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil)).Return(0, nil).Once()

	response, err := handleListTracking(context.Background(), "user-123", events.APIGatewayV2HTTPRequest{
		RawQueryString: "page=2",
	})

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	// page is echoed in the pre-cursor position and totalCount keeps its place.
	assert.Contains(t, response.Body, `"page":2`)
	assert.Contains(t, response.Body, `"pageSize":20,"totalCount":0`)
	assert.NotContains(t, response.Body, "nextCursor")
	repo.AssertExpectations(t)
}
