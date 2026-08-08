package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBook_Valid(t *testing.T) {
	b, err := NewBook(
		NewBookId("zyTCAlFPjgYC"),
		"The Hobbit",
		[]string{"J.R.R. Tolkien"},
		"9780547928227",
		300,
		"https://books.google.com/cover.jpg",
		"Houghton Mifflin",
		"1937-09-21",
		"Bilbo Baggins is a hobbit who enjoys a comfortable life.",
		"Fantasy",
	)
	require.NoError(t, err)
	assert.Equal(t, "zyTCAlFPjgYC", b.BookId.String())
	assert.Equal(t, "The Hobbit", b.Title)
	assert.Equal(t, []string{"J.R.R. Tolkien"}, b.Authors)
	assert.Equal(t, "9780547928227", b.Isbn)
	assert.Equal(t, 300, b.PageCount)
	assert.Equal(t, "https://books.google.com/cover.jpg", b.CoverUrl)
	assert.Equal(t, "Houghton Mifflin", b.Publisher)
	assert.Equal(t, "1937-09-21", b.PublishedDate)
	assert.Equal(t, "Bilbo Baggins is a hobbit who enjoys a comfortable life.", b.Description)
	assert.Equal(t, "Fantasy", b.Genre)
	assert.False(t, b.LastUpdated.IsZero(), "LastUpdated must be stamped by the constructor")
}

func TestNewBook_RejectsEmptyBookId(t *testing.T) {
	b, err := NewBook(NewBookId("  "), "Title", nil, "", 0, "", "", "", "", "")
	require.Error(t, err)
	assert.Nil(t, b)
	assert.Contains(t, err.Error(), "bookId")
}

func TestNewBook_RejectsEmptyTitle(t *testing.T) {
	b, err := NewBook(NewBookId("id-1"), "", nil, "", 0, "", "", "", "", "")
	require.Error(t, err)
	assert.Nil(t, b)
	assert.Contains(t, err.Error(), "title")
}

func TestNewBook_CopiesAuthors(t *testing.T) {
	authors := []string{"Author One", "Author Two"}
	b, err := NewBook(NewBookId("id-1"), "Title", authors, "", 0, "", "", "", "", "")
	require.NoError(t, err)

	authors[0] = "Mutated"
	assert.Equal(t, "Author One", b.Authors[0], "mutating the input slice must not affect the aggregate")
	b.Authors[1] = "Mutated"
	assert.Equal(t, "Author Two", authors[1], "mutating the aggregate must not affect the caller's slice")
}

func TestUpdateMetadata_AppliesAllFields(t *testing.T) {
	b, err := NewBook(NewBookId("id-1"), "Old Title", []string{"Old Author"}, "old-isbn", 1, "", "", "", "", "")
	require.NoError(t, err)
	b.LastUpdated = time.Time{} // zero it so the bump is observable

	err = b.UpdateMetadata(
		"New Title",
		[]string{"New Author"},
		"9780547928227",
		320,
		"https://books.google.com/new.jpg",
		"New Publisher",
		"2020-01-01",
		"New description.",
		"Science Fiction",
	)
	require.NoError(t, err)
	assert.Equal(t, "New Title", b.Title)
	assert.Equal(t, []string{"New Author"}, b.Authors)
	assert.Equal(t, "9780547928227", b.Isbn)
	assert.Equal(t, 320, b.PageCount)
	assert.Equal(t, "https://books.google.com/new.jpg", b.CoverUrl)
	assert.Equal(t, "New Publisher", b.Publisher)
	assert.Equal(t, "2020-01-01", b.PublishedDate)
	assert.Equal(t, "New description.", b.Description)
	assert.Equal(t, "Science Fiction", b.Genre)
	assert.False(t, b.LastUpdated.IsZero(), "LastUpdated must be bumped by the update")
}

func TestUpdateMetadata_RejectsEmptyTitle(t *testing.T) {
	b, err := NewBook(NewBookId("id-1"), "Old Title", nil, "", 0, "", "", "", "", "")
	require.NoError(t, err)

	err = b.UpdateMetadata("", nil, "", 0, "", "", "", "", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "title")
	assert.Equal(t, "Old Title", b.Title, "a failed update must not mutate the aggregate")
}

func TestUpdateMetadata_CopiesAuthors(t *testing.T) {
	b, err := NewBook(NewBookId("id-1"), "Title", nil, "", 0, "", "", "", "", "")
	require.NoError(t, err)

	authors := []string{"A", "B"}
	require.NoError(t, b.UpdateMetadata("Title", authors, "", 0, "", "", "", "", ""))
	authors[0] = "Changed"
	assert.Equal(t, "A", b.Authors[0])
}
