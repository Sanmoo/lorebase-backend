package infrastructure

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/ports"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

// defaultSearchLimit is used by SearchByTitle when the caller passes a
// limit of zero. The value is intentionally generous to provide a
// reasonable out-of-the-box experience without an explicit limit.
const defaultSearchLimit = 20

// unknownGenre and unknownPlatform are the sentinels used in the GSI
// partition keys for records that lack a genre or platform. The same
// value is used in both code paths so the GSI queries can target
// "GENRE#Unknown" / "PLATFORM#Unknown" deterministically.
const (
	unknownGenre    = "Unknown"
	unknownPlatform = "Unknown"
)

// GameDynamoRepository is the DynamoDB-backed implementation of
// ports.GameRepository. It is the only place in the service that talks
// to AWS DynamoDB; the application layer interacts with the port.
type GameDynamoRepository struct {
	client    sharedaws.DynamoDBClient
	tableName string
}

// NewGameDynamoRepository constructs a repository that targets the given
// DynamoDB table. The shared DynamoDBClient interface is used so that
// tests can swap in a mock client.
func NewGameDynamoRepository(client sharedaws.DynamoDBClient, tableName string) ports.GameRepository {
	return &GameDynamoRepository{
		client:    client,
		tableName: tableName,
	}
}

// gameRecord is the DynamoDB row representation of a game. Tags map the
// Go fields to the DynamoDB attribute names; PK/SK and the GSI keys
// are computed from the domain fields by gameToRecord.
type gameRecord struct {
	PK               string    `dynamodbav:"PK"`
	SK               string    `dynamodbav:"SK"`
	GameId           string    `dynamodbav:"gameId"`
	Title            string    `dynamodbav:"title"`
	Summary          string    `dynamodbav:"summary"`
	Genre            string    `dynamodbav:"genre"`
	CoverUrl         string    `dynamodbav:"coverUrl"`
	BackdropUrl      string    `dynamodbav:"backdropUrl"`
	BackdropResolved bool      `dynamodbav:"backdropResolved"`
	ReleaseDate      string    `dynamodbav:"releaseDate"`
	Platforms        []string  `dynamodbav:"platforms"`
	Developer        string    `dynamodbav:"developer"`
	Publisher        string    `dynamodbav:"publisher"`
	Franchise        string    `dynamodbav:"franchise"`
	GameModes        []string  `dynamodbav:"gameModes"`
	IgdbId           string    `dynamodbav:"igdbId"`
	LastUpdated      time.Time `dynamodbav:"lastUpdated"`
	GSI1PK           string    `dynamodbav:"GSI1PK"`
	GSI1SK           string    `dynamodbav:"GSI1SK"`
	GSI2PK           string    `dynamodbav:"GSI2PK"`
	GSI2SK           string    `dynamodbav:"GSI2SK"`
	GSI3PK           string    `dynamodbav:"GSI3PK"`
	GSI3SK           string    `dynamodbav:"GSI3SK"`
}

// GetById fetches a single game by its id. It returns
// errors.NewNotFound("Game") when the key is missing.
func (r *GameDynamoRepository) GetById(ctx context.Context, id domain.GameId) (*domain.Game, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: strPtr(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("GAME#%s", id.String())},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("META#%s", id.String())},
		},
	})
	if err != nil {
		return nil, err
	}
	if result.Item == nil {
		return nil, errors.NewNotFound("Game")
	}

	var rec gameRecord
	if err := attributevalue.UnmarshalMap(result.Item, &rec); err != nil {
		return nil, err
	}
	return recordToGame(rec), nil
}

// SearchByTitle queries the title-index GSI for games whose title
// starts with the supplied query (case-insensitive). The query
// expression targets GSI2PK (TITLE_PREFIX#<3-char prefix>) and uses
// begins_with on GSI2SK (TITLE#<lowercased title>) so the partition
// pruning is coarse but the row-level filter is precise.
func (r *GameDynamoRepository) SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Game, error) {
	if limit == 0 {
		limit = defaultSearchLimit
	}

	prefix := titlePrefix(query)
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              strPtr(r.tableName),
		IndexName:              strPtr("title-index"),
		KeyConditionExpression: strPtr("GSI2PK = :pk AND begins_with(GSI2SK, :prefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":     &types.AttributeValueMemberS{Value: fmt.Sprintf("TITLE_PREFIX#%s", prefix)},
			":prefix": &types.AttributeValueMemberS{Value: fmt.Sprintf("TITLE#%s", strings.ToLower(query))},
		},
		Limit: int32Ptr(int32(limit)),
	})
	if err != nil {
		return nil, err
	}
	return recordsToGames(result.Items), nil
}

// BatchGetByIDs reads multiple games in a single round-trip. Ids are
// chunked in groups of 100 (the DynamoDB BatchGetItem limit) and the
// returned map is keyed by GameId. Missing ids are simply absent from
// the result.
func (r *GameDynamoRepository) BatchGetByIDs(ctx context.Context, ids []domain.GameId) (map[domain.GameId]*domain.Game, error) {
	if len(ids) == 0 {
		return map[domain.GameId]*domain.Game{}, nil
	}

	const maxBatchSize = 100
	result := make(map[domain.GameId]*domain.Game, len(ids))

	for i := 0; i < len(ids); i += maxBatchSize {
		end := i + maxBatchSize
		if end > len(ids) {
			end = len(ids)
		}
		batch := ids[i:end]

		keys := make([]map[string]types.AttributeValue, 0, len(batch))
		for _, id := range batch {
			keys = append(keys, map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("GAME#%s", id.String())},
				"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("META#%s", id.String())},
			})
		}

		output, err := r.client.BatchGetItem(ctx, &dynamodb.BatchGetItemInput{
			RequestItems: map[string]types.KeysAndAttributes{
				r.tableName: {Keys: keys},
			},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to batch get games: %w", err)
		}

		responses := output.Responses[r.tableName]
		for _, item := range responses {
			var rec gameRecord
			if err := attributevalue.UnmarshalMap(item, &rec); err != nil {
				return nil, fmt.Errorf("failed to unmarshal game record: %w", err)
			}
			game := recordToGame(rec)
			if game != nil {
				result[game.GameId] = game
			}
		}
	}

	return result, nil
}

// Save persists a game aggregate, replacing any existing record with
// the same id. The GSI keys are recomputed from the current field
// values so the record is consistent with the domain state.
func (r *GameDynamoRepository) Save(ctx context.Context, game *domain.Game) error {
	rec := gameToRecord(game)
	item, _ := attributevalue.MarshalMap(rec)

	_, err := r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: strPtr(r.tableName),
		Item:      item,
	})
	return err
}

// gameToRecord converts a domain.Game into the DynamoDB row shape. The
// GSI partition keys fall back to "Unknown" for missing genre or
// platform so the row can still be retrieved via the secondary index.
func gameToRecord(g *domain.Game) gameRecord {
	genre := g.Genre
	if genre == "" {
		genre = unknownGenre
	}
	platform := firstPlatformOrUnknown(g.Platforms)

	return gameRecord{
		PK:               fmt.Sprintf("GAME#%s", g.GameId.String()),
		SK:               fmt.Sprintf("META#%s", g.GameId.String()),
		GameId:           g.GameId.String(),
		Title:            g.Title,
		Summary:          g.Summary,
		Genre:            g.Genre,
		CoverUrl:         g.CoverUrl,
		BackdropUrl:      g.BackdropUrl,
		BackdropResolved: g.BackdropResolved,
		ReleaseDate:      g.ReleaseDate,
		Platforms:        append([]string(nil), g.Platforms...),
		Developer:        g.Developer,
		Publisher:        g.Publisher,
		Franchise:        g.Franchise,
		GameModes:        append([]string(nil), g.GameModes...),
		IgdbId:           g.IgdbId,
		LastUpdated:      g.LastUpdated,
		GSI1PK:           fmt.Sprintf("GENRE#%s", genre),
		GSI1SK:           fmt.Sprintf("TITLE#%s", strings.ToLower(g.Title)),
		GSI2PK:           fmt.Sprintf("TITLE_PREFIX#%s", titlePrefix(g.Title)),
		GSI2SK:           fmt.Sprintf("TITLE#%s", strings.ToLower(g.Title)),
		GSI3PK:           fmt.Sprintf("PLATFORM#%s", platform),
		GSI3SK:           fmt.Sprintf("TITLE#%s", strings.ToLower(g.Title)),
	}
}

// recordToGame is the inverse of gameToRecord. It defensively copies
// the Platforms and GameModes slices so a caller mutating the returned
// game does not affect the original record.
func recordToGame(rec gameRecord) *domain.Game {
	return &domain.Game{
		GameId:           domain.NewGameId(rec.GameId),
		Title:            rec.Title,
		Summary:          rec.Summary,
		Genre:            rec.Genre,
		CoverUrl:         rec.CoverUrl,
		BackdropUrl:      rec.BackdropUrl,
		BackdropResolved: rec.BackdropResolved,
		ReleaseDate:      rec.ReleaseDate,
		Platforms:        append([]string(nil), rec.Platforms...),
		Developer:        rec.Developer,
		Publisher:        rec.Publisher,
		Franchise:        rec.Franchise,
		GameModes:        append([]string(nil), rec.GameModes...),
		IgdbId:           rec.IgdbId,
		LastUpdated:      rec.LastUpdated,
	}
}

// recordsToGames maps a slice of DynamoDB items to a slice of
// *domain.Game, skipping any items that fail to unmarshal. The
// returned slice is non-nil but may be shorter than the input.
func recordsToGames(items []map[string]types.AttributeValue) []*domain.Game {
	games := make([]*domain.Game, 0, len(items))
	for _, item := range items {
		var rec gameRecord
		if err := attributevalue.UnmarshalMap(item, &rec); err != nil {
			continue
		}
		games = append(games, recordToGame(rec))
	}
	return games
}

// strPtr returns a pointer to the supplied string. It is used to
// satisfy AWS SDK fields that take *string.
func strPtr(s string) *string { return &s }

// int32Ptr returns a pointer to the supplied int32. It is used to
// satisfy AWS SDK fields that take *int32.
func int32Ptr(i int32) *int32 { return &i }

// titlePrefix returns the lowercased first three characters of a title,
// or the entire lowercased string if the title is shorter than three
// characters. It drives the GSI2 partition key so all titles sharing a
// three-letter prefix are colocated in the index.
func titlePrefix(title string) string {
	if len(title) < 3 {
		return strings.ToLower(title)
	}
	return strings.ToLower(title[:3])
}

// firstPlatformOrUnknown returns the first platform in the list, or
// "Unknown" if the list is empty. It populates the GSI3 partition key
// so platform-based lookups remain stable when a game has no platform
// metadata.
func firstPlatformOrUnknown(platforms []string) string {
	if len(platforms) == 0 {
		return unknownPlatform
	}
	return platforms[0]
}
