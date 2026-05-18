package service

import "github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"

type SummaryProvider interface {
	Genres() valueobject.GenreVector
	RecentMedia() []string
	TotalTracked() int
}

type DiscoveryService struct{}

func NewDiscoveryService() *DiscoveryService { return &DiscoveryService{} }

func (s *DiscoveryService) ComputeAffinity(userA, userB SummaryProvider) float64 {
	totalA := userA.TotalTracked()
	if totalA == 0 {
		return 0
	}

	mediaA := userA.RecentMedia()
	mediaB := userB.RecentMedia()
	commonMedia := intersection(mediaA, mediaB)
	overlapScore := float64(len(commonMedia)) / float64(totalA)

	genresA := userA.Genres()
	genresB := userB.Genres()
	genreScore := genresA.CosineSimilarity(genresB)

	return (overlapScore * 0.6) + (genreScore * 0.4)
}

func intersection(a, b []string) []string {
	set := make(map[string]bool, len(a))
	for _, item := range a {
		set[item] = true
	}
	var result []string
	for _, item := range b {
		if set[item] {
			result = append(result, item)
		}
	}
	return result
}
