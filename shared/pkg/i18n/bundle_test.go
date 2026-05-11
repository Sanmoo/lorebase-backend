package i18n

import (
	"embed"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
)

type readFileErrFS struct {
	fs.FS
}

func (r readFileErrFS) ReadFile(string) ([]byte, error) {
	return nil, fs.ErrNotExist
}

//go:embed testdata/*.json
var testFS embed.FS

//go:embed testdata/err/invalid.json
var errTestFS embed.FS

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

func TestBundle_New_InvalidGlob(t *testing.T) {
	b, err := New(testFS, "[invalid")
	assert.Error(t, err)
	assert.Nil(t, b)
}

func TestBundle_New_NoMatchingFiles(t *testing.T) {
	b, err := New(testFS, "nonexistent/*.json")
	assert.NoError(t, err)
	assert.NotNil(t, b)
}

func TestBundle_New_InvalidJSON(t *testing.T) {
	b, err := New(errTestFS, "testdata/err/*.json")
	assert.Error(t, err)
	assert.Nil(t, b)
}

func TestBundle_New_ReadFileError(t *testing.T) {
	b, err := New(readFileErrFS{testFS}, "testdata/*.json")
	assert.Error(t, err)
	assert.Nil(t, b)
}
