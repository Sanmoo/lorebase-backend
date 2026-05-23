package application

import (
	"context"
	"fmt"
	"time"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

// RefreshSummaryUseCase recomputes dirty persisted summaries from the async queue.
type RefreshSummaryUseCase struct {
	summaryRepo     ports.SummaryRepository
	queue           ports.SummaryRefreshQueue
	getSummary      *GetSummaryUseCase
	debounceSeconds int
	lockSeconds     int
	now             func() time.Time
}

func NewRefreshSummaryUseCase(summaryRepo ports.SummaryRepository, queue ports.SummaryRefreshQueue, getSummary *GetSummaryUseCase, debounceSeconds int, lockSeconds int, now func() time.Time) *RefreshSummaryUseCase {
	if debounceSeconds <= 0 {
		debounceSeconds = 30
	}
	if lockSeconds <= 0 {
		lockSeconds = 120
	}
	if now == nil {
		now = time.Now
	}
	return &RefreshSummaryUseCase{summaryRepo: summaryRepo, queue: queue, getSummary: getSummary, debounceSeconds: debounceSeconds, lockSeconds: lockSeconds, now: now}
}

func (uc *RefreshSummaryUseCase) Execute(ctx context.Context, userId valueobject.UserId) error {
	current, err := uc.summaryRepo.GetSummary(ctx, userId)
	if err != nil || current == nil || current.DirtySince == nil {
		return err
	}

	now := uc.now().UTC()
	if current.RecomputeAfter != nil && current.RecomputeAfter.After(now) {
		return uc.deferRefresh(ctx, userId)
	}

	acquired, locked, err := uc.summaryRepo.TryAcquireRecomputeLock(ctx, userId, now, now.Add(time.Duration(uc.lockSeconds)*time.Second))
	if err != nil {
		return err
	}
	if !acquired {
		return uc.deferRefresh(ctx, userId)
	}

	fresh, err := uc.getSummary.ComputeFresh(ctx, userId)
	if err != nil {
		return err
	}
	return uc.summaryRepo.SaveComputedSummary(ctx, persistedFromSummary(userId, fresh, now), locked.DirtySince)
}

func (uc *RefreshSummaryUseCase) deferRefresh(ctx context.Context, userId valueobject.UserId) error {
	if uc.queue == nil {
		return fmt.Errorf("summary refresh for %s deferred but no queue is configured", userId.String())
	}
	if err := uc.queue.EnqueueSummaryRefresh(ctx, userId, int32(uc.debounceSeconds)); err != nil {
		return fmt.Errorf("defer summary refresh for %s: %w", userId.String(), err)
	}
	return nil
}
