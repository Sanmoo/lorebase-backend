package entity

import (
	"time"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

type FollowRelationship struct {
	FollowerId valueobject.UserId
	FollowedId valueobject.UserId
	FollowedAt time.Time
}

func NewFollowRelationship(followerId, followedId valueobject.UserId) *FollowRelationship {
	if followerId.String() == followedId.String() {
		panic("cannot follow yourself")
	}
	return &FollowRelationship{
		FollowerId: followerId,
		FollowedId: followedId,
		FollowedAt: time.Now().UTC(),
	}
}
