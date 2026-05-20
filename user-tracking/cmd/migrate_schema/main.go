package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Converte itens do schema antigo para o novo schema media-agnostic and
// backfills the public-user-updated-index keys (GSI3PK/GSI3SK) for existing
// tracking records.
//
// Command:
//   TABLE_NAME=user-tracking-local DYNAMODB_ENDPOINT=http://localhost:8000 \
//   AWS_REGION=us-east-1 go run ./cmd/migrate_schema
//
// Antigo                           → Novo
// ─────────────────────────────────────────────────────
// seriesId                         → mediaId
// seriesRating                     → rating
// seriesReview                     → review
// (ausente)                        → mediaType = "SERIES"
// GSI1PK: SERIES#<id>              → MEDIA#<id>
// GSI2SK: USER#<uid>#SERIES#<id>   → MEDIA_TYPE#SERIES#USER#<uid>#MEDIA#<id>
// (ausente)                        → GSI3PK/GSI3SK for public-user-updated-index

func main() {
	ctx := context.Background()

	tableName := os.Getenv("TABLE_NAME")
	if tableName == "" {
		fmt.Fprintln(os.Stderr, "TABLE_NAME env var required")
		os.Exit(1)
	}

	awsRegion := os.Getenv("AWS_REGION")
	if awsRegion == "" {
		awsRegion = "us-east-1"
	}

	dryRun := os.Getenv("DRY_RUN") == "1" || os.Getenv("DRY_RUN") == "true"

	cfgOpts := []func(*config.LoadOptions) error{
		config.WithRegion(awsRegion),
	}

	if dynamoEndpoint := os.Getenv("DYNAMODB_ENDPOINT"); dynamoEndpoint != "" {
		cfgOpts = append(cfgOpts,
			config.WithEndpointResolverWithOptions(
				aws.EndpointResolverWithOptionsFunc(
					func(service, region string, options ...interface{}) (aws.Endpoint, error) {
						return aws.Endpoint{
							URL:           dynamoEndpoint,
							SigningRegion: awsRegion,
						}, nil
					},
				),
			),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
				"dummy", "dummy", "dummy",
			)),
		)
		fmt.Printf("Using local DynamoDB endpoint: %s\n", dynamoEndpoint)
	}

	cfg, err := config.LoadDefaultConfig(ctx, cfgOpts...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load AWS config: %v\n", err)
		os.Exit(1)
	}

	client := dynamodb.NewFromConfig(cfg)

	fmt.Printf("Scanning table %q in %s...\n", tableName, awsRegion)

	var migrated, skipped, total int

	var exclusiveStartKey map[string]types.AttributeValue

	for {
		result, err := client.Scan(ctx, &dynamodb.ScanInput{
			TableName:         aws.String(tableName),
			ExclusiveStartKey: exclusiveStartKey,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "scan failed: %v\n", err)
			os.Exit(1)
		}

		for _, item := range result.Items {
			total++

			// Existing media-agnostic records may still need the sparse public list GSI.
			if _, hasMediaId := item["mediaId"]; hasMediaId {
				if needsPublicGSIBackfill(item) {
					if dryRun {
						fmt.Printf("[DRY RUN] backfill GSI3: mediaId=%s userId=%s\n", getStringAttr(item, "mediaId"), getStringAttr(item, "userId"))
						migrated++
						continue
					}
					newItem := copyItem(item)
					setPublicGSI(newItem, getStringAttr(item, "userId"), getStringAttr(item, "mediaId"), getStringAttr(item, "lastUpdated"))
					if _, err := client.PutItem(ctx, &dynamodb.PutItemInput{TableName: aws.String(tableName), Item: newItem}); err != nil {
						fmt.Fprintf(os.Stderr, "putItem failed for mediaId=%s: %v\n", getStringAttr(item, "mediaId"), err)
						continue
					}
					migrated++
					fmt.Printf("Backfilled GSI3: mediaId=%-12s userId=%s\n", getStringAttr(item, "mediaId"), getStringAttr(item, "userId"))
					time.Sleep(50 * time.Millisecond)
					continue
				}
				skipped++
				continue
			}

			// Só migra itens que têm o atributo antigo seriesId
			seriesIdAttr, hasSeriesId := item["seriesId"]
			if !hasSeriesId {
				skipped++
				continue
			}
			seriesId := seriesIdAttr.(*types.AttributeValueMemberS).Value

			// Extrai userId para recompor GSIs
			var userId string
			if uidAttr, ok := item["userId"]; ok {
				userId = uidAttr.(*types.AttributeValueMemberS).Value
			}

			// Constrói o novo item copiando todos os atributos
			newItem := make(map[string]types.AttributeValue)

			for key, val := range item {
				switch key {
				case "seriesId":
					// renomeia para mediaId
					newItem["mediaId"] = val
				case "seriesRating":
					// renomeia para rating
					newItem["rating"] = val
				case "seriesReview":
					// renomeia para review
					newItem["review"] = val
				case "GSI1PK":
					// atualiza formato: SERIES#<id> → MEDIA#<id>
					newItem["GSI1PK"] = &types.AttributeValueMemberS{
						Value: fmt.Sprintf("MEDIA#%s", seriesId),
					}
				case "GSI2SK":
					// atualiza formato: USER#<uid>#SERIES#<id> → MEDIA_TYPE#SERIES#USER#<uid>#MEDIA#<id>
					newItem["GSI2SK"] = &types.AttributeValueMemberS{
						Value: fmt.Sprintf("MEDIA_TYPE#SERIES#USER#%s#MEDIA#%s", userId, seriesId),
					}
				default:
					// mantém os demais atributos
					newItem[key] = val
				}
			}

			// Adiciona mediaType (não existia no schema antigo)
			newItem["mediaType"] = &types.AttributeValueMemberS{Value: "SERIES"}
			setPublicGSI(newItem, userId, seriesId, getStringAttr(item, "lastUpdated"))

			if dryRun {
				fmt.Printf("[DRY RUN] migraria item: mediaId=%s userId=%s status=%s\n",
					seriesId, userId, getStringAttr(item, "status"))
				migrated++
				continue
			}

			_, err := client.PutItem(ctx, &dynamodb.PutItemInput{
				TableName: aws.String(tableName),
				Item:      newItem,
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "putItem failed for mediaId=%s: %v\n", seriesId, err)
				continue
			}
			migrated++
			fmt.Printf("Migrated: mediaId=%-12s userId=%s\n", seriesId, userId)
			time.Sleep(50 * time.Millisecond) // avoid ProvisionedThroughputExceeded
		}

		if result.LastEvaluatedKey == nil {
			break
		}
		exclusiveStartKey = result.LastEvaluatedKey
	}

	fmt.Printf("\nDone. Total=%d Migrated=%d Skipped=%d\n", total, migrated, skipped)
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
	newItem := make(map[string]types.AttributeValue, len(item)+2)
	for k, v := range item {
		newItem[k] = v
	}
	return newItem
}

func needsPublicGSIBackfill(item map[string]types.AttributeValue) bool {
	return getStringAttr(item, "userId") != "" && getStringAttr(item, "mediaId") != "" && getStringAttr(item, "lastUpdated") != "" && (getStringAttr(item, "GSI3PK") == "" || getStringAttr(item, "GSI3SK") == "")
}

func setPublicGSI(item map[string]types.AttributeValue, userId, mediaId, lastUpdated string) {
	if userId == "" || mediaId == "" || lastUpdated == "" {
		return
	}
	item["GSI3PK"] = &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId)}
	item["GSI3SK"] = &types.AttributeValueMemberS{Value: fmt.Sprintf("UPDATED#%s#MEDIA#%s", lastUpdated, mediaId)}
}
