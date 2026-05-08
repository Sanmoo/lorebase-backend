package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseQueryParams_Ids(t *testing.T) {
	params := parseQueryParams("ids=1,2,3")
	assert.Equal(t, "1,2,3", params["ids"])
}

func TestParseQueryParams_Empty(t *testing.T) {
	params := parseQueryParams("")
	assert.Empty(t, params)
}
