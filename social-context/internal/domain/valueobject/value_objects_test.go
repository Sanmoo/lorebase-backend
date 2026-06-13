package valueobject

import (
	"testing"
)

func TestUserId_String(t *testing.T) {
	uid := NewUserId("user-123")
	if uid.String() != "user-123" {
		t.Errorf("expected 'user-123', got '%s'", uid.String())
	}
}

func TestUserId_Empty(t *testing.T) {
	uid := NewUserId("")
	if uid.String() != "" {
		t.Errorf("expected empty string, got '%s'", uid.String())
	}
}

func TestEventId_Unique(t *testing.T) {
	e1 := NewEventId()
	e2 := NewEventId()
	if e1.String() == e2.String() {
		t.Error("expected unique event IDs")
	}
}

func TestEventId_NotEmpty(t *testing.T) {
	e1 := NewEventId()
	if e1.String() == "" {
		t.Error("expected non-empty event ID")
	}
}

func TestEventId_FromString(t *testing.T) {
	e := NewEventIdFromString("my-custom-id")
	if e.String() != "my-custom-id" {
		t.Errorf("expected 'my-custom-id', got '%s'", e.String())
	}
}

func TestMediaId_String(t *testing.T) {
	mid := NewMediaId("tt0903747")
	if mid.String() != "tt0903747" {
		t.Errorf("expected 'tt0903747', got '%s'", mid.String())
	}
}

func TestMediaType_Valid(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"series valid", "SERIES", true},
		{"movie valid", "MOVIE", true},
		{"game valid", "GAME", true},
		{"invalid", "PODCAST", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mt := MediaType(tt.input)
			if mt.IsValid() != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, mt.IsValid())
			}
		})
	}
}

func TestMediaTypeGame_Constant(t *testing.T) {
	if MediaTypeGame != "GAME" {
		t.Errorf("expected MediaTypeGame 'GAME', got '%s'", MediaTypeGame)
	}
	if !MediaTypeGame.IsValid() {
		t.Error("MediaTypeGame should be a valid MediaType")
	}
}

func TestMediaType_String(t *testing.T) {
	mt := MediaType("SERIES")
	if mt.String() != "SERIES" {
		t.Errorf("expected 'SERIES', got '%s'", mt.String())
	}
}

func TestActivityType_String(t *testing.T) {
	if ActivityTypeRated.String() != "RATED" {
		t.Errorf("expected 'RATED', got '%s'", ActivityTypeRated.String())
	}
}

func TestActivityType_Valid(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"started_watching", "STARTED_WATCHING", true},
		{"rated", "RATED", true},
		{"reviewed", "REVIEWED", true},
		{"completed", "COMPLETED", true},
		{"dropped", "DROPPED", true},
		{"added_to_list", "ADDED_TO_LIST", true},
		{"started_playing", "STARTED_PLAYING", true},
		{"invalid", "UNKNOWN", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			at := ActivityType(tt.input)
			if at.IsValid() != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, at.IsValid())
			}
		})
	}
}

func TestActivityTypeStartedPlaying_Constant(t *testing.T) {
	if ActivityTypeStartedPlaying != "STARTED_PLAYING" {
		t.Errorf("expected ActivityTypeStartedPlaying 'STARTED_PLAYING', got '%s'", ActivityTypeStartedPlaying)
	}
	if !ActivityTypeStartedPlaying.IsValid() {
		t.Error("ActivityTypeStartedPlaying should be a valid ActivityType")
	}
}

func TestAffinityScore_New(t *testing.T) {
	as := NewAffinityScore(0.85, []string{"Sci-Fi", "Drama"}, []string{"Breaking Bad", "Interstellar"})
	if as.Score != 0.85 {
		t.Errorf("expected 0.85, got %f", as.Score)
	}
	if len(as.CommonGenres) != 2 {
		t.Errorf("expected 2 common genres, got %d", len(as.CommonGenres))
	}
	if len(as.CommonMedia) != 2 {
		t.Errorf("expected 2 common media, got %d", len(as.CommonMedia))
	}
}

func TestGenreVector_CosineSimilarity(t *testing.T) {
	a := GenreVector{"Sci-Fi": 12, "Drama": 8}
	b := GenreVector{"Sci-Fi": 5, "Drama": 10, "Comedy": 3}

	result := a.CosineSimilarity(b)
	if result < 0 || result > 1 {
		t.Errorf("cosine similarity should be between 0 and 1, got %f", result)
	}
}

func TestGenreVector_CosineSimilarity_Identical(t *testing.T) {
	a := GenreVector{"Sci-Fi": 5, "Drama": 3}
	result := a.CosineSimilarity(a)
	if result < 0.99 || result > 1.01 {
		t.Errorf("identical vectors should have similarity ~1.0, got %f", result)
	}
}

func TestGenreVector_CosineSimilarity_Empty(t *testing.T) {
	a := GenreVector{}
	b := GenreVector{"Sci-Fi": 5}
	result := a.CosineSimilarity(b)
	if result != 0 {
		t.Errorf("empty vector similarity should be 0, got %f", result)
	}
}

func TestGenreVector_CosineSimilarity_ZeroMagnitude(t *testing.T) {
	a := GenreVector{"Sci-Fi": 0, "Drama": 0}
	b := GenreVector{"Sci-Fi": 5, "Drama": 3}
	result := a.CosineSimilarity(b)
	if result != 0 {
		t.Errorf("zero magnitude vector similarity should be 0, got %f", result)
	}
}

func TestGenreVector_CosineSimilarity_KnownValue(t *testing.T) {
	a := GenreVector{"A": 2, "B": 1}
	b := GenreVector{"A": 1, "B": 2}
	result := a.CosineSimilarity(b)
	// dot = 2*1 + 1*2 = 4
	// magA = sqrt(4+1) = sqrt(5) ≈ 2.23607
	// magB = sqrt(1+4) = sqrt(5) ≈ 2.23607
	// cos = 4 / (2.23607 * 2.23607) = 4 / 5 = 0.8
	if result != result { // NaN check
		t.Errorf("got NaN, expected ~0.8")
	}
	expected := 0.8
	if result < expected-0.001 || result > expected+0.001 {
		t.Errorf("expected similarity ~0.8, got %f", result)
	}
}

func TestGenreVector_CosineSimilarity_EmptyAWithNonEmptyB(t *testing.T) {
	a := GenreVector{}
	b := GenreVector{"Sci-Fi": 5, "Drama": 3}
	if result := a.CosineSimilarity(b); result != 0 {
		t.Fatalf("expected 0 for empty A and non-empty B, got %f", result)
	}
}

func TestGenreVector_CosineSimilarity_NonEmptyAWithEmptyB(t *testing.T) {
	a := GenreVector{"Sci-Fi": 5, "Drama": 3}
	b := GenreVector{}
	if result := a.CosineSimilarity(b); result != 0 {
		t.Fatalf("expected 0 for non-empty A and empty B, got %f", result)
	}
}

func TestGenreVector_CosineSimilarity_OneElementOverlapIsPositive(t *testing.T) {
	a := GenreVector{"Sci-Fi": 5}
	b := GenreVector{"Sci-Fi": 3}
	if result := a.CosineSimilarity(b); result <= 0 {
		t.Fatalf("expected positive similarity for one-element overlap, got %f", result)
	}
}

func TestGenreVector_CosineSimilarity_EmptyB(t *testing.T) {
	a := GenreVector{"Sci-Fi": 5}
	b := GenreVector{}
	result := a.CosineSimilarity(b)
	if result != 0 {
		t.Errorf("expected 0 for empty B vector, got %f", result)
	}
}

func TestGenreVector_CosineSimilarity_ZeroMagnitudeB(t *testing.T) {
	a := GenreVector{"Sci-Fi": 5}
	b := GenreVector{"Sci-Fi": 0} // magnitude zero
	result := a.CosineSimilarity(b)
	if result != 0 {
		t.Errorf("expected 0 for zero-magnitude B vector, got %f", result)
	}
}
