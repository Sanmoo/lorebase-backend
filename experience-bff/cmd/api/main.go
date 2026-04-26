package main

import (
	"context"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/aggregator"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/handlers"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/middleware"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
)

var (
	log                  *logger.Logger
	seriesCatalogClient  *clients.SeriesCatalogClient
	userTrackingClient   *clients.UserTrackingClient
	recommendationClient *clients.RecommendationClient

	// Handlers
	dashboardHandler      *handlers.DashboardHandler
	seriesHandler         *handlers.SeriesHandler
	trackingHandler       *handlers.TrackingHandler
	recommendationHandler *handlers.RecommendationHandler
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
	lambdaClient, err := sharedaws.NewLambdaClient(cfg)
	if err != nil {
		log.Error("Failed to create Lambda client", err, nil)
		os.Exit(1)
	}

	// Get function names (AWS) and local URLs (dev) from environment
	seriesCatalogFn := os.Getenv("SERIES_CATALOG_FUNCTION_NAME")
	userTrackingFn := os.Getenv("USER_TRACKING_FUNCTION_NAME")
	recommendationFn := os.Getenv("RECOMMENDATION_FUNCTION_NAME")

	seriesCatalogLocalURL := os.Getenv("SERIES_CATALOG_LOCAL_URL")
	userTrackingLocalURL := os.Getenv("USER_TRACKING_LOCAL_URL")
	recommendationLocalURL := os.Getenv("RECOMMENDATION_LOCAL_URL")

	// Initialize clients
	if seriesCatalogFn != "" || seriesCatalogLocalURL != "" {
		seriesCatalogClient = clients.NewSeriesCatalogClient(lambdaClient, seriesCatalogFn, seriesCatalogLocalURL)
	}
	if userTrackingFn != "" || userTrackingLocalURL != "" {
		userTrackingClient = clients.NewUserTrackingClient(lambdaClient, userTrackingFn, userTrackingLocalURL)
	}
	if recommendationFn != "" || recommendationLocalURL != "" {
		recommendationClient = clients.NewRecommendationClient(lambdaClient, recommendationFn, recommendationLocalURL)
	}

	// Initialize aggregator
	dashboardBuilder := aggregator.NewDashboardBuilder(seriesCatalogClient, userTrackingClient, recommendationClient)

	// Initialize handlers
	dashboardHandler = handlers.NewDashboardHandler(dashboardBuilder)
	seriesHandler = handlers.NewSeriesHandler(seriesCatalogClient)
	trackingHandler = handlers.NewTrackingHandler(userTrackingClient)
	recommendationHandler = handlers.NewRecommendationHandler(recommendationClient, seriesCatalogClient)

	log.Info("Dependencies initialized successfully", map[string]interface{}{
		"seriesCatalogOK":  seriesCatalogClient != nil,
		"userTrackingOK":   userTrackingClient != nil,
		"recommendationOK": recommendationClient != nil,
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
	userId, authToken, err := middleware.ExtractAuth(request)
	if err != nil {
		return httputil.ErrorResponse(http.StatusUnauthorized, "UNAUTHORIZED", err.Error()), nil
	}

	// Add userId and auth token to request context for downstream handlers
	request.RequestContext.Authorizer = map[string]interface{}{
		"userId":    userId,
		"authToken": authToken,
	}

	// Route handling based on path and method
	path := request.Path
	method := request.HTTPMethod

	// Dashboard routes
	if path == "/dashboard" && method == "GET" {
		return dashboardHandler.Handle(ctx, request)
	}

	// Series routes
	if path == "/series" && method == "GET" {
		return seriesHandler.HandleSearch(ctx, request)
	}
	if strings.HasPrefix(path, "/series/") && method == "GET" {
		// Extract ID from path
		request.PathParameters["id"] = strings.TrimPrefix(path, "/series/")
		return seriesHandler.HandleGet(ctx, request)
	}

	// Tracking routes
	if path == "/tracking" {
		switch method {
		case "GET":
			return trackingHandler.HandleList(ctx, request)
		case "POST":
			return trackingHandler.HandleCreate(ctx, request)
		}
	}
	if strings.HasPrefix(path, "/tracking/") {
		// Extract ID from path
		request.PathParameters["id"] = strings.TrimPrefix(path, "/tracking/")
		switch method {
		case "PUT":
			return trackingHandler.HandleUpdate(ctx, request)
		case "DELETE":
			return trackingHandler.HandleDelete(ctx, request)
		}
	}

	// Recommendation routes
	if path == "/recommendation/next" && method == "GET" {
		return recommendationHandler.Handle(ctx, request)
	}

	return httputil.ErrorResponse(http.StatusNotFound, "NOT_FOUND", "Route not found"), nil
}

func main() {
	lambda.Start(handler)
}
