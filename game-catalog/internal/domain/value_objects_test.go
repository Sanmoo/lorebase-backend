package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewGameId(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "trims whitespace", in: "  game_42  ", want: "game_42"},
		{name: "preserves inner spaces", in: "  game 42  ", want: "game 42"},
		{name: "empty stays empty", in: "", want: ""},
		{name: "only whitespace becomes empty", in: "   ", want: ""},
		{name: "plain id", in: "igdb-1020", want: "igdb-1020"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := NewGameId(tt.in)
			assert.Equal(t, tt.want, id.String())
		})
	}
}

func TestGameId_IsEmpty(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{name: "non-empty id", in: "1020", want: false},
		{name: "empty string", in: "", want: true},
		{name: "whitespace only", in: "   \t", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NewGameId(tt.in).IsEmpty())
		})
	}
}

func TestGameId_String(t *testing.T) {
	id := NewGameId("halo-1234")
	assert.Equal(t, "halo-1234", id.String())
}
