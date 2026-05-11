package clients

import "context"

type SeriesCatalogGetter interface {
	Search(ctx context.Context, query string, limit int, locale string) (*SearchResponse, error)
	Get(ctx context.Context, seriesID string, locale string) (*Series, error)
}

type UserTrackingOperator interface {
	ListTracking(ctx context.Context, userID, status string, page, pageSize int, authToken string, locale string, includeSeries ...bool) (*ListTrackingResponse, error)
	StartTracking(ctx context.Context, userID, seriesID, status, authToken string, locale string) (*TrackedSeries, error)
	UpdateProgress(ctx context.Context, userID, seriesID string, req UpdateProgressRequest, authToken string, locale string) (*TrackedSeries, error)
	DeleteTracking(ctx context.Context, userID, seriesID, authToken string, locale string) error
}

type RecommendationGetter interface {
	GetNextRecommendation(ctx context.Context, userID string, authToken string, locale string) (*Recommendation, error)
}
