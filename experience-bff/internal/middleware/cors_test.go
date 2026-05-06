package middleware

import (
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"
)

func TestHandleCORS_OptionsWithOrigin(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{
			"origin": "https://app.example.com",
		},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: "OPTIONS",
			},
		},
	}

	response, handled := HandleCORS(request)

	assert.True(t, handled)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, "https://app.example.com", response.Headers["Access-Control-Allow-Origin"])
	assert.Equal(t, "GET,POST,PUT,DELETE,PATCH,OPTIONS", response.Headers["Access-Control-Allow-Methods"])
	assert.Contains(t, response.Headers["Access-Control-Allow-Headers"], "authorization")
	assert.Contains(t, response.Headers["Access-Control-Allow-Headers"], "content-type")
	assert.Equal(t, "x-request-id", response.Headers["Access-Control-Expose-Headers"])
	assert.Equal(t, "300", response.Headers["Access-Control-Max-Age"])
	assert.Empty(t, response.Body)
}

func TestHandleCORS_OptionsWithoutOrigin(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: "OPTIONS",
			},
		},
	}

	response, handled := HandleCORS(request)

	assert.False(t, handled)
	assert.Equal(t, http.StatusNoContent, response.StatusCode)
}

func TestHandleCORS_NonOptionsMethod(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{
			"origin": "https://app.example.com",
		},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: "GET",
			},
		},
	}

	_, handled := HandleCORS(request)

	assert.False(t, handled)
}

func TestHandleCORS_LocalhostOrigin(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{
			"origin": "http://localhost:5173",
		},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: "OPTIONS",
			},
		},
	}

	response, handled := HandleCORS(request)

	assert.True(t, handled)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, "http://localhost:5173", response.Headers["Access-Control-Allow-Origin"])
}

func TestHandleCORS_OriginCaseInsensitive(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{
			"Origin": "https://app.example.com",
		},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: "OPTIONS",
			},
		},
	}

	response, handled := HandleCORS(request)

	assert.True(t, handled)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, "https://app.example.com", response.Headers["Access-Control-Allow-Origin"])
}

func TestApplyCORSHeaders_WithOrigin(t *testing.T) {
	response := events.APIGatewayV2HTTPResponse{
		StatusCode: 200,
		Body:       `{"data":"ok"}`,
	}
	origin := "https://app.example.com"

	result := ApplyCORSHeaders(response, origin)

	assert.Equal(t, 200, result.StatusCode)
	assert.Equal(t, `{"data":"ok"}`, result.Body)
	assert.Equal(t, "https://app.example.com", result.Headers["Access-Control-Allow-Origin"])
	assert.Equal(t, "GET,POST,PUT,DELETE,PATCH,OPTIONS", result.Headers["Access-Control-Allow-Methods"])
	assert.Contains(t, result.Headers["Access-Control-Allow-Headers"], "authorization")
}

func TestApplyCORSHeaders_EmptyOrigin(t *testing.T) {
	response := events.APIGatewayV2HTTPResponse{
		StatusCode: 500,
		Body:       `{"error":"fail"}`,
		Headers:    map[string]string{"Content-Type": "application/json"},
	}

	result := ApplyCORSHeaders(response, "")

	assert.Equal(t, 500, result.StatusCode)
	assert.Equal(t, "application/json", result.Headers["Content-Type"])
	assert.Empty(t, result.Headers["Access-Control-Allow-Origin"])
}

func TestApplyCORSHeaders_PreservesExistingHeaders(t *testing.T) {
	response := events.APIGatewayV2HTTPResponse{
		StatusCode: 401,
		Body:       `{"error":"unauthorized"}`,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}
	origin := "https://app.example.com"

	result := ApplyCORSHeaders(response, origin)

	assert.Equal(t, 401, result.StatusCode)
	assert.Equal(t, "application/json", result.Headers["Content-Type"])
	assert.Equal(t, "https://app.example.com", result.Headers["Access-Control-Allow-Origin"])
}

func TestApplyCORSHeaders_NilHeaders(t *testing.T) {
	response := events.APIGatewayV2HTTPResponse{
		StatusCode: 200,
		Body:       `ok`,
	}
	origin := "https://app.example.com"

	result := ApplyCORSHeaders(response, origin)

	assert.Equal(t, 200, result.StatusCode)
	assert.Equal(t, "https://app.example.com", result.Headers["Access-Control-Allow-Origin"])
}

func TestGetOrigin_Lowercase(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{
			"origin": "https://app.example.com",
		},
	}

	assert.Equal(t, "https://app.example.com", GetOrigin(request))
}

func TestGetOrigin_Uppercase(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{
			"Origin": "https://app.example.com",
		},
	}

	assert.Equal(t, "https://app.example.com", GetOrigin(request))
}

func TestGetOrigin_Empty(t *testing.T) {
	request := events.APIGatewayV2HTTPRequest{
		Headers: map[string]string{},
	}

	assert.Equal(t, "", GetOrigin(request))
}
