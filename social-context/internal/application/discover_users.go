package application

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/service"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

// summaryAdapter adapts ports.GenreSummary to the service.SummaryProvider interface.
type summaryAdapter struct {
	summary *ports.GenreSummary
}

func (a *summaryAdapter) Genres() valueobject.GenreVector {
	return a.summary.Genres
}

func (a *summaryAdapter) RecentMedia() []string {
	ids := make([]string, len(a.summary.RecentMedia))
	for i, m := range a.summary.RecentMedia {
		ids[i] = m.MediaId
	}
	return ids
}

func (a *summaryAdapter) TotalTracked() int {
	return a.summary.Total
}

// Ensure summaryAdapter implements service.SummaryProvider.
var _ service.SummaryProvider = (*summaryAdapter)(nil)

const discoverSummaryBatchSize = 50

// ---------------------------------------------------------------------------

type DiscoverUsersInput struct {
	UserId valueobject.UserId
	Limit  int
	Offset int
}

type DiscoverItem struct {
	UserId         valueobject.UserId     `json:"userId"`
	DisplayName    string                 `json:"displayName"`
	AvatarUrl      string                 `json:"avatarUrl"`
	AffinityScore  float64                `json:"affinityScore"`
	CommonGenres   []string               `json:"commonGenres"`
	CommonMediaIds []string               `json:"commonMediaIds"`
	CommonMedia    []ports.MediaReference `json:"-"`
	profileUpdated time.Time
}

type DiscoverUsersOutput struct {
	Items   []DiscoverItem `json:"items"`
	HasMore bool           `json:"hasMore"`
}

type DiscoverUsersUseCase struct {
	repo           ports.SocialRepository
	trackingClient ports.UserTrackingSummaryClient
	discoverySvc   *service.DiscoveryService
}

func NewDiscoverUsersUseCase(
	repo ports.SocialRepository,
	trackingClient ports.UserTrackingSummaryClient,
	discoverySvc *service.DiscoveryService,
) *DiscoverUsersUseCase {
	return &DiscoverUsersUseCase{
		repo:           repo,
		trackingClient: trackingClient,
		discoverySvc:   discoverySvc,
	}
}

func (uc *DiscoverUsersUseCase) Execute(ctx context.Context, input DiscoverUsersInput) (*DiscoverUsersOutput, error) {
	// 1. Get requesting user's summary via tracking client
	userSummary, err := uc.trackingClient.GetSummary(ctx, input.UserId)
	if err != nil {
		return nil, fmt.Errorf("discover users: %w", err)
	}
	userAdapter := &summaryAdapter{summary: userSummary}

	// 2. List all public profiles from repo
	profiles, err := uc.repo.ListPublicProfiles(ctx)
	if err != nil {
		return nil, fmt.Errorf("discover users: %w", err)
	}

	limit := input.Limit
	if limit <= 0 {
		limit = 20
	}

	// 3. Batch-load candidate summaries, then compute affinity for candidates with summaries.
	candidateProfiles := make([]*aggregate.UserProfile, 0, len(profiles))
	candidateIds := make([]valueobject.UserId, 0, len(profiles))
	for _, profile := range profiles {
		if profile.UserId.String() == input.UserId.String() {
			continue // skip self
		}
		candidateProfiles = append(candidateProfiles, profile)
		candidateIds = append(candidateIds, profile.UserId)
	}

	candidateSummaries := make(map[string]*ports.GenreSummary, len(candidateIds))
	for start := 0; start < len(candidateIds); start += discoverSummaryBatchSize {
		end := start + discoverSummaryBatchSize
		if end > len(candidateIds) {
			end = len(candidateIds)
		}

		chunkSummaries, err := uc.trackingClient.GetSummaries(ctx, candidateIds[start:end])
		if err != nil {
			return nil, fmt.Errorf("discover users: %w", err)
		}
		for userId, summary := range chunkSummaries {
			candidateSummaries[userId] = summary
		}
	}

	var candidates []DiscoverItem
	for _, profile := range candidateProfiles {
		candidateSummary := candidateSummaries[profile.UserId.String()]
		if candidateSummary == nil {
			continue // skip users without summaries
		}
		candidateAdapter := &summaryAdapter{summary: candidateSummary}

		score := uc.discoverySvc.ComputeAffinity(userAdapter, candidateAdapter)

		commonGenres := commonGenres(userSummary.Genres, candidateSummary.Genres)
		commonMedia, commonRefs := commonMediaDetails(userSummary.RecentMedia, candidateSummary.RecentMedia)

		candidates = append(candidates, DiscoverItem{
			UserId:         profile.UserId,
			DisplayName:    profile.DisplayName,
			AvatarUrl:      profile.AvatarUrl,
			AffinityScore:  score,
			CommonGenres:   commonGenres,
			CommonMediaIds: commonMedia,
			CommonMedia:    commonRefs,
			profileUpdated: profile.UpdatedAt,
		})
	}

	// 4. Filter out already-followed users
	following, err := uc.repo.ListFollowing(ctx, input.UserId, 1000, "")
	if err != nil {
		return nil, fmt.Errorf("discover users: %w", err)
	}
	followingSet := make(map[string]bool)
	if following != nil {
		for _, f := range following.Items {
			followingSet[f.FollowedId.String()] = true
		}
	}

	var filtered []DiscoverItem
	for _, c := range candidates {
		if !followingSet[c.UserId.String()] {
			filtered = append(filtered, c)
		}
	}

	// 5. Prefer candidates with common media, then sort by score DESC, return top N.
	sort.Slice(filtered, func(i, j int) bool {
		if len(filtered[i].CommonMedia) != len(filtered[j].CommonMedia) {
			return len(filtered[i].CommonMedia) > len(filtered[j].CommonMedia)
		}
		if filtered[i].AffinityScore != filtered[j].AffinityScore {
			return filtered[i].AffinityScore > filtered[j].AffinityScore
		}
		if !filtered[i].profileUpdated.Equal(filtered[j].profileUpdated) {
			return filtered[i].profileUpdated.After(filtered[j].profileUpdated)
		}
		return filtered[i].UserId.String() > filtered[j].UserId.String()
	})

	if input.Offset > 0 {
		if input.Offset >= len(filtered) {
			filtered = []DiscoverItem{}
		} else {
			filtered = filtered[input.Offset:]
		}
	}
	hasMore := len(filtered) > limit
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}

	if filtered == nil {
		filtered = []DiscoverItem{}
	}

	return &DiscoverUsersOutput{Items: filtered, HasMore: hasMore}, nil
}
