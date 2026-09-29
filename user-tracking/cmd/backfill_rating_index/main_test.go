package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/require"
)

type fakeDynamo struct {
	pages     []*dynamodb.ScanOutput
	updates   []*dynamodb.UpdateItemInput
	scanErr   error
	updateErr error
	starts    []map[string]types.AttributeValue
}

func (f *fakeDynamo) Scan(ctx context.Context, in *dynamodb.ScanInput, opts ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error) {
	f.starts = append(f.starts, in.ExclusiveStartKey)
	if f.scanErr != nil {
		return nil, f.scanErr
	}
	out := f.pages[0]
	f.pages = f.pages[1:]
	return out, nil
}
func (f *fakeDynamo) UpdateItem(ctx context.Context, in *dynamodb.UpdateItemInput, opts ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
	f.updates = append(f.updates, in)
	return &dynamodb.UpdateItemOutput{}, f.updateErr
}
func trackingItem() map[string]types.AttributeValue {
	item := map[string]types.AttributeValue{}
	for k, v := range map[string]string{"PK": "USER#u", "SK": "TRACKING#SERIES#a", "userId": "u", "mediaId": "a", "mediaType": "SERIES", "status": "COMPLETED"} {
		item[k] = &types.AttributeValueMemberS{Value: v}
	}
	item["rating"] = &types.AttributeValueMemberN{Value: "9"}
	return item
}

func TestBackfillErrors(t *testing.T) {
	for _, mode := range []string{"scan", "conflict", "invalid rating", "invalid type", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			item := trackingItem()
			client := &fakeDynamo{pages: []*dynamodb.ScanOutput{{Items: []map[string]types.AttributeValue{item}}}}
			switch mode {
			case "scan":
				client.scanErr = errors.New("scan unavailable")
			case "conflict":
				client.updateErr = &types.ConditionalCheckFailedException{}
			case "invalid rating":
				item["rating"] = &types.AttributeValueMemberN{Value: "11"}
			case "invalid type":
				item["mediaType"] = &types.AttributeValueMemberS{Value: "unknown"}
			case "malformed":
				item["rating"] = &types.AttributeValueMemberS{Value: "bad"}
			}
			require.Error(t, run(context.Background(), client, "tracking", false, io.Discard))
		})
	}
}

func TestExecute(t *testing.T) {
	require.ErrorContains(t, execute(context.Background(), func(string) string { return "" }, io.Discard), "TABLE_NAME")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "DynamoDB_20120810.Scan", r.Header.Get("X-Amz-Target"))
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		_, _ = w.Write([]byte(`{"Items":[]}`))
	}))
	defer server.Close()
	env := map[string]string{"TABLE_NAME": "tracking", "DYNAMODB_ENDPOINT": server.URL, "DRY_RUN": "true"}
	var out bytes.Buffer
	require.NoError(t, execute(context.Background(), func(key string) string { return env[key] }, &out))
	require.Contains(t, out.String(), "dryRun=true scanned=0 changed=0 unchanged=0")
}

func TestBackfill(t *testing.T) {
	for _, mode := range []string{"missing", "divergent", "unchanged", "dry-run", "unrated"} {
		t.Run(mode, func(t *testing.T) {
			item := trackingItem()
			if mode == "divergent" {
				item["GSI4PK"] = &types.AttributeValueMemberS{Value: "old"}
			}
			if mode == "unchanged" {
				item["GSI4PK"] = &types.AttributeValueMemberS{Value: "STATUS#COMPLETED"}
				item["GSI4SK"] = &types.AttributeValueMemberS{Value: "MEDIA_TYPE#SERIES#USER#u#RATING#02#MEDIA#a"}
			}
			if mode == "unrated" {
				delete(item, "rating")
			}
			client := &fakeDynamo{pages: []*dynamodb.ScanOutput{
				{Items: []map[string]types.AttributeValue{{"SK": &types.AttributeValueMemberS{Value: "SUMMARY"}}}, LastEvaluatedKey: map[string]types.AttributeValue{"PK": &types.AttributeValueMemberS{Value: "next"}}},
				{Items: []map[string]types.AttributeValue{item}},
			}}
			err := run(context.Background(), client, "tracking", mode == "dry-run", io.Discard)
			require.NoError(t, err)
			require.Len(t, client.starts, 2)
			require.NotEmpty(t, client.starts[1])
			if mode == "unchanged" || mode == "dry-run" {
				require.Empty(t, client.updates)
				return
			}
			require.Len(t, client.updates, 1)
			update := client.updates[0]
			require.Equal(t, "tracking", *update.TableName)
			require.Equal(t, item["PK"], update.Key["PK"])
			require.Equal(t, "SET GSI4PK = :pk, GSI4SK = :sk", *update.UpdateExpression)
			require.Equal(t, &types.AttributeValueMemberS{Value: "STATUS#COMPLETED"}, update.ExpressionAttributeValues[":pk"])
			expected := "MEDIA_TYPE#SERIES#USER#u#RATING#02#MEDIA#a"
			if mode == "unrated" {
				expected = "MEDIA_TYPE#SERIES#USER#u#RATING#11#MEDIA#a"
				require.Contains(t, *update.ConditionExpression, "attribute_not_exists(#rating)")
			} else {
				require.Contains(t, *update.ConditionExpression, "#rating = :rating")
				require.Equal(t, item["rating"], update.ExpressionAttributeValues[":rating"])
			}
			require.Equal(t, &types.AttributeValueMemberS{Value: expected}, update.ExpressionAttributeValues[":sk"])
			require.Contains(t, *update.ConditionExpression, "attribute_exists(PK)")
			require.Contains(t, *update.ConditionExpression, "#status = :status")
		})
	}
}
