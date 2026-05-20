package application

import (
	"context"
	"fmt"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/service"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type GetProfileAffinityInput struct {
	ViewerId valueobject.UserId
	UserId   valueobject.UserId
}

type GetProfileAffinityOutput struct {
	UserId         string               `json:"userId"`
	AffinityScore  float64              `json:"affinityScore"`
	CommonGenres   []string             `json:"commonGenres"`
	CommonMediaIds []string             `json:"commonMediaIds"`
	CommonMedia    []ports.MediaDetails `json:"commonMedia"`
}

type GetProfileAffinityUseCase struct {
	repo           ports.SocialRepository
	trackingClient ports.UserTrackingSummaryClient
	discoverySvc   *service.DiscoveryService
	mediaClient    ports.MediaCatalogClient
}

func NewGetProfileAffinityUseCase(
	repo ports.SocialRepository,
	trackingClient ports.UserTrackingSummaryClient,
	discoverySvc *service.DiscoveryService,
	mediaClient ports.MediaCatalogClient,
) *GetProfileAffinityUseCase {
	return &GetProfileAffinityUseCase{repo: repo, trackingClient: trackingClient, discoverySvc: discoverySvc, mediaClient: mediaClient}
}

func (uc *GetProfileAffinityUseCase) Execute(ctx context.Context, input GetProfileAffinityInput) (*GetProfileAffinityOutput, error) {
	if input.ViewerId == input.UserId {
		return nil, sharederrors.NewValidation("userId", "cannot calculate affinity for self")
	}

	profile, err := uc.repo.GetProfile(ctx, input.UserId)
	if err != nil {
		return nil, fmt.Errorf("get profile affinity: %w", err)
	}
	if !profile.IsPublic {
		return nil, sharederrors.NewNotFound("UserProfile")
	}

	viewerSummary, err := uc.trackingClient.GetSummary(ctx, input.ViewerId)
	if err != nil {
		return nil, fmt.Errorf("get profile affinity: %w", err)
	}
	targetSummary, err := uc.trackingClient.GetSummary(ctx, input.UserId)
	if err != nil {
		return nil, fmt.Errorf("get profile affinity: %w", err)
	}

	if viewerSummary.Total == 0 || targetSummary.Total == 0 {
		return &GetProfileAffinityOutput{UserId: input.UserId.String(), CommonGenres: []string{}, CommonMediaIds: []string{}, CommonMedia: []ports.MediaDetails{}}, nil
	}

	score := uc.discoverySvc.ComputeAffinity(&summaryAdapter{summary: viewerSummary}, &summaryAdapter{summary: targetSummary})
	genres := commonGenres(viewerSummary.Genres, targetSummary.Genres)
	mediaIds, refs := commonMediaDetails(viewerSummary.RecentMedia, targetSummary.RecentMedia)
	media := uc.enrichCommonMedia(ctx, refs)

	return &GetProfileAffinityOutput{UserId: input.UserId.String(), AffinityScore: score, CommonGenres: genres, CommonMediaIds: mediaIds, CommonMedia: media}, nil
}

func (uc *GetProfileAffinityUseCase) enrichCommonMedia(ctx context.Context, refs []ports.MediaReference) []ports.MediaDetails {
	if len(refs) == 0 {
		return []ports.MediaDetails{}
	}
	found := map[string]ports.MediaDetails{}
	if uc.mediaClient != nil {
		if details, err := uc.mediaClient.BatchGetMedia(ctx, refs); err == nil {
			found = details
		}
	}
	details := mediaDetailsWithFallback(refs, found)
	out := make([]ports.MediaDetails, 0, len(refs))
	for _, ref := range refs {
		out = append(out, details[ports.MediaKey(ref.MediaType, ref.MediaId)])
	}
	return out
}
