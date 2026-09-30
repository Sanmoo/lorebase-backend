package aggregator

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/dto"
)

// DashboardBuilder aggregates data from multiple domain contexts to create
// optimized dashboard responses for the Flutter app.
type DashboardBuilder struct {
	trackingLister       TrackingLister
	recommendationClient *clients.RecommendationClient
}

// sectionResult holds the result of fetching a single section
type sectionResult struct {
	status  string
	section dto.ListSection
	err     error
}

// NewDashboardBuilder creates a new DashboardBuilder with the required clients
func NewDashboardBuilder(
	userTrackingClient *clients.UserTrackingClient,
	recommendationClient *clients.RecommendationClient,
) *DashboardBuilder {
	return &DashboardBuilder{
		trackingLister:       userTrackingClient,
		recommendationClient: recommendationClient,
	}
}

// NewDashboardBuilderWithInterfaces creates a DashboardBuilder using interfaces,
// primarily for testing with mocks.
func NewDashboardBuilderWithInterfaces(
	trackingLister TrackingLister,
	recommendationClient *clients.RecommendationClient,
) *DashboardBuilder {
	return &DashboardBuilder{
		trackingLister:       trackingLister,
		recommendationClient: recommendationClient,
	}
}

// Build constructs a DashboardResponse by making parallel calls to fetch
// different tracking lists and stats.
func (b *DashboardBuilder) Build(ctx context.Context, userID string, pageSize int, authToken string, locale string, mediaType string) (*dto.DashboardResponse, error) {
	if pageSize <= 0 {
		pageSize = 1000 // Default pagination size
	}

	sectionChan := make(chan sectionResult, 4)

	var wg sync.WaitGroup

	statuses := []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED", "DROPPED"}
	if strings.EqualFold(mediaType, "game") {
		// Game media uses PLAYING / WANT_TO_PLAY vocabulary. Results are mapped
		// to the existing `watching` / `wantToWatch` response sections for
		// backwards compatibility with the Flutter client (spec is silent on
		// new dashboard field names for MVP).
		statuses = []string{"PLAYING", "WANT_TO_PLAY", "COMPLETED", "DROPPED"}
	}
	if strings.EqualFold(mediaType, "book") {
		// Book media uses READING / WANT_TO_READ vocabulary. Results are mapped
		// to the existing `watching` / `wantToWatch` response sections, same as
		// the game case (the mapping-table refactor is deferred by the spec).
		statuses = []string{"READING", "WANT_TO_READ", "COMPLETED", "DROPPED"}
	}
	for _, status := range statuses {
		wg.Add(1)
		go func(s string) {
			defer wg.Done()
			section, err := b.fetchSection(ctx, userID, s, mediaType, 1, pageSize, authToken, locale)
			sectionChan <- sectionResult{status: s, section: section, err: err}
		}(status)
	}

	go func() {
		wg.Wait()
		close(sectionChan)
	}()

	dashboard := &dto.DashboardResponse{}
	var sectionErrors []string

	for result := range sectionChan {
		if result.err != nil {
			sectionErrors = append(sectionErrors, fmt.Sprintf("%s: %v", result.status, result.err))
			continue
		}

		switch result.status {
		case "WATCHING", "PLAYING", "READING":
			dashboard.Watching = result.section
		case "WANT_TO_WATCH", "WANT_TO_PLAY", "WANT_TO_READ":
			dashboard.WantToWatch = result.section
		case "COMPLETED":
			dashboard.Completed = result.section
		case "DROPPED":
			dashboard.Dropped = result.section
		}
	}

	if len(sectionErrors) > 0 {
		return nil, fmt.Errorf("failed to build dashboard: %s", strings.Join(sectionErrors, "; "))
	}

	dashboard.Stats = dto.DashboardStats{
		WatchingCount:    dashboard.Watching.Total,
		WantToWatchCount: dashboard.WantToWatch.Total,
		CompletedCount:   dashboard.Completed.Total,
		DroppedCount:     dashboard.Dropped.Total,
	}
	dashboard.Stats.TotalTracked = dashboard.Stats.WatchingCount + dashboard.Stats.WantToWatchCount +
		dashboard.Stats.CompletedCount + dashboard.Stats.DroppedCount

	return dashboard, nil
}

// fetchSection retrieves a list of tracked media for a specific status
func (b *DashboardBuilder) fetchSection(ctx context.Context, userID, status, mediaType string, page, pageSize int, authToken string, locale string) (dto.ListSection, error) {
	section := dto.ListSection{
		Items:   make([]dto.MediaSummary, 0),
		Total:   0,
		HasMore: false,
	}

	// Fetch tracking entries from User Tracking service
	trackingResponse, err := b.trackingLister.ListTracking(ctx, userID, status, mediaType, page, pageSize, authToken, locale, clients.ListTrackingOptions{IncludeMedia: true})
	if err != nil {
		return section, fmt.Errorf("failed to fetch tracking list for status %s: %w", status, err)
	}

	// The service only computes the total on the first page, so an absent count
	// (cursor page) leaves the section total at zero rather than failing.
	total := 0
	if trackingResponse.TotalCount != nil {
		total = *trackingResponse.TotalCount
	}
	section.Total = total
	section.HasMore = total > (page * pageSize)

	// Enrich each tracking entry with media details
	for _, tracked := range trackingResponse.Items {
		summary := buildMediaSummary(tracked)
		section.Items = append(section.Items, summary)
	}

	return section, nil
}

// buildMediaSummary creates a MediaSummary from tracking data enriched with
// embedded media data from batch enrichment
func buildMediaSummary(tracked clients.TrackedMedia) dto.MediaSummary {
	summary := dto.MediaSummary{
		MediaId:        tracked.MediaId,
		MediaType:      tracked.MediaType,
		Status:         tracked.Status,
		TrackingRating: tracked.Rating,
		AddedAt:        tracked.AddedAt,
	}

	if tracked.MediaInfo != nil {
		summary.Title = tracked.MediaInfo.Title
		summary.Overview = tracked.MediaInfo.Overview
		summary.PosterPath = tracked.MediaInfo.PosterPath
		summary.SeasonCount = tracked.MediaInfo.SeasonCount
		summary.Runtime = tracked.MediaInfo.Runtime
	}

	return summary
}

// BuildPaginated builds a dashboard with pagination for a specific section
func (b *DashboardBuilder) BuildPaginated(ctx context.Context, userID string, status string, page, pageSize int, authToken string, locale string, mediaType string) (*dto.ListSection, error) {
	if pageSize <= 0 {
		pageSize = 10
	}
	if page <= 0 {
		page = 1
	}

	section, err := b.fetchSection(ctx, userID, status, mediaType, page, pageSize, authToken, locale)
	if err != nil {
		return nil, err
	}
	return &section, nil
}
