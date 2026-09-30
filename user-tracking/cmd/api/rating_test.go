package main

import (
	"context"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/application"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/infrastructure"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestHandleListRatingAndCacheIsolation(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "")
	oldUC, oldCache := listTrackingUseCase, trackingCache
	t.Cleanup(func() { listTrackingUseCase, trackingCache = oldUC, oldCache })
	repo := new(mockTrackingRepository)
	listTrackingUseCase = application.NewListTrackingUseCase(repo)
	trackingCache = infrastructure.NewTrackingCache()
	user := valueobject.NewUserId("u")
	mt := valueobject.MediaTypeSeries
	status := domain.TrackingStatusCompleted
	for _, sortBy := range []string{"", "rating"} {
		media := "default"
		method := "ListByUser"
		var mediaArg interface{} = &mt
		if sortBy == "rating" {
			media = "rated"
			method = "ListByUserRating"
			mediaArg = mt
		}
		item := makeTrackedMedia(t, "t", "u", media, status)
		repo.On(method, mock.Anything, user, status, mediaArg, 20, "").Return(trackingPage([]*entity.TrackedMedia{item}), nil).Once()
		repo.On("CountByUserAndStatus", mock.Anything, user, status, &mt).Return(1, nil).Once()
		req := events.APIGatewayV2HTTPRequest{RawQueryString: "status=COMPLETED&mediaType=SERIES"}
		if sortBy != "" {
			req.RawQueryString += "&sortBy=" + sortBy
		}
		for i := 0; i < 2; i++ {
			resp, err := handleListTracking(context.Background(), "u", req)
			require.NoError(t, err)
			require.Equal(t, 200, resp.StatusCode)
			require.Contains(t, resp.Body, `"mediaId":"`+media+`"`)
		}
	}
	for _, query := range []string{"sortBy=&status=COMPLETED&mediaType=SERIES", "sortBy=title&status=COMPLETED&mediaType=SERIES", "sortBy=rating&status=COMPLETED", "sortBy=rating&mediaType=SERIES", "sortBy=rating&status=invalid&mediaType=SERIES", "sortBy=rating&status=COMPLETED&mediaType=invalid"} {
		resp, err := handleListTracking(context.Background(), "u", events.APIGatewayV2HTTPRequest{RawQueryString: query})
		require.NoError(t, err)
		require.Equal(t, 400, resp.StatusCode)
		require.Contains(t, resp.Body, "VALIDATION_ERROR")
	}
	repo.AssertExpectations(t)
}
