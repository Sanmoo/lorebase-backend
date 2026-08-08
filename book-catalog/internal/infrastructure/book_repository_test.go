package infrastructure

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func makeBookItem(bookId, title, genre string) map[string]types.AttributeValue {
	now := time.Now().UTC().Format(time.RFC3339)
	return map[string]types.AttributeValue{
		"PK":            &types.AttributeValueMemberS{Value: "BOOK#" + bookId},
		"SK":            &types.AttributeValueMemberS{Value: "META#" + bookId},
		"bookId":        &types.AttributeValueMemberS{Value: bookId},
		"title":         &types.AttributeValueMemberS{Value: title},
		"authors":       &types.AttributeValueMemberL{Value: []types.AttributeValue{&types.AttributeValueMemberS{Value: "Author"}}},
		"isbn":          &types.AttributeValueMemberS{Value: "9780547928227"},
		"pageCount":     &types.AttributeValueMemberN{Value: "300"},
		"coverUrl":      &types.AttributeValueMemberS{Value: "https://books.google.com/c.jpg"},
		"publisher":     &types.AttributeValueMemberS{Value: "Pub"},
		"publishedDate": &types.AttributeValueMemberS{Value: "1937-09-21"},
		"description":   &types.AttributeValueMemberS{Value: "desc"},
		"genre":         &types.AttributeValueMemberS{Value: genre},
		"lastUpdated":   &types.AttributeValueMemberS{Value: now},
		"GSI1PK":        &types.AttributeValueMemberS{Value: "GENRE#" + genre},
		"GSI1SK":        &types.AttributeValueMemberS{Value: "TITLE#" + title},
		"GSI2PK":        &types.AttributeValueMemberS{Value: "TITLE_PREFIX#" + titlePrefix(title)},
		"GSI2SK":        &types.AttributeValueMemberS{Value: "TITLE#" + title},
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

func TestNewBookDynamoRepository(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "table")
	assert.NotNil(t, repo)
}

func TestBookToRecord_Success(t *testing.T) {
	now := time.Now().UTC()
	b := &domain.Book{
		BookId:        domain.NewBookId("zyTCAlFPjgYC"),
		Title:         "The Hobbit",
		Authors:       []string{"J.R.R. Tolkien"},
		Isbn:          "9780547928227",
		PageCount:     300,
		CoverUrl:      "https://books.google.com/c.jpg",
		Publisher:     "Houghton Mifflin",
		PublishedDate: "1937-09-21",
		Description:   "desc",
		Genre:         "Fantasy",
		LastUpdated:   now,
	}

	rec := bookToRecord(b)

	assert.Equal(t, "BOOK#zyTCAlFPjgYC", rec.PK)
	assert.Equal(t, "META#zyTCAlFPjgYC", rec.SK)
	assert.Equal(t, "zyTCAlFPjgYC", rec.BookId)
	assert.Equal(t, "The Hobbit", rec.Title)
	assert.Equal(t, []string{"J.R.R. Tolkien"}, rec.Authors)
	assert.Equal(t, "9780547928227", rec.Isbn)
	assert.Equal(t, 300, rec.PageCount)
	assert.Equal(t, "https://books.google.com/c.jpg", rec.CoverUrl)
	assert.Equal(t, "Houghton Mifflin", rec.Publisher)
	assert.Equal(t, "1937-09-21", rec.PublishedDate)
	assert.Equal(t, "desc", rec.Description)
	assert.Equal(t, "Fantasy", rec.Genre)
	assert.Equal(t, now, rec.LastUpdated)
	// GSI keys: genre-index and title-index
	assert.Equal(t, "GENRE#Fantasy", rec.GSI1PK)
	assert.Equal(t, "TITLE#the hobbit", rec.GSI1SK)
	assert.Equal(t, "TITLE_PREFIX#the", rec.GSI2PK)
	assert.Equal(t, "TITLE#the hobbit", rec.GSI2SK)
}

func TestBookToRecord_UnknownGenreSentinel(t *testing.T) {
	b := &domain.Book{
		BookId: domain.NewBookId("id-1"),
		Title:  "No Genre",
	}
	rec := bookToRecord(b)
	assert.Equal(t, "GENRE#Unknown", rec.GSI1PK)
}

func TestBookToRecord_CopiesAuthors(t *testing.T) {
	b := &domain.Book{
		BookId:  domain.NewBookId("id-1"),
		Title:   "T",
		Authors: []string{"A"},
	}
	rec := bookToRecord(b)
	rec.Authors[0] = "Changed"
	assert.Equal(t, "A", b.Authors[0], "mutating the record must not affect the aggregate")
}

func TestRecordToBook_RoundTrip(t *testing.T) {
	now := time.Now().UTC()
	b := &domain.Book{
		BookId:        domain.NewBookId("zyTCAlFPjgYC"),
		Title:         "The Hobbit",
		Authors:       []string{"J.R.R. Tolkien"},
		Isbn:          "9780547928227",
		PageCount:     300,
		CoverUrl:      "https://books.google.com/c.jpg",
		Publisher:     "Houghton Mifflin",
		PublishedDate: "1937-09-21",
		Description:   "desc",
		Genre:         "Fantasy",
		LastUpdated:   now,
	}
	got := recordToBook(bookToRecord(b))
	assert.Equal(t, b.BookId, got.BookId)
	assert.Equal(t, b.Title, got.Title)
	assert.Equal(t, b.Authors, got.Authors)
	assert.Equal(t, b.Isbn, got.Isbn)
	assert.Equal(t, b.PageCount, got.PageCount)
	assert.Equal(t, b.CoverUrl, got.CoverUrl)
	assert.Equal(t, b.Publisher, got.Publisher)
	assert.Equal(t, b.PublishedDate, got.PublishedDate)
	assert.Equal(t, b.Description, got.Description)
	assert.Equal(t, b.Genre, got.Genre)
	assert.Equal(t, b.LastUpdated, got.LastUpdated)
}

func TestGetById_Found(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	item := makeBookItem("zyTCAlFPjgYC", "The Hobbit", "Fantasy")
	mc.On("GetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.GetItemInput) bool {
		return *in.TableName == "book-table" &&
			in.Key["PK"].(*types.AttributeValueMemberS).Value == "BOOK#zyTCAlFPjgYC" &&
			in.Key["SK"].(*types.AttributeValueMemberS).Value == "META#zyTCAlFPjgYC"
	})).Return(&dynamodb.GetItemOutput{Item: item}, nil)

	book, err := repo.GetById(context.Background(), domain.NewBookId("zyTCAlFPjgYC"))
	require.NoError(t, err)
	require.NotNil(t, book)
	assert.Equal(t, "The Hobbit", book.Title)
	assert.Equal(t, []string{"Author"}, book.Authors)
	assert.Equal(t, 300, book.PageCount)
	mc.AssertExpectations(t)
}

func TestGetById_MissingReturnsNotFound(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	mc.On("GetItem", mock.Anything, mock.Anything).Return(&dynamodb.GetItemOutput{Item: nil}, nil)

	_, err := repo.GetById(context.Background(), domain.NewBookId("missing"))
	require.Error(t, err)
	assert.True(t, errors.IsNotFound(err))
	mc.AssertExpectations(t)
}

func TestGetById_ClientErrorPropagates(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	mc.On("GetItem", mock.Anything, mock.Anything).Return(nil, context.DeadlineExceeded)

	_, err := repo.GetById(context.Background(), domain.NewBookId("id"))
	require.Error(t, err)
	mc.AssertExpectations(t)
}

func TestSearchByTitle_QueriesTitleIndex(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	items := []map[string]types.AttributeValue{
		makeBookItem("vol-1", "The Hobbit", "Fantasy"),
		makeBookItem("vol-2", "The Silmarillion", "Fantasy"),
	}
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		if *in.TableName != "book-table" || *in.IndexName != "title-index" {
			return false
		}
		if *in.KeyConditionExpression != "GSI2PK = :pk AND begins_with(GSI2SK, :prefix)" {
			return false
		}
		pk := in.ExpressionAttributeValues[":pk"].(*types.AttributeValueMemberS).Value
		prefix := in.ExpressionAttributeValues[":prefix"].(*types.AttributeValueMemberS).Value
		return pk == "TITLE_PREFIX#the" && prefix == "TITLE#the hobbit"
	})).Return(&dynamodb.QueryOutput{Items: items}, nil)

	books, err := repo.SearchByTitle(context.Background(), "the hobbit", 20)
	require.NoError(t, err)
	require.Len(t, books, 2)
	assert.Equal(t, "vol-1", books[0].BookId.String())
	assert.Equal(t, "The Hobbit", books[0].Title)
	mc.AssertExpectations(t)
}

func TestSearchByTitle_DefaultLimit(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return *in.TableName == "book-table" && *in.Limit == int32(20)
	})).Return(&dynamodb.QueryOutput{Items: nil}, nil)

	_, err := repo.SearchByTitle(context.Background(), "hobbit", 0)
	require.NoError(t, err)
	mc.AssertExpectations(t)
}

func TestSearchByTitle_ClientErrorPropagates(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	mc.On("Query", mock.Anything, mock.Anything).Return(nil, context.DeadlineExceeded)

	_, err := repo.SearchByTitle(context.Background(), "hobbit", 10)
	require.Error(t, err)
	mc.AssertExpectations(t)
}

func TestBatchGetByIDs_ChunksAndMerges(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	// Two batches: 100 + 1 ids exercise the chunk boundary.
	ids := make([]domain.BookId, 0, 101)
	for i := 0; i < 101; i++ {
		ids = append(ids, domain.NewBookId("vol-"+string(rune('a'+i%26))+string(rune('0'+i%10))))
	}

	firstKeys := make([]map[string]types.AttributeValue, 0, 100)
	secondKeys := make([]map[string]types.AttributeValue, 0, 1)
	for i, id := range ids {
		keys := map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "BOOK#" + id.String()},
			"SK": &types.AttributeValueMemberS{Value: "META#" + id.String()},
		}
		if i < 100 {
			firstKeys = append(firstKeys, keys)
		} else {
			secondKeys = append(secondKeys, keys)
		}
	}

	firstItem := makeBookItem(ids[0].String(), "First", "Fantasy")
	secondItem := makeBookItem(ids[100].String(), "Second", "Sci-Fi")
	mc.On("BatchGetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.BatchGetItemInput) bool {
		keys := in.RequestItems["book-table"].Keys
		if len(keys) != 100 {
			return false
		}
		return keys[0]["PK"].(*types.AttributeValueMemberS).Value == firstKeys[0]["PK"].(*types.AttributeValueMemberS).Value
	})).Return(&dynamodb.BatchGetItemOutput{
		Responses: map[string][]map[string]types.AttributeValue{"book-table": {firstItem}},
	}, nil)
	mc.On("BatchGetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.BatchGetItemInput) bool {
		keys := in.RequestItems["book-table"].Keys
		if len(keys) != 1 {
			return false
		}
		return keys[0]["PK"].(*types.AttributeValueMemberS).Value == secondKeys[0]["PK"].(*types.AttributeValueMemberS).Value
	})).Return(&dynamodb.BatchGetItemOutput{
		Responses: map[string][]map[string]types.AttributeValue{"book-table": {secondItem}},
	}, nil)

	got, err := repo.BatchGetByIDs(context.Background(), ids)
	require.NoError(t, err)
	assert.Len(t, got, 2)
	assert.Equal(t, "First", got[ids[0]].Title)
	assert.Equal(t, "Second", got[ids[100]].Title)
	mc.AssertExpectations(t)
}

func TestBatchGetByIDs_Empty(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	got, err := repo.BatchGetByIDs(context.Background(), nil)
	require.NoError(t, err)
	assert.Empty(t, got)
	mc.AssertNotCalled(t, "BatchGetItem", mock.Anything, mock.Anything)
}

func TestBatchGetByIDs_ClientErrorPropagates(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	mc.On("BatchGetItem", mock.Anything, mock.Anything).Return(nil, context.DeadlineExceeded)

	_, err := repo.BatchGetByIDs(context.Background(), []domain.BookId{domain.NewBookId("1")})
	require.Error(t, err)
	mc.AssertExpectations(t)
}

func TestGetById_UnmarshalError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	item := map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "BOOK#1"},
		"SK":          &types.AttributeValueMemberS{Value: "META#1"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "not-a-valid-time"},
	}
	mc.On("GetItem", mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: item}, nil)

	_, err := repo.GetById(context.Background(), domain.NewBookId("1"))
	assert.Error(t, err)
	mc.AssertExpectations(t)
}

func TestBatchGetByIDs_UnmarshalError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	badItem := map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "BOOK#1"},
		"SK":          &types.AttributeValueMemberS{Value: "META#1"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "not-a-valid-time"},
	}
	mc.On("BatchGetItem", mock.Anything, mock.Anything).
		Return(&dynamodb.BatchGetItemOutput{
			Responses: map[string][]map[string]types.AttributeValue{"book-table": {badItem}},
		}, nil)

	_, err := repo.BatchGetByIDs(context.Background(), []domain.BookId{domain.NewBookId("1")})
	assert.Error(t, err)
	mc.AssertExpectations(t)
}

func TestSave_PutsRecord(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	b := &domain.Book{
		BookId:  domain.NewBookId("vol-1"),
		Title:   "Dune",
		Authors: []string{"Frank Herbert"},
		Genre:   "Science Fiction",
	}

	mc.On("PutItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.PutItemInput) bool {
		if *in.TableName != "book-table" {
			return false
		}
		return in.Item["PK"].(*types.AttributeValueMemberS).Value == "BOOK#vol-1" &&
			in.Item["GSI2PK"].(*types.AttributeValueMemberS).Value == "TITLE_PREFIX#dun" &&
			in.Item["GSI2SK"].(*types.AttributeValueMemberS).Value == "TITLE#dune"
	})).Return(&dynamodb.PutItemOutput{}, nil)

	err := repo.Save(context.Background(), b)
	require.NoError(t, err)
	mc.AssertExpectations(t)
}

func TestSave_ClientErrorPropagates(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewBookDynamoRepository(mc, "book-table")

	b := &domain.Book{BookId: domain.NewBookId("vol-1"), Title: "Dune"}
	mc.On("PutItem", mock.Anything, mock.Anything).Return(nil, context.DeadlineExceeded)

	err := repo.Save(context.Background(), b)
	require.Error(t, err)
	mc.AssertExpectations(t)
}

func TestTitlePrefix(t *testing.T) {
	assert.Equal(t, "the", titlePrefix("The Hobbit"))
	assert.Equal(t, "dun", titlePrefix("Dune"))
	assert.Equal(t, "go", titlePrefix("Go"))
	assert.Equal(t, "it", titlePrefix("It"))
}

func TestRecordToBooks_SkipsUnmarshalableItems(t *testing.T) {
	badItem := map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "BOOK#bad"},
		"SK":          &types.AttributeValueMemberS{Value: "META#bad"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "not-a-valid-time"},
	}
	items := []map[string]types.AttributeValue{
		makeBookItem("vol-1", "Valid", "Fantasy"),
		badItem,
	}
	books := recordsToBooks(items)
	require.Len(t, books, 1)
	assert.Equal(t, "vol-1", books[0].BookId.String())
}

func TestRecordToBook_Unmarshal(t *testing.T) {
	item := makeBookItem("vol-1", "Dune", "Science Fiction")
	var rec bookRecord
	require.NoError(t, attributevalue.UnmarshalMap(item, &rec))
	assert.Equal(t, 300, rec.PageCount)
	assert.Equal(t, []string{"Author"}, rec.Authors)
}
