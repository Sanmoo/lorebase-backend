package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewBookId_TrimsWhitespace(t *testing.T) {
	id := NewBookId("  zyTCAlFPjgYC  ")
	assert.Equal(t, "zyTCAlFPjgYC", id.String())
}

func TestBookId_IsEmpty(t *testing.T) {
	assert.True(t, NewBookId("").IsEmpty())
	assert.True(t, NewBookId("   ").IsEmpty(), "whitespace-only ids are empty after trimming")
	assert.False(t, NewBookId("zyTCAlFPjgYC").IsEmpty())
}
