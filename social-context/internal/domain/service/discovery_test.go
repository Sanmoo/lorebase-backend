package service

import (
	"math"
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

type testSummary struct {
	genres      valueobject.GenreVector
	recentMedia []string
	total       int
}

func (s testSummary) Genres() valueobject.GenreVector { return s.genres }
func (s testSummary) RecentMedia() []string           { return s.recentMedia }
func (s testSummary) TotalTracked() int               { return s.total }

func TestDiscoveryService_ComputeAffinity_Identical(t *testing.T) {
	svc := NewDiscoveryService()
	userA := testSummary{genres: valueobject.GenreVector{"Sci-Fi": 5, "Drama": 3}, recentMedia: []string{"tt1", "tt2", "tt3"}, total: 3}
	userB := testSummary{genres: valueobject.GenreVector{"Sci-Fi": 5, "Drama": 3}, recentMedia: []string{"tt1", "tt2", "tt3"}, total: 3}
	score := svc.ComputeAffinity(userA, userB)
	if math.Abs(score-1.0) > 0.01 {
		t.Errorf("identical users should have affinity ~1.0, got %f", score)
	}
}

func TestDiscoveryService_ComputeAffinity_NoOverlap(t *testing.T) {
	svc := NewDiscoveryService()
	userA := testSummary{genres: valueobject.GenreVector{"Sci-Fi": 5}, recentMedia: []string{"tt1", "tt2"}, total: 2}
	userB := testSummary{genres: valueobject.GenreVector{"Drama": 5}, recentMedia: []string{"tt3", "tt4"}, total: 2}
	score := svc.ComputeAffinity(userA, userB)
	if math.Abs(score-0.0) > 0.01 {
		t.Errorf("expected affinity ~0.0, got %f", score)
	}
}

func TestDiscoveryService_ComputeAffinity_PartialOverlap(t *testing.T) {
	svc := NewDiscoveryService()
	userA := testSummary{genres: valueobject.GenreVector{"Sci-Fi": 10, "Drama": 5, "Comedy": 2}, recentMedia: []string{"tt1", "tt2", "tt3", "tt4"}, total: 4}
	userB := testSummary{genres: valueobject.GenreVector{"Sci-Fi": 8, "Drama": 6, "Action": 4}, recentMedia: []string{"tt1", "tt2", "tt5"}, total: 3}
	score := svc.ComputeAffinity(userA, userB)
	if score < 0 || score > 1 {
		t.Errorf("affinity should be 0-1, got %f", score)
	}
	if score < 0.5 {
		t.Errorf("expected > 0.5, got %f", score)
	}
}

func TestDiscoveryService_ComputeAffinity_EmptyUser(t *testing.T) {
	svc := NewDiscoveryService()
	userA := testSummary{genres: valueobject.GenreVector{}, recentMedia: []string{}, total: 0}
	userB := testSummary{genres: valueobject.GenreVector{"Sci-Fi": 5}, recentMedia: []string{"tt1"}, total: 1}
	score := svc.ComputeAffinity(userA, userB)
	if score != 0 {
		t.Errorf("expected 0, got %f", score)
	}
}
