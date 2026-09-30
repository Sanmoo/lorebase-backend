package application

import (
	"context"
	"errors"
	"testing"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/stretchr/testify/require"
)

func TestListTrackingRating(t *testing.T) {
	ctx := context.Background()
	user := valueobject.NewUserId("u")
	status := domain.TrackingStatusCompleted
	mediaType := valueobject.MediaTypeSeries
	for _, mode := range []string{"success", "query error", "count error"} {
		t.Run(mode, func(t *testing.T) {
			repo := new(MockTrackingRepository)
			items := []*entity.TrackedMedia{makeTrackedMediaPtr("a", "u", "a", status), makeTrackedMediaPtr("b", "u", "b", status)}
			var queryErr, countErr error
			if mode == "query error" {
				queryErr = errors.New("query failed")
			}
			if mode == "count error" {
				countErr = errors.New("count failed")
			}
			repo.On("ListByUserRating", ctx, user, status, mediaType, 1, "").Return(trackingPage(items[:1]), queryErr).Once()
			if queryErr == nil {
				repo.On("CountByUserAndStatus", ctx, user, status, &mediaType).Return(7, countErr).Once()
			}
			output, err := NewListTrackingUseCase(repo).Execute(ctx, ListTrackingInput{UserId: user, Status: &status, MediaType: &mediaType, SortBy: "rating", PageSize: 1})
			if mode != "success" {
				require.Error(t, err)
				require.Nil(t, output)
			} else {
				require.NoError(t, err)
				require.Equal(t, items[:1], output.Items)
				require.NotNil(t, output.TotalCount)
				require.Equal(t, 7, *output.TotalCount)
				require.Equal(t, 1, output.PageSize)
				require.Equal(t, 1, output.Page)
			}
			repo.AssertExpectations(t)
		})
	}
}

func TestListTrackingRatingValidation(t *testing.T) {
	status := domain.TrackingStatusCompleted
	mediaType := valueobject.MediaTypeSeries
	for _, input := range []ListTrackingInput{
		{SortBy: "title", Status: &status, MediaType: &mediaType},
		{SortBy: "RATING", Status: &status, MediaType: &mediaType},
		{SortBy: "rating", MediaType: &mediaType},
		{SortBy: "rating", Status: &status},
		{SortBy: "rating"},
	} {
		t.Run(input.SortBy+" missing filters", func(t *testing.T) {
			repo := new(MockTrackingRepository)
			output, err := NewListTrackingUseCase(repo).Execute(context.Background(), input)
			require.Nil(t, output)
			var domainErr *sharederrors.DomainError
			require.ErrorAs(t, err, &domainErr)
			require.Contains(t, err.Error(), "sortBy")
			require.Empty(t, repo.Calls)
		})
	}
}
