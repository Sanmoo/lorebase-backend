package steps

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/cucumber/godog"
	"github.com/lorebase/lorebase-backend/e2e/support"
)

var varPattern = regexp.MustCompile(`<([^>]+)>`)

func RegisterHTTPSteps(sc *godog.ScenarioContext, state *support.TestState, client *support.HTTPClient) {
	sc.Step("^faço `(POST /tracking)`$", httpDoPostTrackingWithBody(state, client))
	sc.Step("^faço `(PUT) ([^`]+)`$", httpDoWithBody(state, client))
	sc.Step("^faço `(POST /users/<second_user_id>/follow)`$", httpDoBodylessPostPath(state, client))
	sc.Step("^faço `(GET|DELETE) ([^`]+)`$", httpDo(state, client))
	sc.Step("^faço `(GET|DELETE) ([^`]+)` com header \"([^:]+): ([^\"]+)\"$", httpDoWithHeader(state, client))
	sc.Step("^o status é `(\\d+)`$", assertStatus(state))
	sc.Step("^o body da resposta é:$", assertBodyExact(state))
	sc.Step("^o body da resposta contém:$", assertBodyContains(state, client))
	sc.Step("^o body da resposta não contém o campo `([^`]+)`$", assertBodyDoesNotContainTopLevelField(state))
	sc.Step("^obtenho o `([^`]+)` do primeiro item como `([^`]+)`$", extractFromFirstItem(state))
	sc.Step("^obtenho o campo `([^`]+)` como `([^`]+)`$", extractTopLevelField(state))
	sc.Step("^o campo `([^`]+)` é maior que `(\\d+)`$", assertFieldGreaterThan(state))
	sc.Step("^o campo `([^`]+)` contém `([^`]+)`$", assertFieldContains(state))
	sc.Step(`^o body da resposta contém (\d+) itens$`, assertBodyItemCount(state))
	sc.Step(`^cada item do body da resposta tem "([^"]+)": "([^"]*)"$`, assertEachItemHas(state))
	sc.Step(`^cada item do body da resposta tem `+"`"+`"([^"]+)": "([^"]*)"`+"`"+`$`, assertEachItemHas(state))
	sc.Step(`^o body da resposta contém um item com "([^"]+)": "([^"]*)"$`, assertAnyItemHas(state, client))
	sc.Step(`^o body da resposta contém um item com `+"`"+`"([^"]+)": "([^"]*)"`+"`"+`$`, assertAnyItemHas(state, client))
	sc.Step("^que uso o cabeçalho \"([^\"]+)\"$", useHeader(state))
}

func httpDo(state *support.TestState, client *support.HTTPClient) func(ctx context.Context, method, rawPath string) error {
	return func(ctx context.Context, method, rawPath string) error {
		return doRequest(state, client, method, rawPath, nil)
	}
}

func httpDoBodylessPostPath(state *support.TestState, client *support.HTTPClient) func(ctx context.Context, full string) error {
	return func(ctx context.Context, full string) error {
		rawPath := strings.TrimPrefix(full, "POST ")
		return doRequest(state, client, "POST", rawPath, nil)
	}
}

func doRequest(state *support.TestState, client *support.HTTPClient, method, rawPath string, body interface{}) error {
	resolvedPath := resolveVars(rawPath, state)
	resolvedPath = strings.ReplaceAll(resolvedPath, "<second_user_id>", client.UserID2())
	resolvedPath = strings.ReplaceAll(resolvedPath, "<primary_user_id>", client.UserID())
	resolvedPath = strings.ReplaceAll(resolvedPath, "<user>", client.UserID())
	headers := state.GetHeaders()
	resp, err := client.Request(method, resolvedPath, body, headers)
	if err != nil {
		return err
	}
	state.LastResponse = resp
	state.RecordRequest(method, resolvedPath, headers)
	return nil
}

func httpDoWithHeader(state *support.TestState, client *support.HTTPClient) func(ctx context.Context, method, rawPath, headerKey, headerValue string) error {
	return func(ctx context.Context, method, rawPath, headerKey, headerValue string) error {
		resolvedPath := resolveVars(rawPath, state)
		resolvedPath = strings.ReplaceAll(resolvedPath, "<second_user_id>", client.UserID2())
		resolvedPath = strings.ReplaceAll(resolvedPath, "<primary_user_id>", client.UserID())
		resolvedPath = strings.ReplaceAll(resolvedPath, "<user>", client.UserID())
		headers := map[string]string{headerKey: headerValue}
		resp, err := client.RequestWithHeaders(method, resolvedPath, nil, headers)
		if err != nil {
			return err
		}
		state.LastResponse = resp
		state.RecordRequest(method, resolvedPath, headers)
		return nil
	}
}

func httpDoPostTrackingWithBody(state *support.TestState, client *support.HTTPClient) func(ctx context.Context, full string, body *godog.DocString) error {
	return func(ctx context.Context, full string, body *godog.DocString) error {
		return doRequestWithJSONBody(state, client, "POST", "/tracking", body)
	}
}

func httpDoWithBody(state *support.TestState, client *support.HTTPClient) func(ctx context.Context, method, rawPath string, body *godog.DocString) error {
	return func(ctx context.Context, method, rawPath string, body *godog.DocString) error {
		return doRequestWithJSONBody(state, client, method, rawPath, body)
	}
}

func doRequestWithJSONBody(state *support.TestState, client *support.HTTPClient, method, rawPath string, body *godog.DocString) error {
	resolvedPath := resolveVars(rawPath, state)
	resolvedPath = strings.ReplaceAll(resolvedPath, "<second_user_id>", client.UserID2())
	resolvedPath = strings.ReplaceAll(resolvedPath, "<primary_user_id>", client.UserID())
	resolvedPath = strings.ReplaceAll(resolvedPath, "<user>", client.UserID())
	resolvedBody := resolveBodyVars(body.Content, state, client)
	var bodyObj interface{}
	if err := json.Unmarshal([]byte(resolvedBody), &bodyObj); err != nil {
		return fmt.Errorf("failed to parse request body JSON: %w\n%s", err, body.Content)
	}
	headers := state.GetHeaders()
	resp, err := client.Request(method, resolvedPath, bodyObj, headers)
	if err != nil {
		return err
	}
	state.LastResponse = resp
	state.RecordRequest(method, resolvedPath, headers)
	return nil
}

func resolveBodyVars(body string, state *support.TestState, client *support.HTTPClient) string {
	resolved := resolveVars(body, state)
	resolved = strings.ReplaceAll(resolved, "<second_user_id>", client.UserID2())
	resolved = strings.ReplaceAll(resolved, "<primary_user_id>", client.UserID())
	resolved = strings.ReplaceAll(resolved, "<user>", client.UserID())
	return resolved
}

func useHeader(state *support.TestState) func(ctx context.Context, header string) error {
	return func(ctx context.Context, header string) error {
		parts := strings.SplitN(header, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid header format %q (expected 'Name: value')", header)
		}
		state.SetHeader(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		return nil
	}
}

func assertStatus(state *support.TestState) func(ctx context.Context, codeStr string) error {
	return func(ctx context.Context, codeStr string) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available (no HTTP request was made)")
		}
		expected, _ := strconv.Atoi(codeStr)
		if state.LastResponse.StatusCode != expected {
			return fmt.Errorf("expected status %d but got %d\nbody: %s", expected, state.LastResponse.StatusCode, state.LastResponse.String())
		}
		return nil
	}
}

func assertBodyExact(state *support.TestState) func(ctx context.Context, body *godog.DocString) error {
	return func(ctx context.Context, body *godog.DocString) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		return support.AssertExactMatch(state.LastResponse.Body, []byte(body.Content))
	}
}

const (
	// readRetryAttempts and readRetryInterval bound how long a read assertion
	// replays the last GET when just-written data is not visible yet
	// (DynamoDB eventually-consistent reads can lag briefly).
	readRetryAttempts = 20
	readRetryInterval = 150 * time.Millisecond
)

// isReplayableRead reports whether the last request was a GET that can be
// safely re-issued to wait out eventual-consistency lag.
func isReplayableRead(state *support.TestState) bool {
	return state.LastRequestMethod == http.MethodGet && state.LastRequestPath != ""
}

// retryReadAssertion replays the last GET request until match succeeds or the
// retry budget is exhausted, returning the last match error.
func retryReadAssertion(state *support.TestState, client *support.HTTPClient, match func(body []byte) error) error {
	var lastErr error
	for i := 0; i < readRetryAttempts; i++ {
		time.Sleep(readRetryInterval)
		resp, err := client.Request(http.MethodGet, state.LastRequestPath, nil, state.LastRequestHeaders)
		if err != nil {
			lastErr = err
			continue
		}
		state.LastResponse = resp
		if err := match(resp.Body); err != nil {
			lastErr = err
			continue
		}
		return nil
	}
	return lastErr
}

func assertBodyContains(state *support.TestState, client *support.HTTPClient) func(ctx context.Context, body *godog.DocString) error {
	return func(ctx context.Context, body *godog.DocString) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		expected := []byte(resolveVars(body.Content, state))
		err := support.AssertSubsetMatch(state.LastResponse.Body, expected)
		if err == nil || !isReplayableRead(state) {
			return err
		}
		return retryReadAssertion(state, client, func(body []byte) error {
			return support.AssertSubsetMatch(body, expected)
		})
	}
}

func assertBodyDoesNotContainTopLevelField(state *support.TestState) func(ctx context.Context, field string) error {
	return func(ctx context.Context, field string) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		var body map[string]interface{}
		if err := json.Unmarshal(state.LastResponse.Body, &body); err != nil {
			return fmt.Errorf("failed to parse response as JSON object: %w", err)
		}
		if _, ok := body[field]; ok {
			return fmt.Errorf("response unexpectedly contains top-level field %q: %s", field, state.LastResponse.String())
		}
		return nil
	}
}

func extractFromFirstItem(state *support.TestState) func(ctx context.Context, field, varName string) error {
	return func(ctx context.Context, field, varName string) error {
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
		value, ok := first[field]
		if !ok {
			return fmt.Errorf("first item has no field %q", field)
		}
		state.Set(varName, fmt.Sprintf("%v", unprefix(value)))
		return nil
	}
}

func extractTopLevelField(state *support.TestState) func(ctx context.Context, field, varName string) error {
	return func(ctx context.Context, field, varName string) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		var body map[string]interface{}
		if err := json.Unmarshal(state.LastResponse.Body, &body); err != nil {
			return fmt.Errorf("failed to parse response: %w", err)
		}
		value, ok := body[field]
		if !ok {
			return fmt.Errorf("response has no field %q", field)
		}
		strValue, ok := value.(string)
		if !ok {
			return fmt.Errorf("field %q is not a string (got %T)", field, value)
		}
		if strValue == "" {
			return fmt.Errorf("field %q is empty", field)
		}
		state.Set(varName, strValue)
		return nil
	}
}

func assertFieldGreaterThan(state *support.TestState) func(ctx context.Context, field, thresholdStr string) error {
	return func(ctx context.Context, field, thresholdStr string) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		threshold, _ := strconv.ParseFloat(thresholdStr, 64)
		var body map[string]interface{}
		if err := json.Unmarshal(state.LastResponse.Body, &body); err != nil {
			return fmt.Errorf("failed to parse response: %w", err)
		}
		value, ok := body[field]
		if !ok {
			return fmt.Errorf("field %q not found in response", field)
		}
		num, ok := value.(float64)
		if !ok {
			return fmt.Errorf("field %q is not a number (got %T)", field, value)
		}
		if num <= threshold {
			return fmt.Errorf("expected %s > %v but got %v", field, threshold, num)
		}
		return nil
	}
}

func assertFieldContains(state *support.TestState) func(ctx context.Context, path, expected string) error {
	return func(ctx context.Context, path, expected string) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		var body interface{}
		if err := json.Unmarshal(state.LastResponse.Body, &body); err != nil {
			return fmt.Errorf("failed to parse response: %w", err)
		}
		actual, err := resolveJSONPath(body, path)
		if err != nil {
			return err
		}
		switch v := actual.(type) {
		case string:
			if !strings.Contains(v, expected) {
				return fmt.Errorf("field %q does not contain %q\nactual: %q", path, expected, v)
			}
			return nil
		case []interface{}:
			for _, item := range v {
				if s, ok := item.(string); ok && strings.Contains(s, expected) {
					return nil
				}
			}
			return fmt.Errorf("field %q (list) does not contain %q\nactual: %v", path, expected, v)
		default:
			return fmt.Errorf("field %q is not a string or list (got %T)", path, actual)
		}
	}
}

func assertBodyItemCount(state *support.TestState) func(ctx context.Context, n int) error {
	return func(ctx context.Context, n int) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		var body struct {
			Items []interface{} `json:"items"`
		}
		if err := json.Unmarshal(state.LastResponse.Body, &body); err != nil {
			return fmt.Errorf("body is not a list response: %w", err)
		}
		if len(body.Items) != n {
			return fmt.Errorf("expected %d items, got %d", n, len(body.Items))
		}
		return nil
	}
}

func assertEachItemHas(state *support.TestState) func(ctx context.Context, key, value string) error {
	return func(ctx context.Context, key, value string) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		var body struct {
			Items []map[string]interface{} `json:"items"`
		}
		if err := json.Unmarshal(state.LastResponse.Body, &body); err != nil {
			return fmt.Errorf("body is not a list response: %w", err)
		}
		for i, item := range body.Items {
			v, ok := item[key]
			if !ok {
				return fmt.Errorf("item %d missing key %q", i, key)
			}
			if v != value {
				return fmt.Errorf("item %d key %q: expected %q, got %v", i, key, value, v)
			}
		}
		return nil
	}
}

func assertAnyItemHas(state *support.TestState, client *support.HTTPClient) func(ctx context.Context, key, value string) error {
	return func(ctx context.Context, key, value string) error {
		if state.LastResponse == nil {
			return fmt.Errorf("no response available")
		}
		err := matchAnyItemHas(state, key, value)
		if err == nil || !isReplayableRead(state) {
			return err
		}
		return retryReadAssertion(state, client, func(body []byte) error {
			return matchAnyItemHasBytes(body, key, value)
		})
	}
}

func matchAnyItemHas(state *support.TestState, key, value string) error {
	return matchAnyItemHasBytes(state.LastResponse.Body, key, value)
}

func matchAnyItemHasBytes(body []byte, key, value string) error {
	var parsed struct {
		Items []map[string]interface{} `json:"items"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return fmt.Errorf("body is not a list response: %w", err)
	}
	for _, item := range parsed.Items {
		if v, ok := item[key]; ok && v == value {
			return nil
		}
	}
	return fmt.Errorf("no item with %q=%q in body: %s", key, value, string(body))
}

func resolveJSONPath(body interface{}, path string) (interface{}, error) {
	parts := strings.Split(path, ".")
	current := body
	for _, part := range parts {
		if idx := strings.Index(part, "["); idx >= 0 {
			key := part[:idx]
			indexStr := part[idx+1 : len(part)-1]
			index, err := strconv.Atoi(indexStr)
			if err != nil {
				return nil, fmt.Errorf("invalid array index in path %q", path)
			}
			obj, ok := current.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("cannot index into non-object at %q", part)
			}
			arr, ok := obj[key].([]interface{})
			if !ok {
				return nil, fmt.Errorf("field %q is not an array", key)
			}
			if index < 0 || index >= len(arr) {
				return nil, fmt.Errorf("index %d out of bounds for array %q", index, key)
			}
			current = arr[index]
		} else {
			obj, ok := current.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("cannot access field %q on non-object", part)
			}
			val, ok := obj[part]
			if !ok {
				return nil, fmt.Errorf("field %q not found in response", part)
			}
			current = val
		}
	}
	return current, nil
}

func resolveVars(rawPath string, state *support.TestState) string {
	return varPattern.ReplaceAllStringFunc(rawPath, func(match string) string {
		key := match[1 : len(match)-1]
		if val := state.Get(key); val != "" {
			return val
		}
		return match
	})
}

func unprefix(v interface{}) interface{} {
	if f, ok := v.(float64); ok && f == float64(int64(f)) {
		return int64(f)
	}
	return v
}
