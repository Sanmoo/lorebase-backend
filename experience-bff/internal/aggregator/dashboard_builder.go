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
	seriesGetter         SeriesGetter
	trackingLister       TrackingLister
	recommendationClient *clients.RecommendationClient
}

// sectionResult holds the result of fetching a single section
type sectionResult struct {
	status  string
	section dto.ListSection
	err     error
}

// statsResult holds the result of fetching stats
type statsResult struct {
	stats dto.DashboardStats
	err   error
}

// NewDashboardBuilder creates a new DashboardBuilder with the required clients
func NewDashboardBuilder(
	seriesCatalogClient *clients.SeriesCatalogClient,
	userTrackingClient *clients.UserTrackingClient,
	recommendationClient *clients.RecommendationClient,
) *DashboardBuilder {
	return &DashboardBuilder{
		seriesGetter:         seriesCatalogClient,
		trackingLister:       userTrackingClient,
		recommendationClient: recommendationClient,
	}
}

// NewDashboardBuilderWithInterfaces creates a DashboardBuilder using interfaces,
// primarily for testing with mocks.
func NewDashboardBuilderWithInterfaces(
	seriesGetter SeriesGetter,
	trackingLister TrackingLister,
	recommendationClient *clients.RecommendationClient,
) *DashboardBuilder {
	return &DashboardBuilder{
		seriesGetter:         seriesGetter,
		trackingLister:       trackingLister,
		recommendationClient: recommendationClient,
	}
}

// Build constructs a DashboardResponse by making parallel calls to fetch
// different tracking lists and stats. It continues even if individual calls fail.
func (b *DashboardBuilder) Build(ctx context.Context, userID string, pageSize int, authToken string) (*dto.DashboardResponse, error) {
	if pageSize <= 0 {
		pageSize = 10 // Default pagination size
	}

	// Channel for collecting section results
	sectionChan := make(chan sectionResult, 4)
	statsChan := make(chan statsResult, 1)

	var wg sync.WaitGroup

	// Launch parallel goroutines for each status
	statuses := []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED", "DROPPED"}
	for _, status := range statuses {
		wg.Add(1)
		go func(s string) {
			defer wg.Done()
			section, err := b.fetchSection(ctx, userID, s, 1, pageSize, authToken)
			sectionChan <- sectionResult{status: s, section: section, err: err}
		}(status)
	}

	// Launch goroutine for fetching stats
	wg.Add(1)
	go func() {
		defer wg.Done()
		stats, err := b.fetchStats(ctx, userID, authToken)
		statsChan <- statsResult{stats: stats, err: err}
	}()

	// Close channels when all goroutines complete
	go func() {
		wg.Wait()
		close(sectionChan)
		close(statsChan)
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

	// Collect stats result
	statsResult := <-statsChan
	if statsResult.err != nil {
		fmt.Printf("Warning: failed to fetch stats: %v\n", statsResult.err)
		// Calculate approximate stats from sections if full stats failed
		dashboard.Stats = b.calculateApproximateStats(dashboard)
	} else {
		dashboard.Stats = statsResult.stats
	}

	return dashboard, nil
}

// fetchSection retrieves a list of tracked series for a specific status
func (b *DashboardBuilder) fetchSection(ctx context.Context, userID, status string, page, pageSize int, authToken string) (dto.ListSection, error) {
	section := dto.ListSection{
		Items:   make([]dto.SeriesSummary, 0),
		Total:   0,
		HasMore: false,
	}

	// Fetch tracking entries from User Tracking service
	trackingResponse, err := b.trackingLister.ListTracking(ctx, userID, status, page, pageSize, authToken)
	if err != nil {
		return section, fmt.Errorf("failed to fetch tracking list for status %s: %w", status, err)
	}

	section.Total = trackingResponse.TotalCount
	section.HasMore = trackingResponse.TotalCount > (page * pageSize)

	// Enrich each tracking entry with series details
	for _, tracked := range trackingResponse.Items {
		summary, err := b.buildSeriesSummary(ctx, tracked)
		if err != nil {
			// Continue with other items if one fails
			fmt.Printf("Warning: failed to build summary for series %s: %v\n", tracked.SeriesID, err)
			continue
		}
		section.Items = append(section.Items, summary)
	}

	return section, nil
}

// buildSeriesSummary creates a SeriesSummary from tracking data enriched with catalog data
func (b *DashboardBuilder) buildSeriesSummary(ctx context.Context, tracked clients.TrackedSeries) (dto.SeriesSummary, error) {
	summary := dto.SeriesSummary{
		SeriesID:       tracked.SeriesID,
		Status:         tracked.Status,
		TrackingRating: tracked.SeriesRating,
		AddedAt:        tracked.AddedAt,
	}

	// Fetch series details from Series Catalog service
	series, err := b.seriesGetter.Get(ctx, tracked.SeriesID)
	if err != nil {
		// Return partial summary if catalog fetch fails
		// The UI can handle missing catalog data gracefully
		return summary, nil
	}

	// Enrich summary with catalog data
	summary.Title = series.Title
	summary.PosterPath = series.PosterPath
	summary.SeasonCount = series.SeasonCount

	return summary, nil
}

// fetchStats retrieves statistics for all tracking statuses
func (b *DashboardBuilder) fetchStats(ctx context.Context, userID string, authToken string) (dto.DashboardStats, error) {
	stats := dto.DashboardStats{}

	// Fetch counts for each status
	statuses := []string{"WATCHING", "WANT_TO_WATCH", "COMPLETED", "DROPPED"}
	var wg sync.WaitGroup
	var mu sync.Mutex
	errChan := make(chan error, len(statuses))

	for _, status := range statuses {
		wg.Add(1)
		go func(s string) {
			defer wg.Done()

			// Fetch with minimal page size to get total count
			response, err := b.trackingLister.ListTracking(ctx, userID, s, 1, 1, authToken)
			if err != nil {
				errChan <- fmt.Errorf("failed to fetch count for status %s: %w", s, err)
				return
			}

			mu.Lock()
			switch s {
			case "WATCHING":
				stats.WatchingCount = response.TotalCount
			case "WANT_TO_WATCH":
				stats.WantToWatchCount = response.TotalCount
			case "COMPLETED":
				stats.CompletedCount = response.TotalCount
			case "DROPPED":
				stats.DroppedCount = response.TotalCount
			}
			mu.Unlock()
		}(status)
	}

	// Wait for all goroutines to complete
	wg.Wait()
	close(errChan)

	// Check for any errors
	var firstErr error
	for err := range errChan {
		if firstErr == nil {
			firstErr = err
		}
	}

	// Calculate total
	stats.TotalTracked = stats.WatchingCount + stats.WantToWatchCount + 
		stats.CompletedCount + stats.DroppedCount

	if firstErr != nil {
		return stats, firstErr
	}

	return stats, nil
}

// calculateApproximateStats calculates stats from the loaded sections
// This is a fallback when the full stats fetch fails
func (b *DashboardBuilder) calculateApproximateStats(dashboard *dto.DashboardResponse) dto.DashboardStats {
	stats := dto.DashboardStats{
		WatchingCount:    dashboard.Watching.Total,
		WantToWatchCount: dashboard.WantToWatch.Total,
		CompletedCount:   dashboard.Completed.Total,
		DroppedCount:     dashboard.Dropped.Total,
	}
	stats.TotalTracked = stats.WatchingCount + stats.WantToWatchCount + 
		stats.CompletedCount + stats.DroppedCount
	return stats
}

// BuildPaginated builds a dashboard with pagination for a specific section
func (b *DashboardBuilder) BuildPaginated(ctx context.Context, userID string, status string, page, pageSize int, authToken string) (*dto.ListSection, error) {
	if pageSize <= 0 {
		pageSize = 10
	}
	if page <= 0 {
		page = 1
	}

	section, err := b.fetchSection(ctx, userID, status, page, pageSize, authToken)
	if err != nil {
		return nil, err
	}
	return &section, nil
}
