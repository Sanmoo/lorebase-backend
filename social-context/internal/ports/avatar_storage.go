package ports

import (
	"context"
	"io"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

type SaveAvatarInput struct {
	UserId      valueobject.UserId
	Content     io.Reader
	ContentType string
	Extension   string
	Size        int64
}

type SaveAvatarOutput struct {
	URL string
	Key string
}

type AvatarStorage interface {
	SaveAvatar(ctx context.Context, input SaveAvatarInput) (*SaveAvatarOutput, error)
	DeleteAvatarByURL(ctx context.Context, avatarURL string) error
}
