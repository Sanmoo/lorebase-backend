// Command migrate_legacy_tracking_keys collapses the pre-media-type tracking
// keys into the current media-type-aware key format.
//
// It is safe to run repeatedly. Use DRY_RUN=1 before writing:
//
//	TABLE_NAME=user-tracking-dev AWS_REGION=us-east-1 DRY_RUN=1 \
//		go run ./cmd/migrate_legacy_tracking_keys
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type trackingItem struct {
	item        map[string]types.AttributeValue
	pk          string
	sk          string
	mediaID     string
	mediaType   string
	lastUpdated time.Time
	canonical   bool
}

type trackingGroup struct {
	pk        string
	mediaID   string
	mediaType string
	items     []trackingItem
}

func main() {
	ctx := context.Background()
	tableName := os.Getenv("TABLE_NAME")
	if tableName == "" {
		fmt.Fprintln(os.Stderr, "TABLE_NAME env var required")
		os.Exit(1)
	}

	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}
	dryRun := os.Getenv("DRY_RUN") == "1" || strings.EqualFold(os.Getenv("DRY_RUN"), "true")

	client, err := newDynamoClient(ctx, region, os.Getenv("DYNAMODB_ENDPOINT"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create DynamoDB client: %v\n", err)
		os.Exit(1)
	}

	groups, scanned, skipped, err := scanTrackingGroups(ctx, client, tableName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scan failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d tracking records in %d media groups (skipped=%d)\n", scanned, len(groups), skipped)
	if dryRun {
		fmt.Println("DRY RUN: no DynamoDB writes will be performed")
	}

	var repaired, unchanged, failures int
	for _, group := range groups {
		actions := migrationActions(group, tableName)
		if len(actions) == 0 {
			unchanged++
			continue
		}

		if dryRun {
			fmt.Printf("[DRY RUN] user=%s mediaType=%s mediaId=%s actions=%d\n", group.pk, group.mediaType, group.mediaID, len(actions))
			repaired++
			continue
		}

		_, err := client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
			TransactItems: actions,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "migration failed for user=%s mediaType=%s mediaId=%s: %v\n", group.pk, group.mediaType, group.mediaID, err)
			failures++
			continue
		}
		repaired++
		fmt.Printf("Migrated user=%s mediaType=%s mediaId=%s actions=%d\n", group.pk, group.mediaType, group.mediaID, len(actions))
	}

	fmt.Printf("Done. Repaired=%d Unchanged=%d Failures=%d\n", repaired, unchanged, failures)
	if failures > 0 {
		os.Exit(1)
	}
}

func newDynamoClient(ctx context.Context, region, endpoint string) (*dynamodb.Client, error) {
	cfgOptions := []func(*config.LoadOptions) error{config.WithRegion(region)}
	if endpoint != "" {
		cfgOptions = append(cfgOptions,
			config.WithEndpointResolverWithOptions(
				aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{URL: endpoint, SigningRegion: region}, nil
				}),
			),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("dummy", "dummy", "dummy")),
		)
		fmt.Printf("Using local DynamoDB endpoint: %s\n", endpoint)
	}
	cfg, err := config.LoadDefaultConfig(ctx, cfgOptions...)
	if err != nil {
		return nil, err
	}
	return dynamodb.NewFromConfig(cfg), nil
}

func scanTrackingGroups(ctx context.Context, client *dynamodb.Client, tableName string) (map[string]*trackingGroup, int, int, error) {
	groups := make(map[string]*trackingGroup)
	var startKey map[string]types.AttributeValue
	scanned, skipped := 0, 0

	for {
		result, err := client.Scan(ctx, &dynamodb.ScanInput{
			TableName:         aws.String(tableName),
			ExclusiveStartKey: startKey,
		})
		if err != nil {
			return nil, scanned, skipped, err
		}

		for _, item := range result.Items {
			record, ok := parseTrackingItem(item)
			if !ok {
				continue
			}
			scanned++
			if record.mediaType == "" {
				skipped++
				continue
			}

			groupKey := record.pk + "\x00" + record.mediaType + "\x00" + record.mediaID
			group, ok := groups[groupKey]
			if !ok {
				group = &trackingGroup{pk: record.pk, mediaID: record.mediaID, mediaType: record.mediaType}
				groups[groupKey] = group
			}
			group.items = append(group.items, record)
		}

		if len(result.LastEvaluatedKey) == 0 {
			return groups, scanned, skipped, nil
		}
		startKey = result.LastEvaluatedKey
	}
}

func parseTrackingItem(item map[string]types.AttributeValue) (trackingItem, bool) {
	pk := getStringAttr(item, "PK")
	sk := getStringAttr(item, "SK")
	if pk == "" || !strings.HasPrefix(sk, "TRACKING#") {
		return trackingItem{}, false
	}

	parts := strings.Split(sk, "#")
	var mediaType, mediaID string
	canonical := false
	switch len(parts) {
	case 2:
		mediaID = parts[1]
		mediaType = getStringAttr(item, "mediaType")
	case 3:
		mediaType = parts[1]
		mediaID = parts[2]
		canonical = true
	default:
		return trackingItem{}, false
	}
	if mediaID == "" {
		return trackingItem{}, false
	}
	if storedMediaID := getStringAttr(item, "mediaId"); storedMediaID != "" && storedMediaID != mediaID {
		return trackingItem{}, false
	}
	if storedMediaType := getStringAttr(item, "mediaType"); storedMediaType != "" && storedMediaType != mediaType {
		return trackingItem{}, false
	}

	lastUpdated, _ := time.Parse(time.RFC3339Nano, getStringAttr(item, "lastUpdated"))
	return trackingItem{
		item:        item,
		pk:          pk,
		sk:          sk,
		mediaID:     mediaID,
		mediaType:   mediaType,
		lastUpdated: lastUpdated,
		canonical:   canonical,
	}, true
}

func migrationActions(group *trackingGroup, tableName string) []types.TransactWriteItem {
	if len(group.items) == 0 {
		return nil
	}

	winner := group.items[0]
	for _, candidate := range group.items[1:] {
		if candidate.lastUpdated.After(winner.lastUpdated) ||
			(candidate.lastUpdated.Equal(winner.lastUpdated) && candidate.canonical && !winner.canonical) {
			winner = candidate
		}
	}

	canonicalSK := fmt.Sprintf("TRACKING#%s#%s", group.mediaType, group.mediaID)
	actions := make([]types.TransactWriteItem, 0, len(group.items)+1)
	if winner.sk != canonicalSK {
		canonicalItem := copyItem(winner.item)
		canonicalItem["SK"] = &types.AttributeValueMemberS{Value: canonicalSK}
		canonicalItem["mediaId"] = &types.AttributeValueMemberS{Value: group.mediaID}
		canonicalItem["mediaType"] = &types.AttributeValueMemberS{Value: group.mediaType}
		actions = append(actions, types.TransactWriteItem{
			Put: &types.Put{TableName: aws.String(tableName), Item: canonicalItem},
		})
	}

	for _, item := range group.items {
		if item.sk == canonicalSK {
			continue
		}
		actions = append(actions, types.TransactWriteItem{
			Delete: &types.Delete{
				TableName: aws.String(tableName),
				Key: map[string]types.AttributeValue{
					"PK": &types.AttributeValueMemberS{Value: item.pk},
					"SK": &types.AttributeValueMemberS{Value: item.sk},
				},
			},
		})
	}
	return actions
}

func getStringAttr(item map[string]types.AttributeValue, key string) string {
	if attr, ok := item[key]; ok {
		if s, ok := attr.(*types.AttributeValueMemberS); ok {
			return s.Value
		}
	}
	return ""
}

func copyItem(item map[string]types.AttributeValue) map[string]types.AttributeValue {
	copied := make(map[string]types.AttributeValue, len(item)+2)
	for key, value := range item {
		copied[key] = value
	}
	return copied
}
