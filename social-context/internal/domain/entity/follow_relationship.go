package entity

import (
	"errors"
	"time"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

type FollowRelationship struct {
	FollowerId valueobject.UserId
	FollowedId valueobject.UserId
	FollowedAt time.Time
}

func NewFollowRelationship(followerId, followedId valueobject.UserId) (*FollowRelationship, error) {
	if followerId.String() == followedId.String() {
		return nil, errors.New("cannot follow yourself")
	}
	return &FollowRelationship{
		FollowerId: followerId,
		FollowedId: followedId,
		FollowedAt: time.Now().UTC(),
	}, nil
}
