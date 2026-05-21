package application

import (
	"context"
	"errors"
	"sort"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

// GetSummaryUseCase aggregates genre counts and recent media for a user's tracking summary.
type GetSummaryUseCase struct {
	repository          ports.TrackingRepository
	seriesCatalogClient ports.CatalogClient
	movieCatalogClient  ports.CatalogClient
}

// NewGetSummaryUseCase creates a new GetSummaryUseCase.
func NewGetSummaryUseCase(repository ports.TrackingRepository, seriesCatalogClient, movieCatalogClient ports.CatalogClient) *GetSummaryUseCase {
	return &GetSummaryUseCase{
		repository:          repository,
		seriesCatalogClient: seriesCatalogClient,
		movieCatalogClient:  movieCatalogClient,
	}
}

// SummaryMediaItem represents a media item in the summary response.
type SummaryMediaItem struct {
	MediaId   string   `json:"mediaId"`
	MediaType string   `json:"mediaType"`
	Title     string   `json:"title"`
	Poster    string   `json:"poster,omitempty"`
	Rating    *int     `json:"rating,omitempty"`
	Genres    []string `json:"genres"`
}

// SummaryResponse is the response returned by the GetSummary use case.
type SummaryResponse struct {
	Genres       map[string]int     `json:"genres"`
	RecentMedia  []SummaryMediaItem `json:"recentMedia"`
	TotalTracked int                `json:"totalTracked"`
}

// ExecuteBatch fetches summaries for multiple users, skipping empty user IDs
// and individual user failures.
func (uc *GetSummaryUseCase) ExecuteBatch(ctx context.Context, userIDs []valueobject.UserId) (map[string]*SummaryResponse, error) {
	results := make(map[string]*SummaryResponse)
	for _, userID := range userIDs {
		if userID.String() == "" {
			continue
		}

		summary, err := uc.Execute(ctx, userID)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, err
			}
			continue
		}
		results[userID.String()] = summary
	}

	return results, nil
}

// Execute fetches all tracking for a user, aggregates genre counts, and returns
// a summary with the top 10 rated recent media items.
func (uc *GetSummaryUseCase) Execute(ctx context.Context, userId valueobject.UserId) (*SummaryResponse, error) {
	// List all tracking for user (status="", limit=200)
	trackings, err := uc.repository.ListByUser(ctx, userId, domain.TrackingStatus(""), nil, 200)
	if err != nil {
		return nil, err
	}

	// Group by mediaType
	seriesIDs := make([]valueobject.MediaId, 0)
	movieIDs := make([]valueobject.MediaId, 0)
	for _, t := range trackings {
		switch t.MediaType {
		case valueobject.MediaTypeSeries:
			seriesIDs = append(seriesIDs, t.MediaId)
		case valueobject.MediaTypeMovie:
			movieIDs = append(movieIDs, t.MediaId)
		}
	}

	// Fetch media info from catalog clients
	genreMap := make(map[string]int)
	mediaInfo := make(map[string]ports.CatalogDTO)

	if len(seriesIDs) > 0 && uc.seriesCatalogClient != nil {
		result, err := uc.seriesCatalogClient.GetMediaByIDs(ctx, seriesIDs, valueobject.MediaTypeSeries, "pt-BR")
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, err
		}
		if err == nil {
			for k, v := range result {
				mediaInfo[k] = v
				for _, g := range v.Genres {
					genreMap[g]++
				}
			}
		}
	}

	if len(movieIDs) > 0 && uc.movieCatalogClient != nil {
		result, err := uc.movieCatalogClient.GetMediaByIDs(ctx, movieIDs, valueobject.MediaTypeMovie, "pt-BR")
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, err
		}
		if err == nil {
			for k, v := range result {
				mediaInfo[k] = v
				for _, g := range v.Genres {
					genreMap[g]++
				}
			}
		}
	}

	// Build recent media list
	recent := make([]SummaryMediaItem, 0, len(trackings))
	for _, t := range trackings {
		item := SummaryMediaItem{
			MediaId:   t.MediaId.String(),
			MediaType: string(t.MediaType),
			Rating:    t.Rating,
		}
		if info, ok := mediaInfo[t.MediaId.String()]; ok {
			item.Title = info.Title
			item.Poster = info.PosterPath
			item.Genres = info.Genres
		}
		recent = append(recent, item)
	}

	// Sort by rating DESC (nil ratings last)
	sort.Slice(recent, func(i, j int) bool {
		if recent[i].Rating == nil && recent[j].Rating == nil {
			return false
		}
		if recent[i].Rating == nil {
			return false
		}
		if recent[j].Rating == nil {
			return true
		}
		return *recent[i].Rating > *recent[j].Rating
	})

	// Limit to 10
	if len(recent) > 10 {
		recent = recent[:10]
	}

	return &SummaryResponse{
		Genres:       genreMap,
		RecentMedia:  recent,
		TotalTracked: len(trackings),
	}, nil
}
