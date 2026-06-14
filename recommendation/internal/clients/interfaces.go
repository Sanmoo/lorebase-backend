package clients

import "context"

type UserTrackingGetter interface {
	GetListByStatus(ctx context.Context, userId, mediaType, status, authToken string) ([]string, error)
}
