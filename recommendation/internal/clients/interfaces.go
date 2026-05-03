package clients

import "context"

type UserTrackingGetter interface {
	GetWantToWatchList(ctx context.Context, userId string, authToken string) ([]string, error)
}
