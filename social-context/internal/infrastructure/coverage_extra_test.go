package infrastructure

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

func TestMediaCatalogClient_BatchGetMediaBranches(t *testing.T) {
	t.Run("empty refs and missing URLs return empty map", func(t *testing.T) {
		client := NewMediaCatalogClient(sharedaws.NewLambdaClientWithHTTP(http.DefaultClient, false), "", "")
		out, err := client.BatchGetMedia(context.Background(), []ports.MediaReference{{MediaId: "", MediaType: "MOVIE"}, {MediaId: "m1", MediaType: "BOOK"}})
		if err != nil {
			t.Fatalf("BatchGetMedia returned error: %v", err)
		}
		if len(out) != 0 {
			t.Fatalf("expected empty output, got %#v", out)
		}
	})
	t.Run("deduplicates ids case insensitively", func(t *testing.T) {
		series := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := r.URL.Query().Get("ids"); got != "s1" {
				t.Fatalf("expected deduplicated ids, got %q", got)
			}
			_, _ = w.Write([]byte(`{"series":[{"seriesId":"s1","title":"S","posterPath":"/s.jpg"}]}`))
		}))
		defer series.Close()
		client := NewMediaCatalogClient(sharedaws.NewLambdaClientWithHTTP(series.Client(), false), series.URL, "")
		out, err := client.BatchGetMedia(context.Background(), []ports.MediaReference{{MediaId: "s1", MediaType: "series"}, {MediaId: "s1", MediaType: "SERIES"}})
		if err != nil {
			t.Fatalf("BatchGetMedia returned error: %v", err)
		}
		if out[ports.MediaKey("SERIES", "s1")].Title != "S" {
			t.Fatalf("unexpected output: %#v", out)
		}
	})
	t.Run("series invoke error", func(t *testing.T) {
		series := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "down", http.StatusInternalServerError) }))
		defer series.Close()
		client := NewMediaCatalogClient(sharedaws.NewLambdaClientWithHTTP(series.Client(), false), series.URL, "")
		_, err := client.BatchGetMedia(context.Background(), []ports.MediaReference{{MediaId: "s1", MediaType: "SERIES"}})
		if err == nil || !strings.Contains(err.Error(), "failed to batch get series") {
			t.Fatalf("expected series error, got %v", err)
		}
	})
	t.Run("movie invoke error", func(t *testing.T) {
		movies := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "down", http.StatusInternalServerError) }))
		defer movies.Close()
		client := NewMediaCatalogClient(sharedaws.NewLambdaClientWithHTTP(movies.Client(), false), "", movies.URL)
		_, err := client.BatchGetMedia(context.Background(), []ports.MediaReference{{MediaId: "m1", MediaType: "MOVIE"}})
		if err == nil || !strings.Contains(err.Error(), "failed to batch get movies") {
			t.Fatalf("expected movie error, got %v", err)
		}
	})
	for _, tc := range []struct {
		name      string
		mediaType string
		body      string
		wantErr   string
	}{
		{name: "series malformed json", mediaType: "SERIES", body: `{`, wantErr: "failed to parse series batch"},
		{name: "movie malformed json", mediaType: "MOVIE", body: `{`, wantErr: "failed to parse movie batch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(tc.body)) }))
			defer ts.Close()
			seriesURL, movieURL := "", ""
			if tc.mediaType == "SERIES" {
				seriesURL = ts.URL
			} else {
				movieURL = ts.URL
			}
			client := NewMediaCatalogClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), seriesURL, movieURL)
			_, err := client.BatchGetMedia(context.Background(), []ports.MediaReference{{MediaId: "id1", MediaType: tc.mediaType}})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected %q error, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestSocialDynamoRepository_ListActivityByUserBranches(t *testing.T) {
	userId := valueobject.NewUserId("user1")
	t.Run("extra item cursor encode error", func(t *testing.T) {
		item := map[string]types.AttributeValue{
			"PK":        &types.AttributeValueMemberS{Value: "USER#user1"},
			"SK":        &types.AttributeValueMemberS{Value: "EVENT#1#e1"},
			"GSI2PK":    &types.AttributeValueMemberS{Value: "ACTIVITY_USER#user1"},
			"eventId":   &types.AttributeValueMemberS{Value: "e1"},
			"userId":    &types.AttributeValueMemberS{Value: "user1"},
			"mediaId":   &types.AttributeValueMemberS{Value: "m1"},
			"mediaType": &types.AttributeValueMemberS{Value: "MOVIE"},
			"createdAt": &types.AttributeValueMemberS{Value: "2026-05-20T00:00:00Z"},
		}
		repo := &SocialDynamoRepository{tableName: "test", client: &mockDynamoDB{queryFn: func(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			return &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{item, item}}, nil
		}}}
		_, err := repo.ListActivityByUser(context.Background(), userId, 1, "")
		if err == nil || !strings.Contains(err.Error(), "missing GSI2SK") {
			t.Fatalf("expected cursor encode error, got %v", err)
		}
	})
	t.Run("default limit query error", func(t *testing.T) {
		repo := &SocialDynamoRepository{tableName: "test", client: &mockDynamoDB{queryFn: func(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			if params.Limit == nil || *params.Limit != 21 {
				t.Fatalf("expected query limit 21, got %#v", params.Limit)
			}
			return nil, errors.New("query failed")
		}}}
		_, err := repo.ListActivityByUser(context.Background(), userId, 0, "")
		if err == nil || !strings.Contains(err.Error(), "query failed") {
			t.Fatalf("expected query error, got %v", err)
		}
	})
	t.Run("invalid item is skipped", func(t *testing.T) {
		valid, err := attributevalue.MarshalMap(activityEventRecord{PK: "USER#user1", SK: "EVENT#1#e1", EventId: "e1", UserId: "user1", ActivityType: "RATED", MediaId: "m1", MediaType: "MOVIE", MediaTitle: "Movie"})
		if err != nil {
			t.Fatalf("marshal valid item: %v", err)
		}
		invalid := map[string]types.AttributeValue{"createdAt": &types.AttributeValueMemberBOOL{Value: true}}
		repo := &SocialDynamoRepository{tableName: "test", client: &mockDynamoDB{queryFn: func(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			return &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{invalid, valid}}, nil
		}}}
		page, err := repo.ListActivityByUser(context.Background(), userId, 1, "")
		if err != nil {
			t.Fatalf("ListActivityByUser returned error: %v", err)
		}
		if len(page.Items) != 1 || page.Items[0].EventId.String() != "e1" {
			t.Fatalf("expected only valid item, got %#v", page.Items)
		}
	})
}

func TestEncodeActivityCursor_MissingComponent(t *testing.T) {
	empty, err := encodeActivityCursor(nil)
	if err != nil || empty != "" {
		t.Fatalf("expected empty nil cursor, got cursor=%q err=%v", empty, err)
	}
	key := map[string]types.AttributeValue{
		"PK":     &types.AttributeValueMemberS{Value: "USER#user1"},
		"SK":     &types.AttributeValueMemberS{Value: "EVENT#1#e1"},
		"GSI2PK": &types.AttributeValueMemberS{Value: "ACTIVITY_USER#user1"},
	}
	cursor, err := encodeActivityCursor(key)
	if err == nil || !strings.Contains(err.Error(), "missing GSI2SK") {
		t.Fatalf("expected missing component error, got cursor=%q err=%v", cursor, err)
	}
}

func TestFollowCursorBranches(t *testing.T) {
	t.Run("follow page final empty and under limit", func(t *testing.T) {
		for _, rawItems := range [][]map[string]types.AttributeValue{nil, {followTestItem("u1", "u2")}} {
			page, err := followPageFromItems(rawItems, 2)
			if err != nil {
				t.Fatalf("followPageFromItems returned error: %v", err)
			}
			if page.HasMore || page.NextCursor != "" || len(page.Items) != len(rawItems) {
				t.Fatalf("unexpected final page for %#v: %#v", rawItems, page)
			}
		}
	})

	t.Run("follow page cursor encode error", func(t *testing.T) {
		badCursorItem := followTestItem("u1", "u2")
		delete(badCursorItem, "GSI1SK")
		_, err := followPageFromItems([]map[string]types.AttributeValue{badCursorItem, followTestItem("u1", "u3")}, 1)
		if err == nil || !strings.Contains(err.Error(), "missing GSI1SK") {
			t.Fatalf("expected cursor encode error, got %v", err)
		}
	})

	for _, tc := range []struct {
		name    string
		key     map[string]types.AttributeValue
		wantErr string
	}{
		{name: "empty key", key: map[string]types.AttributeValue{}, wantErr: "missing PK"},
		{name: "missing component", key: map[string]types.AttributeValue{"PK": &types.AttributeValueMemberS{Value: "USER#u1"}}, wantErr: "missing SK"},
		{name: "non-string component", key: map[string]types.AttributeValue{"PK": &types.AttributeValueMemberN{Value: "1"}}, wantErr: "PK must be a string"},
	} {
		t.Run("encode "+tc.name, func(t *testing.T) {
			cursor, err := encodeFollowCursor(tc.key)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected %q error, got cursor=%q err=%v", tc.wantErr, cursor, err)
			}
		})
	}

	for _, tc := range []struct {
		name    string
		plain   string
		wantErr string
	}{
		{name: "malformed JSON", plain: `{`, wantErr: "malformed JSON"},
		{name: "missing component", plain: `{"PK":"USER#u1"}`, wantErr: "missing SK"},
		{name: "non-string component", plain: `{"PK":1,"SK":"FOLLOWING#u2","GSI1PK":"FOLLOWED#u2","GSI1SK":"FOLLOWED_AT#t"}`, wantErr: "malformed JSON"},
	} {
		t.Run("decode "+tc.name, func(t *testing.T) {
			cursor := base64.RawURLEncoding.EncodeToString([]byte(tc.plain))
			key, err := decodeFollowCursor(cursor, "PK", "USER#u1", followCursorKeyComponents)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected %q error, got key=%#v err=%v", tc.wantErr, key, err)
			}
		})
	}
}

func TestUserTrackingClient_ListPublicTrackingBranches(t *testing.T) {
	t.Run("forwards optional query without bearer", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("mediaType") != "SERIES" || r.URL.Query().Get("cursor") != "abc" {
				t.Fatalf("unexpected query: %s", r.URL.RawQuery)
			}
			if r.Header.Get("Authorization") != "" || r.Header.Get("X-Forwarded-Authorization") != "" {
				t.Fatalf("unexpected auth headers: %#v", r.Header)
			}
			_, _ = w.Write([]byte(`{"items":[],"nextCursor":"","hasMore":false}`))
		}))
		defer ts.Close()
		client := NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
		out, err := client.ListPublicTracking(context.Background(), ports.PublicTrackingListInput{UserId: valueobject.NewUserId("user1"), MediaType: "SERIES", Cursor: "abc"})
		if err != nil {
			t.Fatalf("ListPublicTracking returned error: %v", err)
		}
		if len(out.Items) != 0 || out.HasMore || out.NextCursor != "" {
			t.Fatalf("unexpected output: %#v", out)
		}
	})
	t.Run("invoke error", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "down", http.StatusInternalServerError) }))
		defer ts.Close()
		client := NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
		_, err := client.ListPublicTracking(context.Background(), ports.PublicTrackingListInput{UserId: valueobject.NewUserId("user1")})
		if err == nil || !strings.Contains(err.Error(), "failed to list public tracking") {
			t.Fatalf("expected invoke error, got %v", err)
		}
	})
	t.Run("malformed json", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{`)) }))
		defer ts.Close()
		client := NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
		_, err := client.ListPublicTracking(context.Background(), ports.PublicTrackingListInput{UserId: valueobject.NewUserId("user1")})
		if err == nil || !strings.Contains(err.Error(), "failed to parse public tracking list") {
			t.Fatalf("expected parse error, got %v", err)
		}
	})
}

var _ = aws.String
