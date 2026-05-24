package application

import (
	"context"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

// ---------------------------------------------------------------------------
// mockSocialRepository — implements ports.SocialRepository via function fields
// ---------------------------------------------------------------------------

type mockSocialRepository struct {
	getProfileFn         func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error)
	saveProfileFn        func(ctx context.Context, profile *aggregate.UserProfile) error
	listPublicProfilesFn func(ctx context.Context) ([]*aggregate.UserProfile, error)
	followFn             func(ctx context.Context, relationship *entity.FollowRelationship) error
	unfollowFn           func(ctx context.Context, followerId, followedId valueobject.UserId) error
	isFollowingFn        func(ctx context.Context, followerId, followedId valueobject.UserId) (bool, error)
	listFollowingFn      func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error)
	listFollowersFn      func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error)
	countFollowingFn     func(ctx context.Context, userId valueobject.UserId) (int, error)
	countFollowersFn     func(ctx context.Context, userId valueobject.UserId) (int, error)
	saveActivityEventFn  func(ctx context.Context, event *entity.ActivityEvent) error
	getFeedFn            func(ctx context.Context, followedUserIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error)
	listActivityByUserFn func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error)
}

func (m *mockSocialRepository) GetProfile(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
	return m.getProfileFn(ctx, userId)
}

func (m *mockSocialRepository) SaveProfile(ctx context.Context, profile *aggregate.UserProfile) error {
	return m.saveProfileFn(ctx, profile)
}

func (m *mockSocialRepository) ListPublicProfiles(ctx context.Context) ([]*aggregate.UserProfile, error) {
	return m.listPublicProfilesFn(ctx)
}

func (m *mockSocialRepository) Follow(ctx context.Context, relationship *entity.FollowRelationship) error {
	return m.followFn(ctx, relationship)
}

func (m *mockSocialRepository) Unfollow(ctx context.Context, followerId, followedId valueobject.UserId) error {
	return m.unfollowFn(ctx, followerId, followedId)
}

func (m *mockSocialRepository) IsFollowing(ctx context.Context, followerId, followedId valueobject.UserId) (bool, error) {
	return m.isFollowingFn(ctx, followerId, followedId)
}

func (m *mockSocialRepository) ListFollowing(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
	return m.listFollowingFn(ctx, userId, limit, cursor)
}

func (m *mockSocialRepository) ListFollowers(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
	return m.listFollowersFn(ctx, userId, limit, cursor)
}

func (m *mockSocialRepository) CountFollowing(ctx context.Context, userId valueobject.UserId) (int, error) {
	return m.countFollowingFn(ctx, userId)
}

func (m *mockSocialRepository) CountFollowers(ctx context.Context, userId valueobject.UserId) (int, error) {
	return m.countFollowersFn(ctx, userId)
}

func (m *mockSocialRepository) SaveActivityEvent(ctx context.Context, event *entity.ActivityEvent) error {
	return m.saveActivityEventFn(ctx, event)
}

func (m *mockSocialRepository) GetFeed(ctx context.Context, followedUserIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
	return m.getFeedFn(ctx, followedUserIds, limit)
}

func (m *mockSocialRepository) ListActivityByUser(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
	return m.listActivityByUserFn(ctx, userId, limit, cursor)
}

// Compile-time check that mockSocialRepository implements ports.SocialRepository.
var _ ports.SocialRepository = (*mockSocialRepository)(nil)

// ---------------------------------------------------------------------------
// mockUserTrackingClient — implements ports.UserTrackingSummaryClient
// ---------------------------------------------------------------------------

type mockUserTrackingClient struct {
	getSummaryFn   func(ctx context.Context, userId valueobject.UserId) (*ports.GenreSummary, error)
	getSummariesFn func(ctx context.Context, userIds []valueobject.UserId) (map[string]*ports.GenreSummary, error)
}

func (m *mockUserTrackingClient) GetSummary(ctx context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
	return m.getSummaryFn(ctx, userId)
}

func (m *mockUserTrackingClient) GetSummaries(ctx context.Context, userIds []valueobject.UserId) (map[string]*ports.GenreSummary, error) {
	if m.getSummariesFn != nil {
		return m.getSummariesFn(ctx, userIds)
	}
	summaries := make(map[string]*ports.GenreSummary, len(userIds))
	for _, userId := range userIds {
		summary, err := m.getSummaryFn(ctx, userId)
		if err != nil {
			return nil, err
		}
		summaries[userId.String()] = summary
	}
	return summaries, nil
}

// Compile-time check that mockUserTrackingClient implements ports.UserTrackingSummaryClient.
var _ ports.UserTrackingSummaryClient = (*mockUserTrackingClient)(nil)
