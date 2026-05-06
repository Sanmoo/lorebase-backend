package middleware

import (
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

var corsHeaders = map[string]string{
	"Access-Control-Allow-Methods":  "GET,POST,PUT,DELETE,PATCH,OPTIONS",
	"Access-Control-Allow-Headers":  "authorization,content-type,x-request-id",
	"Access-Control-Expose-Headers": "x-request-id",
	"Access-Control-Max-Age":        "300",
}

func getOrigin(request events.APIGatewayV2HTTPRequest) string {
	if origin := request.Headers["origin"]; origin != "" {
		return origin
	}
	return request.Headers["Origin"]
}

func GetOrigin(request events.APIGatewayV2HTTPRequest) string {
	return getOrigin(request)
}

func HandleCORS(request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, bool) {
	if request.RequestContext.HTTP.Method != "OPTIONS" {
		return events.APIGatewayV2HTTPResponse{}, false
	}

	origin := getOrigin(request)
	if origin == "" {
		return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusNoContent}, false
	}

	headers := map[string]string{"Access-Control-Allow-Origin": origin}
	for k, v := range corsHeaders {
		headers[k] = v
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Headers:    headers,
	}, true
}

func ApplyCORSHeaders(response events.APIGatewayV2HTTPResponse, origin string) events.APIGatewayV2HTTPResponse {
	if origin == "" {
		return response
	}

	if response.Headers == nil {
		response.Headers = map[string]string{}
	}
	response.Headers["Access-Control-Allow-Origin"] = origin
	for k, v := range corsHeaders {
		if _, exists := response.Headers[k]; !exists {
			response.Headers[k] = v
		}
	}

	return response
}
