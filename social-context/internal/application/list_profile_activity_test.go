package application

import (
	"context"
	"errors"
	"testing"
	"time"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type mockMediaCatalogClient struct {
	batchGetMediaFn func(ctx context.Context, refs []ports.MediaReference) (map[string]ports.MediaDetails, error)
}

func (m *mockMediaCatalogClient) BatchGetMedia(ctx context.Context, refs []ports.MediaReference) (map[string]ports.MediaDetails, error) {
	return m.batchGetMediaFn(ctx, refs)
}

func TestListProfileActivity_PublicProfileReturnsEnrichedEvents(t *testing.T) {
	target := valueobject.NewUserId("target")
	viewer := valueobject.NewUserId("viewer")
	event := testActivityEvent(target, "movie-1", "MOVIE", "Fallback Movie", time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC))

	repo := &mockSocialRepository{
		getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			return aggregate.NewUserProfile(userId, "Target", "", true), nil
		},
		listActivityByUserFn: func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
			if userId != target || limit != 20 || cursor != "" {
				t.Fatalf("unexpected list args: userId=%s limit=%d cursor=%q", userId, limit, cursor)
			}
			return &ports.ActivityPage{Items: []*entity.ActivityEvent{event}, NextCursor: "next", HasMore: true}, nil
		},
	}
	media := &mockMediaCatalogClient{batchGetMediaFn: func(ctx context.Context, refs []ports.MediaReference) (map[string]ports.MediaDetails, error) {
		if len(refs) != 1 || refs[0].MediaId != "movie-1" || refs[0].MediaType != "MOVIE" || refs[0].FallbackTitle != "Fallback Movie" {
			t.Fatalf("unexpected refs: %#v", refs)
		}
		return map[string]ports.MediaDetails{ports.MediaKey("MOVIE", "movie-1"): {MediaId: "movie-1", MediaType: "MOVIE", Title: "Catalog Movie", PosterUrl: "https://img.test/poster.jpg"}}, nil
	}}

	out, err := NewListProfileActivityUseCase(repo, media).Execute(context.Background(), ListProfileActivityInput{ViewerId: viewer, UserId: target})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if len(out.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(out.Items))
	}
	if out.Items[0].MediaTitle != "Catalog Movie" || out.Items[0].MediaPosterUrl != "https://img.test/poster.jpg" {
		t.Fatalf("event not enriched: %#v", out.Items[0])
	}
	if out.NextCursor != "next" || !out.HasMore {
		t.Fatalf("unexpected pagination: %#v", out)
	}
}

func TestListProfileActivity_MediaEnrichmentFailureUsesEventFallback(t *testing.T) {
	target := valueobject.NewUserId("target")
	event := testActivityEvent(target, "movie-1", "MOVIE", "Fallback Movie", time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC))
	repo := &mockSocialRepository{
		getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			return aggregate.NewUserProfile(userId, "Target", "", true), nil
		},
		listActivityByUserFn: func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
			return &ports.ActivityPage{Items: []*entity.ActivityEvent{event}}, nil
		},
	}
	media := &mockMediaCatalogClient{batchGetMediaFn: func(ctx context.Context, refs []ports.MediaReference) (map[string]ports.MediaDetails, error) {
		return nil, errors.New("catalog unavailable")
	}}

	out, err := NewListProfileActivityUseCase(repo, media).Execute(context.Background(), ListProfileActivityInput{ViewerId: valueobject.NewUserId("viewer"), UserId: target})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if len(out.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(out.Items))
	}
	if out.Items[0].MediaTitle != "Fallback Movie" {
		t.Fatalf("expected fallback title, got %q", out.Items[0].MediaTitle)
	}
	if out.Items[0].MediaPosterUrl != "" {
		t.Fatalf("expected empty poster URL, got %q", out.Items[0].MediaPosterUrl)
	}
}

func TestListProfileActivity_PrivateOtherUserReturnsNotFound(t *testing.T) {
	target := valueobject.NewUserId("target")
	repo := &mockSocialRepository{
		getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			return aggregate.NewUserProfile(userId, "Target", "", false), nil
		},
		listActivityByUserFn: func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
			t.Fatal("ListActivityByUser should not be called")
			return nil, nil
		},
	}

	_, err := NewListProfileActivityUseCase(repo, nil).Execute(context.Background(), ListProfileActivityInput{ViewerId: valueobject.NewUserId("other"), UserId: target})
	if !sharederrors.IsNotFound(err) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestListProfileActivity_LimitOneStaysOne(t *testing.T) {
	assertProfileActivityLimit(t, 1, 1)
}

func TestListProfileActivity_LimitFiftyStaysFifty(t *testing.T) {
	assertProfileActivityLimit(t, 50, 50)
}

func TestListProfileActivity_NilMediaClientUsesEventFallback(t *testing.T) {
	target := valueobject.NewUserId("target")
	event := testActivityEvent(target, "series-1", "SERIES", "Fallback Series", time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC))
	repo := &mockSocialRepository{
		getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			return aggregate.NewUserProfile(userId, "Target", "", true), nil
		},
		listActivityByUserFn: func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
			return &ports.ActivityPage{Items: []*entity.ActivityEvent{event}}, nil
		},
	}

	out, err := NewListProfileActivityUseCase(repo, nil).Execute(context.Background(), ListProfileActivityInput{ViewerId: valueobject.NewUserId("viewer"), UserId: target, Limit: 1})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if len(out.Items) != 1 {
		t.Fatalf("expected one activity item, got %#v", out.Items)
	}
	if out.Items[0].MediaTitle != "Fallback Series" || out.Items[0].MediaPosterUrl != "" {
		t.Fatalf("expected fallback title with empty poster when media client is nil, got %#v", out.Items[0])
	}
}

func assertProfileActivityLimit(t *testing.T, inputLimit, wantLimit int) {
	t.Helper()
	target := valueobject.NewUserId("target")
	repo := &mockSocialRepository{
		getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			return aggregate.NewUserProfile(userId, "Target", "", true), nil
		},
		listActivityByUserFn: func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
			if limit != wantLimit {
				t.Fatalf("expected repository limit %d, got %d", wantLimit, limit)
			}
			return &ports.ActivityPage{}, nil
		},
	}
	_, err := NewListProfileActivityUseCase(repo, nil).Execute(context.Background(), ListProfileActivityInput{ViewerId: valueobject.NewUserId("viewer"), UserId: target, Limit: inputLimit})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
}

func TestListProfileActivity_PrivateSelfAllowed(t *testing.T) {
	target := valueobject.NewUserId("target")
	called := false
	repo := &mockSocialRepository{
		getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			return aggregate.NewUserProfile(userId, "Target", "", false), nil
		},
		listActivityByUserFn: func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
			called = true
			if limit != 50 {
				t.Fatalf("expected limit clamped to 50, got %d", limit)
			}
			return &ports.ActivityPage{}, nil
		},
	}

	out, err := NewListProfileActivityUseCase(repo, nil).Execute(context.Background(), ListProfileActivityInput{ViewerId: target, UserId: target, Limit: 99})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if !called {
		t.Fatal("expected ListActivityByUser call")
	}
	if len(out.Items) != 0 || out.HasMore || out.NextCursor != "" {
		t.Fatalf("unexpected output: %#v", out)
	}
}

func TestListProfileActivity_NoProfileSelfAllowed(t *testing.T) {
	target := valueobject.NewUserId("target")
	called := false
	repo := &mockSocialRepository{
		getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			return nil, sharederrors.NewNotFound("UserProfile")
		},
		listActivityByUserFn: func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
			called = true
			return &ports.ActivityPage{}, nil
		},
	}

	out, err := NewListProfileActivityUseCase(repo, nil).Execute(context.Background(), ListProfileActivityInput{ViewerId: target, UserId: target, Limit: 20})
	if err != nil {
		t.Fatalf("Execute retornou erro: %v", err)
	}
	if !called {
		t.Fatal("esperava chamada a ListActivityByUser")
	}
	if out == nil {
		t.Fatal("expected non-nil output")
	}
}

func TestListProfileActivity_NoProfileOtherUserReturnsNotFound(t *testing.T) {
	target := valueobject.NewUserId("target")
	other := valueobject.NewUserId("other")
	repo := &mockSocialRepository{
		getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
			return nil, sharederrors.NewNotFound("UserProfile")
		},
		listActivityByUserFn: func(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
			t.Fatal("não deveria chamar ListActivityByUser")
			return nil, nil
		},
	}

	_, err := NewListProfileActivityUseCase(repo, nil).Execute(context.Background(), ListProfileActivityInput{ViewerId: other, UserId: target, Limit: 20})
	if err == nil || !sharederrors.IsNotFound(err) {
		t.Fatalf("esperava NotFound, got %v", err)
	}
}

func testActivityEvent(userId valueobject.UserId, mediaId, mediaType, title string, createdAt time.Time) *entity.ActivityEvent {
	return &entity.ActivityEvent{EventId: valueobject.NewEventId(), UserId: userId, ActivityType: valueobject.ActivityTypeRated, MediaId: valueobject.NewMediaId(mediaId), MediaType: valueobject.MediaType(mediaType), MediaTitle: title, CreatedAt: createdAt}
}
