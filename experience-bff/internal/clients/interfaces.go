package clients

import "context"

type SeriesCatalogGetter interface {
	Search(ctx context.Context, query string, limit int, locale string) (*SearchResponse, error)
	Get(ctx context.Context, seriesID string, locale string) (*Series, error)
}

type MovieCatalogGetter interface {
	Search(ctx context.Context, query string, limit int, locale string) (*SearchResponse, error)
	Get(ctx context.Context, movieID string, locale string) (*Movie, error)
}

type UserTrackingOperator interface {
	ListTracking(ctx context.Context, userID, status, mediaType string, page, pageSize int, authToken string, locale string, includeSeries ...bool) (*ListTrackingResponse, error)
	StartTracking(ctx context.Context, userID, mediaID, mediaType, status, authToken string, locale string) (*TrackedMedia, error)
	UpdateProgress(ctx context.Context, userID, mediaID string, req UpdateProgressRequest, authToken string, locale string) (*TrackedMedia, error)
	DeleteTracking(ctx context.Context, userID, mediaID, authToken string, locale string) error
}

type RecommendationGetter interface {
	GetNextRecommendation(ctx context.Context, userID string, authToken string, locale string) (*Recommendation, error)
}
