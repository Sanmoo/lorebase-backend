package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFromDomain_MapsAllFields(t *testing.T) {
	b := &domain.Book{
		BookId:        domain.NewBookId("zyTCAlFPjgYC"),
		Title:         "The Hobbit",
		Authors:       []string{"J.R.R. Tolkien"},
		Isbn:          "9780547928227",
		PageCount:     300,
		CoverUrl:      "https://books.google.com/c.jpg",
		Publisher:     "Houghton Mifflin",
		PublishedDate: "1937-09-21",
		Description:   "Bilbo Baggins is a hobbit.",
		Genre:         "Fantasy",
		LastUpdated:   time.Now().UTC(),
	}

	resp := FromDomain(b)
	require.NotNil(t, resp)
	assert.Equal(t, "zyTCAlFPjgYC", resp.BookId)
	assert.Equal(t, "The Hobbit", resp.Title)
	assert.Equal(t, []string{"J.R.R. Tolkien"}, resp.Authors)
	assert.Equal(t, "9780547928227", resp.Isbn)
	assert.Equal(t, 300, resp.PageCount)
	assert.Equal(t, "https://books.google.com/c.jpg", resp.CoverUrl)
	assert.Equal(t, "Houghton Mifflin", resp.Publisher)
	assert.Equal(t, "1937-09-21", resp.PublishedDate)
	assert.Equal(t, "Bilbo Baggins is a hobbit.", resp.Description)
	assert.Equal(t, "Fantasy", resp.Genre)
}

func TestFromDomain_NilReturnsNil(t *testing.T) {
	assert.Nil(t, FromDomain(nil))
}

func TestFromDomain_CopiesAuthors(t *testing.T) {
	b := &domain.Book{
		BookId:  domain.NewBookId("vol-1"),
		Title:   "T",
		Authors: []string{"A"},
	}
	resp := FromDomain(b)
	resp.Authors[0] = "Changed"
	assert.Equal(t, "A", b.Authors[0], "mutating the response must not affect the domain aggregate")
}

func TestBookResponse_JSONShape(t *testing.T) {
	resp := &BookResponse{
		BookId: "vol-1",
		Title:  "Minimal",
	}
	raw, err := json.Marshal(resp)
	require.NoError(t, err)
	assert.JSONEq(t, `{"bookId":"vol-1","title":"Minimal"}`, string(raw))
}

func TestSearchResponse_JSONShape(t *testing.T) {
	resp := SearchResponse{
		Items: []BookResponse{{BookId: "vol-1", Title: "Dune"}},
		Query: "dune",
		Count: 1,
		Page:  1,
		Limit: 10,
	}
	raw, err := json.Marshal(resp)
	require.NoError(t, err)
	assert.JSONEq(t, `{"items":[{"bookId":"vol-1","title":"Dune"}],"query":"dune","count":1,"page":1,"limit":10}`, string(raw))
}

func TestBookBatchResponse_JSONShape(t *testing.T) {
	resp := BookBatchResponse{
		Books: []BookResponse{{BookId: "vol-1", Title: "Dune"}},
	}
	raw, err := json.Marshal(resp)
	require.NoError(t, err)
	assert.JSONEq(t, `{"books":[{"bookId":"vol-1","title":"Dune"}]}`, string(raw))
}

func TestValidateResponse_JSONShape(t *testing.T) {
	raw, err := json.Marshal(ValidateResponse{Exists: true})
	require.NoError(t, err)
	assert.JSONEq(t, `{"exists":true}`, string(raw))
}
