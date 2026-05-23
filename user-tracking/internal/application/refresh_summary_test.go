package application

import (
	"context"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRefreshSummaryUseCase_DefersBeforeRecomputeAfter(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	recomputeAfter := now.Add(10 * time.Second)
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &now, RecomputeAfter: &recomputeAfter}}}
	queue := &fakeSummaryQueue{}
	uc := NewRefreshSummaryUseCase(repo, queue, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil), 30, 120, func() time.Time { return now })

	require.NoError(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")))

	assert.Equal(t, []string{"u1"}, queue.enqueued)
}

func TestRefreshSummaryUseCase_ReenqueuesAndReturnsErrorWhenLockNotAcquiredWithoutQueue(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	acquire := false
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}, acquire: &acquire}
	uc := NewRefreshSummaryUseCase(repo, nil, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil), 45, 120, func() time.Time { return now })

	err := uc.Execute(context.Background(), valueobject.NewUserId("u1"))

	require.Error(t, err)
}

func TestRefreshSummaryUseCase_ReenqueuesWhenLockNotAcquired(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	acquire := false
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}, acquire: &acquire}
	queue := &fakeSummaryQueue{}
	uc := NewRefreshSummaryUseCase(repo, queue, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil), 45, 120, func() time.Time { return now })

	require.NoError(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")))

	assert.Equal(t, []string{"u1"}, queue.enqueued)
	assert.Equal(t, []int32{45}, queue.delays)
}

func TestRefreshSummaryUseCase_ReturnsRetryableErrorWhenLockNotAcquiredAndEnqueueFails(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	acquire := false
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}, acquire: &acquire}
	uc := NewRefreshSummaryUseCase(repo, &fakeSummaryQueue{err: errFakeSummaryQueue}, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil), 45, 120, func() time.Time { return now })

	err := uc.Execute(context.Background(), valueobject.NewUserId("u1"))

	require.ErrorIs(t, err, errFakeSummaryQueue)
}

func TestRefreshSummaryUseCase_ComputeFailureThenLockNotAcquiredDoesNotAck(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}}
	trackingRepo := new(MockTrackingRepository)
	computeErr := assert.AnError
	trackingRepo.On("ListByUser", mock.Anything, valueobject.NewUserId("u1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200).Return([]*entity.TrackedMedia(nil), computeErr).Once()
	queue := &fakeSummaryQueue{}
	uc := NewRefreshSummaryUseCase(repo, queue, NewGetSummaryUseCase(trackingRepo, nil, nil, func() time.Time { return now }), 30, 120, func() time.Time { return now })

	require.ErrorIs(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")), computeErr)
	acquire := false
	repo.acquire = &acquire
	require.NoError(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")))

	assert.Equal(t, []string{"u1"}, queue.enqueued)
	trackingRepo.AssertExpectations(t)
}

func TestRefreshSummaryUseCase_RecomputesAndSaves(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}}
	trackingRepo := new(MockTrackingRepository)
	trackingRepo.On("ListByUser", mock.Anything, valueobject.NewUserId("u1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200).Return([]*entity.TrackedMedia{}, nil)
	uc := NewRefreshSummaryUseCase(repo, &fakeSummaryQueue{}, NewGetSummaryUseCase(trackingRepo, nil, nil, func() time.Time { return now }), 30, 120, func() time.Time { return now })

	require.NoError(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")))

	assert.NotNil(t, repo.items["u1"])
	assert.Nil(t, repo.items["u1"].DirtySince)
	assert.Equal(t, 0, repo.items["u1"].TotalTracked)
	trackingRepo.AssertExpectations(t)
}
