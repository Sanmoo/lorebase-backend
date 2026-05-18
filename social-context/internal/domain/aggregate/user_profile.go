package aggregate

import (
	"time"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

type UserProfile struct {
	UserId      valueobject.UserId
	DisplayName string
	AvatarUrl   string
	IsPublic    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewUserProfile(userId valueobject.UserId, displayName, avatarUrl string, isPublic bool) *UserProfile {
	now := time.Now().UTC()
	return &UserProfile{
		UserId:      userId,
		DisplayName: displayName,
		AvatarUrl:   avatarUrl,
		IsPublic:    isPublic,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (p *UserProfile) Update(displayName, avatarUrl string, isPublic bool) {
	p.DisplayName = displayName
	p.AvatarUrl = avatarUrl
	p.IsPublic = isPublic
	p.UpdatedAt = time.Now().UTC()
}
