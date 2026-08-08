package application

import (
	"context"
	"testing"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func publicTracked(id string, status domain.TrackingStatus, mt valueobject.MediaType) *entity.TrackedMedia {
	return entity.NewTrackedMedia(valueobject.NewTrackingId("t-"+id), valueobject.NewUserId("user-1"), valueobject.NewMediaId(id), mt, status)
}

func TestListPublicTracking_AllStatuses(t *testing.T) {
	repo := new(MockTrackingRepository)
	uc := NewListPublicTrackingUseCase(repo)
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("user-1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 20, "").Return(&ports.PublicTrackingRepositoryPage{Items: []*entity.TrackedMedia{publicTracked("m1", domain.TrackingStatusWatching, valueobject.MediaTypeSeries)}}, nil)
	out, err := uc.Execute(context.Background(), ListPublicTrackingInput{UserId: "user-1"})
	require.NoError(t, err)
	assert.Len(t, out.Items, 1)
	repo.AssertExpectations(t)
}

func TestListPublicTracking_StatusPlanToWatchMapsToWantToWatch(t *testing.T) {
	repo := new(MockTrackingRepository)
	uc := NewListPublicTrackingUseCase(repo)
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("user-1"), domain.TrackingStatusWantToWatch, (*valueobject.MediaType)(nil), 20, "").Return(&ports.PublicTrackingRepositoryPage{}, nil)
	_, err := uc.Execute(context.Background(), ListPublicTrackingInput{UserId: "user-1", Status: "PLAN_TO_WATCH"})
	require.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestListPublicTracking_FiltersMediaType(t *testing.T) {
	repo := new(MockTrackingRepository)
	uc := NewListPublicTrackingUseCase(repo)
	mt := valueobject.MediaTypeMovie
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("user-1"), domain.TrackingStatusCompleted, &mt, 20, "").Return(&ports.PublicTrackingRepositoryPage{}, nil)
	_, err := uc.Execute(context.Background(), ListPublicTrackingInput{UserId: "user-1", Status: "COMPLETED", MediaType: "MOVIE"})
	require.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestListPublicTracking_InvalidStatus(t *testing.T) {
	repo := new(MockTrackingRepository)
	uc := NewListPublicTrackingUseCase(repo)
	_, err := uc.Execute(context.Background(), ListPublicTrackingInput{UserId: "user-1", Status: "BAD"})
	assert.Error(t, err)
	repo.AssertNotCalled(t, "ListPublicByUser")
}

func TestListPublicTracking_CursorPagination(t *testing.T) {
	repo := new(MockTrackingRepository)
	uc := NewListPublicTrackingUseCase(repo)
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("user-1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 50, "abc").Return(&ports.PublicTrackingRepositoryPage{NextCursor: "def"}, nil)
	out, err := uc.Execute(context.Background(), ListPublicTrackingInput{UserId: "user-1", Limit: 500, Cursor: "abc"})
	require.NoError(t, err)
	assert.Equal(t, "def", out.NextCursor)
	repo.AssertExpectations(t)
}

func TestListPublicTracking_InvalidMediaType(t *testing.T) {
	repo := new(MockTrackingRepository)
	uc := NewListPublicTrackingUseCase(repo)
	_, err := uc.Execute(context.Background(), ListPublicTrackingInput{UserId: "user-1", MediaType: "ALBUM"})
	assert.Error(t, err)
	repo.AssertNotCalled(t, "ListPublicByUser")
}

func TestListPublicTracking_RepositoryError(t *testing.T) {
	repo := new(MockTrackingRepository)
	uc := NewListPublicTrackingUseCase(repo)
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("user-1"), domain.TrackingStatusWatching, (*valueobject.MediaType)(nil), 20, "").Return((*ports.PublicTrackingRepositoryPage)(nil), assert.AnError)
	_, err := uc.Execute(context.Background(), ListPublicTrackingInput{UserId: "user-1", Status: "WATCHING"})
	assert.Error(t, err)
	repo.AssertExpectations(t)
}

func TestListPublicTracking_MapsOutputFields(t *testing.T) {
	repo := new(MockTrackingRepository)
	uc := NewListPublicTrackingUseCase(repo)
	rating := 8
	tracked := publicTracked("m1", domain.TrackingStatusCompleted, valueobject.MediaTypeMovie)
	tracked.Rating = &rating
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("user-1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 20, "").Return(&ports.PublicTrackingRepositoryPage{Items: []*entity.TrackedMedia{tracked}}, nil)
	out, err := uc.Execute(context.Background(), ListPublicTrackingInput{UserId: "user-1"})
	require.NoError(t, err)
	require.Len(t, out.Items, 1)
	assert.Equal(t, "m1", out.Items[0].MediaId)
	assert.Equal(t, "MOVIE", out.Items[0].MediaType)
	assert.Equal(t, "COMPLETED", out.Items[0].Status)
	assert.Equal(t, &rating, out.Items[0].Rating)
	trackedWantToWatch := publicTracked("m2", domain.TrackingStatusWantToWatch, valueobject.MediaTypeSeries)
	repo.On("ListPublicByUser", mock.Anything, valueobject.NewUserId("user-1"), domain.TrackingStatusWantToWatch, (*valueobject.MediaType)(nil), 20, "").Return(&ports.PublicTrackingRepositoryPage{Items: []*entity.TrackedMedia{trackedWantToWatch}}, nil)
	out, err = uc.Execute(context.Background(), ListPublicTrackingInput{UserId: "user-1", Status: "PLAN_TO_WATCH"})
	require.NoError(t, err)
	require.Len(t, out.Items, 1)
	assert.Equal(t, "PLAN_TO_WATCH", out.Items[0].Status)
	assert.NotEmpty(t, out.Items[0].AddedAt)
	assert.NotEmpty(t, out.Items[0].LastUpdated)
	repo.AssertExpectations(t)
}
