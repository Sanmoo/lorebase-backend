package handlers

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/stretchr/testify/require"
)

func TestTrackingHandlerRejectsEmptySort(t *testing.T) {
	handler := &TrackingHandler{log: &mockLogger{}}
	request := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"sortBy": ""},
		RequestContext:        events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u"}}}},
	}
	response, err := handler.HandleList(context.Background(), request, "en-US")
	require.NoError(t, err)
	require.Equal(t, 400, response.StatusCode)
	require.Contains(t, response.Body, "VALIDATION_ERROR")
}

func TestTrackingHandlerRatingPassThrough(t *testing.T) {
	for _, sortBy := range []string{"", "rating", "invalid"} {
		t.Run(sortBy, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, sortBy, r.URL.Query().Get("sortBy"))
				require.Equal(t, sortBy != "", r.URL.Query().Has("sortBy"))
				require.Equal(t, "COMPLETED", r.URL.Query().Get("status"))
				require.Equal(t, "BOOK", r.URL.Query().Get("mediaType"))
				require.Equal(t, "true", r.URL.Query().Get("includeMedia"))
				if sortBy == "invalid" {
					w.WriteHeader(400)
					fmt.Fprint(w, `{"code":"VALIDATION_ERROR","message":"unsupported sorting"}`)
					return
				}
				fmt.Fprint(w, `{"items":[],"totalCount":0,"page":1,"pageSize":10}`)
			}))
			defer server.Close()
			client := clients.NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(server.Client(), false), server.URL)
			handler := NewTrackingHandler(client, &mockLogger{})
			req := events.APIGatewayV2HTTPRequest{
				QueryStringParameters: map[string]string{"sortBy": sortBy, "status": "COMPLETED", "mediaType": "BOOK", "includeMedia": "true"},
				RequestContext:        events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u"}}}},
			}
			if sortBy == "" {
				delete(req.QueryStringParameters, "sortBy")
			}
			response, err := handler.HandleList(context.Background(), req, "en-US")
			require.NoError(t, err)
			if sortBy == "invalid" {
				require.Equal(t, 400, response.StatusCode)
			} else {
				require.Equal(t, 200, response.StatusCode)
			}
		})
	}
}
