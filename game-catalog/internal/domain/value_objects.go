package domain

import "strings"

// GameId is a value object wrapping a game's unique identifier (typically the
// IGDB numeric id rendered as a string). The value is trimmed of leading and
// trailing whitespace so that callers cannot accidentally construct an id
// that is only "empty" by virtue of incidental whitespace.
type GameId struct {
	value string
}

// NewGameId constructs a GameId from a raw string and trims surrounding
// whitespace. The trimmed value is the canonical form returned by String
// and used by IsEmpty.
func NewGameId(id string) GameId {
	return GameId{value: strings.TrimSpace(id)}
}

// String returns the canonical string form of the id.
func (g GameId) String() string {
	return g.value
}

// IsEmpty reports whether the id is the empty string. Note that
// NewGameId trims whitespace, so an id constructed from "   " is
// considered empty.
func (g GameId) IsEmpty() bool {
	return g.value == ""
}
