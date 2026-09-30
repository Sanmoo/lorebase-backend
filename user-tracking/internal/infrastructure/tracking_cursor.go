package infrastructure

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// sortByRating is the ordering served by the rating index.
const sortByRating = "rating"

// trackingCursorScope is the query a continuation token belongs to: the filters
// that produced it plus the index key attributes the query resumes from. A token
// is only accepted by the query that produced it, so a token from another user,
// status, media type or ordering is rejected instead of silently resuming the
// wrong window.
type trackingCursorScope struct {
	userId        string
	status        string
	mediaType     string
	sortBy        string
	keyAttributes []string
}

// trackingCursorToken is the on-the-wire form of a continuation token. The scope
// travels inside the token, so the token stays opaque to clients and no
// pagination state is kept on the server.
type trackingCursorToken struct {
	UserId    string            `json:"userId"`
	Status    string            `json:"status"`
	MediaType string            `json:"mediaType"`
	SortBy    string            `json:"sortBy"`
	Key       map[string]string `json:"key"`
}

var marshalTrackingCursorJSON = json.Marshal

// encodeTrackingCursor turns DynamoDB's continuation key into an opaque token.
// An empty key means the list is exhausted, which produces no token.
func encodeTrackingCursor(scope trackingCursorScope, key map[string]types.AttributeValue) (string, error) {
	if len(key) == 0 {
		return "", nil
	}
	plain := make(map[string]string, len(key))
	for name, value := range key {
		if s, ok := value.(*types.AttributeValueMemberS); ok {
			plain[name] = s.Value
		}
	}
	raw, err := marshalTrackingCursorJSON(trackingCursorToken{
		UserId:    scope.userId,
		Status:    scope.status,
		MediaType: scope.mediaType,
		SortBy:    scope.sortBy,
		Key:       plain,
	})
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// decodeTrackingCursor turns a token back into the DynamoDB continuation key.
// An empty token means "start at the beginning". Anything that is not a complete
// token for this scope is an error, never a silently different window.
func decodeTrackingCursor(cursor string, scope trackingCursorScope) (map[string]types.AttributeValue, error) {
	if cursor == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, err
	}
	var token trackingCursorToken
	if err := json.Unmarshal(raw, &token); err != nil {
		return nil, err
	}
	if token.UserId != scope.userId || token.Status != scope.status || token.MediaType != scope.mediaType || token.SortBy != scope.sortBy {
		return nil, fmt.Errorf("cursor does not belong to this query")
	}
	if len(token.Key) == 0 {
		return nil, fmt.Errorf("cursor is missing its continuation key")
	}
	for _, name := range scope.keyAttributes {
		if token.Key[name] == "" {
			return nil, fmt.Errorf("cursor is missing %s", name)
		}
	}
	key := make(map[string]types.AttributeValue, len(token.Key))
	for name, value := range token.Key {
		key[name] = &types.AttributeValueMemberS{Value: value}
	}
	return key, nil
}
