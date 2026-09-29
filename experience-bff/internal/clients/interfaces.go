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

type GameCatalogGetter interface {
	Search(ctx context.Context, query string, page, limit int, locale string) (*GameSearchResponse, error)
	Get(ctx context.Context, gameID string, locale string) (*Game, error)
}

type BookCatalogGetter interface {
	Search(ctx context.Context, query string, page, limit int, locale string) (*BookSearchResponse, error)
	Get(ctx context.Context, bookID string, locale string) (*Book, error)
}

type UserTrackingOperator interface {
	ListTracking(ctx context.Context, userID, status, mediaType string, page, pageSize int, authToken string, locale string, options ...ListTrackingOptions) (*ListTrackingResponse, error)
	GetTracking(ctx context.Context, userID, mediaID, mediaType, authToken string, locale string) (*TrackedMedia, error)
	StartTracking(ctx context.Context, userID, mediaID, mediaType, status string, selectedPlatform *string, hoursPlayed *float64, rating *int, review *string, authToken string, locale string) (*TrackedMedia, error)
	UpdateProgress(ctx context.Context, userID, mediaID string, req UpdateProgressRequest, authToken string, locale string) (*TrackedMedia, error)
	DeleteTracking(ctx context.Context, userID, mediaID, mediaType, authToken string, locale string) error
}

type RecommendationGetter interface {
	GetNextRecommendation(ctx context.Context, userID string, authToken string, locale string) (*Recommendation, error)
}

// ── Social ─────────────────────────────────────────

type SocialOperator interface {
	GetProfile(ctx context.Context, userId, authToken string) (*ProfileResponse, error)
	UpdateProfile(ctx context.Context, body UpdateProfileBody, authToken string) (*ProfileResponse, error)
	UpdateAvatar(ctx context.Context, body []byte, contentType, authToken string) (*ProfileResponse, error)
	Follow(ctx context.Context, userId, authToken string) error
	Unfollow(ctx context.Context, userId, authToken string) error
	ListFollowing(ctx context.Context, userId string, limit int, cursor, authToken string) (*ListResponse, error)
	ListFollowers(ctx context.Context, userId string, limit int, cursor, authToken string) (*ListResponse, error)
	GetFeed(ctx context.Context, limit int, cursor, authToken string) (*FeedResponse, error)
	Discover(ctx context.Context, limit int, cursor, authToken string) (*DiscoveryResponse, error)
	GetProfileActivity(ctx context.Context, userId string, limit int, cursor, authToken string) (*ProfileActivityResponse, error)
	GetProfileAffinity(ctx context.Context, userId, authToken string) (*ProfileAffinityResponse, error)
	GetProfileLists(ctx context.Context, userId, status, mediaType string, limit int, cursor, authToken string) (*ProfileListsResponse, error)
}

// ProfileResponse represents a user profile.
type ProfileResponse struct {
	UserId         string `json:"userId"`
	Username       string `json:"username"`
	DisplayName    string `json:"displayName"`
	AvatarURL      string `json:"avatarUrl"`
	Bio            string `json:"bio,omitempty"`
	FollowingCount int    `json:"followingCount"`
	FollowerCount  int    `json:"followerCount"`
	IsFollowedByMe bool   `json:"isFollowedByMe"`
	FollowsMe      bool   `json:"followsMe"`
	IsPublic       bool   `json:"isPublic"`
}

// UpdateProfileBody is the request body for updating a profile.
type UpdateProfileBody struct {
	Username    string `json:"username,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	AvatarURL   string `json:"avatarUrl"`
	Bio         string `json:"bio,omitempty"`
	IsPublic    bool   `json:"isPublic"`
}

// FollowItem represents a user entry in follow lists.
type FollowItem struct {
	UserId      string `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
	IsFollowing bool   `json:"isFollowing"`
}

// ListResponse is the response for list endpoints (following/followers).
type ListResponse struct {
	Items      []FollowItem `json:"items"`
	NextCursor string       `json:"nextCursor"`
	HasMore    bool         `json:"hasMore"`
	Limit      int          `json:"limit"`
}

// FeedUser represents the user in a feed item.
type FeedUser struct {
	UserId      string `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
}

// FeedMedia represents enriched media in a feed item.
type FeedMedia struct {
	MediaId   string `json:"mediaId"`
	MediaType string `json:"mediaType"`
	Title     string `json:"title"`
	PosterURL string `json:"posterUrl"`
}

// FeedItem represents a single feed entry.
type FeedItem struct {
	ID           string                 `json:"id,omitempty"`
	EventId      string                 `json:"eventId,omitempty"`
	UserId       string                 `json:"userId,omitempty"`
	User         FeedUser               `json:"user"`
	Action       string                 `json:"action,omitempty"`
	ActivityType string                 `json:"activityType,omitempty"`
	MediaId      string                 `json:"mediaId,omitempty"`
	MediaType    string                 `json:"mediaType,omitempty"`
	MediaTitle   string                 `json:"mediaTitle,omitempty"`
	Media        *FeedMedia             `json:"media,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt    string                 `json:"createdAt"`
}

// FeedResponse is the response for the feed endpoint.
type FeedResponse struct {
	Items      []FeedItem `json:"items"`
	TotalCount int        `json:"totalCount"`
	Page       int        `json:"page"`
	Limit      int        `json:"limit"`
	NextCursor string     `json:"nextCursor"`
	HasMore    bool       `json:"hasMore"`
}

// DiscoverMedia represents enriched common media in discovery and affinity responses.
type DiscoverMedia struct {
	MediaId   string `json:"mediaId"`
	MediaType string `json:"mediaType"`
	Title     string `json:"title"`
	PosterURL string `json:"posterUrl"`
}

// DiscoveryItem represents a user in discovery results.
type DiscoveryItem struct {
	UserId         string          `json:"userId"`
	Username       string          `json:"username,omitempty"`
	DisplayName    string          `json:"displayName"`
	AvatarURL      string          `json:"avatarUrl"`
	Bio            string          `json:"bio,omitempty"`
	AffinityScore  float64         `json:"affinityScore,omitempty"`
	CommonGenres   []string        `json:"commonGenres,omitempty"`
	CommonMediaIds []string        `json:"commonMediaIds,omitempty"`
	CommonMedia    []DiscoverMedia `json:"commonMedia,omitempty"`
	IsFollowing    bool            `json:"isFollowing"`
	IsFollowedByMe bool            `json:"isFollowedByMe"`
}

// DiscoveryResponse is the response from the discover endpoint.
type DiscoveryResponse struct {
	Items      []DiscoveryItem `json:"items"`
	Total      int             `json:"total"`
	NextCursor string          `json:"nextCursor"`
	HasMore    bool            `json:"hasMore"`
}

// ProfileActivityResponse is the response for public profile activity.
type ProfileActivityResponse struct {
	Items      []ProfileActivityItem `json:"items"`
	NextCursor string                `json:"nextCursor"`
	HasMore    bool                  `json:"hasMore"`
}

type ProfileActivityItem struct {
	EventId        string                 `json:"eventId"`
	UserId         string                 `json:"userId"`
	ActivityType   string                 `json:"activityType"`
	MediaId        string                 `json:"mediaId"`
	MediaType      string                 `json:"mediaType"`
	MediaTitle     string                 `json:"mediaTitle"`
	MediaPosterURL string                 `json:"mediaPosterUrl,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt      string                 `json:"createdAt"`
}

type ProfileAffinityResponse struct {
	UserId         string          `json:"userId"`
	AffinityScore  float64         `json:"affinityScore"`
	CommonGenres   []string        `json:"commonGenres"`
	CommonMediaIds []string        `json:"commonMediaIds"`
	CommonMedia    []DiscoverMedia `json:"commonMedia"`
}

type ProfileListsResponse struct {
	Items      []ProfileListItem `json:"items"`
	NextCursor string            `json:"nextCursor"`
	HasMore    bool              `json:"hasMore"`
}

type ProfileListItem struct {
	MediaId     string `json:"mediaId"`
	MediaType   string `json:"mediaType"`
	Status      string `json:"status"`
	Title       string `json:"title"`
	PosterURL   string `json:"posterUrl"`
	Rating      *int   `json:"rating,omitempty"`
	Review      string `json:"review,omitempty"`
	StartedAt   string `json:"startedAt,omitempty"`
	CompletedAt string `json:"completedAt,omitempty"`
	UpdatedAt   string `json:"updatedAt"`
}
