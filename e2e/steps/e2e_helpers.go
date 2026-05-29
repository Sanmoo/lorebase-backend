package steps

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lorebase/lorebase-backend/e2e/support"
)

func invalidateSecondUserTrackingCache(client *support.HTTPClient) error {
	resp, err := client.RequestAsUser2("DELETE", "/tracking/__cache_invalidate__", nil)
	if err != nil {
		return fmt.Errorf("failed to invalidate second user tracking cache: %w", err)
	}
	if resp.StatusCode >= 500 {
		return fmt.Errorf("failed to invalidate second user tracking cache, status %d: %s", resp.StatusCode, resp.String())
	}
	return nil
}

func waitForProfileActivityCount(ctx context.Context, client *support.HTTPClient, userID string, minItems int) error {
	deadline := time.Now().Add(5 * time.Second)
	var lastErr error
	for {
		resp, err := client.Request("GET", fmt.Sprintf("/profiles/%s/activity?limit=%d", userID, minItems), nil)
		if err != nil {
			lastErr = err
		} else if resp.StatusCode == 200 {
			var body struct {
				Items []interface{} `json:"items"`
			}
			if err := json.Unmarshal(resp.Body, &body); err != nil {
				lastErr = fmt.Errorf("failed to parse activity readiness response: %w", err)
			} else if len(body.Items) >= minItems {
				return nil
			} else {
				lastErr = fmt.Errorf("activity readiness expected at least %d items, got %d", minItems, len(body.Items))
			}
		} else {
			lastErr = fmt.Errorf("activity readiness got status %d: %s", resp.StatusCode, resp.String())
		}

		if time.Now().After(deadline) {
			return lastErr
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func waitForProfileActivityMetadata(ctx context.Context, client *support.HTTPClient, userID, mediaTitle, activityType, status, listName string) error {
	deadline := time.Now().Add(5 * time.Second)
	var lastErr error
	for {
		resp, err := client.Request("GET", fmt.Sprintf("/profiles/%s/activity?limit=20", userID), nil)
		if err != nil {
			lastErr = err
		} else if resp.StatusCode == 200 {
			var body struct {
				Items []struct {
					ActivityType string                 `json:"activityType"`
					MediaTitle   string                 `json:"mediaTitle"`
					Metadata     map[string]interface{} `json:"metadata"`
				} `json:"items"`
			}
			if err := json.Unmarshal(resp.Body, &body); err != nil {
				lastErr = fmt.Errorf("failed to parse activity metadata readiness response: %w", err)
			} else {
				for _, item := range body.Items {
					if item.ActivityType == activityType && item.MediaTitle == mediaTitle && item.Metadata["status"] == status && item.Metadata["listName"] == listName {
						return nil
					}
				}
				lastErr = fmt.Errorf("activity readiness did not find %s for %q with status %q and listName %q", activityType, mediaTitle, status, listName)
			}
		} else {
			lastErr = fmt.Errorf("activity metadata readiness got status %d: %s", resp.StatusCode, resp.String())
		}

		if time.Now().After(deadline) {
			return lastErr
		}

		select {
		case <-ctx.Done():
			if lastErr != nil {
				return fmt.Errorf("activity metadata readiness cancelled: %w", lastErr)
			}
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}
