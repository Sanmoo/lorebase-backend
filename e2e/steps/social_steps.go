package steps

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cucumber/godog"
	"github.com/lorebase/lorebase-backend/e2e/support"
	"github.com/lorebase/lorebase-backend/e2e/testdata"
)

var tinyPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

func RegisterSocialSteps(sc *godog.ScenarioContext, state *support.TestState, client *support.HTTPClient, dynamo *support.DynamoHelper, auth *support.AuthManager, s3Helper *support.S3Helper) {
	sc.Step(`^que estou autenticado como segundo usuário$`, func(ctx context.Context) error {
		if err := auth.AuthenticateSecondUser(); err != nil {
			return fmt.Errorf("failed to authenticate second user: %w", err)
		}
		if err := dynamo.ClearSocialContext(ctx, auth.UserID2()); err != nil {
			return fmt.Errorf("failed to clear social context for second user: %w", err)
		}
		if err := dynamo.ClearUserTracking(ctx, auth.UserID2()); err != nil {
			return fmt.Errorf("failed to clear tracking for second user: %w", err)
		}
		if err := invalidateSecondUserTrackingCache(client); err != nil {
			return err
		}
		return nil
	})

	sc.Step(`^que o contexto social está limpo para o usuário atual$`, func(ctx context.Context) error {
		if err := dynamo.ClearSocialContext(ctx, client.UserID()); err != nil {
			return fmt.Errorf("failed to clear social context: %w", err)
		}
		return nil
	})

	sc.Step(`^faço upload de um avatar PNG válido$`, func(ctx context.Context) error {
		resp, err := client.UploadMultipart("/users/me/avatar", "avatar", "avatar.png", "image/png", tinyPNG)
		if err != nil {
			return err
		}
		state.LastResponse = resp
		if resp.StatusCode == 200 {
			var body struct {
				AvatarURL string `json:"avatarUrl"`
			}
			if err := json.Unmarshal(resp.Body, &body); err != nil {
				return fmt.Errorf("failed to parse avatar response: %w", err)
			}
			if err := s3Helper.TrackAvatarURL(state, body.AvatarURL); err != nil {
				return err
			}
		}
		return nil
	})

	sc.Step(`^o avatarUrl da resposta é salvo como `+"`"+`([^`+"`"+`]+)`+"`"+`$`, func(ctx context.Context, varName string) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		var body struct {
			AvatarURL string `json:"avatarUrl"`
		}
		if err := json.Unmarshal(state.LastResponse.Body, &body); err != nil {
			return fmt.Errorf("failed to parse response: %w", err)
		}
		if body.AvatarURL == "" {
			return fmt.Errorf("avatarUrl is empty")
		}
		state.Set(varName, body.AvatarURL)
		return nil
	})

	sc.Step(`^o avatarUrl da resposta é igual a `+"`"+`([^`+"`"+`]+)`+"`"+`$`, func(ctx context.Context, varName string) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		expected := state.Get(varName)
		if expected == "" {
			return fmt.Errorf("state variable %q is empty", varName)
		}
		var body struct {
			AvatarURL string `json:"avatarUrl"`
		}
		if err := json.Unmarshal(state.LastResponse.Body, &body); err != nil {
			return fmt.Errorf("failed to parse response: %w", err)
		}
		if body.AvatarURL != expected {
			return fmt.Errorf("expected avatarUrl %q, got %q", expected, body.AvatarURL)
		}
		return nil
	})

	sc.Step(`^que o segundo usuário atualiza seu perfil como (público|privado)$`, func(ctx context.Context, visibility string) error {
		isPublic := visibility == "público"
		body := map[string]interface{}{
			"displayName": "Segundo Usuário",
			"isPublic":    isPublic,
		}
		resp, err := client.RequestAsUser2("PUT", "/users/me/profile", body)
		if err != nil {
			return fmt.Errorf("second user profile update request failed: %w", err)
		}
		if resp.StatusCode != 200 {
			return fmt.Errorf("expected 200 updating second user profile, got %d: %s", resp.StatusCode, resp.String())
		}
		return nil
	})

	sc.Step(`^que eu sigo o segundo usuário$`, func(ctx context.Context) error {
		resp, err := client.Request("POST", "/users/"+auth.UserID2()+"/follow", nil)
		if err != nil {
			return fmt.Errorf("follow request failed: %w", err)
		}
		if resp.StatusCode != 201 {
			return fmt.Errorf("expected 201 following second user, got %d: %s", resp.StatusCode, resp.String())
		}
		return nil
	})

	sc.Step(`^o segundo usuário tenta ver meu perfil$`, func(ctx context.Context) error {
		resp, err := client.RequestAsUser2("GET", "/users/"+client.UserID()+"/profile", nil)
		if err != nil {
			return fmt.Errorf("request failed: %w", err)
		}
		state.LastResponse = resp
		return nil
	})

	sc.Step(`^o segundo usuário faz `+"`"+`(GET|DELETE) ([^`+"`"+`]+)`+"`"+`$`, func(ctx context.Context, method, rawPath string) error {
		resolvedPath := rawPath
		resolvedPath = strings.ReplaceAll(resolvedPath, "<second_user_id>", auth.UserID2())
		resolvedPath = strings.ReplaceAll(resolvedPath, "<primary_user_id>", client.UserID())
		resp, err := client.RequestAsUser2(method, resolvedPath, nil)
		if err != nil {
			return fmt.Errorf("second user request failed: %w", err)
		}
		state.LastResponse = resp
		return nil
	})

	sc.Step(`^que o segundo usuário tem atividades suficientes para paginar$`, func(ctx context.Context) error {
		activities := []struct {
			title        string
			activityType string
			rating       int
		}{
			{title: "Game of Thrones", activityType: "COMPLETED", rating: 9},
			{title: "Naruto", activityType: "RATED", rating: 8},
		}
		for _, activity := range activities {
			s, ok := testdata.FindSeries(activity.title)
			if !ok {
				return fmt.Errorf("unknown test series: %s", activity.title)
			}
			if err := dynamo.SeedSeries(ctx, s.SeriesID, s.Title, s.Description, s.Genre, s.TmdbID, s.TotalSeasons, s.Status, s.PosterUrl); err != nil {
				return fmt.Errorf("failed to seed series %q: %w", activity.title, err)
			}
			state.TrackCleanup("series", "SERIES#"+s.SeriesID, "META#"+s.SeriesID)
			metadata := map[string]interface{}{"rating": float64(activity.rating)}
			if err := dynamo.SeedActivityEvent(ctx, auth.UserID2(), s.SeriesID, "SERIES", activity.title, activity.activityType, metadata); err != nil {
				return fmt.Errorf("failed to seed activity event for %q: %w", activity.title, err)
			}
		}
		return waitForProfileActivityCount(ctx, client, auth.UserID2(), len(activities))
	})

	sc.Step(`^que existem candidatos públicos suficientes para paginar no discovery$`, func(ctx context.Context) error {
		s, ok := testdata.FindSeries("Naruto")
		if !ok {
			return fmt.Errorf("unknown test series: Naruto")
		}
		for i := 1; i <= 2; i++ {
			candidateID := fmt.Sprintf("e2e-discover-candidate-%d-%s", i, auth.UserID2())
			if err := dynamo.SeedSocialProfile(ctx, candidateID, fmt.Sprintf("Candidato %d", i), true); err != nil {
				return fmt.Errorf("failed to seed candidate profile %d: %w", i, err)
			}
			state.TrackCleanup("social", "USER#"+candidateID, "PROFILE")
			if err := dynamo.SeedTracking(ctx, candidateID, s.SeriesID, "SERIES", "COMPLETED"); err != nil {
				return fmt.Errorf("failed to seed candidate tracking %d: %w", i, err)
			}
			state.TrackCleanup("tracking", "USER#"+candidateID, "TRACKING#"+s.SeriesID)
			if err := dynamo.SeedTrackingSummary(ctx, candidateID, s.SeriesID, "SERIES", s.Title, s.PosterUrl, s.Genre); err != nil {
				return fmt.Errorf("failed to seed candidate summary %d: %w", i, err)
			}
			state.TrackCleanup("tracking", "USER#"+candidateID, "SUMMARY")
		}
		return nil
	})

	sc.Step(`^que o segundo usuário tem uma atividade "([^"]*)" da série "([^"]*)" com nota (\d+)$`, func(ctx context.Context, activityType, seriesTitle string, rating int) error {
		s, ok := testdata.FindSeries(seriesTitle)
		if !ok {
			return fmt.Errorf("unknown test series: %s", seriesTitle)
		}

		metadata := map[string]interface{}{
			"rating": float64(rating),
		}
		if err := dynamo.SeedActivityEvent(ctx, auth.UserID2(), s.SeriesID, "SERIES", seriesTitle, activityType, metadata); err != nil {
			return fmt.Errorf("failed to seed activity event: %w", err)
		}
		return nil
	})

	sc.Step(`^que o segundo usuário tem listas públicas com todos os status$`, func(ctx context.Context) error {
		seriesStatuses := []struct {
			title  string
			status string
		}{
			{title: "Game of Thrones", status: "WATCHING"},
			{title: "Naruto", status: "COMPLETED"},
			{title: "Stranger Things", status: "WANT_TO_WATCH"},
		}
		for _, item := range seriesStatuses {
			s, ok := testdata.FindSeries(item.title)
			if !ok {
				return fmt.Errorf("unknown test series: %s", item.title)
			}
			if err := dynamo.SeedSeries(ctx, s.SeriesID, s.Title, s.Description, s.Genre, s.TmdbID, s.TotalSeasons, s.Status, s.PosterUrl); err != nil {
				return fmt.Errorf("failed to seed series %q: %w", item.title, err)
			}
			state.TrackCleanup("series", "SERIES#"+s.SeriesID, "META#"+s.SeriesID)
			if err := dynamo.SeedTracking(ctx, auth.UserID2(), s.SeriesID, "SERIES", item.status); err != nil {
				return fmt.Errorf("failed to seed second user tracking for %q: %w", item.title, err)
			}
			state.TrackCleanup("tracking", "USER#"+auth.UserID2(), "TRACKING#"+s.SeriesID)
		}

		m, ok := testdata.FindMovie("Inception")
		if !ok {
			return fmt.Errorf("unknown test movie: Inception")
		}
		if err := dynamo.SeedMovie(ctx, m.MovieID, m.Title, m.Description, m.Genre, m.TmdbID, m.Runtime, m.ReleaseDate, m.Language, m.PosterUrl, m.BackdropUrl); err != nil {
			return fmt.Errorf("failed to seed movie %q: %w", m.Title, err)
		}
		state.TrackCleanup("movie", "MOVIE#"+m.MovieID, "META#"+m.MovieID)
		if err := dynamo.SeedTracking(ctx, auth.UserID2(), m.MovieID, "MOVIE", "DROPPED"); err != nil {
			return fmt.Errorf("failed to seed second user movie tracking: %w", err)
		}
		state.TrackCleanup("tracking", "USER#"+auth.UserID2(), "TRACKING#"+m.MovieID)
		if err := invalidateSecondUserTrackingCache(client); err != nil {
			return err
		}
		return nil
	})

	sc.Step(`^que o segundo usuário também acompanha "([^"]*)" como "([^"]*)"$`, func(ctx context.Context, title, status string) error {
		s, ok := testdata.FindSeries(title)
		if !ok {
			return fmt.Errorf("unknown test series: %s", title)
		}

		if state.Get("seededSeries:"+title) == "" {
			if err := dynamo.SeedSeries(ctx, s.SeriesID, s.Title, s.Description, s.Genre, s.TmdbID, s.TotalSeasons, s.Status, s.PosterUrl); err != nil {
				return fmt.Errorf("failed to seed series %q: %w", title, err)
			}
			state.TrackCleanup("series", "SERIES#"+s.SeriesID, "META#"+s.SeriesID)
			state.Set("seededSeries:"+title, s.SeriesID)
		}

		body := map[string]string{
			"mediaId":   s.SeriesID,
			"mediaType": "SERIES",
			"status":    status,
		}
		resp, err := client.RequestAsUser2("POST", "/tracking", body)
		if err != nil {
			return fmt.Errorf("second user tracking request failed: %w", err)
		}
		if resp.StatusCode != 201 {
			return fmt.Errorf("expected 201 starting tracking for second user, got %d: %s", resp.StatusCode, resp.String())
		}
		return nil
	})

	sc.Step(`^a atividade pública do segundo usuário contém "([^"]*)" da série "([^"]*)" com status "([^"]*)" e listName "([^"]*)"$`, func(ctx context.Context, activityType, title, status, listName string) error {
		return waitForProfileActivityMetadata(ctx, client, auth.UserID2(), title, activityType, status, listName)
	})

	sc.Step(`^que atualizo meu perfil como privado$`, func(ctx context.Context) error {
		body := map[string]interface{}{
			"displayName": "Usuário Principal",
			"isPublic":    false,
		}
		resp, err := client.Request("PUT", "/users/me/profile", body)
		if err != nil {
			return fmt.Errorf("profile update request failed: %w", err)
		}
		if resp.StatusCode != 200 {
			return fmt.Errorf("expected 200 updating profile, got %d: %s", resp.StatusCode, resp.String())
		}
		return nil
	})

	sc.Step(`^que eu sigo usuários públicos suficientes para paginar$`, func(ctx context.Context) error {
		followedUsers := []struct {
			id          string
			displayName string
		}{
			{id: "e2e-followed-public-a-" + client.UserID(), displayName: "Seguido Público A"},
			{id: "e2e-followed-public-b-" + client.UserID(), displayName: "Seguido Público B"},
		}
		for _, user := range followedUsers {
			if err := dynamo.SeedSocialProfile(ctx, user.id, user.displayName, true); err != nil {
				return fmt.Errorf("failed to seed followed profile %s: %w", user.id, err)
			}
			state.TrackCleanup("social", "USER#"+user.id, "PROFILE")
			if err := dynamo.SeedFollowRelationship(ctx, client.UserID(), user.id); err != nil {
				return fmt.Errorf("failed to seed follow relationship for %s: %w", user.id, err)
			}
			state.TrackCleanup("social", "USER#"+client.UserID(), "FOLLOWING#"+user.id)
		}
		return nil
	})

	sc.Step(`^que existe um seguidor (público|privado) para o usuário atual$`, func(ctx context.Context, visibility string) error {
		isPublic := visibility == "público"
		displayName := "Seguidor Público"
		if !isPublic {
			displayName = "Seguidor Privado"
		}
		followerID := "e2e-follower-" + visibility + "-" + client.UserID()
		if err := dynamo.SeedSocialProfile(ctx, followerID, displayName, isPublic); err != nil {
			return fmt.Errorf("failed to seed follower profile: %w", err)
		}
		state.TrackCleanup("social", "USER#"+followerID, "PROFILE")
		if err := dynamo.SeedFollowRelationship(ctx, followerID, client.UserID()); err != nil {
			return fmt.Errorf("failed to seed follower relationship: %w", err)
		}
		state.TrackCleanup("social", "USER#"+followerID, "FOLLOWING#"+client.UserID())
		return nil
	})

	sc.Step(`^o primeiro item não tem `+"`"+`([^`+"`"+`]+)`+"`"+` igual a `+"`"+`([^`+"`"+`]+)`+"`"+`$`, func(ctx context.Context, field, varName string) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		var body map[string]interface{}
		if err := json.Unmarshal(state.LastResponse.Body, &body); err != nil {
			return fmt.Errorf("failed to parse response: %w", err)
		}
		items, ok := body["items"].([]interface{})
		if !ok || len(items) == 0 {
			return fmt.Errorf("response has no 'items' array or it is empty")
		}
		first, ok := items[0].(map[string]interface{})
		if !ok {
			return fmt.Errorf("first item is not an object")
		}
		actual, ok := first[field]
		if !ok {
			return fmt.Errorf("first item has no field %q", field)
		}
		expected := state.Get(varName)
		if fmt.Sprintf("%v", actual) == expected {
			return fmt.Errorf("expected first item %s not to repeat %q", field, expected)
		}
		return nil
	})

	// "Quando consulto a atividade de <user>" — used by the game social
	// activity feature to fetch the authenticated user's own activity
	// feed. <user> is the existing path-interpolation placeholder that
	// resolves to the primary user id in doRequest.
	sc.Step(`^consulto a atividade de <user>$`, func(ctx context.Context) error {
		return consultUserActivity(state, client)
	})

}

// consultUserActivity issues `GET /profiles/<user>/activity` against the
// BFF, using the primary user id resolved by doRequest's path
// interpolation. The response is stored in state.LastResponse so the
// subsequent assertion steps (e.g. "o body da resposta contém um item
// com ...") can read it. Extracted as a package-level function so the
// unit tests in social_steps_test.go can drive it without a godog
// scenario context.
func consultUserActivity(state *support.TestState, client *support.HTTPClient) error {
	return doRequest(state, client, "GET", "/profiles/<user>/activity", nil)
}
