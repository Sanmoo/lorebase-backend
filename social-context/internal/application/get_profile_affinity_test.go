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

func TestGetProfileAffinityUseCase_PublicProfileReturnsAffinity(t *testing.T) {
	viewer := valueobject.NewUserId("viewer")
	target := valueobject.NewUserId("target")
	repo := &mockSocialRepository{getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
		if userId != target {
			t.Fatalf("unexpected profile id: %s", userId)
		}
		return aggregate.NewUserProfile(target, "Target", "avatar", true), nil
	}}
	tracking := &mockUserTrackingClient{getSummaryFn: func(ctx context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
		switch userId {
		case viewer:
			return &ports.GenreSummary{Genres: valueobject.GenreVector{"Sci-Fi": 5, "Drama": 2}, RecentMedia: []ports.MediaSummary{{MediaId: "m1", MediaType: "MOVIE", Title: "Fallback"}}, Total: 2}, nil
		case target:
			return &ports.GenreSummary{Genres: valueobject.GenreVector{"Sci-Fi": 3, "Comedy": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "m1", MediaType: "MOVIE", Title: "Fallback"}}, Total: 2}, nil
		default:
			return nil, errors.New("unexpected user")
		}
	}}
	media := &mockMediaCatalogClient{batchGetMediaFn: func(ctx context.Context, refs []ports.MediaReference) (map[string]ports.MediaDetails, error) {
		if len(refs) != 1 || refs[0].MediaId != "m1" || refs[0].MediaType != "MOVIE" {
			t.Fatalf("unexpected refs: %#v", refs)
		}
		return map[string]ports.MediaDetails{ports.MediaKey("MOVIE", "m1"): {MediaId: "m1", MediaType: "MOVIE", Title: "Catalog", PosterUrl: "poster"}}, nil
	}}

	out, err := NewGetProfileAffinityUseCase(repo, tracking, service.NewDiscoveryService(), media).Execute(context.Background(), GetProfileAffinityInput{ViewerId: viewer, UserId: target})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if out.AffinityScore <= 0 {
		t.Fatalf("expected positive affinity, got %f", out.AffinityScore)
	}
	if len(out.CommonGenres) != 1 || out.CommonGenres[0] != "Sci-Fi" {
		t.Fatalf("unexpected common genres: %#v", out.CommonGenres)
	}
	if len(out.CommonMediaIds) != 1 || out.CommonMediaIds[0] != "m1" {
		t.Fatalf("unexpected common media ids: %#v", out.CommonMediaIds)
	}
	if len(out.CommonMedia) != 1 || out.CommonMedia[0].Title != "Catalog" || out.CommonMedia[0].PosterUrl != "poster" {
		t.Fatalf("unexpected common media: %#v", out.CommonMedia)
	}
}

func TestGetProfileAffinityUseCase_SelfProfileReturnsValidation(t *testing.T) {
	user := valueobject.NewUserId("user")
	_, err := NewGetProfileAffinityUseCase(&mockSocialRepository{}, nil, service.NewDiscoveryService(), nil).Execute(context.Background(), GetProfileAffinityInput{ViewerId: user, UserId: user})
	var domainErr *sharederrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestGetProfileAffinityUseCase_PrivateOtherUserReturnsNotFound(t *testing.T) {
	viewer := valueobject.NewUserId("viewer")
	target := valueobject.NewUserId("target")
	repo := &mockSocialRepository{getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
		return aggregate.NewUserProfile(target, "Target", "", false), nil
	}}
	_, err := NewGetProfileAffinityUseCase(repo, nil, service.NewDiscoveryService(), nil).Execute(context.Background(), GetProfileAffinityInput{ViewerId: viewer, UserId: target})
	if !sharederrors.IsNotFound(err) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestGetProfileAffinityUseCase_EmptyTrackingReturnsZeroScore(t *testing.T) {
	viewer := valueobject.NewUserId("viewer")
	target := valueobject.NewUserId("target")
	repo := &mockSocialRepository{getProfileFn: func(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
		return aggregate.NewUserProfile(target, "Target", "", true), nil
	}}
	tracking := &mockUserTrackingClient{getSummaryFn: func(ctx context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
		return &ports.GenreSummary{Genres: valueobject.GenreVector{"Sci-Fi": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "m1", MediaType: "MOVIE", Title: "Movie"}}, Total: 0}, nil
	}}

	out, err := NewGetProfileAffinityUseCase(repo, tracking, service.NewDiscoveryService(), nil).Execute(context.Background(), GetProfileAffinityInput{ViewerId: viewer, UserId: target})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if out.AffinityScore != 0 || len(out.CommonGenres) != 0 || len(out.CommonMediaIds) != 0 || len(out.CommonMedia) != 0 {
		t.Fatalf("expected zero affinity with empty lists, got %#v", out)
	}
}
