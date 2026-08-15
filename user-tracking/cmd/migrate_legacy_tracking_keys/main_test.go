package main

import (
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func migrationItem(pk, sk, mediaID, mediaType, status, lastUpdated string) trackingItem {
	return trackingItem{
		item: map[string]types.AttributeValue{
			"PK":          &types.AttributeValueMemberS{Value: pk},
			"SK":          &types.AttributeValueMemberS{Value: sk},
			"mediaId":     &types.AttributeValueMemberS{Value: mediaID},
			"mediaType":   &types.AttributeValueMemberS{Value: mediaType},
			"status":      &types.AttributeValueMemberS{Value: status},
			"lastUpdated": &types.AttributeValueMemberS{Value: lastUpdated},
		},
		pk:          pk,
		sk:          sk,
		mediaID:     mediaID,
		mediaType:   mediaType,
		lastUpdated: mustParseMigrationTime(lastUpdated),
		canonical:   sk == "TRACKING#"+mediaType+"#"+mediaID,
	}
}

func mustParseMigrationTime(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		panic(err)
	}
	return parsed
}

func TestParseTrackingItem_LegacyAndCanonicalKeys(t *testing.T) {
	legacy := map[string]types.AttributeValue{
		"PK":        &types.AttributeValueMemberS{Value: "USER#u1"},
		"SK":        &types.AttributeValueMemberS{Value: "TRACKING#220102"},
		"mediaId":   &types.AttributeValueMemberS{Value: "220102"},
		"mediaType": &types.AttributeValueMemberS{Value: "SERIES"},
	}
	canonical := map[string]types.AttributeValue{
		"PK":        &types.AttributeValueMemberS{Value: "USER#u1"},
		"SK":        &types.AttributeValueMemberS{Value: "TRACKING#SERIES#220102"},
		"mediaId":   &types.AttributeValueMemberS{Value: "220102"},
		"mediaType": &types.AttributeValueMemberS{Value: "SERIES"},
	}

	legacyRecord, ok := parseTrackingItem(legacy)
	require.True(t, ok)
	assert.False(t, legacyRecord.canonical)
	assert.Equal(t, "SERIES", legacyRecord.mediaType)

	canonicalRecord, ok := parseTrackingItem(canonical)
	require.True(t, ok)
	assert.True(t, canonicalRecord.canonical)
	assert.Equal(t, "220102", canonicalRecord.mediaID)
}

func TestParseTrackingItem_LegacyWithoutMediaTypeIsReportedAsSkippable(t *testing.T) {
	item := map[string]types.AttributeValue{
		"PK":      &types.AttributeValueMemberS{Value: "USER#u1"},
		"SK":      &types.AttributeValueMemberS{Value: "TRACKING#220102"},
		"mediaId": &types.AttributeValueMemberS{Value: "220102"},
	}

	record, ok := parseTrackingItem(item)
	require.True(t, ok)
	assert.Empty(t, record.mediaType)
}

func TestMigrationActions_LegacyOnlyCopiesToCanonicalAndDeletesLegacy(t *testing.T) {
	legacy := migrationItem("USER#u1", "TRACKING#220102", "220102", "SERIES", "WATCHING", "2026-05-31T19:23:30.128766361Z")
	group := &trackingGroup{pk: "USER#u1", mediaID: "220102", mediaType: "SERIES", items: []trackingItem{legacy}}

	actions := migrationActions(group, "user-tracking-dev")

	require.Len(t, actions, 2)
	require.NotNil(t, actions[0].Put)
	assert.Equal(t, "user-tracking-dev", *actions[0].Put.TableName)
	assert.Equal(t, "TRACKING#SERIES#220102", actions[0].Put.Item["SK"].(*types.AttributeValueMemberS).Value)
	require.NotNil(t, actions[1].Delete)
	assert.Equal(t, "TRACKING#220102", actions[1].Delete.Key["SK"].(*types.AttributeValueMemberS).Value)
}

func TestMigrationActions_CanonicalWinsWhenItIsNewer(t *testing.T) {
	legacy := migrationItem("USER#u1", "TRACKING#220102", "220102", "SERIES", "WATCHING", "2026-05-31T19:23:30.128766361Z")
	canonical := migrationItem("USER#u1", "TRACKING#SERIES#220102", "220102", "SERIES", "COMPLETED", "2026-08-15T20:06:05.547033574Z")
	group := &trackingGroup{pk: "USER#u1", mediaID: "220102", mediaType: "SERIES", items: []trackingItem{legacy, canonical}}

	actions := migrationActions(group, "user-tracking-dev")

	require.Len(t, actions, 1)
	require.NotNil(t, actions[0].Delete)
	assert.Equal(t, "TRACKING#220102", actions[0].Delete.Key["SK"].(*types.AttributeValueMemberS).Value)
}

func TestMigrationActions_LegacyWinsWhenItIsNewer(t *testing.T) {
	canonical := migrationItem("USER#u1", "TRACKING#SERIES#220102", "220102", "SERIES", "WATCHING", "2026-05-31T19:23:30.128766361Z")
	legacy := migrationItem("USER#u1", "TRACKING#220102", "220102", "SERIES", "COMPLETED", "2026-08-15T20:06:05.547033574Z")
	group := &trackingGroup{pk: "USER#u1", mediaID: "220102", mediaType: "SERIES", items: []trackingItem{canonical, legacy}}

	actions := migrationActions(group, "user-tracking-dev")

	require.Len(t, actions, 2)
	require.NotNil(t, actions[0].Put)
	assert.Equal(t, "COMPLETED", actions[0].Put.Item["status"].(*types.AttributeValueMemberS).Value)
	assert.Equal(t, "TRACKING#SERIES#220102", actions[0].Put.Item["SK"].(*types.AttributeValueMemberS).Value)
	require.NotNil(t, actions[1].Delete)
	assert.Equal(t, "TRACKING#220102", actions[1].Delete.Key["SK"].(*types.AttributeValueMemberS).Value)
}

func TestMigrationActions_CanonicalOnlyIsUnchanged(t *testing.T) {
	canonical := migrationItem("USER#u1", "TRACKING#SERIES#220102", "220102", "SERIES", "COMPLETED", "2026-08-15T20:06:05.547033574Z")
	group := &trackingGroup{pk: "USER#u1", mediaID: "220102", mediaType: "SERIES", items: []trackingItem{canonical}}

	assert.Empty(t, migrationActions(group, "user-tracking-dev"))
}
