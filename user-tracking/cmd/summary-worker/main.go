package main

import (
	"context"
	"encoding/json"
	"os"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/application"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/infrastructure"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

var refreshUC *application.RefreshSummaryUseCase
var log = logger.New("user-tracking-summary-worker")

func init() {
	ctx := context.Background()
	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}

	opts := []func(*config.LoadOptions) error{config.WithRegion(region)}
	if endpoint := os.Getenv("DYNAMODB_ENDPOINT"); endpoint != "" {
		opts = append(opts,
			config.WithEndpointResolverWithOptions(aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
				if service != dynamodb.ServiceID {
					return aws.Endpoint{}, &aws.EndpointNotFoundError{}
				}
				return aws.Endpoint{URL: endpoint, SigningRegion: region}, nil
			})),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("dummy", "dummy", "dummy")),
		)
	}

	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		panic(err)
	}

	dynamoClient := dynamodb.NewFromConfig(cfg)
	table := os.Getenv("TABLE_NAME")
	if table == "" {
		table = "user-tracking"
	}
	summaryRepo := infrastructure.NewSummaryDynamoRepository(dynamoClient, table)
	var queue ports.SummaryRefreshQueue
	if queueURL := os.Getenv("SUMMARY_REFRESH_QUEUE_URL"); queueURL != "" {
		queue = infrastructure.NewSQSSummaryRefreshQueue(sqs.NewFromConfig(cfg), queueURL)
	}

	var seriesCatalogClient ports.CatalogClient
	var movieCatalogClient ports.CatalogClient
	var gameCatalogClient ports.CatalogClient
	var bookCatalogClient ports.CatalogClient
	lambdaClient, err := sharedaws.NewLambdaClient(cfg)
	if err == nil && lambdaClient != nil {
		if url := os.Getenv("SERIES_CATALOG_URL"); url != "" {
			seriesCatalogClient = infrastructure.NewSeriesCatalogClient(lambdaClient, url)
		}
		if url := os.Getenv("MOVIE_CATALOG_URL"); url != "" {
			movieCatalogClient = infrastructure.NewMovieCatalogClient(lambdaClient, url)
		}
		if url := os.Getenv("GAME_CATALOG_URL"); url != "" {
			gameCatalogClient = infrastructure.NewGameCatalogClient(lambdaClient, url)
		}
		if url := os.Getenv("BOOK_CATALOG_URL"); url != "" {
			bookCatalogClient = infrastructure.NewBookCatalogClient(lambdaClient, url)
		}
	}

	getSummary := application.NewGetSummaryUseCase(infrastructure.NewTrackingDynamoRepository(dynamoClient, table), seriesCatalogClient, movieCatalogClient, gameCatalogClient, bookCatalogClient)
	refreshUC = application.NewRefreshSummaryUseCase(summaryRepo, queue, getSummary, envInt("SUMMARY_DEBOUNCE_SECONDS", 30), envInt("SUMMARY_RECOMPUTE_LOCK_SECONDS", 120), nil)
}

func Handler(ctx context.Context, event events.SQSEvent) error {
	for _, record := range event.Records {
		var body struct {
			UserId string `json:"userId"`
		}
		if err := json.Unmarshal([]byte(record.Body), &body); err != nil {
			log.Error("invalid summary refresh message", err, nil)
			continue
		}
		if body.UserId == "" {
			continue
		}
		if err := refreshUC.Execute(ctx, valueobject.NewUserId(body.UserId)); err != nil {
			return err
		}
	}
	return nil
}

func envInt(name string, fallback int) int {
	if v, err := strconv.Atoi(os.Getenv(name)); err == nil && v > 0 {
		return v
	}
	return fallback
}

func main() { lambda.Start(Handler) }
