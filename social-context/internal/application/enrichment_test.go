package application

import (
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

func TestMapMediaDetailsFallsBackToProvidedTitles(t *testing.T) {
	refs := []ports.MediaReference{
		{MediaId: "series-1", MediaType: "series", FallbackTitle: "Fallback Series"},
		{MediaId: "movie-1", MediaType: "movie", FallbackTitle: "Fallback Movie"},
	}
	found := map[string]ports.MediaDetails{
		ports.MediaKey("series", "series-1"): {MediaId: "series-1", MediaType: "series", Title: "", PosterUrl: "https://example.test/poster.jpg"},
	}

	details := mediaDetailsWithFallback(refs, found)

	series := details[ports.MediaKey("series", "series-1")]
	if series.Title != "Fallback Series" {
		t.Fatalf("expected fallback title on empty catalog title, got %q", series.Title)
	}
	if series.PosterUrl != "https://example.test/poster.jpg" {
		t.Fatalf("expected catalog poster URL, got %q", series.PosterUrl)
	}

	movie := details[ports.MediaKey("movie", "movie-1")]
	if movie.Title != "Fallback Movie" {
		t.Fatalf("expected fallback title, got %q", movie.Title)
	}
	if movie.PosterUrl != "" {
		t.Fatalf("expected empty fallback poster URL, got %q", movie.PosterUrl)
	}
}

func TestCommonMediaDetailsReturnsIdsAndTypedRefs(t *testing.T) {
	viewerMedia := []ports.MediaSummary{
		{MediaId: "shared-series", MediaType: "series", Title: "Shared Series"},
		{MediaId: "shared-movie", MediaType: "movie", Title: "Shared Movie"},
		{MediaId: "same-id", MediaType: "series", Title: "Series With Shared ID"},
	}
	candidateMedia := []ports.MediaSummary{
		{MediaId: "shared-movie", MediaType: "movie", Title: "Candidate Movie"},
		{MediaId: "candidate-only", MediaType: "series", Title: "Candidate Only"},
		{MediaId: "shared-series", MediaType: "series", Title: "Candidate Series"},
		{MediaId: "same-id", MediaType: "movie", Title: "Movie With Shared ID"},
	}

	ids, refs := commonMediaDetails(viewerMedia, candidateMedia)

	wantIDs := []string{"shared-movie", "shared-series"}
	if len(ids) != len(wantIDs) {
		t.Fatalf("expected %d ids, got %d", len(wantIDs), len(ids))
	}
	for i := range wantIDs {
		if ids[i] != wantIDs[i] {
			t.Fatalf("ids[%d] = %q, want %q", i, ids[i], wantIDs[i])
		}
	}

	wantRefs := []ports.MediaReference{
		{MediaId: "shared-movie", MediaType: "movie", FallbackTitle: "Candidate Movie"},
		{MediaId: "shared-series", MediaType: "series", FallbackTitle: "Candidate Series"},
	}
	if len(refs) != len(wantRefs) {
		t.Fatalf("expected %d refs, got %d", len(wantRefs), len(refs))
	}
	for i := range wantRefs {
		if refs[i] != wantRefs[i] {
			t.Fatalf("refs[%d] = %#v, want %#v", i, refs[i], wantRefs[i])
		}
	}
}
