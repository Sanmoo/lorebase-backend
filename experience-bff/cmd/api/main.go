package main

import (
	"context"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/middleware"
)

var (
	log                   *logger.Logger
	seriesCatalogClient   *clients.SeriesCatalogClient
	userTrackingClient    *clients.UserTrackingClient
	recommendationClient  *clients.RecommendationClient
)

func init() {
	log = logger.New("experience-bff")

	ctx := context.Background()

	// Load AWS config
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(getEnv("AWS_REGION", "us-east-1")),
	)
	if err != nil {
		log.Error("Failed to load AWS config", err, nil)
		os.Exit(1)
	}

	// Initialize Lambda client for service-to-service calls
	lambdaClient := sharedaws.NewLambdaClient(cfg)

	// Get service URLs from environment
	seriesCatalogURL := os.Getenv("SERIES_CATALOG_URL")
	userTrackingURL := os.Getenv("USER_TRACKING_URL")
	recommendationURL := os.Getenv("RECOMMENDATION_URL")

	// Initialize clients
	if seriesCatalogURL != "" {
		seriesCatalogClient = clients.NewSeriesCatalogClient(lambdaClient, seriesCatalogURL)
	}
	if userTrackingURL != "" {
		userTrackingClient = clients.NewUserTrackingClient(lambdaClient, userTrackingURL)
	}
	if recommendationURL != "" {
		recommendationClient = clients.NewRecommendationClient(lambdaClient, recommendationURL)
	}

	log.Info("Dependencies initialized successfully", map[string]interface{}{
		"seriesCatalogURL":   seriesCatalogURL != "",
		"userTrackingURL":    userTrackingURL != "",
		"recommendationURL":  recommendationURL != "",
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

	// Extract and validate JWT token
	userId, err := middleware.ExtractUserId(request)
	if err != nil {
		return httputil.ErrorResponse(http.StatusUnauthorized, "UNAUTHORIZED", err.Error()), nil
	}

	// Add userId to request context for downstream handlers
	request.RequestContext.Authorizer = map[string]interface{}{
		"userId": userId,
	}

	// Route handling - stubs for now, will be implemented in Task 5.5
	switch request.HTTPMethod {
	case "GET":
		return handleGet(ctx, request)
	case "POST":
		return handlePost(ctx, request)
	case "PUT":
		return handlePut(ctx, request)
	case "DELETE":
		return handleDelete(ctx, request)
	default:
		return httputil.ErrorResponse(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed"), nil
	}
}

// handleGet handles GET requests
func handleGet(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// TODO: Implement in Task 5.5
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       `{"message": "GET handler - to be implemented in Task 5.5"}`,
	}, nil
}

// handlePost handles POST requests
func handlePost(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// TODO: Implement in Task 5.5
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       `{"message": "POST handler - to be implemented in Task 5.5"}`,
	}, nil
}

// handlePut handles PUT requests
func handlePut(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// TODO: Implement in Task 5.5
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       `{"message": "PUT handler - to be implemented in Task 5.5"}`,
	}, nil
}

// handleDelete handles DELETE requests
func handleDelete(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// TODO: Implement in Task 5.5
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       `{"message": "DELETE handler - to be implemented in Task 5.5"}`,
	}, nil
}

func main() {
	lambda.Start(handler)
}
