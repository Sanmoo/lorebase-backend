package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
	"github.com/lorebase/lorebase-backend/recommendation/internal/clients"
	"github.com/lorebase/lorebase-backend/recommendation/internal/handlers"
)

var (
	log                     *logger.Logger
	recommendationHandler   *handlers.RecommendationHandler
)

func init() {
	log = logger.New("recommendation")

	ctx := context.Background()

	// Load AWS config
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(getEnv("AWS_REGION", "us-east-1")),
	)
	if err != nil {
		log.Error("Failed to load AWS config", err, nil)
		os.Exit(1)
	}

	// Get UserTracking URL
	userTrackingURL := os.Getenv("USER_TRACKING_URL")
	if userTrackingURL == "" {
		log.Error("USER_TRACKING_URL environment variable is required", nil, nil)
		os.Exit(1)
	}

	// Initialize Lambda client
	lambdaClient := sharedaws.NewLambdaClient(cfg)

	// Initialize UserTracking client
	userTrackingClient := clients.NewUserTrackingClient(lambdaClient, userTrackingURL)

	// Initialize recommendation handler
	recommendationHandler = handlers.NewRecommendationHandler(userTrackingClient, log)

	log.Info("Dependencies initialized successfully", map[string]interface{}{
		"userTrackingURL": userTrackingURL,
	})
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	log.Info("Received request", map[string]interface{}{
		"path":   request.Path,
		"method": request.HTTPMethod,
	})

	// Route handling
	switch request.HTTPMethod {
	case "GET":
		if request.Path == "/recommendation/next" {
			return recommendationHandler.HandleNextRecommendation(ctx, request)
		}
		return httputil.ErrorResponse(http.StatusNotFound, "NOT_FOUND", "Path not found"), nil
	default:
		return httputil.ErrorResponse(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed"), nil
	}
}

func main() {
	lambda.Start(handler)
}
