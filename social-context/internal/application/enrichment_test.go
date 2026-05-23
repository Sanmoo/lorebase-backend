package application

import (
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

func TestMapMediaDetailsFallsBackToProvidedTitlesAndPosters(t *testing.T) {
	refs := []ports.MediaReference{
		{MediaId: "series-1", MediaType: "series", FallbackTitle: "Fallback Series", FallbackPosterUrl: "https://example.test/fallback-series.jpg"},
		{MediaId: "movie-1", MediaType: "movie", FallbackTitle: "Fallback Movie", FallbackPosterUrl: "https://example.test/fallback-movie.jpg"},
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
	if movie.PosterUrl != "https://example.test/fallback-movie.jpg" {
		t.Fatalf("expected fallback poster URL, got %q", movie.PosterUrl)
	}
}

func TestCommonGenresReturnsSortedDeterministicList(t *testing.T) {
	viewer := map[string]int{"Sci-Fi": 1, "Anime": 1, "Drama": 1}
	target := map[string]int{"Drama": 1, "Sci-Fi": 1, "Anime": 1}

	got := commonGenres(viewer, target)
	want := []string{"Anime", "Drama", "Sci-Fi"}
	if len(got) != len(want) {
		t.Fatalf("expected %d genres, got %d: %#v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("genre[%d] = %q, want %q; full list: %#v", i, got[i], want[i], got)
		}
	}
}

func TestCommonMediaDetailsReturnsIdsAndTypedRefs(t *testing.T) {
	viewerMedia := []ports.MediaSummary{
		{MediaId: "shared-series", MediaType: "series", Title: "Shared Series"},
		{MediaId: "shared-movie", MediaType: "movie", Title: "Shared Movie"},
		{MediaId: "same-id", MediaType: "series", Title: "Series With Shared ID"},
	}
	candidateMedia := []ports.MediaSummary{
		{MediaId: "shared-movie", MediaType: "movie", Title: "Candidate Movie", Poster: "movie-poster"},
		{MediaId: "candidate-only", MediaType: "series", Title: "Candidate Only"},
		{MediaId: "shared-series", MediaType: "series", Title: "Candidate Series", Poster: "series-poster"},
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
		{MediaId: "shared-movie", MediaType: "movie", FallbackTitle: "Candidate Movie", FallbackPosterUrl: "movie-poster"},
		{MediaId: "shared-series", MediaType: "series", FallbackTitle: "Candidate Series", FallbackPosterUrl: "series-poster"},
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
