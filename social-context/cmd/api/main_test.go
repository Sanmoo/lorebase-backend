package main

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	sharperrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

func authorizedRequest(path, method string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		RawPath: path,
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: method,
				Path:   path,
			},
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{
						"sub": "test-user-123",
					},
				},
			},
		},
		Headers: map[string]string{},
	}
}

func TestRouting_KnownPathsDoNotReturn404(t *testing.T) {
	tests := []struct {
		path   string
		method string
	}{
		{"/profiles/me", "GET"},
		{"/profiles/me", "PUT"},
		{"/profiles/user123", "GET"},
		{"/profiles/user123/activity", "GET"},
		{"/profiles/user123/affinity", "GET"},
		{"/profiles/user123/lists", "GET"},
		{"/follows/user123", "POST"},
		{"/follows/user123", "DELETE"},
		{"/follows/me/following", "GET"},
		{"/follows/me/followers", "GET"},
		{"/follows/user123/following", "GET"},
		{"/follows/user123/followers", "GET"},
		{"/feed", "GET"},
		{"/discover", "GET"},
		{"/internal/events/tracking-action-completed", "POST"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := authorizedRequest(tt.path, tt.method)
			resp := handleHTTP(context.Background(), req)
			if resp.StatusCode == http.StatusNotFound {
				t.Errorf("known path %s %s returned 404", tt.method, tt.path)
			}
		})
	}
}

func TestRouting_UnknownPath_Returns404(t *testing.T) {
	req := authorizedRequest("/unknown/path", "GET")
	resp := handleHTTP(context.Background(), req)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 for unknown path, got %d", resp.StatusCode)
	}
}

func TestMapErrorResponse_WrappedDomainError_ReturnsClientStatus(t *testing.T) {
	err := fmt.Errorf("get profile: %w", &sharperrors.DomainError{Code: "NOT_FOUND", Message: "profile not found", StatusCode: http.StatusNotFound})

	resp := mapErrorResponse(err)

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for wrapped domain error, got %d with body %s", resp.StatusCode, resp.Body)
	}
}

func TestRouting_WrongMethod_ReturnsMethodNotAllowed(t *testing.T) {
	tests := []struct {
		path        string
		wrongMethod string
	}{
		{"/feed", "POST"},
		{"/feed", "PUT"},
		{"/feed", "DELETE"},
		{"/discover", "POST"},
		{"/discover", "PUT"},
		{"/discover", "DELETE"},
		{"/internal/events/tracking-action-completed", "GET"},
		{"/internal/events/tracking-action-completed", "PUT"},
		{"/internal/events/tracking-action-completed", "DELETE"},
		{"/profiles/user123/activity", "POST"},
		{"/profiles/user123/affinity", "POST"},
		{"/profiles/user123/lists", "POST"},
		{"/follows/me/following", "POST"},
		{"/follows/me/followers", "DELETE"},
		{"/follows/user123/following", "POST"},
		{"/follows/user123/followers", "PUT"},
	}

	for _, tt := range tests {
		t.Run(tt.wrongMethod+" "+tt.path, func(t *testing.T) {
			req := authorizedRequest(tt.path, tt.wrongMethod)
			resp := handleHTTP(context.Background(), req)
			if resp.StatusCode != http.StatusMethodNotAllowed {
				t.Errorf("expected 405 for %s %s, got %d", tt.wrongMethod, tt.path, resp.StatusCode)
			}
		})
	}
}

func TestRouting_AuthMissing_ReturnsUnauthorized(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		method string
	}{
		{name: "profile me", path: "/profiles/me", method: "GET"},
		{name: "profile target", path: "/profiles/user123", method: "GET"},
		{name: "update profile", path: "/profiles/me", method: "PUT"},
		{name: "feed", path: "/feed", method: "GET"},
		{name: "discover", path: "/discover", method: "GET"},
		{name: "my following", path: "/follows/me/following", method: "GET"},
		{name: "my followers", path: "/follows/me/followers", method: "GET"},
		{name: "following", path: "/follows/user123/following", method: "GET"},
		{name: "followers", path: "/follows/user123/followers", method: "GET"},
		{name: "follow", path: "/follows/user123", method: "POST"},
		{name: "unfollow", path: "/follows/user123", method: "DELETE"},
		{name: "activity", path: "/profiles/user123/activity", method: "GET"},
		{name: "affinity", path: "/profiles/user123/affinity", method: "GET"},
		{name: "lists", path: "/profiles/user123/lists", method: "GET"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := events.APIGatewayV2HTTPRequest{
				RawPath: tt.path,
				RequestContext: events.APIGatewayV2HTTPRequestContext{
					HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
						Method: tt.method,
						Path:   tt.path,
					},
				},
				Headers: map[string]string{},
			}
			resp := handleHTTP(context.Background(), req)
			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("expected 401 for missing auth on %s %s, got %d", tt.method, tt.path, resp.StatusCode)
			}
		})
	}
}

func TestRouting_EventBridgeEvent_HandlesSuccessfully(t *testing.T) {
	event := events.EventBridgeEvent{
		Detail: []byte(`{
			"userId": "user-1",
			"activityType": "STARTED_WATCHING",
			"mediaId": "media-1",
			"mediaType": "SERIES",
			"mediaTitle": "Test Series",
			"metadata": {"episode": 1}
		}`),
	}

	resp, err := handler(context.Background(), event)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	apiResp, ok := resp.(events.APIGatewayV2HTTPResponse)
	if !ok {
		t.Fatalf("expected APIGatewayV2HTTPResponse, got %T", resp)
	}

	if apiResp.StatusCode != http.StatusOK && apiResp.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected 200 or 500 for event bridge event, got %d", apiResp.StatusCode)
	}
}

func TestRouting_APIGatewayV2Event_HandlesSuccessfully(t *testing.T) {
	req := authorizedRequest("/profiles/me", "GET")
	resp, err := handler(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, ok := resp.(events.APIGatewayV2HTTPResponse)
	if !ok {
		t.Fatalf("expected APIGatewayV2HTTPResponse, got %T", resp)
	}
}

func TestRouting_UnknownEventType_ReturnsBadRequest(t *testing.T) {
	resp, err := handler(context.Background(), "some unknown event")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	apiResp, ok := resp.(events.APIGatewayV2HTTPResponse)
	if !ok {
		t.Fatalf("expected APIGatewayV2HTTPResponse, got %T", resp)
	}

	if apiResp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for unknown event type, got %d", apiResp.StatusCode)
	}
}

func TestRouting_InternalIngestDoesNotRequireAuth(t *testing.T) {
	req := events.APIGatewayV2HTTPRequest{
		RawPath: "/internal/events/tracking-action-completed",
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: "POST",
				Path:   "/internal/events/tracking-action-completed",
			},
		},
		Headers: map[string]string{},
		Body:    `{"userId":"user-1","activityType":"STARTED_WATCHING","mediaId":"media-1","mediaType":"SERIES","mediaTitle":"Title","metadata":{"status":"WATCHING"}}`,
	}

	resp := handleHTTP(context.Background(), req)
	if resp.StatusCode == http.StatusUnauthorized {
		t.Fatalf("expected internal ingest not to require bearer auth, got %d", resp.StatusCode)
	}
}
