package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

func main() {
	dryRun := flag.Bool("dry-run", true, "show what would be updated without modifying")
	pageSize := flag.Int("page-size", 100, "items per Scan page")
	workers := flag.Int("workers", 10, "number of concurrent update workers")
	flag.Parse()

	tableName := os.Getenv("TABLE_NAME")
	if tableName == "" {
		tableName = "movie-catalog-dev"
	}
	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}
	endpoint := os.Getenv("DYNAMODB_ENDPOINT")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	go func() {
		<-sigCh
		log.Println("\ninterrupted, shutting down...")
		cancel()
	}()

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		log.Fatalf("unable to load SDK config: %v", err)
	}

	var svc *dynamodb.Client
	if endpoint != "" {
		svc = dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
			o.BaseEndpoint = aws.String(endpoint)
			o.EndpointResolverV2 = nil
		})
	} else {
		svc = dynamodb.NewFromConfig(cfg)
	}

	log.Printf("table: %s | region: %s | endpoint: %s | dry-run: %v | page-size: %d | workers: %d",
		tableName, region, endpoint, *dryRun, *pageSize, *workers)

	var scanned, updated, skipped, errors atomic.Int64
	taskCh := make(chan movieKey, *pageSize**workers)

	var scanWg sync.WaitGroup
	scanWg.Add(1)
	go func() {
		defer scanWg.Done()
		defer close(taskCh)

		p := dynamodb.NewScanPaginator(svc, &dynamodb.ScanInput{
			TableName:        aws.String(tableName),
			Limit:            aws.Int32(int32(*pageSize)),
			FilterExpression: aws.String("#runtime = :placeholder AND begins_with(PK, :moviePrefix)"),
			ExpressionAttributeNames: map[string]string{
				"#runtime": "runtime",
			},
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":placeholder": &types.AttributeValueMemberN{Value: "60"},
				":moviePrefix": &types.AttributeValueMemberS{Value: "MOVIE#"},
			},
		})
		for p.HasMorePages() {
			page, err := p.NextPage(ctx)
			if err != nil {
				log.Fatalf("scan error: %v", err)
			}

			for _, item := range page.Items {
				scanned.Add(1)
				key := movieKey{pk: extractS(item, "PK"), sk: extractS(item, "SK")}
				if key.pk == "" || key.sk == "" {
					log.Printf("WARN: skipping item with missing key: PK=%s SK=%s", key.pk, key.sk)
					skipped.Add(1)
					continue
				}

				if *dryRun {
					log.Printf("DRY: PK=%s SK=%s -> REMOVE runtime", key.pk, key.sk)
					continue
				}

				select {
				case taskCh <- key:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	var updateWg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		updateWg.Add(1)
		go func() {
			defer updateWg.Done()
			for key := range taskCh {
				_, err := svc.UpdateItem(ctx, &dynamodb.UpdateItemInput{
					TableName: aws.String(tableName),
					Key: map[string]types.AttributeValue{
						"PK": &types.AttributeValueMemberS{Value: key.pk},
						"SK": &types.AttributeValueMemberS{Value: key.sk},
					},
					UpdateExpression:    aws.String("REMOVE #runtime"),
					ConditionExpression: aws.String("#runtime = :placeholder"),
					ExpressionAttributeNames: map[string]string{
						"#runtime": "runtime",
					},
					ExpressionAttributeValues: map[string]types.AttributeValue{
						":placeholder": &types.AttributeValueMemberN{Value: "60"},
					},
				})
				if err != nil {
					log.Printf("ERROR updating PK=%s SK=%s: %v", key.pk, key.sk, err)
					errors.Add(1)
				} else {
					updated.Add(1)
				}
			}
		}()
	}

	scanWg.Wait()
	updateWg.Wait()

	log.Printf("Done — matched=%d updated=%d skipped=%d errors=%d",
		scanned.Load(), updated.Load(), skipped.Load(), errors.Load())
}

type movieKey struct {
	pk string
	sk string
}

func extractS(item map[string]types.AttributeValue, name string) string {
	v, ok := item[name].(*types.AttributeValueMemberS)
	if !ok {
		return ""
	}
	return v.Value
}
