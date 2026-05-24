package application

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/service"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

func TestDiscoverUsersUseCase(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	aliceId := valueobject.NewUserId("alice")
	bobId := valueobject.NewUserId("bob")

	aliceProfile := aggregate.NewUserProfile(aliceId, "Alice", "avatar-alice", true)
	bobProfile := aggregate.NewUserProfile(bobId, "Bob", "avatar-bob", true)

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{aliceProfile, bobProfile}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			switch userId.String() {
			case "requestor":
				return &ports.GenreSummary{
					Genres:      valueobject.GenreVector{"Sci-Fi": 5, "Drama": 3},
					RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
					Total:       1,
				}, nil
			case "alice":
				return &ports.GenreSummary{
					Genres:      valueobject.GenreVector{"Sci-Fi": 5, "Drama": 3},
					RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
					Total:       1,
				}, nil
			case "bob":
				return &ports.GenreSummary{
					Genres:      valueobject.GenreVector{"Comedy": 5},
					RecentMedia: []ports.MediaSummary{{MediaId: "tt2", Title: "Movie 2"}},
					Total:       1,
				}, nil
			default:
				return &ports.GenreSummary{
					Genres:      valueobject.GenreVector{},
					RecentMedia: nil,
					Total:       0,
				}, nil
			}
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Items) != 2 {
		t.Errorf("expected 2 items, got %d", len(result.Items))
	}

	// Alice (identical profile) should be ranked higher than Bob
	if result.Items[0].AffinityScore <= result.Items[1].AffinityScore {
		t.Errorf("expected Alice (score: %f) to have higher affinity than Bob (score: %f)",
			result.Items[0].AffinityScore, result.Items[1].AffinityScore)
	}

	// Alice should have affinity score close to 1.0
	if result.Items[0].AffinityScore < 0.9 {
		t.Errorf("expected Alice affinity ~1.0, got %f", result.Items[0].AffinityScore)
	}

	// Verify common media for Alice
	if len(result.Items[0].CommonMedia) == 0 {
		t.Error("expected common media for Alice")
	}
}

func TestDiscoverUsersUseCase_NilFollowingPageTreatsAsNoFollows(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	aliceId := valueobject.NewUserId("alice")
	aliceProfile := aggregate.NewUserProfile(aliceId, "Alice", "avatar-alice", true)

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{aliceProfile}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			if limit != 1000 {
				t.Errorf("expected ListFollowing limit 1000, got %d", limit)
			}
			return nil, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{"Sci-Fi": 5},
				RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
				Total:       1,
			}, nil
		},
	}

	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, service.NewDiscoveryService())
	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected 1 discover item when nil following page is treated as no follows, got %d", len(result.Items))
	}
	if result.Items[0].UserId.String() != "alice" {
		t.Fatalf("expected alice, got %s", result.Items[0].UserId.String())
	}
	if result.HasMore {
		t.Error("expected HasMore to be false")
	}
}

func TestDiscoverUsersUseCase_UsesBatchSummariesForCandidates(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	aliceId := valueobject.NewUserId("alice")
	bobId := valueobject.NewUserId("bob")

	selfProfile := aggregate.NewUserProfile(requestorId, "Self", "avatar-self", true)
	aliceProfile := aggregate.NewUserProfile(aliceId, "Alice", "avatar-alice", true)
	bobProfile := aggregate.NewUserProfile(bobId, "Bob", "avatar-bob", true)

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{selfProfile, aliceProfile, bobProfile}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	getSummaryCalls := make([]string, 0)
	var batchCalls [][]string
	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			getSummaryCalls = append(getSummaryCalls, userId.String())
			if userId.String() != "requestor" {
				t.Fatalf("expected GetSummary only for requestor, got %s", userId.String())
			}
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{"Sci-Fi": 5, "Drama": 3},
				RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
				Total:       1,
			}, nil
		},
		getSummariesFn: func(_ context.Context, userIds []valueobject.UserId) (map[string]*ports.GenreSummary, error) {
			ids := make([]string, len(userIds))
			for i, id := range userIds {
				ids[i] = id.String()
			}
			batchCalls = append(batchCalls, ids)
			return map[string]*ports.GenreSummary{
				"alice": {
					Genres:      valueobject.GenreVector{"Sci-Fi": 5, "Drama": 3},
					RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
					Total:       1,
				},
				"bob": {
					Genres:      valueobject.GenreVector{"Comedy": 5},
					RecentMedia: []ports.MediaSummary{{MediaId: "tt2", Title: "Movie 2"}},
					Total:       1,
				},
			}, nil
		},
	}

	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, service.NewDiscoveryService())
	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(getSummaryCalls) != 1 || getSummaryCalls[0] != "requestor" {
		t.Fatalf("expected GetSummary once for requestor, got %v", getSummaryCalls)
	}
	if len(batchCalls) != 1 {
		t.Fatalf("expected GetSummaries called once, got %d calls", len(batchCalls))
	}
	if got := batchCalls[0]; len(got) != 2 || got[0] != "alice" || got[1] != "bob" {
		t.Fatalf("expected batch candidate ids [alice bob], got %v", got)
	}
	if len(result.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(result.Items))
	}
	if result.Items[0].UserId.String() != "alice" || result.Items[1].UserId.String() != "bob" {
		t.Fatalf("expected alice and bob in output, got %s and %s", result.Items[0].UserId.String(), result.Items[1].UserId.String())
	}
}

func TestDiscoverUsersUseCase_ChunksCandidateSummaryBatches(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	profiles := make([]*aggregate.UserProfile, 0, 56)
	profiles = append(profiles, aggregate.NewUserProfile(requestorId, "Self", "avatar-self", true))
	for i := 0; i < 55; i++ {
		id := valueobject.NewUserId(fmt.Sprintf("user-%02d", i))
		profiles = append(profiles, aggregate.NewUserProfile(id, fmt.Sprintf("User %02d", i), "avatar", true))
	}

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return profiles, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	var batchSizes []int
	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			if userId.String() != "requestor" {
				t.Fatalf("expected GetSummary only for requestor, got %s", userId.String())
			}
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{"Sci-Fi": 5},
				RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
				Total:       1,
			}, nil
		},
		getSummariesFn: func(_ context.Context, userIds []valueobject.UserId) (map[string]*ports.GenreSummary, error) {
			batchSizes = append(batchSizes, len(userIds))
			if len(userIds) > 50 {
				t.Fatalf("expected chunk size <= 50, got %d", len(userIds))
			}
			summaries := make(map[string]*ports.GenreSummary, len(userIds))
			for _, userId := range userIds {
				summaries[userId.String()] = &ports.GenreSummary{
					Genres:      valueobject.GenreVector{"Sci-Fi": 5},
					RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
					Total:       1,
				}
			}
			return summaries, nil
		},
	}

	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, service.NewDiscoveryService())
	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 60})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(batchSizes) != 2 {
		t.Fatalf("expected GetSummaries called twice, got %d calls with sizes %v", len(batchSizes), batchSizes)
	}
	if batchSizes[0] != 50 || batchSizes[1] != 5 {
		t.Fatalf("expected batch sizes [50 5], got %v", batchSizes)
	}
	if len(result.Items) != 55 {
		t.Fatalf("expected 55 items, got %d", len(result.Items))
	}
}

func TestDiscoverUsersUseCase_TrackingClientError(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return nil, fmt.Errorf("tracking service error")
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	_, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err == nil {
		t.Fatal("expected error when tracking client fails, got nil")
	}
}

func TestDiscoverUsersUseCase_EmptyPublicProfiles(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{},
				RecentMedia: nil,
				Total:       0,
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Items == nil {
		t.Error("expected non-nil Items")
	}
	if len(result.Items) != 0 {
		t.Errorf("expected 0 items, got %d", len(result.Items))
	}
}

func TestDiscoverUsersUseCase_CandidateTrackingError(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	aliceId := valueobject.NewUserId("alice")

	aliceProfile := aggregate.NewUserProfile(aliceId, "Alice", "avatar", true)

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{aliceProfile}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			if userId.String() == "requestor" {
				return &ports.GenreSummary{
					Genres:      valueobject.GenreVector{"Sci-Fi": 5},
					RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
					Total:       1,
				}, nil
			}
			return nil, fmt.Errorf("tracking error for candidate")
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	_, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err == nil {
		t.Fatal("expected error when candidate batch summaries fail, got nil")
	}
}

func TestDiscoverUsersUseCase_ExcludesSelfAndFollowed(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	aliceId := valueobject.NewUserId("alice")

	aliceProfile := aggregate.NewUserProfile(aliceId, "Alice", "avatar", true)

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			// Include self in public profiles (though unrealistic, should be filtered)
			self := aggregate.NewUserProfile(requestorId, "Self", "", true)
			return []*aggregate.UserProfile{self, aliceProfile}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			// Already following Alice
			return &ports.FollowPage{Items: []*entity.FollowRelationship{
				{FollowerId: requestorId, FollowedId: aliceId},
			}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{},
				RecentMedia: nil,
				Total:       0,
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Items) != 0 {
		t.Errorf("expected 0 items (self excluded, followed excluded), got %d", len(result.Items))
	}
}

func TestDiscoverUsersUseCase_ListPublicProfilesError(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return nil, fmt.Errorf("db error")
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{},
				RecentMedia: nil,
				Total:       0,
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	_, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err == nil {
		t.Fatal("expected error when ListPublicProfiles fails, got nil")
	}
}

func TestDiscoverUsersUseCase_DefaultLimit(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{},
				RecentMedia: nil,
				Total:       0,
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Items == nil {
		t.Error("expected non-nil Items")
	}
}

func TestDiscoverUsersUseCase_ListFollowingError(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	aliceId := valueobject.NewUserId("alice")

	aliceProfile := aggregate.NewUserProfile(aliceId, "Alice", "avatar", true)

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{aliceProfile}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return nil, fmt.Errorf("db error")
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{},
				RecentMedia: nil,
				Total:       0,
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	_, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err == nil {
		t.Fatal("expected error when ListFollowing fails, got nil")
	}
}

func TestDiscoverUsersUseCase_MoreCandidatesThanLimit(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	profiles := make([]*aggregate.UserProfile, 22)
	for i := range profiles {
		id := valueobject.NewUserId(fmt.Sprintf("user-%d", i))
		profiles[i] = aggregate.NewUserProfile(id, fmt.Sprintf("User %d", i), fmt.Sprintf("avatar-%d", i), true)
	}

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return profiles, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			if limit != 1000 {
				t.Errorf("expected ListFollowing limit 1000, got %d", limit)
			}
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{"Sci-Fi": 5},
				RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
				Total:       1,
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	// Use Limit: 0 to exercise the default limit path
	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 20 {
		t.Errorf("expected 20 items (default limit), got %d", len(result.Items))
	}
}

func TestDiscoverUsersUseCase_NegativeLimit(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			if limit != 1000 {
				t.Errorf("expected ListFollowing limit 1000, got %d", limit)
			}
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{},
				RecentMedia: nil,
				Total:       0,
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	// Negative limit should be treated same as zero (use default 20)
	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: -1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Items == nil {
		t.Error("expected non-nil Items")
	}
}

func TestDiscoverUsersUseCase_SelfInMiddle(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	aliceId := valueobject.NewUserId("alice")
	bobId := valueobject.NewUserId("bob")

	aliceProfile := aggregate.NewUserProfile(aliceId, "Alice", "avatar-alice", true)
	selfProfile := aggregate.NewUserProfile(requestorId, "Self", "", true)
	bobProfile := aggregate.NewUserProfile(bobId, "Bob", "avatar-bob", true)

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			// Self in the MIDDLE — continue→break would skip Bob
			return []*aggregate.UserProfile{aliceProfile, selfProfile, bobProfile}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{"Sci-Fi": 5},
				RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
				Total:       1,
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Both Alice and Bob should appear (self excluded)
	if len(result.Items) != 2 {
		t.Errorf("expected 2 items (alice and bob), got %d", len(result.Items))
	}
}

func TestDiscoverUsersUseCase_CandidateErrorInMiddle(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	aliceId := valueobject.NewUserId("alice")
	bobId := valueobject.NewUserId("bob")
	carolId := valueobject.NewUserId("carol")

	aliceProfile := aggregate.NewUserProfile(aliceId, "Alice", "avatar-alice", true)
	bobProfile := aggregate.NewUserProfile(bobId, "Bob", "avatar-bob", true)
	carolProfile := aggregate.NewUserProfile(carolId, "Carol", "avatar-carol", true)

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{aliceProfile, bobProfile, carolProfile}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			if userId.String() != "requestor" {
				return nil, fmt.Errorf("unexpected single summary request for %s", userId.String())
			}
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{"Sci-Fi": 5},
				RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
				Total:       1,
			}, nil
		},
		getSummariesFn: func(_ context.Context, userIds []valueobject.UserId) (map[string]*ports.GenreSummary, error) {
			return map[string]*ports.GenreSummary{
				"alice": {
					Genres:      valueobject.GenreVector{"Sci-Fi": 3},
					RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
					Total:       1,
				},
				// Bob is omitted to verify missing candidate summaries are skipped.
				"carol": {
					Genres:      valueobject.GenreVector{"Drama": 5},
					RecentMedia: []ports.MediaSummary{{MediaId: "tt3", Title: "Movie 3"}},
					Total:       1,
				},
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Alice and Carol should appear (Bob skipped due to tracking error)
	if len(result.Items) != 2 {
		t.Errorf("expected 2 items (alice and carol), got %d", len(result.Items))
	}
}

func TestDiscoverUsersUseCase_ExactlyLimit(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	profiles := make([]*aggregate.UserProfile, 3)
	for i := range profiles {
		id := valueobject.NewUserId(fmt.Sprintf("user-%d", i))
		profiles[i] = aggregate.NewUserProfile(id, fmt.Sprintf("User %d", i), fmt.Sprintf("avatar-%d", i), true)
	}

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return profiles, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{"Sci-Fi": 5},
				RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
				Total:       1,
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	// Exactly 3 candidates with Limit: 3 → should NOT truncate
	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 3 {
		t.Errorf("expected 3 items (exactly limit, no truncation), got %d", len(result.Items))
	}
}

func TestDiscoverUsersUseCase_LimitOne(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	profiles := make([]*aggregate.UserProfile, 3)
	for i := range profiles {
		id := valueobject.NewUserId(fmt.Sprintf("user-%d", i))
		profiles[i] = aggregate.NewUserProfile(id, fmt.Sprintf("User %d", i), fmt.Sprintf("avatar-%d", i), true)
	}

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return profiles, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres:      valueobject.GenreVector{"Sci-Fi": 5},
				RecentMedia: []ports.MediaSummary{{MediaId: "tt1", Title: "Movie 1"}},
				Total:       1,
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	// Limit: 1 with 3 candidates — should only return 1 item
	// This tests that Limit: 1 does NOT trigger the default (limit <= 0)
	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Items))
	}
}

func TestDiscoverUsersUseCase_SameScoreSorting(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor")
	aliceId := valueobject.NewUserId("alice")
	bobId := valueobject.NewUserId("bob")

	aliceProfile := aggregate.NewUserProfile(aliceId, "Alice", "avatar-alice", true)
	bobProfile := aggregate.NewUserProfile(bobId, "Bob", "avatar-bob", true)

	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{aliceProfile, bobProfile}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}

	// Both alice and bob have IDENTICAL genre vectors → same affinity score
	mockTracking := &mockUserTrackingClient{
		getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
			return &ports.GenreSummary{
				Genres: valueobject.GenreVector{"Sci-Fi": 5, "Drama": 3},
				RecentMedia: []ports.MediaSummary{
					{MediaId: "tt1", Title: "Movie 1"},
					{MediaId: "tt2", Title: "Movie 2"},
				},
				Total: 2,
			}, nil
		},
	}

	discoverySvc := service.NewDiscoveryService()
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, discoverySvc)

	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 2 {
		t.Errorf("expected 2 items, got %d", len(result.Items))
	}
	// Both should have the same score
	if result.Items[0].AffinityScore != result.Items[1].AffinityScore {
		t.Errorf("expected equal scores, got %f vs %f", result.Items[0].AffinityScore, result.Items[1].AffinityScore)
	}
	// Verify common genres and media are populated (kills expression/remove mutations)
	if len(result.Items[0].CommonGenres) == 0 {
		t.Error("expected CommonGenres to be populated")
	}
	if len(result.Items[0].CommonMedia) == 0 {
		t.Error("expected CommonMedia to be populated")
	}
}

func TestDiscoverUsersUseCase_OffsetAndHasMore(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor-offset")
	profiles := []*aggregate.UserProfile{
		aggregate.NewUserProfile(valueobject.NewUserId("candidate-1"), "Candidate 1", "", true),
		aggregate.NewUserProfile(valueobject.NewUserId("candidate-2"), "Candidate 2", "", true),
		aggregate.NewUserProfile(valueobject.NewUserId("candidate-3"), "Candidate 3", "", true),
	}
	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) { return profiles, nil },
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}
	mockTracking := &mockUserTrackingClient{getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
		return &ports.GenreSummary{Genres: valueobject.GenreVector{"Other": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "46260", MediaType: "SERIES", Title: "Naruto"}}, Total: 1}, nil
	}}
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, service.NewDiscoveryService())

	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(result.Items))
	}
	if !result.HasMore {
		t.Fatal("expected more results after the offset page")
	}
}

func TestDiscoverUsersUseCase_SortingScoreAndUserIdTieBreaker(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor-sort")
	candidateA := aggregate.NewUserProfile(valueobject.NewUserId("candidate-a"), "A", "", true)
	candidateZ := aggregate.NewUserProfile(valueobject.NewUserId("candidate-z"), "Z", "", true)
	candidateLow := aggregate.NewUserProfile(valueobject.NewUserId("candidate-low"), "Low", "", true)
	candidateZ.UpdatedAt = candidateA.UpdatedAt
	candidateLow.UpdatedAt = candidateA.UpdatedAt
	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{candidateA, candidateZ, candidateLow}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}
	mockTracking := &mockUserTrackingClient{getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
		if userId.String() == "candidate-low" {
			return &ports.GenreSummary{Genres: valueobject.GenreVector{"Other": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "46260", MediaType: "SERIES", Title: "Naruto"}}, Total: 1}, nil
		}
		return &ports.GenreSummary{Genres: valueobject.GenreVector{"Other": 1, "Action": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "46260", MediaType: "SERIES", Title: "Naruto"}}, Total: 1}, nil
	}}
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, service.NewDiscoveryService())
	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := result.Items[0].UserId.String(); got != "candidate-z" {
		t.Fatalf("expected userId tie-breaker to put candidate-z first, got %s", got)
	}
	if got := result.Items[2].UserId.String(); got != "candidate-low" {
		t.Fatalf("expected lower score candidate last, got %s", got)
	}
}

func TestDiscoverUsersUseCase_OffsetBeyondResults(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor-offset-beyond")
	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{aggregate.NewUserProfile(valueobject.NewUserId("candidate-1"), "Candidate 1", "", true)}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}
	mockTracking := &mockUserTrackingClient{getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
		return &ports.GenreSummary{Genres: valueobject.GenreVector{"Other": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "46260", MediaType: "SERIES", Title: "Naruto"}}, Total: 1}, nil
	}}
	uc := NewDiscoverUsersUseCase(mockRepo, mockTracking, service.NewDiscoveryService())
	result, err := uc.Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 1, Offset: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 0 || result.HasMore {
		t.Fatalf("expected empty final page without hasMore, got len=%d hasMore=%v", len(result.Items), result.HasMore)
	}
}

func TestSummaryAdapterRecentMediaPreservesAllIdsInOrder(t *testing.T) {
	adapter := &summaryAdapter{summary: &ports.GenreSummary{RecentMedia: []ports.MediaSummary{{MediaId: "m1"}, {MediaId: "m2"}}}}
	ids := adapter.RecentMedia()
	if len(ids) != 2 || ids[0] != "m1" || ids[1] != "m2" {
		t.Fatalf("expected [m1 m2], got %#v", ids)
	}
}

func TestDiscoverUsersUseCase_PrefersCommonMediaOverHigherScore(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor-common-first")
	withCommon := aggregate.NewUserProfile(valueobject.NewUserId("candidate-common"), "Common", "", true)
	highScoreNoCommon := aggregate.NewUserProfile(valueobject.NewUserId("candidate-high"), "High", "", true)
	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{highScoreNoCommon, withCommon}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}
	mockTracking := &mockUserTrackingClient{getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
		switch userId.String() {
		case "candidate-common":
			return &ports.GenreSummary{Genres: valueobject.GenreVector{"Other": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "shared", MediaType: "SERIES", Title: "Shared"}}, Total: 1}, nil
		case "candidate-high":
			return &ports.GenreSummary{Genres: valueobject.GenreVector{"Other": 10, "Drama": 10}, RecentMedia: []ports.MediaSummary{{MediaId: "different", MediaType: "SERIES", Title: "Different"}}, Total: 1}, nil
		default:
			return &ports.GenreSummary{Genres: valueobject.GenreVector{"Other": 10, "Drama": 10}, RecentMedia: []ports.MediaSummary{{MediaId: "shared", MediaType: "SERIES", Title: "Shared"}}, Total: 1}, nil
		}
	}}

	result, err := NewDiscoverUsersUseCase(mockRepo, mockTracking, service.NewDiscoveryService()).Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := result.Items[0].UserId.String(); got != "candidate-common" {
		t.Fatalf("expected candidate with common media first, got %s", got)
	}
}

func TestDiscoverUsersUseCase_NewerProfileWinsTieBeforeUserId(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor-newer")
	older := aggregate.NewUserProfile(valueobject.NewUserId("candidate-z"), "Older", "", true)
	newer := aggregate.NewUserProfile(valueobject.NewUserId("candidate-a"), "Newer", "", true)
	older.UpdatedAt = older.UpdatedAt.Add(-time.Hour)
	newer.UpdatedAt = older.UpdatedAt.Add(time.Hour)
	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{older, newer}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}
	mockTracking := &mockUserTrackingClient{getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
		return &ports.GenreSummary{Genres: valueobject.GenreVector{"Other": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "shared", MediaType: "SERIES", Title: "Shared"}}, Total: 1}, nil
	}}

	result, err := NewDiscoverUsersUseCase(mockRepo, mockTracking, service.NewDiscoveryService()).Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := result.Items[0].UserId.String(); got != "candidate-a" {
		t.Fatalf("expected newer candidate-a first, got %s", got)
	}
}

func TestDiscoverUsersUseCase_FirstPageExactLimitHasNoMore(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor-exact")
	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{aggregate.NewUserProfile(valueobject.NewUserId("candidate-1"), "Candidate 1", "", true)}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}
	mockTracking := &mockUserTrackingClient{getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
		return &ports.GenreSummary{Genres: valueobject.GenreVector{"Other": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "shared", MediaType: "SERIES", Title: "Shared"}}, Total: 1}, nil
	}}

	result, err := NewDiscoverUsersUseCase(mockRepo, mockTracking, service.NewDiscoveryService()).Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 1 || result.HasMore {
		t.Fatalf("expected exact first page without hasMore, got %#v", result)
	}
}

func TestDiscoverUsersUseCase_OffsetPageReturnsExpectedCandidateAndNoMore(t *testing.T) {
	requestorId := valueobject.NewUserId("requestor-offset-exact")
	candidate2 := aggregate.NewUserProfile(valueobject.NewUserId("candidate-2"), "Candidate 2", "", true)
	candidate1 := aggregate.NewUserProfile(valueobject.NewUserId("candidate-1"), "Candidate 1", "", true)
	candidate1.UpdatedAt = candidate2.UpdatedAt
	mockRepo := &mockSocialRepository{
		listPublicProfilesFn: func(_ context.Context) ([]*aggregate.UserProfile, error) {
			return []*aggregate.UserProfile{candidate2, candidate1}, nil
		},
		listFollowingFn: func(_ context.Context, uid valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
			return &ports.FollowPage{Items: []*entity.FollowRelationship{}}, nil
		},
	}
	mockTracking := &mockUserTrackingClient{getSummaryFn: func(_ context.Context, userId valueobject.UserId) (*ports.GenreSummary, error) {
		return &ports.GenreSummary{Genres: valueobject.GenreVector{"Other": 1}, RecentMedia: []ports.MediaSummary{{MediaId: "shared", MediaType: "SERIES", Title: "Shared"}}, Total: 1}, nil
	}}

	result, err := NewDiscoverUsersUseCase(mockRepo, mockTracking, service.NewDiscoveryService()).Execute(context.Background(), DiscoverUsersInput{UserId: requestorId, Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].UserId.String() != "candidate-1" || result.HasMore {
		t.Fatalf("expected second candidate final page, got %#v", result)
	}
}
