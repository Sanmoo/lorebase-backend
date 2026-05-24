package ports

import (
	"context"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

type ActivityPage struct {
	Items      []*entity.ActivityEvent
	NextCursor string
	HasMore    bool
}

type FollowPage struct {
	Items      []*entity.FollowRelationship
	NextCursor string
	HasMore    bool
}

type SocialRepository interface {
	GetProfile(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error)
	SaveProfile(ctx context.Context, profile *aggregate.UserProfile) error
	ListPublicProfiles(ctx context.Context) ([]*aggregate.UserProfile, error)

	Follow(ctx context.Context, relationship *entity.FollowRelationship) error
	Unfollow(ctx context.Context, followerId, followedId valueobject.UserId) error
	IsFollowing(ctx context.Context, followerId, followedId valueobject.UserId) (bool, error)
	ListFollowing(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*FollowPage, error)
	ListFollowers(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*FollowPage, error)
	CountFollowing(ctx context.Context, userId valueobject.UserId) (int, error)
	CountFollowers(ctx context.Context, userId valueobject.UserId) (int, error)

	SaveActivityEvent(ctx context.Context, event *entity.ActivityEvent) error
	GetFeed(ctx context.Context, followedUserIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error)
	ListActivityByUser(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ActivityPage, error)
}
