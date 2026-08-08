package infrastructure

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/ports"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

// defaultSearchLimit is used by SearchByTitle when the caller passes a
// limit of zero. The value is intentionally generous to provide a
// reasonable out-of-the-box experience without an explicit limit.
const defaultSearchLimit = 20

// unknownGenre is the sentinel used in the genre-index GSI partition
// key for records that lack a genre. The same value is used in both
// code paths so the GSI queries can target "GENRE#Unknown"
// deterministically.
const unknownGenre = "Unknown"

// BookDynamoRepository is the DynamoDB-backed implementation of
// ports.BookRepository. It is the only place in the service that talks
// to AWS DynamoDB; the application layer interacts with the port.
type BookDynamoRepository struct {
	client    sharedaws.DynamoDBClient
	tableName string
}

// NewBookDynamoRepository constructs a repository that targets the given
// DynamoDB table. The shared DynamoDBClient interface is used so that
// tests can swap in a mock client.
func NewBookDynamoRepository(client sharedaws.DynamoDBClient, tableName string) ports.BookRepository {
	return &BookDynamoRepository{
		client:    client,
		tableName: tableName,
	}
}

// bookRecord is the DynamoDB row representation of a book. Tags map the
// Go fields to the DynamoDB attribute names; PK/SK and the GSI keys
// are computed from the domain fields by bookToRecord.
type bookRecord struct {
	PK            string    `dynamodbav:"PK"`
	SK            string    `dynamodbav:"SK"`
	BookId        string    `dynamodbav:"bookId"`
	Title         string    `dynamodbav:"title"`
	Authors       []string  `dynamodbav:"authors"`
	Isbn          string    `dynamodbav:"isbn"`
	PageCount     int       `dynamodbav:"pageCount"`
	CoverUrl      string    `dynamodbav:"coverUrl"`
	Publisher     string    `dynamodbav:"publisher"`
	PublishedDate string    `dynamodbav:"publishedDate"`
	Description   string    `dynamodbav:"description"`
	Genre         string    `dynamodbav:"genre"`
	LastUpdated   time.Time `dynamodbav:"lastUpdated"`
	GSI1PK        string    `dynamodbav:"GSI1PK"`
	GSI1SK        string    `dynamodbav:"GSI1SK"`
	GSI2PK        string    `dynamodbav:"GSI2PK"`
	GSI2SK        string    `dynamodbav:"GSI2SK"`
}

// GetById fetches a single book by its id. It returns
// errors.NewNotFound("Book") when the key is missing.
func (r *BookDynamoRepository) GetById(ctx context.Context, id domain.BookId) (*domain.Book, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: strPtr(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("BOOK#%s", id.String())},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("META#%s", id.String())},
		},
	})
	if err != nil {
		return nil, err
	}
	if result.Item == nil {
		return nil, errors.NewNotFound("Book")
	}

	var rec bookRecord
	if err := attributevalue.UnmarshalMap(result.Item, &rec); err != nil {
		return nil, err
	}
	return recordToBook(rec), nil
}

// SearchByTitle queries the title-index GSI for books whose title
// starts with the supplied query (case-insensitive). The query
// expression targets GSI2PK (TITLE_PREFIX#<3-char prefix>) and uses
// begins_with on GSI2SK (TITLE#<lowercased title>) so the partition
// pruning is coarse but the row-level filter is precise.
func (r *BookDynamoRepository) SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Book, error) {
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
	return recordsToBooks(result.Items), nil
}

// BatchGetByIDs reads multiple books in a single round-trip. Ids are
// chunked in groups of 100 (the DynamoDB BatchGetItem limit) and the
// returned map is keyed by BookId. Missing ids are simply absent from
// the result.
func (r *BookDynamoRepository) BatchGetByIDs(ctx context.Context, ids []domain.BookId) (map[domain.BookId]*domain.Book, error) {
	if len(ids) == 0 {
		return map[domain.BookId]*domain.Book{}, nil
	}

	const maxBatchSize = 100
	result := make(map[domain.BookId]*domain.Book, len(ids))

	for i := 0; i < len(ids); i += maxBatchSize {
		end := i + maxBatchSize
		if end > len(ids) {
			end = len(ids)
		}
		batch := ids[i:end]

		keys := make([]map[string]types.AttributeValue, 0, len(batch))
		for _, id := range batch {
			keys = append(keys, map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("BOOK#%s", id.String())},
				"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("META#%s", id.String())},
			})
		}

		output, err := r.client.BatchGetItem(ctx, &dynamodb.BatchGetItemInput{
			RequestItems: map[string]types.KeysAndAttributes{
				r.tableName: {Keys: keys},
			},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to batch get books: %w", err)
		}

		responses := output.Responses[r.tableName]
		for _, item := range responses {
			var rec bookRecord
			if err := attributevalue.UnmarshalMap(item, &rec); err != nil {
				return nil, fmt.Errorf("failed to unmarshal book record: %w", err)
			}
			book := recordToBook(rec)
			if book != nil {
				result[book.BookId] = book
			}
		}
	}

	return result, nil
}

// Save persists a book aggregate, replacing any existing record with
// the same id. The GSI keys are recomputed from the current field
// values so the record is consistent with the domain state.
func (r *BookDynamoRepository) Save(ctx context.Context, book *domain.Book) error {
	rec := bookToRecord(book)
	item, _ := attributevalue.MarshalMap(rec)

	_, err := r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: strPtr(r.tableName),
		Item:      item,
	})
	return err
}

// bookToRecord converts a domain.Book into the DynamoDB row shape. The
// genre-index partition key falls back to "Unknown" for a missing genre
// so the row can still be retrieved via the secondary index.
func bookToRecord(b *domain.Book) bookRecord {
	genre := b.Genre
	if genre == "" {
		genre = unknownGenre
	}

	return bookRecord{
		PK:            fmt.Sprintf("BOOK#%s", b.BookId.String()),
		SK:            fmt.Sprintf("META#%s", b.BookId.String()),
		BookId:        b.BookId.String(),
		Title:         b.Title,
		Authors:       append([]string(nil), b.Authors...),
		Isbn:          b.Isbn,
		PageCount:     b.PageCount,
		CoverUrl:      b.CoverUrl,
		Publisher:     b.Publisher,
		PublishedDate: b.PublishedDate,
		Description:   b.Description,
		Genre:         b.Genre,
		LastUpdated:   b.LastUpdated,
		GSI1PK:        fmt.Sprintf("GENRE#%s", genre),
		GSI1SK:        fmt.Sprintf("TITLE#%s", strings.ToLower(b.Title)),
		GSI2PK:        fmt.Sprintf("TITLE_PREFIX#%s", titlePrefix(b.Title)),
		GSI2SK:        fmt.Sprintf("TITLE#%s", strings.ToLower(b.Title)),
	}
}

// recordToBook is the inverse of bookToRecord. It defensively copies
// the Authors slice so a caller mutating the returned book does not
// affect the original record.
func recordToBook(rec bookRecord) *domain.Book {
	return &domain.Book{
		BookId:        domain.NewBookId(rec.BookId),
		Title:         rec.Title,
		Authors:       append([]string(nil), rec.Authors...),
		Isbn:          rec.Isbn,
		PageCount:     rec.PageCount,
		CoverUrl:      rec.CoverUrl,
		Publisher:     rec.Publisher,
		PublishedDate: rec.PublishedDate,
		Description:   rec.Description,
		Genre:         rec.Genre,
		LastUpdated:   rec.LastUpdated,
	}
}

// recordsToBooks maps a slice of DynamoDB items to a slice of
// *domain.Book, skipping any items that fail to unmarshal. The
// returned slice is non-nil but may be shorter than the input.
func recordsToBooks(items []map[string]types.AttributeValue) []*domain.Book {
	books := make([]*domain.Book, 0, len(items))
	for _, item := range items {
		var rec bookRecord
		if err := attributevalue.UnmarshalMap(item, &rec); err != nil {
			continue
		}
		books = append(books, recordToBook(rec))
	}
	return books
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
