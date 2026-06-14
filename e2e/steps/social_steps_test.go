package steps

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lorebase/lorebase-backend/e2e/support"
)

// TestConsultUserActivityIssuesGetRequest exercises the new
// "consulto a atividade de <user>" step body in isolation. The new step
// delegates to doRequest with the path `/profiles/<user>/activity`,
// which doRequest resolves by replacing the `<user>` placeholder with
// the primary user id from client.UserID(). Without a real Cognito
// authentication available in the unit-test environment, the
// userID is empty, so the test verifies the path pattern is reached
// (`/profiles/.../activity`) and the request method is GET, the
// Authorization header is set, and state.LastResponse is populated.
//
// End-to-end coverage of the actual user-id substitution and the
// full /profiles/<userId>/activity round trip happens in Task 8
// (the GREEN godog run against the real BFF).
func TestConsultUserActivityIssuesGetRequest(t *testing.T) {
	var capturedMethod string
	var capturedPath string
	var capturedAuthHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedMethod = r.Method
		capturedPath = r.URL.Path
		capturedAuthHeader = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"items":[],"nextCursor":"","hasMore":false}`))
	}))
	defer server.Close()

	cfg := &support.Config{BFFBaseURL: server.URL, AWSRegion: "us-east-1"}
	auth := support.NewAuthManager(cfg)
	client := support.NewHTTPClient(cfg, auth)
	state := support.NewTestState()

	if err := consultUserActivity(state, client); err != nil {
		t.Fatalf("consultUserActivity failed: %v", err)
	}

	if capturedMethod != http.MethodGet {
		t.Errorf("expected GET method, got %q", capturedMethod)
	}
	// Path must follow the /profiles/<userId>/activity pattern. The
	// exact id value is empty in this unit test, but the placeholder
	// must have been replaced (no literal "<user>" substring).
	if capturedPath != "/profiles//activity" {
		t.Errorf("expected path /profiles//activity (userId empty in unit test), got %q", capturedPath)
	}
	if capturedAuthHeader == "" {
		t.Error("expected Authorization header to be set, got empty")
	}
	if state.LastResponse == nil {
		t.Fatal("expected state.LastResponse to be set, got nil")
	}
	if state.LastResponse.StatusCode != http.StatusOK {
		t.Errorf("expected state.LastResponse.StatusCode 200, got %d", state.LastResponse.StatusCode)
	}
}

// TestConsultUserActivityPropagatesStateHeaders ensures that the new
// step forwards the state's extra headers (e.g. Accept-Language) on
// to the BFF, matching the behavior of the generic "faço" steps. This
// guards against a regression where a refactor accidentally drops the
// headers argument from the doRequest call.
func TestConsultUserActivityPropagatesStateHeaders(t *testing.T) {
	var capturedAcceptLanguage string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAcceptLanguage = r.Header.Get("Accept-Language")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"items":[]}`))
	}))
	defer server.Close()

	cfg := &support.Config{BFFBaseURL: server.URL, AWSRegion: "us-east-1"}
	auth := support.NewAuthManager(cfg)
	client := support.NewHTTPClient(cfg, auth)
	state := support.NewTestState()
	state.SetHeader("Accept-Language", "pt-BR")

	if err := consultUserActivity(state, client); err != nil {
		t.Fatalf("consultUserActivity failed: %v", err)
	}

	if capturedAcceptLanguage != "pt-BR" {
		t.Errorf("expected Accept-Language header to be forwarded, got %q", capturedAcceptLanguage)
	}
}
