package steps

import (
	"context"
	"fmt"
	"strings"

	"github.com/cucumber/godog"
	"github.com/lorebase/lorebase-backend/e2e/support"
	"github.com/lorebase/lorebase-backend/e2e/testdata"
)

func RegisterSocialSteps(sc *godog.ScenarioContext, state *support.TestState, client *support.HTTPClient, dynamo *support.DynamoHelper, auth *support.AuthManager) {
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
}
