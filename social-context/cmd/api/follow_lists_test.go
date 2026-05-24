package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/application"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type followListRepo struct {
	handlerRepo
	followingPage  *ports.FollowPage
	followersPage  *ports.FollowPage
	isFollowing    map[string]bool
	isFollowingErr map[string]error
	seenCursor     string
	seenLimit      int
}

func (r *followListRepo) ListFollowing(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
	r.seenCursor = cursor
	r.seenLimit = limit
	if cursor == "bad-cursor" {
		return nil, fmt.Errorf("invalid follow cursor: malformed base64")
	}
	return r.followingPage, nil
}

func (r *followListRepo) ListFollowers(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
	r.seenCursor = cursor
	r.seenLimit = limit
	if cursor == "bad-cursor" {
		return nil, fmt.Errorf("invalid follow cursor: malformed base64")
	}
	return r.followersPage, nil
}

func (r *followListRepo) IsFollowing(ctx context.Context, followerId, followedId valueobject.UserId) (bool, error) {
	key := followerId.String() + "->" + followedId.String()
	if err := r.isFollowingErr[key]; err != nil {
		return false, err
	}
	return r.isFollowing[key], nil
}

func setupFollowListTest(r *followListRepo) {
	repo = r
	listFollowingUC = application.NewListFollowingUseCase(r)
	listFollowersUC = application.NewListFollowersUseCase(r)
}

func relationship(t *testing.T, follower, followed string) *entity.FollowRelationship {
	t.Helper()
	rel, err := entity.NewFollowRelationship(valueobject.NewUserId(follower), valueobject.NewUserId(followed))
	if err != nil {
		t.Fatal(err)
	}
	return rel
}

func TestHandleListFollowing_EnrichesPublicProfilesAndCursor(t *testing.T) {
	r := &followListRepo{
		handlerRepo: handlerRepo{profiles: map[string]*aggregate.UserProfile{
			"listed-public": aggregate.NewUserProfile(valueobject.NewUserId("listed-public"), "Listed Public", "https://example.test/avatar.png", true),
		}},
		followingPage:  &ports.FollowPage{Items: []*entity.FollowRelationship{relationship(t, "target-user", "listed-public")}, NextCursor: "next-1", HasMore: true},
		isFollowing:    map[string]bool{"test-user-123->listed-public": true},
		isFollowingErr: map[string]error{},
	}
	setupFollowListTest(r)

	req := authorizedRequest("/follows/target-user/following", http.MethodGet)
	req.RawQueryString = "limit=1&cursor=cursor-1"
	resp := handleHTTP(context.Background(), req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, resp.Body)
	}
	if r.seenCursor != "cursor-1" || r.seenLimit != 1 {
		t.Fatalf("cursor/limit not passed: cursor=%q limit=%d", r.seenCursor, r.seenLimit)
	}
	var body struct {
		Items []struct {
			UserId, Username, DisplayName, AvatarUrl string
			IsFollowing                              bool
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
		HasMore    bool   `json:"hasMore"`
		Limit      int    `json:"limit"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatal(err)
	}
	if body.NextCursor != "next-1" || !body.HasMore || body.Limit != 1 {
		t.Fatalf("unexpected page metadata: %#v", body)
	}
	if len(body.Items) != 1 {
		t.Fatalf("items=%d", len(body.Items))
	}
	item := body.Items[0]
	if item.UserId != "listed-public" || item.Username != "" || item.DisplayName != "Listed Public" || item.AvatarUrl != "https://example.test/avatar.png" || !item.IsFollowing {
		t.Fatalf("unexpected item: %#v", item)
	}
}

func TestHandleListFollowers_PrivacyAndIsFollowingFallback(t *testing.T) {
	r := &followListRepo{
		handlerRepo: handlerRepo{profiles: map[string]*aggregate.UserProfile{
			"private-user":  aggregate.NewUserProfile(valueobject.NewUserId("private-user"), "Private", "hidden", false),
			"test-user-123": aggregate.NewUserProfile(valueobject.NewUserId("test-user-123"), "Me", "me.png", false),
		}},
		followersPage:  &ports.FollowPage{Items: []*entity.FollowRelationship{relationship(t, "private-user", "target-user"), relationship(t, "test-user-123", "target-user")}},
		isFollowing:    map[string]bool{"test-user-123->test-user-123": true},
		isFollowingErr: map[string]error{"test-user-123->private-user": errors.New("boom")},
	}
	setupFollowListTest(r)

	resp := handleHTTP(context.Background(), authorizedRequest("/follows/target-user/followers", http.MethodGet))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, resp.Body)
	}
	var body struct {
		Items []struct {
			UserId, DisplayName, AvatarUrl string
			IsFollowing                    bool
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
		HasMore    bool   `json:"hasMore"`
		Limit      int    `json:"limit"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 2 || body.NextCursor != "" || body.HasMore || body.Limit != 20 {
		t.Fatalf("unexpected response: %#v", body)
	}
	if body.Items[0].UserId != "private-user" || body.Items[0].DisplayName != "" || body.Items[0].AvatarUrl != "" || body.Items[0].IsFollowing {
		t.Fatalf("private item leaked or bad fallback: %#v", body.Items[0])
	}
	if body.Items[1].UserId != "test-user-123" || body.Items[1].DisplayName != "Me" || body.Items[1].AvatarUrl != "me.png" || !body.Items[1].IsFollowing {
		t.Fatalf("self item not visible: %#v", body.Items[1])
	}
}

func TestHandleListFollowing_InvalidCursorReturnsValidationError(t *testing.T) {
	r := &followListRepo{handlerRepo: handlerRepo{profiles: map[string]*aggregate.UserProfile{}}, followingPage: &ports.FollowPage{}, isFollowing: map[string]bool{}, isFollowingErr: map[string]error{}}
	setupFollowListTest(r)
	req := authorizedRequest("/follows/target-user/following", http.MethodGet)
	req.RawQueryString = "cursor=bad-cursor"
	resp := handleHTTP(context.Background(), req)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s", resp.StatusCode, resp.Body)
	}
	if !json.Valid([]byte(resp.Body)) || !strings.Contains(resp.Body, "VALIDATION_ERROR") {
		t.Fatalf("expected validation body, got %s", resp.Body)
	}
}

func TestHandleListFollowers_InvalidCursorReturnsValidationError(t *testing.T) {
	r := &followListRepo{handlerRepo: handlerRepo{profiles: map[string]*aggregate.UserProfile{}}, followersPage: &ports.FollowPage{}, isFollowing: map[string]bool{}, isFollowingErr: map[string]error{}}
	setupFollowListTest(r)
	req := authorizedRequest("/follows/target-user/followers", http.MethodGet)
	req.RawQueryString = "cursor=bad-cursor"
	resp := handleHTTP(context.Background(), req)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s", resp.StatusCode, resp.Body)
	}
	if !json.Valid([]byte(resp.Body)) || !strings.Contains(resp.Body, "VALIDATION_ERROR") {
		t.Fatalf("expected validation body, got %s", resp.Body)
	}
}
