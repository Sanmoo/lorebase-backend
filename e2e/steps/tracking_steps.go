package steps

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
	"github.com/lorebase/lorebase-backend/e2e/support"
	"github.com/lorebase/lorebase-backend/e2e/testdata"
)

type trackingItem struct {
	TrackingID    string         `json:"trackingId"`
	SeriesID      string         `json:"seriesId"`
	Status        string         `json:"status"`
	SeriesRating  *int           `json:"seriesRating,omitempty"`
	SeasonRatings []seasonRating `json:"seasonRatings,omitempty"`
}

type seasonRating struct {
	SeasonNumber int `json:"seasonNumber"`
	Rating       int `json:"rating"`
}

type trackingListResponse struct {
	Items      []trackingItem `json:"items"`
	TotalCount int            `json:"totalCount"`
}

func RegisterTrackingSteps(ctx *godog.ScenarioContext, state *support.TestState, client *support.HTTPClient, dynamo *support.DynamoHelper) {
	ctx.Step(`^eu marco "([^"]*)" como "([^"]*)"$`, func(ctx context.Context, title, status string) error {
		s, ok := testdata.FindSeries(title)
		if !ok {
			return fmt.Errorf("unknown test series: %s", title)
		}
		resp, err := client.Post("/tracking", map[string]string{
			"seriesId": s.SeriesID,
			"status":   status,
		})
		if err != nil {
			return fmt.Errorf("start tracking request failed: %w", err)
		}
		state.LastResponse = resp
		if resp.StatusCode != 201 {
			return fmt.Errorf("expected 201, got %d: %s", resp.StatusCode, resp.String())
		}
		state.Set("trackedSeries:"+title, s.SeriesID)
		state.LastTrackedSeriesID = s.SeriesID
		state.TrackCleanup("tracking", "USER#"+client.UserID(), "TRACKING#"+s.SeriesID)
		return nil
	})

	ctx.Step(`^a série deve aparecer na minha lista de tracking$`, func(ctx context.Context) error {
		var item trackingItem
		if err := state.LastResponse.JSON(&item); err != nil {
			return fmt.Errorf("failed to parse tracking item: %w", err)
		}
		if item.SeriesID == "" {
			return fmt.Errorf("expected non-empty seriesId in tracking response")
		}
		return nil
	})

	ctx.Step(`^eu atualizo o tracking de "([^"]*)" para status "([^"]*)" com nota (\d+)$`, func(ctx context.Context, title, status string, rating int) error {
		seriesID := state.Get("trackedSeries:" + title)
		if seriesID == "" {
			return fmt.Errorf("no tracked series for title %q", title)
		}
		body := map[string]interface{}{
			"status":       status,
			"seriesRating": rating,
		}
		resp, err := client.Put("/tracking/"+seriesID, body)
		if err != nil {
			return fmt.Errorf("update tracking request failed: %w", err)
		}
		state.LastResponse = resp
		if resp.StatusCode != 200 {
			return fmt.Errorf("expected 200, got %d: %s", resp.StatusCode, resp.String())
		}
		return nil
	})

	ctx.Step(`^adiciono avaliações das temporadas: ([\d,\s]+)$`, func(ctx context.Context, ratingsStr string) error {
		parts := strings.Split(ratingsStr, ",")
		srs := make([]seasonRating, 0, len(parts))
		for i, r := range parts {
			r = strings.TrimSpace(r)
			rating, err := strconv.Atoi(r)
			if err != nil {
				return fmt.Errorf("invalid rating: %s", r)
			}
			srs = append(srs, seasonRating{
				SeasonNumber: i + 1,
				Rating:       rating,
			})
		}

		if state.LastTrackedSeriesID == "" {
			return fmt.Errorf("no tracked series found in state")
		}

		body := map[string]interface{}{
			"seasonRatings": srs,
		}
		resp, err := client.Put("/tracking/"+state.LastTrackedSeriesID, body)
		if err != nil {
			return fmt.Errorf("update season ratings failed: %w", err)
		}
		state.LastResponse = resp
		return nil
	})

	ctx.Step(`^o tracking de "([^"]*)" deve ter status "([^"]*)"$`, func(ctx context.Context, title, expectedStatus string) error {
		var item trackingItem
		if err := state.LastResponse.JSON(&item); err != nil {
			return fmt.Errorf("failed to parse tracking response: %w", err)
		}
		if item.Status != expectedStatus {
			return fmt.Errorf("expected status %q, got %q", expectedStatus, item.Status)
		}
		return nil
	})

	ctx.Step(`^a nota geral deve ser (\d+)$`, func(ctx context.Context, expectedRating int) error {
		var item trackingItem
		if err := state.LastResponse.JSON(&item); err != nil {
			return fmt.Errorf("failed to parse tracking response: %w", err)
		}
		if item.SeriesRating == nil || *item.SeriesRating != expectedRating {
			actual := "nil"
			if item.SeriesRating != nil {
				actual = strconv.Itoa(*item.SeriesRating)
			}
			return fmt.Errorf("expected rating %d, got %s", expectedRating, actual)
		}
		return nil
	})

	ctx.Step(`^eu listo meu tracking com status "([^"]*)"$`, func(ctx context.Context, status string) error {
		resp, err := client.Get("/tracking?status=" + status)
		if err != nil {
			return fmt.Errorf("list tracking failed: %w", err)
		}
		state.LastResponse = resp
		if resp.StatusCode != 200 {
			return fmt.Errorf("expected 200, got %d: %s", resp.StatusCode, resp.String())
		}
		return nil
	})

	ctx.Step(`^devo ver apenas "([^"]*)" na lista de tracking$`, func(ctx context.Context, title string) error {
		var list trackingListResponse
		if err := state.LastResponse.JSON(&list); err != nil {
			return fmt.Errorf("failed to parse tracking list: %w", err)
		}
		if list.TotalCount != 1 {
			return fmt.Errorf("expected 1 item, got %d", list.TotalCount)
		}
		s, ok := testdata.FindSeries(title)
		if !ok {
			return fmt.Errorf("unknown test series: %s", title)
		}
		if len(list.Items) != 1 || list.Items[0].SeriesID != s.SeriesID {
			return fmt.Errorf("expected seriesID %q in list", s.SeriesID)
		}
		return nil
	})
}
