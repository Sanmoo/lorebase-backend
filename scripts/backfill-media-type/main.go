package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "show what would be updated without modifying")
	pageSize := flag.Int("page-size", 100, "items per Scan page")
	workers := flag.Int("workers", 10, "number of concurrent update workers")
	flag.Parse()

	tableName := os.Getenv("TABLE_NAME")
	if tableName == "" {
		tableName = "user-tracking-local"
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

	taskCh := make(chan updateTask, *pageSize**workers)

	var scanWg sync.WaitGroup
	scanWg.Add(1)
	go func() {
		defer scanWg.Done()
		defer close(taskCh)

		p := dynamodb.NewScanPaginator(svc, &dynamodb.ScanInput{
			TableName: aws.String(tableName),
			Limit:     aws.Int32(int32(*pageSize)),
		})
		for p.HasMorePages() {
			page, err := p.NextPage(ctx)
			if err != nil {
				log.Fatalf("scan error: %v", err)
			}

			for _, item := range page.Items {
				scanned.Add(1)
				if _, has := item["mediaType"]; has {
					skipped.Add(1)
					continue
				}

				task, err := buildUpdateTask(item)
				if err != nil {
					log.Printf("WARN: skipping item PK=%s SK=%s: %v",
						extractS(item, "PK"), extractS(item, "SK"), err)
					skipped.Add(1)
					continue
				}

				if *dryRun {
					log.Printf("DRY: PK=%s SK=%s -> mediaType=SERIES GSI1PK=%s GSI2SK=%s",
						task.pk, task.sk, task.gsi1pk, task.gsi2sk)
					continue
				}

				select {
				case taskCh <- task:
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
			for task := range taskCh {
				_, err := svc.UpdateItem(ctx, &dynamodb.UpdateItemInput{
					TableName: aws.String(tableName),
					Key: map[string]types.AttributeValue{
						"PK": &types.AttributeValueMemberS{Value: task.pk},
						"SK": &types.AttributeValueMemberS{Value: task.sk},
					},
					UpdateExpression: aws.String("SET mediaType = :mt, GSI1PK = :g1pk, GSI2SK = :g2sk"),
					ExpressionAttributeValues: map[string]types.AttributeValue{
						":mt":   &types.AttributeValueMemberS{Value: "SERIES"},
						":g1pk": &types.AttributeValueMemberS{Value: task.gsi1pk},
						":g2sk": &types.AttributeValueMemberS{Value: task.gsi2sk},
					},
				})
				if err != nil {
					log.Printf("ERROR updating PK=%s SK=%s: %v", task.pk, task.sk, err)
					errors.Add(1)
				} else {
					updated.Add(1)
				}
			}
		}()
	}

	scanWg.Wait()
	close(taskCh)
	updateWg.Wait()

	log.Printf("Done — scanned=%d updated=%d skipped=%d errors=%d",
		scanned.Load(), updated.Load(), skipped.Load(), errors.Load())
}

type updateTask struct {
	pk, sk           string
	gsi1pk, gsi2sk   string
}

func buildUpdateTask(item map[string]types.AttributeValue) (updateTask, error) {
	pk := extractS(item, "PK")
	sk := extractS(item, "SK")
	if pk == "" || sk == "" {
		return updateTask{}, fmt.Errorf("missing PK or SK")
	}

	userId := extractS(item, "userId")
	if userId == "" {
		parts := strings.SplitN(pk, "#", 2)
		if len(parts) == 2 && parts[0] == "USER" {
			userId = parts[1]
		}
	}
	mediaId := extractS(item, "mediaId")
	if mediaId == "" {
		parts := strings.SplitN(sk, "#", 2)
		if len(parts) == 2 && parts[0] == "TRACKING" {
			mediaId = parts[1]
		}
	}
	if userId == "" || mediaId == "" {
		return updateTask{}, fmt.Errorf("could not extract userId or mediaId")
	}

	return updateTask{
		pk:     pk,
		sk:     sk,
		gsi1pk: fmt.Sprintf("MEDIA#%s", mediaId),
		gsi2sk: fmt.Sprintf("MEDIA_TYPE#SERIES#USER#%s#MEDIA#%s", userId, mediaId),
	}, nil
}

func extractS(item map[string]types.AttributeValue, key string) string {
	v, ok := item[key]
	if !ok {
		return ""
	}
	av, ok := v.(*types.AttributeValueMemberS)
	if !ok {
		return ""
	}
	return av.Value
}

func init() {
	log.SetFlags(log.Ltime | log.Lmicroseconds)
}
