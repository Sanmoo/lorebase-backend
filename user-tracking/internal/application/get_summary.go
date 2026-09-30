package application

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

// GetSummaryUseCase aggregates genre counts and recent media for a user's tracking summary.
type GetSummaryUseCase struct {
	repository             ports.TrackingRepository
	seriesCatalogClient    ports.CatalogClient
	movieCatalogClient     ports.CatalogClient
	gameCatalogClient      ports.CatalogClient
	bookCatalogClient      ports.CatalogClient
	summaryRepository      ports.SummaryRepository
	summaryQueue           ports.SummaryRefreshQueue
	summaryDebounceSeconds int
	now                    func() time.Time
}

// NewGetSummaryUseCase creates a new GetSummaryUseCase.
func NewGetSummaryUseCase(repository ports.TrackingRepository, seriesCatalogClient, movieCatalogClient, gameCatalogClient ports.CatalogClient, optionalDeps ...interface{}) *GetSummaryUseCase {
	uc := &GetSummaryUseCase{
		repository:             repository,
		seriesCatalogClient:    seriesCatalogClient,
		movieCatalogClient:     movieCatalogClient,
		gameCatalogClient:      gameCatalogClient,
		summaryDebounceSeconds: 30,
		now:                    time.Now,
	}
	for _, dep := range optionalDeps {
		switch v := dep.(type) {
		case ports.CatalogClient:
			uc.bookCatalogClient = v
		case ports.SummaryRepository:
			uc.summaryRepository = v
		case ports.SummaryRefreshQueue:
			uc.summaryQueue = v
		case func() time.Time:
			uc.now = v
		case int:
			if v > 0 {
				uc.summaryDebounceSeconds = v
			}
		}
	}
	return uc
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

func cloneIntPtr(value *int) *int {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func summaryFromPersisted(p *ports.PersistedSummary) *SummaryResponse {
	if p == nil {
		return nil
	}
	recent := make([]SummaryMediaItem, len(p.RecentMedia))
	for i, item := range p.RecentMedia {
		recent[i] = SummaryMediaItem{MediaId: item.MediaId, MediaType: item.MediaType, Title: item.Title, Poster: item.Poster, Genres: append([]string(nil), item.Genres...), Rating: cloneIntPtr(item.Rating)}
	}
	genres := make(map[string]int, len(p.Genres))
	for k, v := range p.Genres {
		genres[k] = v
	}
	return &SummaryResponse{Genres: genres, RecentMedia: recent, TotalTracked: p.TotalTracked}
}

func persistedFromSummary(userId valueobject.UserId, response *SummaryResponse, computedAt time.Time) *ports.PersistedSummary {
	recent := make([]ports.MediaSummary, len(response.RecentMedia))
	for i, item := range response.RecentMedia {
		recent[i] = ports.MediaSummary{MediaId: item.MediaId, MediaType: item.MediaType, Title: item.Title, Poster: item.Poster, Genres: append([]string(nil), item.Genres...), Rating: cloneIntPtr(item.Rating)}
	}
	genres := make(map[string]int, len(response.Genres))
	for k, v := range response.Genres {
		genres[k] = v
	}
	return &ports.PersistedSummary{UserId: userId, Genres: genres, RecentMedia: recent, TotalTracked: response.TotalTracked, ComputedAt: computedAt, UpdatedAt: computedAt}
}

// ExecuteBatch fetches summaries for multiple users, skipping empty user IDs
// and individual user failures. When a summary repository is configured, it only
// returns persisted summaries and schedules missing summaries for refresh.
func (uc *GetSummaryUseCase) ExecuteBatch(ctx context.Context, userIDs []valueobject.UserId) (map[string]*SummaryResponse, error) {
	results := make(map[string]*SummaryResponse)
	if uc.summaryRepository == nil {
		for _, userID := range userIDs {
			if userID.String() == "" {
				continue
			}
			summary, err := uc.ComputeFresh(ctx, userID)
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

	nonEmptyUserIDs := make([]valueobject.UserId, 0, len(userIDs))
	for _, userID := range userIDs {
		if userID.String() != "" {
			nonEmptyUserIDs = append(nonEmptyUserIDs, userID)
		}
	}

	persisted, err := uc.summaryRepository.GetSummaries(ctx, nonEmptyUserIDs)
	if err != nil {
		return nil, err
	}
	now := uc.now()
	for _, userID := range nonEmptyUserIDs {
		if item := persisted[userID.String()]; item != nil && !item.ComputedAt.IsZero() {
			results[userID.String()] = summaryFromPersisted(item)
			continue
		}
		uc.enqueueMissing(ctx, userID, now)
	}
	return results, nil
}

func (uc *GetSummaryUseCase) enqueueMissing(ctx context.Context, userID valueobject.UserId, now time.Time) {
	if uc.summaryRepository == nil || uc.summaryQueue == nil {
		return
	}
	recomputeAfter := now.Add(time.Duration(uc.summaryDebounceSeconds) * time.Second)
	if err := uc.summaryRepository.MarkDirty(ctx, userID, now, recomputeAfter); err != nil {
		return
	}
	_ = uc.summaryQueue.EnqueueSummaryRefresh(ctx, userID, int32(uc.summaryDebounceSeconds))
}

// Execute returns a persisted summary when available, otherwise computes one.
func (uc *GetSummaryUseCase) Execute(ctx context.Context, userId valueobject.UserId) (*SummaryResponse, error) {
	var observedDirtySince *time.Time
	if uc.summaryRepository != nil {
		persisted, err := uc.summaryRepository.GetSummary(ctx, userId)
		if err != nil {
			return nil, err
		}
		if persisted != nil && !persisted.ComputedAt.IsZero() && persisted.DirtySince == nil {
			return summaryFromPersisted(persisted), nil
		}
		if persisted != nil {
			observedDirtySince = persisted.DirtySince
		}
	}

	fresh, err := uc.ComputeFresh(ctx, userId)
	if err != nil {
		return nil, err
	}
	if uc.summaryRepository != nil {
		_ = uc.summaryRepository.SaveComputedSummary(ctx, persistedFromSummary(userId, fresh, uc.now()), observedDirtySince)
	}
	return fresh, nil
}

// ComputeFresh fetches all tracking for a user, aggregates genre counts, and returns
// a summary with the top 10 rated recent media items.
func (uc *GetSummaryUseCase) ComputeFresh(ctx context.Context, userId valueobject.UserId) (*SummaryResponse, error) {
	page, err := uc.repository.ListByUser(ctx, userId, domain.TrackingStatus(""), nil, 200, "")
	if err != nil {
		return nil, err
	}
	trackings := page.Items

	seriesIDs := make([]valueobject.MediaId, 0)
	movieIDs := make([]valueobject.MediaId, 0)
	gameIDs := make([]valueobject.MediaId, 0)
	bookIDs := make([]valueobject.MediaId, 0)
	for _, t := range trackings {
		switch t.MediaType {
		case valueobject.MediaTypeSeries:
			seriesIDs = append(seriesIDs, t.MediaId)
		case valueobject.MediaTypeMovie:
			movieIDs = append(movieIDs, t.MediaId)
		case valueobject.MediaTypeGame:
			gameIDs = append(gameIDs, t.MediaId)
		case valueobject.MediaTypeBook:
			bookIDs = append(bookIDs, t.MediaId)
		}
	}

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

	if len(gameIDs) > 0 && uc.gameCatalogClient != nil {
		result, err := uc.gameCatalogClient.GetMediaByIDs(ctx, gameIDs, valueobject.MediaTypeGame, "pt-BR")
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

	if len(bookIDs) > 0 && uc.bookCatalogClient != nil {
		result, err := uc.bookCatalogClient.GetMediaByIDs(ctx, bookIDs, valueobject.MediaTypeBook, "pt-BR")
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

	recent := make([]SummaryMediaItem, 0, len(trackings))
	for _, t := range trackings {
		item := SummaryMediaItem{MediaId: t.MediaId.String(), MediaType: string(t.MediaType), Rating: t.Rating}
		if info, ok := mediaInfo[t.MediaId.String()]; ok {
			item.Title = info.Title
			item.Poster = info.PosterPath
			item.Genres = info.Genres
		}
		recent = append(recent, item)
	}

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

	if len(recent) > 10 {
		recent = recent[:10]
	}

	return &SummaryResponse{Genres: genreMap, RecentMedia: recent, TotalTracked: len(trackings)}, nil
}
