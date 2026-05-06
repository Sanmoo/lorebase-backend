package steps

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
	"github.com/lorebase/lorebase-backend/e2e/support"
)

type searchResponse struct {
	Items []struct {
		Title       string `json:"title"`
		TmdbID      int    `json:"tmdbId"`
		SeasonCount int    `json:"seasonCount"`
	} `json:"items"`
	Count int `json:"count"`
}

type seriesDetail struct {
	SeriesID    string   `json:"seriesId"`
	Title       string   `json:"title"`
	Overview    string   `json:"overview"`
	Genres      []string `json:"genres"`
	SeasonCount int      `json:"seasonCount"`
}

func RegisterSearchSteps(ctx *godog.ScenarioContext, state *support.TestState, client *support.HTTPClient, dynamo *support.DynamoHelper) {
	ctx.Step(`^eu busco por "([^"]*)"$`, func(ctx context.Context, query string) error {
		resp, err := client.Get("/series?q=" + url.QueryEscape(query))
		if err != nil {
			return fmt.Errorf("search request failed: %w", err)
		}
		state.LastResponse = resp
		if resp.StatusCode != 200 {
			return fmt.Errorf("expected 200, got %d: %s", resp.StatusCode, resp.String())
		}
		return nil
	})

	ctx.Step(`^devo encontrar "([^"]*)" nos resultados$`, func(ctx context.Context, title string) error {
		var sr searchResponse
		if err := state.LastResponse.JSON(&sr); err != nil {
			return fmt.Errorf("failed to parse search response: %w", err)
		}
		for _, item := range sr.Items {
			if strings.EqualFold(item.Title, title) {
				return nil
			}
		}
		return fmt.Errorf("title %q not found in search results (got %d items)", title, sr.Count)
	})

	ctx.Step(`^eu vejo os detalhes de "([^"]*)"$`, func(ctx context.Context, title string) error {
		seriesID := state.Get("seededSeries:" + title)
		if seriesID == "" {
			if state.LastResponse == nil {
				return fmt.Errorf("no seeded series ID for %q and no prior search response available", title)
			}
			var sr searchResponse
			if err := state.LastResponse.JSON(&sr); err != nil {
				return fmt.Errorf("no seeded series ID for %q and failed to parse search results: %w", title, err)
			}
			for _, item := range sr.Items {
				if strings.EqualFold(item.Title, title) {
					seriesID = strconv.Itoa(item.TmdbID)
					break
				}
			}
			if seriesID == "" {
				return fmt.Errorf("series %q not found in search results", title)
			}
		}
		resp, err := client.Get("/series/" + seriesID)
		if err != nil {
			return fmt.Errorf("get series request failed: %w", err)
		}
		state.LastResponse = resp
		if resp.StatusCode != 200 {
			return fmt.Errorf("expected 200, got %d: %s", resp.StatusCode, resp.String())
		}
		return nil
	})

	ctx.Step(`^devo ver o título "([^"]*)"$`, func(ctx context.Context, title string) error {
		var sd seriesDetail
		if err := state.LastResponse.JSON(&sd); err != nil {
			return fmt.Errorf("failed to parse series detail: %w (raw: %s)", err, state.LastResponse.String())
		}
		if !strings.EqualFold(sd.Title, title) {
			return fmt.Errorf("expected title %q, got %q", title, sd.Title)
		}
		return nil
	})

	ctx.Step(`^devo ver uma descrição$`, func(ctx context.Context) error {
		var sd seriesDetail
		if err := state.LastResponse.JSON(&sd); err != nil {
			return fmt.Errorf("failed to parse series detail: %w", err)
		}
		if sd.Overview == "" {
			return fmt.Errorf("expected non-empty description/overview")
		}
		return nil
	})

	ctx.Step(`^devo ver o gênero "([^"]*)"$`, func(ctx context.Context, genre string) error {
		var sd seriesDetail
		if err := state.LastResponse.JSON(&sd); err != nil {
			return fmt.Errorf("failed to parse series detail: %w", err)
		}
		for _, g := range sd.Genres {
			if g == genre {
				return nil
			}
		}
		return fmt.Errorf("genre %q not found in genres %v", genre, sd.Genres)
	})

	ctx.Step(`^devo ver o número de temporadas$`, func(ctx context.Context) error {
		var sd seriesDetail
		if err := state.LastResponse.JSON(&sd); err != nil {
			return fmt.Errorf("failed to parse series detail: %w", err)
		}
		if sd.SeasonCount <= 0 {
			return fmt.Errorf("expected seasonCount > 0, got %d", sd.SeasonCount)
		}
		return nil
	})

	ctx.Step(`^devo encontrar "([^"]*)" com o número de temporadas$`, func(ctx context.Context, title string) error {
		var sr searchResponse
		if err := state.LastResponse.JSON(&sr); err != nil {
			return fmt.Errorf("failed to parse search response: %w", err)
		}
		for _, item := range sr.Items {
			if strings.EqualFold(item.Title, title) {
				if item.SeasonCount <= 0 {
					return fmt.Errorf("expected seasonCount > 0 for %q, got %d", title, item.SeasonCount)
				}
				return nil
			}
		}
		return fmt.Errorf("title %q not found in search results (got %d items)", title, sr.Count)
	})
}
