package infrastructure

import (
	"encoding/base64"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seriesStatusScope() trackingCursorScope {
	return trackingCursorScope{
		userId:        "u1",
		status:        "WATCHING",
		mediaType:     "SERIES",
		sortBy:        "",
		keyAttributes: []string{"PK", "SK", "GSI2PK", "GSI2SK"},
	}
}

func seriesStatusKey() map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK":     &types.AttributeValueMemberS{Value: "USER#u1"},
		"SK":     &types.AttributeValueMemberS{Value: "TRACKING#s9"},
		"GSI2PK": &types.AttributeValueMemberS{Value: "STATUS#WATCHING"},
		"GSI2SK": &types.AttributeValueMemberS{Value: "MEDIA_TYPE#SERIES#USER#u1#MEDIA#s9"},
	}
}

func TestTrackingCursor_RoundTrip(t *testing.T) {
	scope := seriesStatusScope()
	key := seriesStatusKey()

	token, err := encodeTrackingCursor(scope, key)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	decoded, err := decodeTrackingCursor(token, scope)
	require.NoError(t, err)
	assert.Equal(t, key, decoded)
}

func TestTrackingCursor_EncodeEmptyKeyProducesNoToken(t *testing.T) {
	token, err := encodeTrackingCursor(seriesStatusScope(), nil)
	require.NoError(t, err)
	assert.Empty(t, token)
}

func TestTrackingCursor_DecodeEmptyTokenStartsAtBeginning(t *testing.T) {
	key, err := decodeTrackingCursor("", seriesStatusScope())
	require.NoError(t, err)
	assert.Nil(t, key)
}

func TestTrackingCursor_EncodeError(t *testing.T) {
	previous := marshalTrackingCursorJSON
	marshalTrackingCursorJSON = func(any) ([]byte, error) { return nil, errors.New("marshal failed") }
	defer func() { marshalTrackingCursorJSON = previous }()

	token, err := encodeTrackingCursor(seriesStatusScope(), seriesStatusKey())
	require.Error(t, err)
	assert.Empty(t, token)
}

func TestTrackingCursor_DecodeRejectsForeignContext(t *testing.T) {
	key := seriesStatusKey()
	for name, scope := range map[string]trackingCursorScope{
		"another user":       {userId: "other", status: "WATCHING", mediaType: "SERIES", keyAttributes: []string{"PK", "SK", "GSI2PK", "GSI2SK"}},
		"another status":     {userId: "u1", status: "COMPLETED", mediaType: "SERIES", keyAttributes: []string{"PK", "SK", "GSI2PK", "GSI2SK"}},
		"another media type": {userId: "u1", status: "WATCHING", mediaType: "MOVIE", keyAttributes: []string{"PK", "SK", "GSI2PK", "GSI2SK"}},
		"another ordering":   {userId: "u1", status: "WATCHING", mediaType: "SERIES", sortBy: "rating", keyAttributes: []string{"PK", "SK", "GSI4PK", "GSI4SK"}},
		"no filters":         {userId: "u1", keyAttributes: []string{"PK", "SK"}},
	} {
		t.Run(name, func(t *testing.T) {
			token, err := encodeTrackingCursor(seriesStatusScope(), key)
			require.NoError(t, err)

			decoded, err := decodeTrackingCursor(token, scope)
			require.Error(t, err)
			assert.Nil(t, decoded)
		})
	}
}

func TestTrackingCursor_DecodeRejectsMalformedToken(t *testing.T) {
	scope := seriesStatusScope()
	incompleteKey, err := encodeTrackingCursor(scope, map[string]types.AttributeValue{"PK": &types.AttributeValueMemberS{Value: "USER#u1"}})
	require.NoError(t, err)
	emptyValue, err := encodeTrackingCursor(scope, map[string]types.AttributeValue{
		"PK":     &types.AttributeValueMemberS{Value: "USER#u1"},
		"SK":     &types.AttributeValueMemberS{Value: "TRACKING#s9"},
		"GSI2PK": &types.AttributeValueMemberS{Value: "STATUS#WATCHING"},
		"GSI2SK": &types.AttributeValueMemberS{Value: ""},
	})
	require.NoError(t, err)

	for name, token := range map[string]string{
		"not base64":     "!!!!",
		"not json":       base64.RawURLEncoding.EncodeToString([]byte("nope")),
		"no key":         tokenWithoutKey(t, scope),
		"incomplete key": incompleteKey,
		"empty value":    emptyValue,
	} {
		t.Run(name, func(t *testing.T) {
			decoded, err := decodeTrackingCursor(token, scope)
			require.Error(t, err)
			assert.Nil(t, decoded)
		})
	}
}

func tokenWithoutKey(t *testing.T, scope trackingCursorScope) string {
	t.Helper()
	previous := marshalTrackingCursorJSON
	marshalTrackingCursorJSON = func(any) ([]byte, error) {
		return []byte(`{"userId":"u1","status":"WATCHING","mediaType":"SERIES","sortBy":"","key":{}}`), nil
	}
	defer func() { marshalTrackingCursorJSON = previous }()

	token, err := encodeTrackingCursor(scope, seriesStatusKey())
	require.NoError(t, err)
	return token
}
