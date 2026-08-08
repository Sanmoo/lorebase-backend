package domain

import (
	"time"

	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

// Book is the aggregate root for a single book record. It carries the
// metadata needed to present a book (title, authors, cover, description,
// etc.) along with the genre attribute required by the user-tracking
// discovery summary. The BookId is the Google Books volume id (ADR-0001);
// ISBN is an attribute for search and display, never the identity.
type Book struct {
	BookId        BookId
	Title         string
	Authors       []string
	Isbn          string
	PageCount     int
	CoverUrl      string
	Publisher     string
	PublishedDate string
	Description   string
	Genre         string
	LastUpdated   time.Time
}

// NewBook constructs a Book aggregate. The id and title are required.
// Authors is defensively copied so that the caller can safely reuse or
// mutate the input slice without affecting the aggregate.
func NewBook(
	id BookId,
	title string,
	authors []string,
	isbn string,
	pageCount int,
	coverUrl, publisher, publishedDate, description, genre string,
) (*Book, error) {
	if id.IsEmpty() {
		return nil, errors.NewValidation("bookId", "cannot be empty")
	}
	if title == "" {
		return nil, errors.NewValidation("title", "cannot be empty")
	}
	return &Book{
		BookId:        id,
		Title:         title,
		Authors:       append([]string(nil), authors...),
		Isbn:          isbn,
		PageCount:     pageCount,
		CoverUrl:      coverUrl,
		Publisher:     publisher,
		PublishedDate: publishedDate,
		Description:   description,
		Genre:         genre,
		LastUpdated:   time.Now().UTC(),
	}, nil
}

// UpdateMetadata applies a full set of metadata fields to the aggregate,
// defensively copying the Authors slice and bumping LastUpdated. Title
// is required and a validation error is returned when empty.
func (b *Book) UpdateMetadata(
	title string,
	authors []string,
	isbn string,
	pageCount int,
	coverUrl, publisher, publishedDate, description, genre string,
) error {
	if title == "" {
		return errors.NewValidation("title", "cannot be empty")
	}
	b.Title = title
	b.Authors = append([]string(nil), authors...)
	b.Isbn = isbn
	b.PageCount = pageCount
	b.CoverUrl = coverUrl
	b.Publisher = publisher
	b.PublishedDate = publishedDate
	b.Description = description
	b.Genre = genre
	b.LastUpdated = time.Now().UTC()
	return nil
}
