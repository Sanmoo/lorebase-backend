package i18n

import (
	"embed"
	"testing"

	"github.com/stretchr/testify/assert"
)

//go:embed testdata/*.json
var testFS embed.FS

func TestBundle_T_ExactLocale(t *testing.T) {
	b, err := New(testFS, "testdata/*.json")
	assert.NoError(t, err)
	result := b.T("pt-BR", "greeting")
	assert.Equal(t, "Olá", result)
}

func TestBundle_T_FallbackToBaseLocale(t *testing.T) {
	b, err := New(testFS, "testdata/*.json")
	assert.NoError(t, err)
	result := b.T("pt", "greeting")
	assert.Equal(t, "Olá", result)
}

func TestBundle_T_FallbackToEnglish(t *testing.T) {
	b, err := New(testFS, "testdata/*.json")
	assert.NoError(t, err)
	result := b.T("de-DE", "greeting")
	assert.Equal(t, "Hello", result)
}

func TestBundle_T_KeyNotFound(t *testing.T) {
	b, err := New(testFS, "testdata/*.json")
	assert.NoError(t, err)
	result := b.T("en-US", "nonexistent")
	assert.Equal(t, "nonexistent", result)
}

func TestBundle_T_WithArgs(t *testing.T) {
	b, err := New(testFS, "testdata/*.json")
	assert.NoError(t, err)
	result := b.T("en-US", "welcome", "John")
	assert.Equal(t, "Welcome, John", result)
}
