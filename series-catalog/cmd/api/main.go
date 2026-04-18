package main

import (
    "context"
    "net/http"

    "github.com/aws/aws-lambda-go/events"
    "github.com/aws/aws-lambda-go/lambda"
    "github.com/lorebase/lorebase-backend/shared/pkg/logger"
)

var log *logger.Logger

func init() {
    log = logger.New("series-catalog")
}

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    log.Info("Received request", map[string]interface{}{
        "path":   request.Path,
        "method": request.HTTPMethod,
    })

    // Route handling
    switch request.HTTPMethod {
    case "GET":
        if request.Path == "/search" {
            return handleSearch(ctx, request)
        }
        return handleGetSeries(ctx, request)
    case "POST":
        return handleCreateSeries(ctx, request)
    default:
        return events.APIGatewayProxyResponse{
            StatusCode: http.StatusMethodNotAllowed,
            Body:       `{"error": "Method not allowed"}`,
        }, nil
    }
}

func handleSearch(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    query := request.QueryStringParameters["q"]
    if query == "" {
        return events.APIGatewayProxyResponse{
            StatusCode: http.StatusBadRequest,
            Body:       `{"error": "Query parameter 'q' is required"}`,
        }, nil
    }

    // TODO: Implement search logic
    return events.APIGatewayProxyResponse{
        StatusCode: http.StatusOK,
        Body:       `{"items": [], "query": "` + query + `"}`,
    }, nil
}

func handleGetSeries(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    // TODO: Implement get series by ID
    return events.APIGatewayProxyResponse{
        StatusCode: http.StatusOK,
        Body:       `{"seriesId": "test"}`,
    }, nil
}

func handleCreateSeries(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    // TODO: Implement create series from TMDB
    return events.APIGatewayProxyResponse{
        StatusCode: http.StatusCreated,
        Body:       `{"seriesId": "created"}`,
    }, nil
}

func main() {
    lambda.Start(handler)
}
