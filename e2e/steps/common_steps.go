package steps

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/cucumber/godog"
	"github.com/lorebase/lorebase-backend/e2e/support"
	"github.com/lorebase/lorebase-backend/e2e/testdata"
)

// gameCatalogSeedOnce ensures the full game catalog is seeded at most once per
// test process. It exists because godog v0.15.0 removed the BeforeFeature /
// AfterFeature hooks (removed in v0.10.0), so per-feature seeding has to live
// in the per-scenario step itself. The Do closure runs on the first call to
// "que o jogo X existe no catálogo" and captures dynamo + ctx from the step
// closure; the Once singleton guarantees the heavy bulk-seed happens exactly
// once even when godog runs scenarios concurrently.
var gameCatalogSeedOnce sync.Once

func RegisterCommonSteps(sc *godog.ScenarioContext, state *support.TestState, client *support.HTTPClient, dynamo *support.DynamoHelper, s3Helper *support.S3Helper) {
	sc.Before(func(ctx context.Context, s *godog.Scenario) (context.Context, error) {
		state.Reset()
		if err := dynamo.ClearUserTracking(ctx, client.UserID()); err != nil {
			return ctx, fmt.Errorf("failed to clear user tracking: %w", err)
		}
		if err := dynamo.ClearSocialContext(ctx, client.UserID()); err != nil {
			return ctx, fmt.Errorf("failed to clear user social context: %w", err)
		}
		// Invalidate user-tracking in-memory cache via HTTP DELETE for a
		// non-existent tracking entry. Isso chama InvalidateByUser na
		// instância Lambda que receber a requisição.
		client.Request("DELETE", "/tracking/__cache_invalidate__", nil)
		return ctx, nil
	})

	sc.After(func(ctx context.Context, s *godog.Scenario, err error) (context.Context, error) {
		secondUserTrackingCleanup := false
		// Delete tracking entries via HTTP to try to invalidate user-tracking's in-memory cache
		for _, k := range state.CleanupKeys {
			if k.Table == "tracking" {
				if k.PK == "USER#"+client.UserID2() {
					secondUserTrackingCleanup = true
				}
				seriesID := strings.TrimPrefix(k.SK, "TRACKING#")
				client.Request("DELETE", "/tracking/"+seriesID, nil)
			}
		}
		if err := s3Helper.Cleanup(ctx, state.S3CleanupObjects); err != nil {
			return ctx, err
		}
		// Clean up remaining DynamoDB items (series data)
		dynamo.Cleanup(ctx, state.CleanupKeys)
		if secondUserTrackingCleanup {
			if err := invalidateSecondUserTrackingCache(client); err != nil {
				return ctx, err
			}
		}
		return ctx, nil
	})

	sc.Step(`^que estou autenticado no sistema$`, func(ctx context.Context) error {
		return nil
	})

	sc.Step(`^que a série "([^"]*)" existe no catálogo$`, func(ctx context.Context, title string) error {
		s, ok := testdata.FindSeries(title)
		if !ok {
			return fmt.Errorf("unknown test series: %s", title)
		}
		if err := dynamo.SeedSeries(ctx, s.SeriesID, s.Title, s.Description, s.Genre, s.TmdbID, s.TotalSeasons, s.Status, s.PosterUrl); err != nil {
			return fmt.Errorf("failed to seed series %q: %w", title, err)
		}
		state.TrackCleanup("series", "SERIES#"+s.SeriesID, "META#"+s.SeriesID)
		state.Set("seededSeries:"+title, s.SeriesID)
		return nil
	})

	sc.Step(`^que o filme "([^"]*)" existe no catálogo$`, func(ctx context.Context, title string) error {
		m, ok := testdata.FindMovie(title)
		if !ok {
			return fmt.Errorf("unknown test movie: %s", title)
		}
		if err := dynamo.SeedMovie(ctx, m.MovieID, m.Title, m.Description, m.Genre, m.TmdbID, m.Runtime, m.ReleaseDate, m.Language, m.PosterUrl, m.BackdropUrl); err != nil {
			return fmt.Errorf("failed to seed movie %q: %w", title, err)
		}
		state.TrackCleanup("movie", "MOVIE#"+m.MovieID, "META#"+m.MovieID)
		state.Set("seededMovie:"+title, m.MovieID)
		return nil
	})

	sc.Step(`^o DynamoDB contém a série "([^"]*)" com metadados incompletos$`, func(ctx context.Context, seriesId string) error {
		item, err := dynamo.GetSeries(ctx, seriesId)
		if err != nil {
			return fmt.Errorf("failed to read series %q from DynamoDB: %w", seriesId, err)
		}
		if item == nil {
			return fmt.Errorf("series %q not found in DynamoDB", seriesId)
		}
		for _, field := range []string{"posterUrl", "backdropUrl", "firstAirDate"} {
			val, ok := item[field]
			if ok && val != "" {
				return fmt.Errorf("series %q has %s=%v in DynamoDB, expected empty", seriesId, field, val)
			}
		}
		return nil
	})

	sc.Step(`^que a série "([^"]*)" existe no catálogo com metadados incompletos$`, func(ctx context.Context, title string) error {
		s, ok := testdata.FindSeries(title)
		if !ok {
			return fmt.Errorf("unknown test series: %s", title)
		}
		if err := dynamo.SeedLegacySeries(ctx, s.SeriesID, s.Title, s.Description, s.Genre, s.TmdbID, s.TotalSeasons); err != nil {
			return fmt.Errorf("failed to seed legacy series %q: %w", title, err)
		}
		state.TrackCleanup("series", "SERIES#"+s.SeriesID, "META#"+s.SeriesID)
		state.Set("seededSeries:"+title, s.SeriesID)
		return nil
	})

	sc.Step(`^que eu acompanho "([^"]*)" como "([^"]*)" diretamente$`, func(ctx context.Context, title, status string) error {
		s, ok := testdata.FindSeries(title)
		if !ok {
			return fmt.Errorf("unknown test series: %s", title)
		}

		if err := dynamo.SeedTracking(ctx, client.UserID(), s.SeriesID, "SERIES", status); err != nil {
			return fmt.Errorf("failed to seed tracking for %q: %w", title, err)
		}
		state.TrackCleanup("tracking", "USER#"+client.UserID(), "TRACKING#"+s.SeriesID)
		state.Set("trackedSeries:"+title, s.SeriesID)
		state.LastTrackedSeriesID = s.SeriesID
		return nil
	})

	sc.Step(`^que eu acompanho "([^"]*)" como "([^"]*)"$`, func(ctx context.Context, title, status string) error {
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

		resp, err := client.Post("/tracking", map[string]string{
			"mediaId":   s.SeriesID,
			"mediaType": "SERIES",
			"status":    status,
		})
		if err != nil {
			return fmt.Errorf("start tracking request failed: %w", err)
		}
		if resp.StatusCode != 201 {
			return fmt.Errorf("expected 201 starting tracking, got %d: %s", resp.StatusCode, resp.String())
		}

		state.TrackCleanup("tracking", "USER#"+client.UserID(), "TRACKING#"+s.SeriesID)
		state.Set("trackedSeries:"+title, s.SeriesID)
		state.LastTrackedSeriesID = s.SeriesID
		return nil
	})

	sc.Step(`^que eu acompanho o filme "([^"]*)" como "([^"]*)"$`, func(ctx context.Context, title, status string) error {
		m, ok := testdata.FindMovie(title)
		if !ok {
			return fmt.Errorf("unknown test movie: %s", title)
		}

		if state.Get("seededMovie:"+title) == "" {
			if err := dynamo.SeedMovie(ctx, m.MovieID, m.Title, m.Description, m.Genre, m.TmdbID, m.Runtime, m.ReleaseDate, m.Language, m.PosterUrl, m.BackdropUrl); err != nil {
				return fmt.Errorf("failed to seed movie %q: %w", title, err)
			}
			state.TrackCleanup("movie", "MOVIE#"+m.MovieID, "META#"+m.MovieID)
			state.Set("seededMovie:"+title, m.MovieID)
		}

		resp, err := client.Post("/tracking", map[string]string{
			"mediaId":   m.MovieID,
			"mediaType": "MOVIE",
			"status":    status,
		})
		if err != nil {
			return fmt.Errorf("start movie tracking request failed: %w", err)
		}
		if resp.StatusCode != 201 {
			return fmt.Errorf("expected 201 starting movie tracking, got %d: %s", resp.StatusCode, resp.String())
		}

		state.TrackCleanup("tracking", "USER#"+client.UserID(), "TRACKING#"+m.MovieID)
		state.Set("trackedMovie:"+title, m.MovieID)
		state.LastTrackedSeriesID = m.MovieID
		return nil
	})

	sc.Step(`^que o jogo "([^"]*)" existe no catálogo$`, func(ctx context.Context, title string) error {
		g, ok := testdata.FindGame(title)
		if !ok {
			return fmt.Errorf("unknown test game: %s", title)
		}
		// Bulk-seed the full game catalog once per test process. The Once
		// closure captures dynamo + ctx from the step closure; since the
		// Once is a package-level singleton, the clear+seed runs at most
		// once even when godog runs scenarios concurrently.
		gameCatalogSeedOnce.Do(func() {
			if err := dynamo.ClearGameCatalog(ctx); err != nil {
				panic(fmt.Sprintf("failed to clear game catalog: %v", err))
			}
			for _, bg := range testdata.TestGames {
				if err := dynamo.SeedGame(ctx, bg); err != nil {
					panic(fmt.Sprintf("failed to seed game %q: %v", bg.Title, err))
				}
			}
		})
		// Per-game seed (idempotent PutItem overwrite) to make sure the
		// specific game referenced by this step is present even if a future
		// refactor moves the bulk-seed out of the Once.
		if err := dynamo.SeedGame(ctx, g); err != nil {
			return fmt.Errorf("failed to seed game %q: %w", title, err)
		}
		state.TrackCleanup("game", "GAME#"+g.GameID, "META#"+g.GameID)
		state.Set("seededGame:"+title, g.GameID)
		return nil
	})

	sc.Step(`^que eu acompanho "([^"]*)" como "([^"]*)" com mediaType "([^"]*)"$`, func(ctx context.Context, title, status, mediaType string) error {
		id := state.Get("seededGame:" + title)
		if id == "" {
			// Fallback to series / movie state keys for backwards compat.
			if v := state.Get("seededSeries:" + title); v != "" {
				id = v
			} else if v := state.Get("seededMovie:" + title); v != "" {
				id = v
			} else {
				return fmt.Errorf("title %q not seeded; ensure the seed step ran first", title)
			}
		}
		body, _ := json.Marshal(map[string]string{
			"mediaId":   id,
			"mediaType": strings.ToLower(mediaType),
			"status":    status,
		})
		resp, err := client.Request("POST", "/tracking", body, state.GetHeaders())
		if err != nil {
			return fmt.Errorf("start tracking request failed: %w", err)
		}
		if resp.StatusCode != 201 {
			return fmt.Errorf("expected 201 starting tracking, got %d: %s", resp.StatusCode, resp.String())
		}
		state.TrackCleanup("tracking", "USER#"+client.UserID(), "TRACKING#"+strings.ToUpper(mediaType)+"#"+id)
		state.TrackCleanup("tracking", "USER#"+client.UserID(), "TRACKING#"+id) // legacy key for compatibility
		return nil
	})
}
