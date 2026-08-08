package dto

import "github.com/lorebase/lorebase-backend/book-catalog/internal/domain"

// BookResponse is the public projection of a single book record sent
// over the API. The struct uses `omitempty` for fields that are
// optional or may be missing for sparsely-populated books (e.g. no
// description or publisher).
type BookResponse struct {
	BookId        string   `json:"bookId"`
	Title         string   `json:"title"`
	Authors       []string `json:"authors,omitempty"`
	Isbn          string   `json:"isbn,omitempty"`
	PageCount     int      `json:"pageCount,omitempty"`
	CoverUrl      string   `json:"coverUrl,omitempty"`
	Publisher     string   `json:"publisher,omitempty"`
	PublishedDate string   `json:"publishedDate,omitempty"`
	Description   string   `json:"description,omitempty"`
	Genre         string   `json:"genre,omitempty"`
}

// SearchResponse is the body returned for book search requests. Items
// is the list of hits, Query echoes the original query, Count is the
// number of items returned, and Page/Limit capture the pagination
// state used when querying the upstream provider.
type SearchResponse struct {
	Items []BookResponse `json:"items"`
	Query string         `json:"query"`
	Count int            `json:"count"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}

// BookBatchResponse wraps multiple BookResponses for batch-fetch
// endpoints (e.g. GET /books?ids=...). It is keyed by the JSON field
// "books" to keep the response shape stable across consumers.
type BookBatchResponse struct {
	Books []BookResponse `json:"books"`
}

// ValidateResponse is the body returned for media validation lookups
// (e.g. GET /validate?mediaId=...). Exists indicates whether the
// supplied id is known to the catalogue.
type ValidateResponse struct {
	Exists bool `json:"exists"`
}

// FromDomain projects a domain.Book onto its public BookResponse form.
// It returns nil for a nil book and defensively copies the Authors
// slice so the response can be safely mutated by the caller without
// leaking the domain's backing arrays.
func FromDomain(b *domain.Book) *BookResponse {
	if b == nil {
		return nil
	}
	return &BookResponse{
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
	}
}
