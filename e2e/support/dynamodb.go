package support

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/e2e/testdata"
)

type DynamoHelper struct {
	cfg    *Config
	client *dynamodb.Client
}

type localizedSeedRecord struct {
	Title       string `dynamodbav:"title"`
	Description string `dynamodbav:"description"`
	PosterUrl   string `dynamodbav:"posterUrl"`
}

type tmdbEnrichmentSeedRecord struct {
	VoteAverage      float64  `dynamodbav:"voteAverage,omitempty"`
	VoteCount        int      `dynamodbav:"voteCount,omitempty"`
	Popularity       float64  `dynamodbav:"popularity,omitempty"`
	OriginCountry    []string `dynamodbav:"originCountry,omitempty"`
	EpisodeRunTime   []int    `dynamodbav:"episodeRunTime,omitempty"`
	NumberOfEpisodes int      `dynamodbav:"numberOfEpisodes,omitempty"`
	CreatedBy        []string `dynamodbav:"createdBy,omitempty"`
	Type             string   `dynamodbav:"type,omitempty"`
}

type SeriesSeedRecord struct {
	PK             string                         `dynamodbav:"PK"`
	SK             string                         `dynamodbav:"SK"`
	SeriesId       string                         `dynamodbav:"seriesId"`
	Title          string                         `dynamodbav:"title"`
	Description    string                         `dynamodbav:"description"`
	Genre          string                         `dynamodbav:"genre"`
	TotalSeasons   int                            `dynamodbav:"totalSeasons"`
	PosterUrl      string                         `dynamodbav:"posterUrl"`
	BackdropUrl    string                         `dynamodbav:"backdropUrl"`
	FirstAirDate   string                         `dynamodbav:"firstAirDate"`
	Networks       []string                       `dynamodbav:"networks"`
	TmdbId         string                         `dynamodbav:"tmdbId"`
	LastUpdated    time.Time                      `dynamodbav:"lastUpdated"`
	SchemaVersion  int                            `dynamodbav:"schemaVersion"`
	Status         string                         `dynamodbav:"status"`
	Localized      map[string]localizedSeedRecord `dynamodbav:"localized,omitempty"`
	TmdbEnrichment *tmdbEnrichmentSeedRecord      `dynamodbav:"tmdbEnrichment,omitempty"`
	GSI1PK         string                         `dynamodbav:"GSI1PK"`
	GSI1SK         string                         `dynamodbav:"GSI1SK"`
	GSI2PK         string                         `dynamodbav:"GSI2PK"`
	GSI2SK         string                         `dynamodbav:"GSI2SK"`
}

type SeasonRatingRecord struct {
	SeasonNumber int       `dynamodbav:"seasonNumber"`
	Rating       int       `dynamodbav:"rating"`
	RatedAt      time.Time `dynamodbav:"ratedAt"`
}

type TrackingSeedRecord struct {
	PK            string               `dynamodbav:"PK"`
	SK            string               `dynamodbav:"SK"`
	GSI1PK        string               `dynamodbav:"GSI1PK"`
	GSI1SK        string               `dynamodbav:"GSI1SK"`
	GSI2PK        string               `dynamodbav:"GSI2PK"`
	GSI2SK        string               `dynamodbav:"GSI2SK"`
	GSI3PK        string               `dynamodbav:"GSI3PK"`
	GSI3SK        string               `dynamodbav:"GSI3SK"`
	TrackingId    string               `dynamodbav:"trackingId"`
	UserId        string               `dynamodbav:"userId"`
	MediaId       string               `dynamodbav:"mediaId"`
	MediaType     string               `dynamodbav:"mediaType"`
	Status        string               `dynamodbav:"status"`
	SeriesRating  *int                 `dynamodbav:"seriesRating,omitempty"`
	SeriesReview  string               `dynamodbav:"seriesReview,omitempty"`
	SeasonRatings []SeasonRatingRecord `dynamodbav:"seasonRatings,omitempty"`
	AddedAt       time.Time            `dynamodbav:"addedAt"`
	LastUpdated   time.Time            `dynamodbav:"lastUpdated"`
}

type SummarySeedRecord struct {
	PK           string                   `dynamodbav:"PK"`
	SK           string                   `dynamodbav:"SK"`
	UserId       string                   `dynamodbav:"userId"`
	Genres       map[string]int           `dynamodbav:"genres"`
	RecentMedia  []SummaryMediaSeedRecord `dynamodbav:"recentMedia"`
	TotalTracked int                      `dynamodbav:"totalTracked"`
	ComputedAt   string                   `dynamodbav:"computedAt"`
	UpdatedAt    string                   `dynamodbav:"updatedAt"`
}

type SummaryMediaSeedRecord struct {
	MediaId   string   `dynamodbav:"MediaId"`
	MediaType string   `dynamodbav:"MediaType"`
	Title     string   `dynamodbav:"Title"`
	Poster    string   `dynamodbav:"Poster"`
	Genres    []string `dynamodbav:"Genres"`
	Rating    *int     `dynamodbav:"Rating"`
}

type MovieSeedRecord struct {
	PK          string    `dynamodbav:"PK"`
	SK          string    `dynamodbav:"SK"`
	MovieId     string    `dynamodbav:"movieId"`
	Title       string    `dynamodbav:"title"`
	Overview    string    `dynamodbav:"overview"`
	Genre       string    `dynamodbav:"genre"`
	Runtime     int       `dynamodbav:"runtime"`
	ReleaseDate string    `dynamodbav:"releaseDate"`
	PosterUrl   string    `dynamodbav:"posterUrl"`
	BackdropUrl string    `dynamodbav:"backdropUrl"`
	TmdbId      string    `dynamodbav:"tmdbId"`
	Language    string    `dynamodbav:"language"`
	LastUpdated time.Time `dynamodbav:"lastUpdated"`
	GSI1PK      string    `dynamodbav:"GSI1PK"`
	GSI1SK      string    `dynamodbav:"GSI1SK"`
	GSI2PK      string    `dynamodbav:"GSI2PK"`
	GSI2SK      string    `dynamodbav:"GSI2SK"`
}

func NewDynamoHelper(cfg *Config) *DynamoHelper {
	return &DynamoHelper{cfg: cfg}
}

func (d *DynamoHelper) ensureClient() error {
	if d.client != nil {
		return nil
	}

	var opts []func(*config.LoadOptions) error
	if d.cfg.AWSRegion != "" {
		opts = append(opts, config.WithRegion(d.cfg.AWSRegion))
	}

	awsCfg, err := config.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	var dynaOpts []func(*dynamodb.Options)
	if d.cfg.DynamoEndpoint != "" {
		dynaOpts = append(dynaOpts, func(o *dynamodb.Options) {
			o.BaseEndpoint = aws.String(d.cfg.DynamoEndpoint)
		})
	}

	d.client = dynamodb.NewFromConfig(awsCfg, dynaOpts...)
	return nil
}

func (d *DynamoHelper) SeedSeries(ctx context.Context, seriesId, title, description, genre, tmdbId string, totalSeasons int, status string, posterUrl string) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	now := time.Now().UTC()

	record := SeriesSeedRecord{
		PK:            "SERIES#" + seriesId,
		SK:            "META#" + seriesId,
		SeriesId:      seriesId,
		Title:         title,
		Description:   description,
		Genre:         genre,
		TotalSeasons:  totalSeasons,
		PosterUrl:     posterUrl,
		BackdropUrl:   "",
		FirstAirDate:  "",
		Networks:      []string{},
		TmdbId:        tmdbId,
		LastUpdated:   now,
		SchemaVersion: 4,
		Status:        status,
		Localized: map[string]localizedSeedRecord{
			"pt-BR": {Title: title, Description: description, PosterUrl: posterUrl},
		},
		TmdbEnrichment: &tmdbEnrichmentSeedRecord{
			VoteAverage:      7.5,
			VoteCount:        100,
			Popularity:       10.5,
			OriginCountry:    []string{"US"},
			EpisodeRunTime:   []int{60},
			NumberOfEpisodes: totalSeasons * 10,
			CreatedBy:        []string{"Creator"},
			Type:             "Scripted",
		},
		GSI1PK: "GENRE#" + genre,
		GSI1SK: seriesId,
		GSI2PK: "TITLE",
		GSI2SK: strings.ToLower(title),
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal series record: %w", err)
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.SeriesTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to seed series: %w", err)
	}

	return nil
}

func (d *DynamoHelper) SeedLegacySeries(ctx context.Context, seriesId, title, description, genre, tmdbId string, totalSeasons int) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	now := time.Now().UTC()

	record := SeriesSeedRecord{
		PK:            "SERIES#" + seriesId,
		SK:            "META#" + seriesId,
		SeriesId:      seriesId,
		Title:         title,
		Description:   description,
		Genre:         genre,
		TotalSeasons:  totalSeasons,
		PosterUrl:     "",
		BackdropUrl:   "",
		FirstAirDate:  "",
		Networks:      []string{},
		TmdbId:        tmdbId,
		LastUpdated:   now,
		SchemaVersion: 0,
		GSI1PK:        "GENRE#" + genre,
		GSI1SK:        seriesId,
		GSI2PK:        "TITLE",
		GSI2SK:        strings.ToLower(title),
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal legacy series record: %w", err)
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.SeriesTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to seed legacy series: %w", err)
	}

	return nil
}

func (d *DynamoHelper) SeedMovie(ctx context.Context, movieId, title, overview, genre, tmdbId string, runtime int, releaseDate, language, posterUrl, backdropUrl string) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	now := time.Now().UTC()

	record := MovieSeedRecord{
		PK:          "MOVIE#" + movieId,
		SK:          "META#" + movieId,
		MovieId:     movieId,
		Title:       title,
		Overview:    overview,
		Genre:       genre,
		Runtime:     runtime,
		ReleaseDate: releaseDate,
		PosterUrl:   posterUrl,
		BackdropUrl: backdropUrl,
		TmdbId:      tmdbId,
		Language:    language,
		LastUpdated: now,
		GSI1PK:      "GENRE#" + genre,
		GSI1SK:      "TITLE#" + strings.ToLower(title),
		GSI2PK:      "TITLE_PREFIX#" + firstN(strings.ToLower(title), 3),
		GSI2SK:      "TITLE#" + strings.ToLower(title),
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal movie record: %w", err)
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.MovieTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to seed movie: %w", err)
	}

	return nil
}

func (d *DynamoHelper) ClearMovieCatalog(ctx context.Context) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	var lastKey map[string]types.AttributeValue
	for {
		out, err := d.client.Scan(ctx, &dynamodb.ScanInput{
			TableName:            aws.String(d.cfg.MovieTableName),
			ProjectionExpression: aws.String("PK,SK"),
			ExclusiveStartKey:    lastKey,
		})
		if err != nil {
			return fmt.Errorf("failed to scan movie table: %w", err)
		}

		for _, item := range out.Items {
			pk := item["PK"].(*types.AttributeValueMemberS).Value
			sk := item["SK"].(*types.AttributeValueMemberS).Value
			_, _ = d.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
				TableName: aws.String(d.cfg.MovieTableName),
				Key: map[string]types.AttributeValue{
					"PK": &types.AttributeValueMemberS{Value: pk},
					"SK": &types.AttributeValueMemberS{Value: sk},
				},
			})
		}

		if out.LastEvaluatedKey == nil {
			break
		}
		lastKey = out.LastEvaluatedKey
	}

	return nil
}

func (d *DynamoHelper) SeedTrackingSummary(ctx context.Context, userId, mediaId, mediaType, title, posterUrl, genre string) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	now := time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
	record := SummarySeedRecord{
		PK:           "USER#" + userId,
		SK:           "SUMMARY",
		UserId:       userId,
		Genres:       map[string]int{genre: 1},
		RecentMedia:  []SummaryMediaSeedRecord{{MediaId: mediaId, MediaType: mediaType, Title: title, Poster: posterUrl, Genres: []string{genre}}},
		TotalTracked: 1,
		ComputedAt:   now,
		UpdatedAt:    now,
	}
	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal summary record: %w", err)
	}
	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.TrackingTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to seed tracking summary: %w", err)
	}
	return nil
}

func (d *DynamoHelper) SeedTracking(ctx context.Context, userId, mediaId, mediaType, status string) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	now := time.Now().UTC()
	trackingId := "TRACKING#e2e-" + mediaId + "-" + userId

	record := TrackingSeedRecord{
		PK:            "USER#" + userId,
		SK:            "TRACKING#" + mediaId,
		GSI1PK:        "MEDIA#" + mediaId,
		GSI1SK:        "USER#" + userId,
		GSI2PK:        "STATUS#" + status,
		GSI2SK:        "MEDIA_TYPE#" + mediaType + "#USER#" + userId + "#MEDIA#" + mediaId,
		GSI3PK:        "USER#" + userId,
		GSI3SK:        "UPDATED#" + now.Format(time.RFC3339Nano) + "#MEDIA#" + mediaId,
		TrackingId:    trackingId,
		UserId:        userId,
		MediaId:       mediaId,
		MediaType:     mediaType,
		Status:        status,
		SeasonRatings: []SeasonRatingRecord{},
		AddedAt:       now,
		LastUpdated:   now,
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal tracking record: %w", err)
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.TrackingTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to seed tracking: %w", err)
	}

	return nil
}

func (d *DynamoHelper) Cleanup(ctx context.Context, keys []CleanupKey) {
	if err := d.ensureClient(); err != nil {
		return
	}

	for _, k := range keys {
		tableName := d.cfg.SeriesTableName
		if k.Table == "tracking" {
			tableName = d.cfg.TrackingTableName
		} else if k.Table == "movie" {
			tableName = d.cfg.MovieTableName
		} else if k.Table == "social" {
			tableName = d.cfg.SocialTableName
		} else if k.Table == "game" {
			tableName = d.cfg.GameTableName
		}

		_, _ = d.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
			TableName: aws.String(tableName),
			Key: map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: k.PK},
				"SK": &types.AttributeValueMemberS{Value: k.SK},
			},
		})
	}
}

func (d *DynamoHelper) GetSeries(ctx context.Context, seriesId string) (map[string]interface{}, error) {
	if err := d.ensureClient(); err != nil {
		return nil, err
	}

	result, err := d.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(d.cfg.SeriesTableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "SERIES#" + seriesId},
			"SK": &types.AttributeValueMemberS{Value: "META#" + seriesId},
		},
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get series %q: %w", seriesId, err)
	}
	if result.Item == nil {
		return nil, nil
	}

	item := make(map[string]interface{})
	for k, v := range result.Item {
		switch attr := v.(type) {
		case *types.AttributeValueMemberS:
			item[k] = attr.Value
		case *types.AttributeValueMemberN:
			item[k] = attr.Value
		case *types.AttributeValueMemberSS:
			item[k] = attr.Value
		case *types.AttributeValueMemberNS:
			item[k] = attr.Value
		case *types.AttributeValueMemberBOOL:
			item[k] = attr.Value
		default:
			item[k] = fmt.Sprintf("%v", v)
		}
	}
	return item, nil
}

func (d *DynamoHelper) ClearUserTracking(ctx context.Context, userId string) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	result, err := d.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(d.cfg.TrackingTableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :sk)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: "USER#" + userId},
			":sk": &types.AttributeValueMemberS{Value: "TRACKING#"},
		},
	})
	if err != nil {
		return err
	}

	for _, item := range result.Items {
		pk := item["PK"].(*types.AttributeValueMemberS).Value
		sk := item["SK"].(*types.AttributeValueMemberS).Value
		_, _ = d.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
			TableName: aws.String(d.cfg.TrackingTableName),
			Key: map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: pk},
				"SK": &types.AttributeValueMemberS{Value: sk},
			},
		})
	}

	return nil
}

func firstN(s string, n int) string {
	if len(s) < n {
		return s
	}
	return s[:n]
}

type SocialProfileSeedRecord struct {
	PK          string `dynamodbav:"PK"` // USER#<userId>
	SK          string `dynamodbav:"SK"` // PROFILE
	UserId      string `dynamodbav:"userId"`
	DisplayName string `dynamodbav:"displayName"`
	AvatarUrl   string `dynamodbav:"avatarUrl"`
	IsPublic    bool   `dynamodbav:"isPublic"`
	CreatedAt   string `dynamodbav:"createdAt"`
	UpdatedAt   string `dynamodbav:"updatedAt"`
}

func (d *DynamoHelper) SeedSocialProfile(ctx context.Context, userId, displayName string, isPublic bool) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	now := time.Now().UTC().Format(time.RFC3339)

	record := SocialProfileSeedRecord{
		PK:          "USER#" + userId,
		SK:          "PROFILE",
		UserId:      userId,
		DisplayName: displayName,
		AvatarUrl:   "https://example.com/avatar/" + userId + ".jpg",
		IsPublic:    isPublic,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal social profile record: %w", err)
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.SocialTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to seed social profile: %w", err)
	}

	return nil
}

func (d *DynamoHelper) ClearSocialContext(ctx context.Context, userId string) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	result, err := d.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(d.cfg.SocialTableName),
		KeyConditionExpression: aws.String("PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: "USER#" + userId},
		},
	})
	if err != nil {
		return err
	}

	for _, item := range result.Items {
		pk := item["PK"].(*types.AttributeValueMemberS).Value
		sk := item["SK"].(*types.AttributeValueMemberS).Value
		_, _ = d.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
			TableName: aws.String(d.cfg.SocialTableName),
			Key: map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: pk},
				"SK": &types.AttributeValueMemberS{Value: sk},
			},
		})
	}

	return nil
}

type SocialActivityEventSeedRecord struct {
	PK           string                 `dynamodbav:"PK"`
	SK           string                 `dynamodbav:"SK"` // EVENT#<timestamp>#<eventId>
	GSI2PK       string                 `dynamodbav:"GSI2PK"`
	GSI2SK       string                 `dynamodbav:"GSI2SK"`
	EventId      string                 `dynamodbav:"eventId"`
	UserId       string                 `dynamodbav:"userId"`
	ActivityType string                 `dynamodbav:"activityType"`
	MediaId      string                 `dynamodbav:"mediaId"`
	MediaType    string                 `dynamodbav:"mediaType"`
	MediaTitle   string                 `dynamodbav:"mediaTitle"`
	Metadata     map[string]interface{} `dynamodbav:"metadata,omitempty"`
	CreatedAt    string                 `dynamodbav:"createdAt"`
}

func (d *DynamoHelper) SeedActivityEvent(ctx context.Context, userId, mediaId, mediaType, mediaTitle, activityType string, metadata map[string]interface{}) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	now := time.Now().UTC()
	timestamp := now.Format(time.RFC3339Nano)
	eventId := fmt.Sprintf("e2e-%s-%s", now.Format("20060102T150405.000000000Z"), userId)
	sk := fmt.Sprintf("EVENT#%s#%s", timestamp, eventId)
	if metadata == nil {
		metadata = map[string]interface{}{}
	}

	record := SocialActivityEventSeedRecord{
		PK:           "USER#" + userId,
		SK:           sk,
		GSI2PK:       "ACTIVITY_USER#" + userId,
		GSI2SK:       timestamp + "#" + eventId,
		EventId:      eventId,
		UserId:       userId,
		ActivityType: activityType,
		MediaId:      mediaId,
		MediaType:    mediaType,
		MediaTitle:   mediaTitle,
		Metadata:     metadata,
		CreatedAt:    now.Format(time.RFC3339Nano),
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal activity event record: %w", err)
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.SocialTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to seed activity event: %w", err)
	}

	return nil
}

type SocialFollowSeedRecord struct {
	PK         string    `dynamodbav:"PK"`
	SK         string    `dynamodbav:"SK"`
	GSI1PK     string    `dynamodbav:"GSI1PK"`
	GSI1SK     string    `dynamodbav:"GSI1SK"`
	FollowerId string    `dynamodbav:"followerId"`
	FollowedId string    `dynamodbav:"followedId"`
	FollowedAt time.Time `dynamodbav:"followedAt"`
}

func (d *DynamoHelper) SeedFollowRelationship(ctx context.Context, followerId, followedId string) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	followedAt := time.Now().UTC()
	record := SocialFollowSeedRecord{
		PK:         "USER#" + followerId,
		SK:         "FOLLOWING#" + followedId,
		GSI1PK:     "FOLLOWED#" + followedId,
		GSI1SK:     "FOLLOWED_AT#" + followedAt.Format(time.RFC3339Nano),
		FollowerId: followerId,
		FollowedId: followedId,
		FollowedAt: followedAt,
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal social follow record: %w", err)
	}
	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.SocialTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to seed social follow: %w", err)
	}
	return nil
}

type GameSeedRecord struct {
	PK          string   `dynamodbav:"PK"`
	SK          string   `dynamodbav:"SK"`
	GameID      string   `dynamodbav:"gameId"`
	Title       string   `dynamodbav:"title"`
	Summary     string   `dynamodbav:"summary,omitempty"`
	Genre       string   `dynamodbav:"genre,omitempty"`
	CoverURL    string   `dynamodbav:"coverUrl,omitempty"`
	ReleaseDate string   `dynamodbav:"releaseDate,omitempty"`
	Platforms   []string `dynamodbav:"platforms,omitempty"`
	Developer   string   `dynamodbav:"developer,omitempty"`
	Publisher   string   `dynamodbav:"publisher,omitempty"`
	Franchise   string   `dynamodbav:"franchise,omitempty"`
	GameModes   []string `dynamodbav:"gameModes,omitempty"`
	IgdbID      string   `dynamodbav:"igdbId"`
	LastUpdated string   `dynamodbav:"lastUpdated"`
	GSI1PK      string   `dynamodbav:"GSI1PK"`
	GSI1SK      string   `dynamodbav:"GSI1SK"`
	GSI2PK      string   `dynamodbav:"GSI2PK"`
	GSI2SK      string   `dynamodbav:"GSI2SK"`
	GSI3PK      string   `dynamodbav:"GSI3PK"`
	GSI3SK      string   `dynamodbav:"GSI3SK"`
}

func (r GameSeedRecord) toItem() (map[string]types.AttributeValue, error) {
	return attributevalue.MarshalMap(r)
}

func firstPlatform(platforms []string) string {
	if len(platforms) == 0 {
		return "Unknown"
	}
	return platforms[0]
}

func (d *DynamoHelper) SeedGame(ctx context.Context, g testdata.GameFixture) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	prefix := strings.ToLower(strings.TrimSpace(g.Title))
	if len(prefix) > 3 {
		prefix = prefix[:3]
	}
	genre := g.Genre
	if genre == "" {
		genre = "Unknown"
	}
	rec := GameSeedRecord{
		PK:          "GAME#" + g.GameID,
		SK:          "META#" + g.GameID,
		GameID:      g.GameID,
		Title:       g.Title,
		Summary:     g.Summary,
		Genre:       genre,
		CoverURL:    g.CoverURL,
		ReleaseDate: g.ReleaseDate,
		Platforms:   g.Platforms,
		Developer:   g.Developer,
		Publisher:   g.Publisher,
		Franchise:   g.Franchise,
		GameModes:   g.GameModes,
		IgdbID:      g.GameID,
		LastUpdated: time.Now().UTC().Format(time.RFC3339),
		GSI1PK:      "GENRE#" + genre,
		GSI1SK:      "TITLE#" + strings.ToLower(g.Title),
		GSI2PK:      "TITLE_PREFIX#" + prefix,
		GSI2SK:      "TITLE#" + strings.ToLower(g.Title),
		GSI3PK:      "PLATFORM#" + firstPlatform(g.Platforms),
		GSI3SK:      "TITLE#" + strings.ToLower(g.Title),
	}
	item, err := rec.toItem()
	if err != nil {
		return fmt.Errorf("marshal game record: %w", err)
	}
	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.GameTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("put game %q: %w", g.GameID, err)
	}
	return nil
}

func (d *DynamoHelper) ClearGameCatalog(ctx context.Context) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	var items []map[string]types.AttributeValue
	var lastKey map[string]types.AttributeValue
	for {
		out, err := d.client.Scan(ctx, &dynamodb.ScanInput{
			TableName:         aws.String(d.cfg.GameTableName),
			ExclusiveStartKey: lastKey,
		})
		if err != nil {
			return fmt.Errorf("scan game catalog: %w", err)
		}
		items = append(items, out.Items...)
		if len(out.LastEvaluatedKey) == 0 {
			break
		}
		lastKey = out.LastEvaluatedKey
	}
	if len(items) == 0 {
		return nil
	}
	for i := 0; i < len(items); i += 25 {
		end := i + 25
		if end > len(items) {
			end = len(items)
		}
		chunk := items[i:end]
		writes := make([]types.WriteRequest, 0, len(chunk))
		for _, it := range chunk {
			pk, _ := it["PK"].(*types.AttributeValueMemberS)
			sk, _ := it["SK"].(*types.AttributeValueMemberS)
			if pk == nil || sk == nil {
				continue
			}
			writes = append(writes, types.WriteRequest{
				DeleteRequest: &types.DeleteRequest{
					Key: map[string]types.AttributeValue{"PK": pk, "SK": sk},
				},
			})
		}
		if len(writes) == 0 {
			continue
		}
		if _, err := d.client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
			RequestItems: map[string][]types.WriteRequest{
				d.cfg.GameTableName: writes,
			},
		}); err != nil {
			return fmt.Errorf("batch delete games: %w", err)
		}
	}
	return nil
}

func (d *DynamoHelper) GetGame(ctx context.Context, gameID string) (map[string]interface{}, error) {
	if err := d.ensureClient(); err != nil {
		return nil, err
	}

	out, err := d.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(d.cfg.GameTableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "GAME#" + gameID},
			"SK": &types.AttributeValueMemberS{Value: "META#" + gameID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("get game %q: %w", gameID, err)
	}
	if out.Item == nil {
		return nil, fmt.Errorf("game %q not found", gameID)
	}
	var item map[string]interface{}
	if err := attributevalue.UnmarshalMap(out.Item, &item); err != nil {
		return nil, fmt.Errorf("unmarshal game %q: %w", gameID, err)
	}
	return item, nil
}
