package steps

import (
	"strings"
	"testing"

	"github.com/lorebase/lorebase-backend/e2e/support"
)

// TestResolveBodyVarsInterpolatesStatePlaceholders verifies the regression
// fix for the bug where doRequestWithJSONBody unmarshalled the body
// straight from the DocString.Content and never ran it through
// resolveVars. With the fix in place, JSON bodies that contain
// `<...>` placeholders coming from TestState (e.g. `<seededGame:Hades>`
// captured by the bulk-seed step) must be interpolated before
// json.Unmarshal is called.
//
// The HTTPClient here is intentionally constructed with an empty
// Config and an unauthenticated AuthManager: UserID and UserID2
// return empty strings in that state, so the test focuses on the
// state-driven interpolation that the new game scenarios rely on.
func TestResolveBodyVarsInterpolatesStatePlaceholders(t *testing.T) {
	state := support.NewTestState()
	state.Set("user1", "deadbeef")
	state.Set("seededGame:Hades", "G-001")

	client := support.NewHTTPClient(&support.Config{}, support.NewAuthManager(&support.Config{}))

	body := `{"owner_id": "<user1>", "game_id": "<seededGame:Hades>", "note": "primary=<primary_user_id>"}`
	resolved := resolveBodyVars(body, state, client)

	if !strings.Contains(resolved, `"owner_id": "deadbeef"`) {
		t.Errorf("expected state placeholder <user1> to be interpolated, got %q", resolved)
	}
	if !strings.Contains(resolved, `"game_id": "G-001"`) {
		t.Errorf("expected state placeholder <seededGame:Hades> to be interpolated, got %q", resolved)
	}
	// primary_user_id comes from the (empty) client.UserID(), so the
	// placeholder must be gone from the body even if replaced with "".
	if strings.Contains(resolved, "<primary_user_id>") {
		t.Errorf("expected <primary_user_id> placeholder to be replaced, got %q", resolved)
	}
	// No raw state placeholders should leak through.
	if strings.Contains(resolved, "<user1>") || strings.Contains(resolved, "<seededGame:Hades>") {
		t.Errorf("expected all state placeholders to be replaced, got %q", resolved)
	}
}

// TestResolveBodyVarsLeavesNonPlaceholdersAlone guards against a
// regression where the helper would mutate JSON it does not
// understand (e.g. swallow keys, double-quote strings, or strip
// the JSON wrapping).
func TestResolveBodyVarsLeavesNonPlaceholdersAlone(t *testing.T) {
	state := support.NewTestState()
	client := support.NewHTTPClient(&support.Config{}, support.NewAuthManager(&support.Config{}))

	body := `{"a": 1, "b": "literal", "c": ["x", "y"]}`
	resolved := resolveBodyVars(body, state, client)

	if resolved != body {
		t.Errorf("expected body without placeholders to be unchanged\nwant: %q\ngot:  %q", body, resolved)
	}
}

// TestResolveBodyVarsInterpolatesUserPlaceholder verifies that the
// `<user>` placeholder — which the new game-tracking scenarios use
// to refer to the primary (currently authenticated) user — is
// interpolated in JSON bodies the same way `<primary_user_id>`
// already is. With the fix in place, the `<user>` placeholder must
// be replaced with client.UserID() (which is empty when no
// AuthManager has authenticated yet), not left in the body.
func TestResolveBodyVarsInterpolatesUserPlaceholder(t *testing.T) {
	state := support.NewTestState()
	client := support.NewHTTPClient(&support.Config{}, support.NewAuthManager(&support.Config{}))

	body := `{"viewer": "<user>"}`
	resolved := resolveBodyVars(body, state, client)

	if strings.Contains(resolved, "<user>") {
		t.Errorf("<user> placeholder should be removed, got %q", resolved)
	}
	if !strings.Contains(resolved, `"viewer": ""`) {
		t.Errorf("expected viewer to be the empty string (no auth), got %q", resolved)
	}
}
