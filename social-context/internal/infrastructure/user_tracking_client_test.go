package infrastructure

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

func TestUserTrackingClient_GetSummary_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/internal/summary/user123" {
			t.Errorf("expected path /internal/summary/user123, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		rating := 8
		resp := map[string]interface{}{
			"genres": map[string]int{
				"Action": 5,
				"Drama":  3,
			},
			"recentMedia": []map[string]interface{}{
				{
					"mediaId":   "media1",
					"mediaType": "MOVIE",
					"title":     "Test Movie",
					"rating":    &rating,
				},
			},
			"totalTracked": 10,
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	summary, err := client.GetSummary(t.Context(), valueobject.NewUserId("user123"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if summary == nil {
		t.Fatal("expected non-nil summary")
	}

	if summary.Total != 10 {
		t.Errorf("expected Total 10, got %d", summary.Total)
	}

	if summary.Genres == nil {
		t.Fatal("expected non-nil Genres")
	}
	if summary.Genres["Action"] != 5 {
		t.Errorf("expected Action count 5, got %d", summary.Genres["Action"])
	}
	if summary.Genres["Drama"] != 3 {
		t.Errorf("expected Drama count 3, got %d", summary.Genres["Drama"])
	}

	if len(summary.RecentMedia) != 1 {
		t.Fatalf("expected 1 recent media, got %d", len(summary.RecentMedia))
	}
	if summary.RecentMedia[0].MediaId != "media1" {
		t.Errorf("expected MediaId 'media1', got '%s'", summary.RecentMedia[0].MediaId)
	}
	if summary.RecentMedia[0].MediaType != "MOVIE" {
		t.Errorf("expected MediaType 'MOVIE', got '%s'", summary.RecentMedia[0].MediaType)
	}
	if summary.RecentMedia[0].Title != "Test Movie" {
		t.Errorf("expected Title 'Test Movie', got '%s'", summary.RecentMedia[0].Title)
	}
	if summary.RecentMedia[0].Rating == nil {
		t.Fatal("expected non-nil Rating")
	}
	if *summary.RecentMedia[0].Rating != 8 {
		t.Errorf("expected Rating 8, got %d", *summary.RecentMedia[0].Rating)
	}
}

func TestUserTrackingClient_GetSummary_NotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"summary not found"}`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.GetSummary(t.Context(), valueobject.NewUserId("nonexistent"))
	if err == nil {
		t.Fatal("expected error for not found")
	}
	if err.Error() != "failed to get user summary: [LAMBDA_ERROR] {\"error\":\"summary not found\"}" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestUserTrackingClient_GetSummary_EmptyRecentMedia(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		resp := map[string]interface{}{
			"genres":       map[string]int{},
			"recentMedia":  []map[string]interface{}{},
			"totalTracked": 0,
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	summary, err := client.GetSummary(t.Context(), valueobject.NewUserId("emptyuser"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if summary.Total != 0 {
		t.Errorf("expected Total 0, got %d", summary.Total)
	}
	if len(summary.Genres) != 0 {
		t.Errorf("expected empty genres, got %v", summary.Genres)
	}
	if len(summary.RecentMedia) != 0 {
		t.Errorf("expected empty recent media, got %d", len(summary.RecentMedia))
	}
}

func TestUserTrackingClient_GetSummary_MalformedJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.GetSummary(t.Context(), valueobject.NewUserId("user1"))
	if err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
}

func TestUserTrackingClient_GetSummaries_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/internal/summaries" {
			t.Errorf("expected path /internal/summaries, got %s", r.URL.Path)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read body: %v", err)
		}
		var request struct {
			UserIds []string `json:"userIds"`
		}
		if err := json.Unmarshal(body, &request); err != nil {
			t.Fatalf("request body is not JSON: %v", err)
		}
		if len(request.UserIds) != 2 || request.UserIds[0] != "user123" || request.UserIds[1] != "user456" {
			t.Fatalf("unexpected userIds body: %s", string(body))
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"summaries":{"user123":{"genres":{"Action":5},"recentMedia":[{"mediaId":"media1","mediaType":"MOVIE","title":"Test Movie","rating":8}],"totalTracked":10},"user456":{"genres":{"Drama":3},"recentMedia":[],"totalTracked":4}}}`))
	}))
	defer ts.Close()

	client := NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
	summaries, err := client.GetSummaries(t.Context(), []valueobject.UserId{valueobject.NewUserId("user123"), valueobject.NewUserId("user456")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(summaries) != 2 {
		t.Fatalf("expected 2 summaries, got %d", len(summaries))
	}
	if summaries["user123"].Total != 10 || summaries["user123"].Genres["Action"] != 5 {
		t.Fatalf("unexpected user123 summary: %#v", summaries["user123"])
	}
	if len(summaries["user123"].RecentMedia) != 1 || summaries["user123"].RecentMedia[0].MediaId != "media1" || summaries["user123"].RecentMedia[0].Rating == nil || *summaries["user123"].RecentMedia[0].Rating != 8 {
		t.Fatalf("unexpected user123 recent media: %#v", summaries["user123"].RecentMedia)
	}
	if summaries["user456"].Total != 4 || summaries["user456"].Genres["Drama"] != 3 || len(summaries["user456"].RecentMedia) != 0 {
		t.Fatalf("unexpected user456 summary: %#v", summaries["user456"])
	}
}

func TestUserTrackingClient_GetSummaries_EmptyUserIdsDoesNotMakeRequest(t *testing.T) {
	requestCount := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		t.Fatalf("expected no HTTP request for empty userIds, got %s %s", r.Method, r.URL.Path)
	}))
	defer ts.Close()

	client := NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
	summaries, err := client.GetSummaries(t.Context(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(summaries) != 0 {
		t.Fatalf("expected empty summaries, got %#v", summaries)
	}
	if requestCount != 0 {
		t.Fatalf("expected no HTTP requests, got %d", requestCount)
	}
}

func TestUserTrackingClient_GetSummaries_InvokeError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":"downstream unavailable"}`))
	}))
	defer ts.Close()

	client := NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
	_, err := client.GetSummaries(t.Context(), []valueobject.UserId{valueobject.NewUserId("user1")})
	if err == nil {
		t.Fatal("expected invoke error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to get user summaries") {
		t.Fatalf("expected summaries invoke error, got %v", err)
	}
}

func TestUserTrackingClient_GetSummaries_MalformedJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{invalid json`))
	}))
	defer ts.Close()

	client := NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
	_, err := client.GetSummaries(t.Context(), []valueobject.UserId{valueobject.NewUserId("user1")})
	if err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
	if !strings.Contains(err.Error(), "failed to parse summaries") {
		t.Fatalf("expected parse error, got %v", err)
	}
}

func TestUserTrackingClient_ListPublicTracking_ForwardsBearer(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/user123/tracking" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if r.URL.Query().Get("visibility") != "public" || r.URL.Query().Get("status") != "COMPLETED" || r.URL.Query().Get("limit") != "10" {
			t.Fatalf("unexpected query %s", r.URL.RawQuery)
		}
		if r.Header.Get("Authorization") != "Bearer token" {
			t.Fatalf("missing forwarded bearer: %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("X-Forwarded-Authorization") != "Bearer token" {
			t.Fatalf("missing forwarded bearer fallback: %q", r.Header.Get("X-Forwarded-Authorization"))
		}
		_, _ = w.Write([]byte(`{"items":[{"mediaId":"m1","mediaType":"MOVIE","status":"COMPLETED","title":"Movie"}],"nextCursor":"next","hasMore":true}`))
	}))
	defer ts.Close()
	client := NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
	ctx := context.WithValue(t.Context(), BearerTokenContextKey{}, "Bearer token")
	out, err := client.ListPublicTracking(ctx, ports.PublicTrackingListInput{UserId: valueobject.NewUserId("user123"), Status: "COMPLETED", Limit: 10})
	if err != nil {
		t.Fatalf("ListPublicTracking error: %v", err)
	}
	if len(out.Items) != 1 || out.NextCursor != "next" || !out.HasMore {
		t.Fatalf("unexpected output: %#v", out)
	}
}

func TestUserTrackingClient_ImplementsInterface(t *testing.T) {
	lambdaClient := sharedaws.NewLambdaClientWithHTTP(nil, false)
	client := NewUserTrackingClient(lambdaClient, "http://localhost:8080")

	var _ ports.UserTrackingSummaryClient = client
	var _ ports.UserTrackingPublicListClient = client
	_ = client
}
