// Command backfill_rating_index populates the sparse rating index without
// rewriting tracking data. Run with TABLE_NAME and DRY_RUN=1 before writing.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/infrastructure"
)

type dynamoClient interface {
	Scan(context.Context, *dynamodb.ScanInput, ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error)
	UpdateItem(context.Context, *dynamodb.UpdateItemInput, ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error)
}

func main() {
	if err := execute(context.Background(), os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func execute(ctx context.Context, getenv func(string) string, out io.Writer) error {
	table := getenv("TABLE_NAME")
	if table == "" {
		return fmt.Errorf("TABLE_NAME env var required")
	}
	region := getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}
	opts := []func(*config.LoadOptions) error{config.WithRegion(region)}
	endpoint := getenv("DYNAMODB_ENDPOINT")
	if endpoint != "" {
		opts = append(opts, config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("dummy", "dummy", "dummy")))
	}
	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return err
	}
	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	})
	dryRun := getenv("DRY_RUN") == "1" || strings.EqualFold(getenv("DRY_RUN"), "true")
	return run(ctx, client, table, dryRun, out)
}

func run(ctx context.Context, client dynamoClient, table string, dryRun bool, out io.Writer) error {
	var startKey map[string]types.AttributeValue
	scanned, changed, unchanged := 0, 0, 0
	for {
		page, err := client.Scan(ctx, &dynamodb.ScanInput{TableName: aws.String(table), ExclusiveStartKey: startKey, ConsistentRead: aws.Bool(true)})
		if err != nil {
			return fmt.Errorf("scan failed: %w", err)
		}
		for _, item := range page.Items {
			sk, _ := item["SK"].(*types.AttributeValueMemberS)
			if sk == nil || !strings.HasPrefix(sk.Value, "TRACKING#") {
				continue
			}
			scanned++
			update, err := ratingUpdate(table, item)
			if err != nil {
				return err
			}
			if update == nil {
				unchanged++
				continue
			}
			if !dryRun {
				if _, err := client.UpdateItem(ctx, update); err != nil {
					return fmt.Errorf("backfill update failed (rerun after resolving conflict): %w", err)
				}
			}
			changed++
		}
		if len(page.LastEvaluatedKey) == 0 {
			break
		}
		startKey = page.LastEvaluatedKey
	}
	fmt.Fprintf(out, "dryRun=%t scanned=%d changed=%d unchanged=%d\n", dryRun, scanned, changed, unchanged)
	return nil
}

func ratingUpdate(table string, item map[string]types.AttributeValue) (*dynamodb.UpdateItemInput, error) {
	var record struct {
		PK        string                `dynamodbav:"PK"`
		SK        string                `dynamodbav:"SK"`
		UserID    string                `dynamodbav:"userId"`
		MediaID   string                `dynamodbav:"mediaId"`
		MediaType valueobject.MediaType `dynamodbav:"mediaType"`
		Status    domain.TrackingStatus `dynamodbav:"status"`
		Rating    *int                  `dynamodbav:"rating"`
		GSI4PK    string                `dynamodbav:"GSI4PK"`
		GSI4SK    string                `dynamodbav:"GSI4SK"`
	}
	if err := attributevalue.UnmarshalMap(item, &record); err != nil {
		return nil, fmt.Errorf("invalid tracking record: %w", err)
	}
	if record.UserID == "" || record.MediaID == "" || record.PK != "USER#"+record.UserID || !record.Status.IsValidForMediaType(record.MediaType) || (record.Rating != nil && (*record.Rating < 1 || *record.Rating > 10)) {
		return nil, fmt.Errorf("invalid tracking record at %s/%s; repair before backfill", record.PK, record.SK)
	}
	pk, sk := infrastructure.RatingIndexKeys(&entity.TrackedMedia{UserId: valueobject.NewUserId(record.UserID), MediaId: valueobject.NewMediaId(record.MediaID), MediaType: record.MediaType, Status: record.Status, Rating: record.Rating})
	if record.GSI4PK == pk && record.GSI4SK == sk {
		return nil, nil
	}
	values := map[string]types.AttributeValue{":pk": &types.AttributeValueMemberS{Value: pk}, ":sk": &types.AttributeValueMemberS{Value: sk}}
	names := map[string]string{}
	condition := "attribute_exists(PK)"
	// Compare every source attribute, including absent/null ratings. Concurrent
	// deletion or changes fail rather than resurrecting data or indexing stale values.
	for _, name := range []string{"userId", "mediaId", "mediaType", "status", "rating"} {
		names["#"+name] = name
		if value, ok := item[name]; ok {
			condition += " AND #" + name + " = :" + name
			values[":"+name] = value
		} else {
			condition += " AND attribute_not_exists(#" + name + ")"
		}
	}
	return &dynamodb.UpdateItemInput{
		TableName: aws.String(table), Key: map[string]types.AttributeValue{"PK": item["PK"], "SK": item["SK"]},
		UpdateExpression: aws.String("SET GSI4PK = :pk, GSI4SK = :sk"), ConditionExpression: aws.String(condition),
		ExpressionAttributeNames: names, ExpressionAttributeValues: values,
	}, nil
}
