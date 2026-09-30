package infrastructure

import (
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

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

// encodeTrackingCursor turns DynamoDB's continuation key into an opaque token.
// An empty key means the list is exhausted, which produces no token.
func encodeTrackingCursor(scope trackingCursorScope, key map[string]types.AttributeValue) (string, error) {
	if len(key) == 0 {
		return "", nil
	}
	return encodeCursorToken(trackingCursorToken{
		UserId:    scope.userId,
		Status:    scope.status,
		MediaType: scope.mediaType,
		SortBy:    scope.sortBy,
		Key:       plainCursorKey(key),
	})
}

// decodeTrackingCursor turns a token back into the DynamoDB continuation key.
// An empty token means "start at the beginning". Anything that is not a complete
// token for this scope is an error, never a silently different window.
//
// The token is not signed: it only has to be coherent, not trusted. Isolation
// comes from the query itself, whose key condition pins the user (and media type
// where applicable), so a forged token cannot widen the result to another user.
func decodeTrackingCursor(cursor string, scope trackingCursorScope) (map[string]types.AttributeValue, error) {
	if cursor == "" {
		return nil, nil
	}
	var token trackingCursorToken
	if err := decodeCursorToken(cursor, &token); err != nil {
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
	return cursorKeyFromPlain(token.Key), nil
}

// ratingCursorScope is the scope of a rating-ordered list.
func ratingCursorScope(userId valueobject.UserId, status domain.TrackingStatus, mediaType valueobject.MediaType) trackingCursorScope {
	return trackingCursorScope{
		userId:        userId.String(),
		status:        string(status),
		mediaType:     mediaType.String(),
		sortBy:        ports.SortByRating,
		keyAttributes: []string{"PK", "SK", "GSI4PK", "GSI4SK"},
	}
}
