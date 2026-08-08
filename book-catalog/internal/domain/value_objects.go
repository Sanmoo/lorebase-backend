package domain

import "strings"

// BookId is a value object wrapping a book's unique identifier (the
// Google Books volume id). The value is trimmed of leading and trailing
// whitespace so that callers cannot accidentally construct an id that is
// only "empty" by virtue of incidental whitespace.
type BookId struct {
	value string
}

// NewBookId constructs a BookId from a raw string and trims surrounding
// whitespace. The trimmed value is the canonical form returned by String
// and used by IsEmpty.
func NewBookId(id string) BookId {
	return BookId{value: strings.TrimSpace(id)}
}

// String returns the canonical string form of the id.
func (b BookId) String() string {
	return b.value
}

// IsEmpty reports whether the id is the empty string. Note that
// NewBookId trims whitespace, so an id constructed from "   " is
// considered empty.
func (b BookId) IsEmpty() bool {
	return b.value == ""
}
