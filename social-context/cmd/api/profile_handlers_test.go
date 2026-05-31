package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/social-context/internal/application"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/service"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type handlerRepo struct {
	profiles      map[string]*aggregate.UserProfile
	activity      *ports.ActivityPage
	relationships map[string]bool
}

func (r *handlerRepo) GetProfile(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
	if p, ok := r.profiles[userId.String()]; ok {
		return p, nil
	}
	return nil, sharederrors.NewNotFound("UserProfile")
}
func (r *handlerRepo) SaveProfile(ctx context.Context, profile *aggregate.UserProfile) error {
	return nil
}
func (r *handlerRepo) ListPublicProfiles(ctx context.Context) ([]*aggregate.UserProfile, error) {
	return nil, nil
}
func (r *handlerRepo) Follow(ctx context.Context, relationship *entity.FollowRelationship) error {
	return nil
}
func (r *handlerRepo) Unfollow(ctx context.Context, followerId, followedId valueobject.UserId) error {
	return nil
}
func followKey(followerId, followedId valueobject.UserId) string {
	return followerId.String() + "->" + followedId.String()
}

func (r *handlerRepo) IsFollowing(ctx context.Context, followerId, followedId valueobject.UserId) (bool, error) {
	return r.relationships[followKey(followerId, followedId)], nil
}
func (r *handlerRepo) ListFollowing(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
	return &ports.FollowPage{}, nil
}
func (r *handlerRepo) ListFollowers(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
	return &ports.FollowPage{}, nil
}
func (r *handlerRepo) CountFollowing(ctx context.Context, userId valueobject.UserId) (int, error) {
	return 0, nil
}
func (r *handlerRepo) CountFollowers(ctx context.Context, userId valueobject.UserId) (int, error) {
	return 0, nil
}
func (r *handlerRepo) SaveActivityEvent(ctx context.Context, event *entity.ActivityEvent) error {
	return nil
}
func (r *handlerRepo) GetFeed(ctx context.Context, followedUserIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
	return nil, nil
}
func (r *handlerRepo) ListActivityByUser(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
	return r.activity, nil
}

type handlerTrackingClient struct{}

func (c handlerTrackingClient) GetSummary(ctx context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
	return &ports.GenreSummary{Genres: valueobject.GenreVector{"Drama": 3}, RecentMedia: []ports.MediaSummary{{MediaId: "m1", MediaType: "MOVIE", Title: "Movie"}}, Total: 1}, nil
}
func (c handlerTrackingClient) GetSummaries(ctx context.Context, userIds []valueobject.UserId) (map[string]*ports.GenreSummary, error) {
	summaries := make(map[string]*ports.GenreSummary, len(userIds))
	for _, userId := range userIds {
		summary, err := c.GetSummary(ctx, userId)
		if err != nil {
			return nil, err
		}
		summaries[userId.String()] = summary
	}
	return summaries, nil
}
func (handlerTrackingClient) ListPublicTracking(ctx context.Context, input ports.PublicTrackingListInput) (*ports.PublicTrackingListOutput, error) {
	return &ports.PublicTrackingListOutput{Items: []ports.PublicTrackingItem{{MediaId: "m1", MediaType: "MOVIE", Status: "COMPLETED", Title: "Movie"}}}, nil
}

func setupProfileHandlerTest(t *testing.T, targetPublic bool) {
	t.Helper()
	event, err := entity.NewActivityEvent(valueobject.NewEventId(), valueobject.NewUserId("target-user"), valueobject.ActivityTypeCompleted, valueobject.NewMediaId("m1"), valueobject.MediaType("MOVIE"), "Movie", nil)
	if err != nil {
		t.Fatalf("event: %v", err)
	}
	r := &handlerRepo{profiles: map[string]*aggregate.UserProfile{
		"test-user-123": aggregate.NewUserProfile(valueobject.NewUserId("test-user-123"), "Viewer", "", true),
		"target-user":   aggregate.NewUserProfile(valueobject.NewUserId("target-user"), "Target", "", targetPublic),
	}, activity: &ports.ActivityPage{Items: []*entity.ActivityEvent{event}}, relationships: map[string]bool{}}
	repo = r
	getProfileUC = application.NewGetProfileUseCase(r)
	listProfileActivityUC = application.NewListProfileActivityUseCase(r, nil)
	client := handlerTrackingClient{}
	userTrackingListClient = client
	getProfileAffinityUC = application.NewGetProfileAffinityUseCase(r, client, service.NewDiscoveryService(), nil)
}

func TestHandleGetProfileActivity(t *testing.T) {
	setupProfileHandlerTest(t, true)
	resp := handleHTTP(context.Background(), authorizedRequest("/profiles/target-user/activity", http.MethodGet))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, resp.Body)
	}
	var body struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 1 {
		t.Fatalf("expected one activity item, got %d", len(body.Items))
	}
}

func TestHandleGetProfileAffinity(t *testing.T) {
	setupProfileHandlerTest(t, true)
	resp := handleHTTP(context.Background(), authorizedRequest("/profiles/target-user/affinity", http.MethodGet))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, resp.Body)
	}
	if !json.Valid([]byte(resp.Body)) {
		t.Fatalf("invalid json: %s", resp.Body)
	}
}

func TestHandleGetProfileLists(t *testing.T) {
	setupProfileHandlerTest(t, true)
	req := authorizedRequest("/profiles/target-user/lists", http.MethodGet)
	req.RawQueryString = "status=COMPLETED&mediaType=MOVIE&limit=5"
	resp := handleHTTP(context.Background(), req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, resp.Body)
	}
	var body struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 1 {
		t.Fatalf("expected one list item, got %d", len(body.Items))
	}
}

func TestHandleGetProfilePrivateOtherUserReturnsNotFound(t *testing.T) {
	setupProfileHandlerTest(t, false)
	resp := handleHTTP(context.Background(), authorizedRequest("/profiles/target-user/lists", http.MethodGet))
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", resp.StatusCode, resp.Body)
	}
}

func TestHandleGetProfile_ReturnsDirectionalRelationshipState(t *testing.T) {
	viewerId := valueobject.NewUserId("test-user-123")
	targetId := valueobject.NewUserId("target-user")

	tests := []struct {
		name                 string
		followerId           valueobject.UserId
		followedId           valueobject.UserId
		expectedFollowedByMe bool
		expectedFollowsMe    bool
	}{
		{
			name:                 "viewer follows target but target does not follow viewer",
			followerId:           viewerId,
			followedId:           targetId,
			expectedFollowedByMe: true,
			expectedFollowsMe:    false,
		},
		{
			name:                 "target follows viewer but viewer does not follow target",
			followerId:           targetId,
			followedId:           viewerId,
			expectedFollowedByMe: false,
			expectedFollowsMe:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupProfileHandlerTest(t, true)
			r := repo.(*handlerRepo)
			r.relationships[followKey(tt.followerId, tt.followedId)] = true

			resp := handleHTTP(context.Background(), authorizedRequest("/profiles/target-user", http.MethodGet))
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status = %d body=%s", resp.StatusCode, resp.Body)
			}

			var body struct {
				IsFollowedByMe bool `json:"isFollowedByMe"`
				FollowsMe      bool `json:"followsMe"`
			}
			if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
				t.Fatal(err)
			}
			if body.IsFollowedByMe != tt.expectedFollowedByMe || body.FollowsMe != tt.expectedFollowsMe {
				t.Fatalf("expected isFollowedByMe=%v followsMe=%v, got isFollowedByMe=%v followsMe=%v body=%s", tt.expectedFollowedByMe, tt.expectedFollowsMe, body.IsFollowedByMe, body.FollowsMe, resp.Body)
			}
		})
	}
}

func TestHandleGetProfile_OwnProfileRelationshipStateIsFalse(t *testing.T) {
	setupProfileHandlerTest(t, true)
	r := repo.(*handlerRepo)
	r.relationships[followKey(valueobject.NewUserId("test-user-123"), valueobject.NewUserId("test-user-123"))] = true

	resp := handleHTTP(context.Background(), authorizedRequest("/profiles/me", http.MethodGet))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, resp.Body)
	}

	var body struct {
		IsFollowedByMe bool `json:"isFollowedByMe"`
		FollowsMe      bool `json:"followsMe"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatal(err)
	}
	if body.IsFollowedByMe || body.FollowsMe {
		t.Fatalf("expected own profile relationships false, got isFollowedByMe=%v followsMe=%v body=%s", body.IsFollowedByMe, body.FollowsMe, resp.Body)
	}
}
