package infrastructure

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func makeGameItem(gameId, title, genre, platform string) map[string]types.AttributeValue {
	now := time.Now().UTC().Format(time.RFC3339)
	return map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "GAME#" + gameId},
		"SK":          &types.AttributeValueMemberS{Value: "META#" + gameId},
		"gameId":      &types.AttributeValueMemberS{Value: gameId},
		"title":       &types.AttributeValueMemberS{Value: title},
		"summary":     &types.AttributeValueMemberS{Value: "desc"},
		"genre":       &types.AttributeValueMemberS{Value: genre},
		"coverUrl":    &types.AttributeValueMemberS{Value: "/c.jpg"},
		"releaseDate": &types.AttributeValueMemberS{Value: "2020-01-01"},
		"platforms":   &types.AttributeValueMemberL{Value: []types.AttributeValue{&types.AttributeValueMemberS{Value: platform}}},
		"developer":   &types.AttributeValueMemberS{Value: "Dev"},
		"publisher":   &types.AttributeValueMemberS{Value: "Pub"},
		"franchise":   &types.AttributeValueMemberS{Value: "Franchise"},
		"gameModes":   &types.AttributeValueMemberL{Value: []types.AttributeValue{&types.AttributeValueMemberS{Value: "Single player"}}},
		"igdbId":      &types.AttributeValueMemberS{Value: gameId},
		"lastUpdated": &types.AttributeValueMemberS{Value: now},
		"GSI1PK":      &types.AttributeValueMemberS{Value: "GENRE#" + genre},
		"GSI1SK":      &types.AttributeValueMemberS{Value: "TITLE#" + title},
		"GSI2PK":      &types.AttributeValueMemberS{Value: "TITLE_PREFIX#" + titlePrefix(title)},
		"GSI2SK":      &types.AttributeValueMemberS{Value: "TITLE#" + title},
		"GSI3PK":      &types.AttributeValueMemberS{Value: "PLATFORM#" + platform},
		"GSI3SK":      &types.AttributeValueMemberS{Value: "TITLE#" + title},
	}
}

func assertStringAttr(t *testing.T, item map[string]types.AttributeValue, name, want string) bool {
	t.Helper()
	attr, ok := item[name].(*types.AttributeValueMemberS)
	return assert.True(t, ok, "expected %s to be a string attribute", name) && assert.Equal(t, want, attr.Value)
}

func assertStringListAttr(t *testing.T, item map[string]types.AttributeValue, name string, want []string) bool {
	t.Helper()
	attr, ok := item[name].(*types.AttributeValueMemberL)
	if !assert.True(t, ok, "expected %s to be a list attribute", name) {
		return false
	}
	got := make([]string, 0, len(attr.Value))
	for _, v := range attr.Value {
		s, ok := v.(*types.AttributeValueMemberS)
		if !assert.True(t, ok, "expected %s item to be a string", name) {
			return false
		}
		got = append(got, s.Value)
	}
	return assert.Equal(t, want, got)
}

func TestNewGameDynamoRepository(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "table")
	assert.NotNil(t, repo)
}

func TestGameToRecord_Success(t *testing.T) {
	now := time.Now().UTC()
	g := &domain.Game{
		GameId:           domain.NewGameId("1020"),
		Title:            "Example",
		Summary:          "summary",
		Genre:            "RPG",
		CoverUrl:         "cover",
		BackdropUrl:      "backdrop",
		BackdropResolved: true,
		ReleaseDate:      "2026-01-01",
		Platforms:        []string{"PC", "PS5"},
		Developer:        "Dev",
		Publisher:        "Pub",
		Franchise:        "Franchise",
		GameModes:        []string{"Single player"},
		IgdbId:           "1020",
		LastUpdated:      now,
	}

	rec := gameToRecord(g)

	assert.Equal(t, "GAME#1020", rec.PK)
	assert.Equal(t, "META#1020", rec.SK)
	assert.Equal(t, "1020", rec.GameId)
	assert.Equal(t, "Example", rec.Title)
	assert.Equal(t, "RPG", rec.Genre)
	assert.Equal(t, "backdrop", rec.BackdropUrl)
	assert.True(t, rec.BackdropResolved)
	assert.Equal(t, []string{"PC", "PS5"}, rec.Platforms)
	assert.Equal(t, []string{"Single player"}, rec.GameModes)
	assert.WithinDuration(t, now, rec.LastUpdated, time.Second)
	assert.Equal(t, "GENRE#RPG", rec.GSI1PK)
	assert.Equal(t, "TITLE_PREFIX#exa", rec.GSI2PK)
	assert.Equal(t, "PLATFORM#PC", rec.GSI3PK)
}

func TestGameToRecord_EmptyGenreAndPlatforms(t *testing.T) {
	g := &domain.Game{
		GameId: domain.NewGameId("1"),
		Title:  "X",
	}
	rec := gameToRecord(g)

	assert.Equal(t, "GENRE#Unknown", rec.GSI1PK)
	assert.Equal(t, "PLATFORM#Unknown", rec.GSI3PK)
}

func TestGameToRecord_DefensivelyCopiesSlices(t *testing.T) {
	platforms := []string{"PC"}
	modes := []string{"Co-op"}
	g := &domain.Game{
		GameId:    domain.NewGameId("1"),
		Title:     "X",
		Platforms: platforms,
		GameModes: modes,
	}

	rec := gameToRecord(g)
	platforms[0] = "Mutated"
	modes[0] = "Mutated"

	assert.Equal(t, []string{"PC"}, rec.Platforms)
	assert.Equal(t, []string{"Co-op"}, rec.GameModes)
}

func TestRecordToGame_RoundTripsAllFields(t *testing.T) {
	now := time.Now().UTC()
	rec := gameRecord{
		PK:               "GAME#1",
		SK:               "META#1",
		GameId:           "1",
		Title:            "Example",
		Summary:          "summary",
		Genre:            "RPG",
		CoverUrl:         "cover",
		BackdropUrl:      "backdrop",
		BackdropResolved: true,
		ReleaseDate:      "2026-01-01",
		Platforms:        []string{"PC"},
		Developer:        "Dev",
		Publisher:        "Pub",
		Franchise:        "Franchise",
		GameModes:        []string{"Co-op"},
		IgdbId:           "1",
		LastUpdated:      now,
	}

	g := recordToGame(rec)

	assert.Equal(t, "1", g.GameId.String())
	assert.Equal(t, "Example", g.Title)
	assert.Equal(t, "summary", g.Summary)
	assert.Equal(t, "RPG", g.Genre)
	assert.Equal(t, "cover", g.CoverUrl)
	assert.Equal(t, "backdrop", g.BackdropUrl)
	assert.True(t, g.BackdropResolved)
	assert.Equal(t, "2026-01-01", g.ReleaseDate)
	assert.Equal(t, []string{"PC"}, g.Platforms)
	assert.Equal(t, "Dev", g.Developer)
	assert.Equal(t, "Pub", g.Publisher)
	assert.Equal(t, "Franchise", g.Franchise)
	assert.Equal(t, []string{"Co-op"}, g.GameModes)
	assert.Equal(t, "1", g.IgdbId)
	assert.WithinDuration(t, now, g.LastUpdated, time.Second)
}

func TestRecordToGame_DefensivelyCopiesSlices(t *testing.T) {
	rec := gameRecord{
		PK:        "GAME#1",
		SK:        "META#1",
		GameId:    "1",
		Title:     "X",
		Platforms: []string{"PC"},
		GameModes: []string{"Co-op"},
	}

	g := recordToGame(rec)
	g.Platforms[0] = "Mutated"
	g.GameModes[0] = "Mutated"

	assert.Equal(t, []string{"PC"}, rec.Platforms)
	assert.Equal(t, []string{"Co-op"}, rec.GameModes)
}

func TestRecordsToGames_Success(t *testing.T) {
	now := time.Now().UTC()
	rec := gameRecord{
		PK:          "GAME#1",
		SK:          "META#1",
		GameId:      "1",
		Title:       "Example",
		Summary:     "summary",
		Genre:       "RPG",
		ReleaseDate: "2020-01-01",
		Platforms:   []string{"PC"},
		GameModes:   []string{"Single player"},
		LastUpdated: now,
	}
	item, err := attributevalue.MarshalMap(rec)
	require.NoError(t, err)

	games := recordsToGames([]map[string]types.AttributeValue{item})
	require.Len(t, games, 1)
	assert.Equal(t, "Example", games[0].Title)
}

func TestRecordsToGames_SkipsInvalid(t *testing.T) {
	badItem := map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "GAME#bad"},
		"SK":          &types.AttributeValueMemberS{Value: "META#bad"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "not-a-valid-time"},
	}
	goodRecord := gameRecord{
		PK:          "GAME#2",
		SK:          "META#2",
		GameId:      "2",
		Title:       "Good",
		Summary:     "summary",
		Genre:       "Action",
		ReleaseDate: "2021-02-02",
		Platforms:   []string{"PS5"},
		GameModes:   []string{"Multiplayer"},
		LastUpdated: time.Now().UTC(),
	}
	goodItem, err := attributevalue.MarshalMap(goodRecord)
	require.NoError(t, err)

	games := recordsToGames([]map[string]types.AttributeValue{badItem, goodItem})
	require.Len(t, games, 1)
	assert.Equal(t, "Good", games[0].Title)
}

func TestTitlePrefix(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"long title", "Example", "exa"},
		{"short title", "It", "it"},
		{"exactly 3 chars", "ABC", "abc"},
		{"empty string", "", ""},
		{"mixed case", "The Game", "the"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, titlePrefix(tt.title))
		})
	}
}

func TestFirstPlatformOrUnknown(t *testing.T) {
	assert.Equal(t, "PC", firstPlatformOrUnknown([]string{"PC", "PS5"}))
	assert.Equal(t, "Unknown", firstPlatformOrUnknown(nil))
	assert.Equal(t, "Unknown", firstPlatformOrUnknown([]string{}))
}

func TestStrPtr(t *testing.T) {
	s := "x"
	assert.Equal(t, s, *strPtr(s))
}

func TestInt32Ptr(t *testing.T) {
	var i int32 = 7
	assert.Equal(t, i, *int32Ptr(i))
}

func TestGameRepository_GetById_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.GetItemInput) bool {
		return in.TableName != nil && *in.TableName == "t" &&
			assertStringAttr(t, in.Key, "PK", "GAME#1") &&
			assertStringAttr(t, in.Key, "SK", "META#1")
	})).Return(&dynamodb.GetItemOutput{
		Item: makeGameItem("1", "Example", "RPG", "PC"),
	}, nil)

	g, err := repo.GetById(context.Background(), domain.NewGameId("1"))
	require.NoError(t, err)
	assert.Equal(t, "Example", g.Title)
	assert.Equal(t, "RPG", g.Genre)
	assert.Equal(t, []string{"PC"}, g.Platforms)
	assert.Equal(t, []string{"Single player"}, g.GameModes)
}

func TestGameRepository_GetById_NotFound(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: nil}, nil)

	_, err := repo.GetById(context.Background(), domain.NewGameId("x"))
	assert.True(t, errors.IsNotFound(err))
}

func TestGameRepository_GetById_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.GetById(context.Background(), domain.NewGameId("e"))
	assert.Error(t, err)
}

func TestGameRepository_GetById_UnmarshalError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	item := map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "GAME#1"},
		"SK":          &types.AttributeValueMemberS{Value: "META#1"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "not-a-valid-time"},
	}
	mc.On("GetItem", mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: item}, nil)

	_, err := repo.GetById(context.Background(), domain.NewGameId("1"))
	assert.Error(t, err)
}

func TestGameRepository_SearchByTitle_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "title-index" &&
			in.KeyConditionExpression != nil &&
			*in.KeyConditionExpression == "GSI2PK = :pk AND begins_with(GSI2SK, :prefix)"
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{makeGameItem("1", "Example", "RPG", "PC")},
	}, nil)

	games, err := repo.SearchByTitle(context.Background(), "Example", 10)
	require.NoError(t, err)
	require.Len(t, games, 1)
	assert.Equal(t, "Example", games[0].Title)
}

func TestGameRepository_SearchByTitle_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.SearchByTitle(context.Background(), "q", 10)
	assert.Error(t, err)
}

func TestGameRepository_SearchByTitle_LimitZero(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.Limit != nil && *in.Limit == 20
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil)

	_, err := repo.SearchByTitle(context.Background(), "q", 0)
	assert.NoError(t, err)
}

func TestGameRepository_BatchGetByIDs_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	mc.On("BatchGetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.BatchGetItemInput) bool {
		_, ok := in.RequestItems["t"]
		return ok
	})).Return(&dynamodb.BatchGetItemOutput{
		Responses: map[string][]map[string]types.AttributeValue{
			"t": {
				makeGameItem("1", "Game One", "Action", "PC"),
				makeGameItem("2", "Game Two", "RPG", "PS5"),
			},
		},
	}, nil)

	ids := []domain.GameId{domain.NewGameId("1"), domain.NewGameId("2")}
	result, err := repo.BatchGetByIDs(context.Background(), ids)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Game One", result[domain.NewGameId("1")].Title)
	assert.Equal(t, "Game Two", result[domain.NewGameId("2")].Title)
}

func TestGameRepository_BatchGetByIDs_EmptyList(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	result, err := repo.BatchGetByIDs(context.Background(), []domain.GameId{})
	require.NoError(t, err)
	assert.Empty(t, result)
	mc.AssertNotCalled(t, "BatchGetItem", mock.Anything, mock.Anything)
}

func TestGameRepository_BatchGetByIDs_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	mc.On("BatchGetItem", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.BatchGetByIDs(context.Background(), []domain.GameId{domain.NewGameId("1")})
	assert.Error(t, err)
}

func TestGameRepository_BatchGetByIDs_UnmarshalError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	badItem := map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "GAME#1"},
		"SK":          &types.AttributeValueMemberS{Value: "META#1"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "not-a-valid-time"},
	}
	mc.On("BatchGetItem", mock.Anything, mock.Anything).Return(&dynamodb.BatchGetItemOutput{
		Responses: map[string][]map[string]types.AttributeValue{"t": {badItem}},
	}, nil)

	_, err := repo.BatchGetByIDs(context.Background(), []domain.GameId{domain.NewGameId("1")})
	assert.Error(t, err)
}

func TestGameRepository_Save_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	g, err := domain.NewGame(
		domain.NewGameId("1"),
		"Example",
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		[]string{"PC"},
		"Dev",
		"Pub",
		"Franchise",
		[]string{"Single player"},
		"1",
	)
	require.NoError(t, err)

	mc.On("PutItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.PutItemInput) bool {
		return in.TableName != nil && *in.TableName == "t" &&
			assertStringAttr(t, in.Item, "PK", "GAME#1") &&
			assertStringAttr(t, in.Item, "SK", "META#1") &&
			assertStringAttr(t, in.Item, "GSI1PK", "GENRE#RPG") &&
			assertStringAttr(t, in.Item, "GSI2PK", "TITLE_PREFIX#exa") &&
			assertStringAttr(t, in.Item, "GSI3PK", "PLATFORM#PC") &&
			assertStringListAttr(t, in.Item, "platforms", []string{"PC"}) &&
			assertStringListAttr(t, in.Item, "gameModes", []string{"Single player"})
	})).Return(&dynamodb.PutItemOutput{}, nil)

	assert.NoError(t, repo.Save(context.Background(), g))
}

func TestGameRepository_Save_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewGameDynamoRepository(mc, "t")

	g, err := domain.NewGame(
		domain.NewGameId("1"),
		"Example",
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		[]string{"PC"},
		"Dev",
		"Pub",
		"Franchise",
		[]string{"Single player"},
		"1",
	)
	require.NoError(t, err)

	mc.On("PutItem", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	assert.Error(t, repo.Save(context.Background(), g))
}
