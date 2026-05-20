package application

import (
	"context"
	"errors"
	"testing"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/service"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

func TestGetProfileAffinityUseCase_ErrorBranches(t *testing.T) {
	viewer := valueobject.NewUserId("viewer")
	target := valueobject.NewUserId("target")
	t.Run("get profile error", func(t *testing.T) {
		repo := &mockSocialRepository{getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			return nil, sharederrors.NewNotFound("UserProfile")
		}}
		_, err := NewGetProfileAffinityUseCase(repo, nil, service.NewDiscoveryService(), nil).Execute(context.Background(), GetProfileAffinityInput{ViewerId: viewer, UserId: target})
		if err == nil {
			t.Fatal("expected profile error")
		}
	})
	for _, tc := range []struct {
		name        string
		failUser    valueobject.UserId
		wantSummary int
	}{
		{name: "viewer summary error", failUser: viewer, wantSummary: 1},
		{name: "target summary error", failUser: target, wantSummary: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			repo := &mockSocialRepository{getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
				return aggregate.NewUserProfile(target, "Target", "", true), nil
			}}
			tracking := &mockUserTrackingClient{getSummaryFn: func(ctx context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
				calls++
				if userId == tc.failUser {
					return nil, errors.New("summary down")
				}
				return &ports.GenreSummary{Genres: valueobject.GenreVector{"Drama": 1}, Total: 1}, nil
			}}
			_, err := NewGetProfileAffinityUseCase(repo, tracking, service.NewDiscoveryService(), nil).Execute(context.Background(), GetProfileAffinityInput{ViewerId: viewer, UserId: target})
			if err == nil || calls != tc.wantSummary {
				t.Fatalf("expected summary error after %d calls, got calls=%d err=%v", tc.wantSummary, calls, err)
			}
		})
	}
}

func TestGetProfileAffinityUseCase_NoCommonMediaSkipsEnrichment(t *testing.T) {
	viewer := valueobject.NewUserId("viewer")
	target := valueobject.NewUserId("target")
	repo := &mockSocialRepository{getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
		return aggregate.NewUserProfile(target, "Target", "", true), nil
	}}
	tracking := &mockUserTrackingClient{getSummaryFn: func(ctx context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
		if userId == viewer {
			return &ports.GenreSummary{Genres: valueobject.GenreVector{"Drama": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "a", MediaType: "MOVIE", Title: "A"}}, Total: 1}, nil
		}
		return &ports.GenreSummary{Genres: valueobject.GenreVector{"Drama": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "b", MediaType: "MOVIE", Title: "B"}}, Total: 1}, nil
	}}
	media := &mockMediaCatalogClient{batchGetMediaFn: func(ctx context.Context, refs []ports.MediaReference) (map[string]ports.MediaDetails, error) {
		t.Fatal("media enrichment should not be called with no common refs")
		return nil, nil
	}}
	out, err := NewGetProfileAffinityUseCase(repo, tracking, service.NewDiscoveryService(), media).Execute(context.Background(), GetProfileAffinityInput{ViewerId: viewer, UserId: target})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if len(out.CommonMedia) != 0 || len(out.CommonMediaIds) != 0 {
		t.Fatalf("expected no common media, got %#v", out)
	}
}

func TestListProfileActivityUseCase_ErrorAndEmptyBranches(t *testing.T) {
	target := valueobject.NewUserId("target")
	t.Run("profile error", func(t *testing.T) {
		repo := &mockSocialRepository{getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			return nil, errors.New("profile failed")
		}}
		_, err := NewListProfileActivityUseCase(repo, nil).Execute(context.Background(), ListProfileActivityInput{ViewerId: target, UserId: target})
		if err == nil {
			t.Fatal("expected profile error")
		}
	})
	t.Run("list error", func(t *testing.T) {
		repo := &mockSocialRepository{
			getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
				return aggregate.NewUserProfile(target, "Target", "", true), nil
			},
			listActivityByUserFn: func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
				return nil, errors.New("list failed")
			},
		}
		_, err := NewListProfileActivityUseCase(repo, nil).Execute(context.Background(), ListProfileActivityInput{ViewerId: target, UserId: target})
		if err == nil {
			t.Fatal("expected list error")
		}
	})
	t.Run("nil page yields empty output and skips media", func(t *testing.T) {
		repo := &mockSocialRepository{
			getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
				return aggregate.NewUserProfile(target, "Target", "", true), nil
			},
			listActivityByUserFn: func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
				if limit != 20 {
					t.Fatalf("expected default limit 20, got %d", limit)
				}
				return nil, nil
			},
		}
		media := &mockMediaCatalogClient{batchGetMediaFn: func(ctx context.Context, refs []ports.MediaReference) (map[string]ports.MediaDetails, error) {
			t.Fatal("media should not be called for empty page")
			return nil, nil
		}}
		out, err := NewListProfileActivityUseCase(repo, media).Execute(context.Background(), ListProfileActivityInput{ViewerId: target, UserId: target, Limit: -1})
		if err != nil {
			t.Fatalf("Execute returned error: %v", err)
		}
		if len(out.Items) != 0 || out.NextCursor != "" || out.HasMore {
			t.Fatalf("unexpected output: %#v", out)
		}
	})
}
