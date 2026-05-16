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
	ListTracking(ctx context.Context, userID, status, mediaType string, page, pageSize int, authToken string, locale string, includeMedia ...bool) (*ListTrackingResponse, error)
	StartTracking(ctx context.Context, userID, mediaID, mediaType, status, authToken string, locale string) (*TrackedMedia, error)
	UpdateProgress(ctx context.Context, userID, mediaID string, req UpdateProgressRequest, authToken string, locale string) (*TrackedMedia, error)
	DeleteTracking(ctx context.Context, userID, mediaID, authToken string, locale string) error
}

type RecommendationGetter interface {
	GetNextRecommendation(ctx context.Context, userID string, authToken string, locale string) (*Recommendation, error)
}

// ── Social ─────────────────────────────────────────

type SocialOperator interface {
	GetProfile(ctx context.Context, userId, authToken string) (*ProfileResponse, error)
	UpdateProfile(ctx context.Context, body UpdateProfileBody, authToken string) (*ProfileResponse, error)
	Follow(ctx context.Context, userId, authToken string) error
	Unfollow(ctx context.Context, userId, authToken string) error
	ListFollowing(ctx context.Context, userId string, page, limit int, authToken string) (*ListResponse, error)
	ListFollowers(ctx context.Context, userId string, page, limit int, authToken string) (*ListResponse, error)
	GetFeed(ctx context.Context, page, limit int, authToken string) (*FeedResponse, error)
	Discover(ctx context.Context, limit int, authToken string) (*DiscoveryResponse, error)
}

// ProfileResponse represents a user profile.
type ProfileResponse struct {
	UserId         string `json:"userId"`
	Username       string `json:"username"`
	DisplayName    string `json:"displayName"`
	AvatarURL      string `json:"avatarUrl,omitempty"`
	Bio            string `json:"bio,omitempty"`
	FollowingCount int    `json:"followingCount"`
	FollowersCount int    `json:"followersCount"`
	IsFollowing    bool   `json:"isFollowing"`
}

// UpdateProfileBody is the request body for updating a profile.
type UpdateProfileBody struct {
	Username    string `json:"username,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
	Bio         string `json:"bio,omitempty"`
}

// FollowItem represents a user entry in follow lists.
type FollowItem struct {
	UserId      string `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
	IsFollowing bool   `json:"isFollowing"`
}

// ListResponse is the response for list endpoints (following/followers).
type ListResponse struct {
	Items      []FollowItem `json:"items"`
	TotalCount int          `json:"totalCount"`
	Page       int          `json:"page"`
	Limit      int          `json:"limit"`
}

// FeedUser represents the user in a feed item.
type FeedUser struct {
	UserId      string `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
}

// FeedItem represents a single feed entry.
type FeedItem struct {
	ID        string   `json:"id"`
	User      FeedUser `json:"user"`
	Action    string   `json:"action"`
	MediaId   string   `json:"mediaId,omitempty"`
	MediaType string   `json:"mediaType,omitempty"`
	CreatedAt string   `json:"createdAt"`
}

// FeedResponse is the response for the feed endpoint.
type FeedResponse struct {
	Items      []FeedItem `json:"items"`
	TotalCount int        `json:"totalCount"`
	Page       int        `json:"page"`
	Limit      int        `json:"limit"`
}

// DiscoveryItem represents a user in discovery results.
type DiscoveryItem struct {
	UserId      string `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
	Bio         string `json:"bio,omitempty"`
	IsFollowing bool   `json:"isFollowing"`
}

// DiscoveryResponse is the response from the discover endpoint.
type DiscoveryResponse struct {
	Items []DiscoveryItem `json:"items"`
	Total int             `json:"total"`
}
