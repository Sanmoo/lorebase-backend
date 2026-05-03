package steps

import (
	"context"
	"fmt"

	"github.com/cucumber/godog"
	"github.com/lorebase/lorebase-backend/e2e/support"
)

type dashboardResponse struct {
	Watching    listSection    `json:"watching"`
	WantToWatch listSection    `json:"wantToWatch"`
	Completed   listSection    `json:"completed"`
	Dropped     listSection    `json:"dropped"`
	Stats       dashboardStats `json:"stats"`
}

type listSection struct {
	Items   []seriesSummary `json:"items"`
	Total   int             `json:"total"`
	HasMore bool            `json:"hasMore"`
}

type seriesSummary struct {
	SeriesID string `json:"seriesId"`
	Title    string `json:"title"`
	Status   string `json:"status"`
}

type dashboardStats struct {
	WatchingCount    int `json:"watchingCount"`
	WantToWatchCount int `json:"wantToWatchCount"`
	CompletedCount   int `json:"completedCount"`
	DroppedCount     int `json:"droppedCount"`
	TotalTracked     int `json:"totalTracked"`
}

func RegisterDashboardSteps(ctx *godog.ScenarioContext, state *support.TestState, client *support.HTTPClient) {
	ctx.Step(`^eu acesso o dashboard$`, func(ctx context.Context) error {
		resp, err := client.Get("/dashboard")
		if err != nil {
			return fmt.Errorf("dashboard request failed: %w", err)
		}
		state.LastResponse = resp
		if resp.StatusCode != 200 {
			return fmt.Errorf("expected 200, got %d: %s", resp.StatusCode, resp.String())
		}
		return nil
	})

	ctx.Step(`^devo ver um dashboard com zero séries acompanhadas$`, func(ctx context.Context) error {
		var db dashboardResponse
		if err := state.LastResponse.JSON(&db); err != nil {
			return fmt.Errorf("failed to parse dashboard: %w", err)
		}
		if db.Stats.TotalTracked != 0 {
			return fmt.Errorf("expected TotalTracked=0, got %d", db.Stats.TotalTracked)
		}
		return nil
	})

	ctx.Step(`^devo ver "([^"]*)" na seção "([^"]*)"$`, func(ctx context.Context, title, section string) error {
		var db dashboardResponse
		if err := state.LastResponse.JSON(&db); err != nil {
			return fmt.Errorf("failed to parse dashboard: %w (raw: %s)", err, state.LastResponse.String())
		}

		var items []seriesSummary
		switch section {
		case "watching":
			items = db.Watching.Items
		case "wantToWatch":
			items = db.WantToWatch.Items
		case "completed":
			items = db.Completed.Items
		case "dropped":
			items = db.Dropped.Items
		default:
			return fmt.Errorf("unknown section: %s", section)
		}

		for _, item := range items {
			if item.Title == title {
				return nil
			}
		}
		return fmt.Errorf("title %q not found in section %q (have %d items)", title, section, len(items))
	})

	ctx.Step(`^o dashboard deve mostrar estatísticas$`, func(ctx context.Context) error {
		var db dashboardResponse
		if err := state.LastResponse.JSON(&db); err != nil {
			return fmt.Errorf("failed to parse dashboard stats: %w", err)
		}
		if db.Stats.TotalTracked <= 0 {
			return fmt.Errorf("expected TotalTracked > 0, got %d", db.Stats.TotalTracked)
		}
		return nil
	})
}
