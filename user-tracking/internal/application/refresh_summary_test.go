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
	uc := NewRefreshSummaryUseCase(repo, queue, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, nil), 30, 120, func() time.Time { return now })

	require.NoError(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")))

	assert.Equal(t, []string{"u1"}, queue.enqueued)
}

func TestRefreshSummaryUseCase_DefersBeforeRecomputeAfterErrors(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	recomputeAfter := now.Add(10 * time.Second)
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &now, RecomputeAfter: &recomputeAfter}}}
	uc := NewRefreshSummaryUseCase(repo, nil, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, nil), 30, 120, func() time.Time { return now })
	require.Error(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")))

	uc = NewRefreshSummaryUseCase(repo, &fakeSummaryQueue{err: errFakeSummaryQueue}, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, nil), 30, 120, func() time.Time { return now })
	require.ErrorIs(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")), errFakeSummaryQueue)
}

func TestRefreshSummaryUseCase_ComputeFailureReturnsClearError(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}, clearErr: assert.AnError}
	trackingRepo := new(MockTrackingRepository)
	trackingRepo.On("ListByUser", mock.Anything, valueobject.NewUserId("u1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia(nil)), errFakeSummaryQueue).Once()
	uc := NewRefreshSummaryUseCase(repo, nil, NewGetSummaryUseCase(trackingRepo, nil, nil, nil, func() time.Time { return now }), 30, 120, func() time.Time { return now })

	require.ErrorIs(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")), assert.AnError)
	trackingRepo.AssertExpectations(t)
}

func TestRefreshSummaryUseCase_LockNotAcquiredReturnsNilWithoutQueue(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	acquire := false
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}, acquire: &acquire}
	uc := NewRefreshSummaryUseCase(repo, nil, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, nil), 45, 120, func() time.Time { return now })

	require.NoError(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")))
}

func TestRefreshSummaryUseCase_LockNotAcquiredReturnsNilAndDoesNotEnqueue(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	acquire := false
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}, acquire: &acquire}
	queue := &fakeSummaryQueue{}
	uc := NewRefreshSummaryUseCase(repo, queue, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, nil), 45, 120, func() time.Time { return now })

	require.NoError(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")))

	assert.Empty(t, queue.enqueued)
	assert.Empty(t, queue.delays)
}

func TestRefreshSummaryUseCase_ComputeFailureClearsLock(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}}
	trackingRepo := new(MockTrackingRepository)
	computeErr := assert.AnError
	trackingRepo.On("ListByUser", mock.Anything, valueobject.NewUserId("u1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia(nil)), computeErr).Once()
	queue := &fakeSummaryQueue{}
	uc := NewRefreshSummaryUseCase(repo, queue, NewGetSummaryUseCase(trackingRepo, nil, nil, nil, func() time.Time { return now }), 30, 120, func() time.Time { return now })

	require.ErrorIs(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")), computeErr)

	assert.Equal(t, []string{"u1"}, repo.clearedLocks)
	assert.Nil(t, repo.items["u1"].RecomputeInFlightUntil)
	assert.Empty(t, queue.enqueued)
	trackingRepo.AssertExpectations(t)
}

func TestRefreshSummaryUseCase_RecomputesAndSaves(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}}
	trackingRepo := new(MockTrackingRepository)
	trackingRepo.On("ListByUser", mock.Anything, valueobject.NewUserId("u1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{}), nil)
	uc := NewRefreshSummaryUseCase(repo, &fakeSummaryQueue{}, NewGetSummaryUseCase(trackingRepo, nil, nil, nil, func() time.Time { return now }), 30, 120, func() time.Time { return now })

	require.NoError(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")))

	assert.NotNil(t, repo.items["u1"])
	assert.Nil(t, repo.items["u1"].DirtySince)
	assert.Equal(t, 0, repo.items["u1"].TotalTracked)
	trackingRepo.AssertExpectations(t)
}

func TestRefreshSummaryUseCase_SaveErrorReturnsError(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}, saveErr: assert.AnError}
	trackingRepo := new(MockTrackingRepository)
	trackingRepo.On("ListByUser", mock.Anything, valueobject.NewUserId("u1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{}), nil)
	uc := NewRefreshSummaryUseCase(repo, &fakeSummaryQueue{}, NewGetSummaryUseCase(trackingRepo, nil, nil, nil, func() time.Time { return now }), 30, 120, func() time.Time { return now })

	require.ErrorIs(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")), assert.AnError)
}

func TestRefreshSummaryUseCase_DirtyChangedConditionalSaveReturnsNil(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	repo := &fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}, saveErr: ports.ErrSummaryDirtySinceChanged}
	trackingRepo := new(MockTrackingRepository)
	trackingRepo.On("ListByUser", mock.Anything, valueobject.NewUserId("u1"), domain.TrackingStatus(""), (*valueobject.MediaType)(nil), 200, "").Return(trackingPage([]*entity.TrackedMedia{}), nil)
	uc := NewRefreshSummaryUseCase(repo, &fakeSummaryQueue{}, NewGetSummaryUseCase(trackingRepo, nil, nil, nil, func() time.Time { return now }), 30, 120, func() time.Time { return now })

	require.NoError(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")))
	assert.NotNil(t, repo.items["u1"].DirtySince)
	trackingRepo.AssertExpectations(t)
}

func TestNewRefreshSummaryUseCase_Defaults(t *testing.T) {
	uc := NewRefreshSummaryUseCase(&fakeSummaryRepo{}, nil, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, nil), 0, 0, nil)
	assert.Equal(t, 30, uc.debounceSeconds)
	assert.Equal(t, 120, uc.lockSeconds)
	assert.NotNil(t, uc.now)
}

func TestRefreshSummaryUseCase_Execute_ReturnsGetSummaryErrorAndIgnoresCleanOrMissing(t *testing.T) {
	uc := NewRefreshSummaryUseCase(&fakeSummaryRepoWithErrors{getErr: assert.AnError}, nil, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, nil), 1, 1, time.Now)
	require.ErrorIs(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")), assert.AnError)

	uc = NewRefreshSummaryUseCase(&fakeSummaryRepo{items: map[string]*ports.PersistedSummary{}}, nil, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, nil), 1, 1, time.Now)
	require.NoError(t, uc.Execute(context.Background(), valueobject.NewUserId("missing")))
	uc = NewRefreshSummaryUseCase(&fakeSummaryRepo{items: map[string]*ports.PersistedSummary{"u1": {UserId: valueobject.NewUserId("u1")}}}, nil, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, nil), 1, 1, time.Now)
	require.NoError(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")))
}

func TestRefreshSummaryUseCase_Execute_ReturnsAcquireError(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	repo := &fakeAcquireErrorSummaryRepo{item: &ports.PersistedSummary{UserId: valueobject.NewUserId("u1"), DirtySince: &dirty, RecomputeAfter: &dirty}}
	uc := NewRefreshSummaryUseCase(repo, nil, NewGetSummaryUseCase(new(MockTrackingRepository), nil, nil, nil, nil), 1, 1, func() time.Time { return now })
	require.ErrorIs(t, uc.Execute(context.Background(), valueobject.NewUserId("u1")), assert.AnError)
}

type fakeAcquireErrorSummaryRepo struct{ item *ports.PersistedSummary }

func (f *fakeAcquireErrorSummaryRepo) GetSummary(ctx context.Context, userId valueobject.UserId) (*ports.PersistedSummary, error) {
	return f.item, nil
}
func (f *fakeAcquireErrorSummaryRepo) GetSummaries(ctx context.Context, userIds []valueobject.UserId) (map[string]*ports.PersistedSummary, error) {
	return nil, nil
}
func (f *fakeAcquireErrorSummaryRepo) SaveComputedSummary(ctx context.Context, summary *ports.PersistedSummary, observedDirtySince *time.Time) error {
	return nil
}
func (f *fakeAcquireErrorSummaryRepo) MarkDirty(ctx context.Context, userId valueobject.UserId, now time.Time, recomputeAfter time.Time) error {
	return nil
}
func (f *fakeAcquireErrorSummaryRepo) ClearRecomputeLock(ctx context.Context, userId valueobject.UserId, observedDirtySince *time.Time) error {
	return nil
}
func (f *fakeAcquireErrorSummaryRepo) TryAcquireRecomputeLock(ctx context.Context, userId valueobject.UserId, now time.Time, lockUntil time.Time) (bool, *ports.PersistedSummary, error) {
	return false, nil, assert.AnError
}
