package infrastructure

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

func TestMediaCatalogClient_BatchGetMediaGroupsByType(t *testing.T) {
	series := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/series" || r.URL.Query().Get("ids") != "s1" {
			t.Fatalf("unexpected series request: %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"series":[{"seriesId":"s1","title":"Series One","posterPath":"/s.jpg"}]}`))
	}))
	defer series.Close()
	movies := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/movies" || !strings.Contains(r.URL.Query().Get("ids"), "m1") {
			t.Fatalf("unexpected movie request: %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"movies":[{"movieId":"m1","title":"Movie One","posterPath":"/m.jpg"}]}`))
	}))
	defer movies.Close()
	client := NewMediaCatalogClient(sharedaws.NewLambdaClientWithHTTP(http.DefaultClient, false), series.URL, movies.URL)
	details, err := client.BatchGetMedia(context.Background(), []ports.MediaReference{{MediaId: "s1", MediaType: "SERIES"}, {MediaId: "m1", MediaType: "MOVIE"}})
	if err != nil {
		t.Fatalf("BatchGetMedia error: %v", err)
	}
	if details[ports.MediaKey("SERIES", "s1")].Title != "Series One" {
		t.Fatalf("missing series details: %#v", details)
	}
	if details[ports.MediaKey("MOVIE", "m1")].PosterUrl != "/m.jpg" {
		t.Fatalf("missing movie details: %#v", details)
	}
}
