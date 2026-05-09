package aggregator

import (
	"context"
	"fmt"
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
// different tracking lists and stats. It continues even if individual calls fail.
func (b *DashboardBuilder) Build(ctx context.Context, userID string, pageSize int, authToken string, locale string) (*dto.DashboardResponse, error) {
	if pageSize <= 0 {
		pageSize = 1000 // Default pagination size
	}

	// Channel for collecting section results
	sectionChan := make(chan sectionResult, 4)

	var wg sync.WaitGroup

	// Launch parallel goroutines for each status
	statuses := []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED", "DROPPED"}
	for _, status := range statuses {
		wg.Add(1)
		go func(s string) {
			defer wg.Done()
			section, err := b.fetchSection(ctx, userID, s, 1, pageSize, authToken, locale)
			sectionChan <- sectionResult{status: s, section: section, err: err}
		}(status)
	}

	// Close channels when all goroutines complete
	go func() {
		wg.Wait()
		close(sectionChan)
	}()

	// Aggregate results into the dashboard response
	dashboard := &dto.DashboardResponse{}
	
	// Collect section results
	for result := range sectionChan {
		if result.err != nil {
			// Log error but continue with other sections
			// In a real implementation, you might want to use a structured logger
			fmt.Printf("Warning: failed to fetch %s section: %v\n", result.status, result.err)
			continue
		}

		switch result.status {
		case "WATCHING":
			dashboard.Watching = result.section
		case "WANT_TO_WATCH":
			dashboard.WantToWatch = result.section
		case "COMPLETED":
			dashboard.Completed = result.section
		case "DROPPED":
			dashboard.Dropped = result.section
		}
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

// fetchSection retrieves a list of tracked series for a specific status
func (b *DashboardBuilder) fetchSection(ctx context.Context, userID, status string, page, pageSize int, authToken string, locale string) (dto.ListSection, error) {
	section := dto.ListSection{
		Items:   make([]dto.SeriesSummary, 0),
		Total:   0,
		HasMore: false,
	}

	// Fetch tracking entries from User Tracking service
	trackingResponse, err := b.trackingLister.ListTracking(ctx, userID, status, page, pageSize, authToken, locale, true)
	if err != nil {
		return section, fmt.Errorf("failed to fetch tracking list for status %s: %w", status, err)
	}

	section.Total = trackingResponse.TotalCount
	section.HasMore = trackingResponse.TotalCount > (page * pageSize)

	// Enrich each tracking entry with series details
	for _, tracked := range trackingResponse.Items {
		summary := b.buildSeriesSummary(ctx, tracked)
		section.Items = append(section.Items, summary)
	}

	return section, nil
}

// buildSeriesSummary creates a SeriesSummary from tracking data enriched with
// embedded series data from batch enrichment
func (b *DashboardBuilder) buildSeriesSummary(_ context.Context, tracked clients.TrackedSeries) dto.SeriesSummary {
	summary := dto.SeriesSummary{
		SeriesID:       tracked.SeriesID,
		Status:         tracked.Status,
		TrackingRating: tracked.SeriesRating,
		AddedAt:        tracked.AddedAt,
	}

	if tracked.Series == nil {
		return summary
	}

	summary.Title = tracked.Series.Title
	summary.Overview = tracked.Series.Overview
	summary.PosterPath = tracked.Series.PosterPath
	summary.SeasonCount = tracked.Series.SeasonCount

	return summary
}

// BuildPaginated builds a dashboard with pagination for a specific section
func (b *DashboardBuilder) BuildPaginated(ctx context.Context, userID string, status string, page, pageSize int, authToken string, locale string) (*dto.ListSection, error) {
	if pageSize <= 0 {
		pageSize = 10
	}
	if page <= 0 {
		page = 1
	}

	section, err := b.fetchSection(ctx, userID, status, page, pageSize, authToken, locale)
	if err != nil {
		return nil, err
	}
	return &section, nil
}
