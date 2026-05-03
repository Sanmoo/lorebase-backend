package steps

import (
	"context"
	"fmt"

	"github.com/cucumber/godog"
	"github.com/lorebase/lorebase-backend/e2e/support"
)

type recommendationResponse struct {
	SeriesID      string `json:"seriesId"`
	RecommendedAt string `json:"recommendedAt"`
	Reason        string `json:"reason,omitempty"`
}

func RegisterRecommendationSteps(ctx *godog.ScenarioContext, state *support.TestState, client *support.HTTPClient) {
	ctx.Step(`^eu peço a próxima recomendação$`, func(ctx context.Context) error {
		resp, err := client.Get("/recommendation/next")
		if err != nil {
			return fmt.Errorf("recommendation request failed: %w", err)
		}
		state.LastResponse = resp
		if resp.StatusCode != 200 {
			return fmt.Errorf("expected 200, got %d: %s", resp.StatusCode, resp.String())
		}
		return nil
	})

	ctx.Step(`^devo receber uma recomendação$`, func(ctx context.Context) error {
		var rec recommendationResponse
		if err := state.LastResponse.JSON(&rec); err != nil {
			return fmt.Errorf("failed to parse recommendation: %w", err)
		}
		if rec.SeriesID == "" {
			return fmt.Errorf("expected non-empty seriesId in recommendation")
		}
		return nil
	})
}
