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
    log = logger.New("user-tracking")
}

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    log.Info("Received request", map[string]interface{}{
        "path":   request.Path,
        "method": request.HTTPMethod,
    })

    return events.APIGatewayProxyResponse{
        StatusCode: http.StatusOK,
        Body:       `{"status": "ok"}`,
    }, nil
}

func main() {
    lambda.Start(handler)
}
