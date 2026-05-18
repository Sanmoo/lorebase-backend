package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSeries_SetLocalizedData(t *testing.T) {
	s := &Series{
		SeriesId:        NewSeriesId("123"),
		Genre:           "Comedy",
		Localized:       map[string]LocalizedData{},
		LocaleFetchedAt: map[string]time.Time{},
	}
	s.SetLocalizedData("pt-BR", "B99", "Sobre...", "/pt.jpg")

	assert.Equal(t, "B99", s.Localized["pt-BR"].Title)
	assert.Equal(t, "Sobre...", s.Localized["pt-BR"].Description)
	assert.Equal(t, "/pt.jpg", s.Localized["pt-BR"].PosterUrl)
	assert.False(t, s.LocaleFetchedAt["pt-BR"].IsZero())
}

func TestSeries_ApplyLocale_Exact(t *testing.T) {
	s := &Series{
		SeriesId: NewSeriesId("123"),
		Genre:    "Comedy",
		Localized: map[string]LocalizedData{
			"pt-BR": {Title: "B99 PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
		},
	}
	s.ApplyLocale("pt-BR")
	assert.Equal(t, "B99 PT", s.Title)
	assert.Equal(t, "Desc PT", s.Description)
	assert.Equal(t, "/pt.jpg", s.PosterUrl)
}

func TestSeries_NeedsMetadataEnrichment_TotalSeasonsZero(t *testing.T) {
	s := &Series{
		SeriesId:      NewSeriesId("123"),
		SchemaVersion: CurrentSchemaVersion,
		TotalSeasons:  0,
		Language:      "en",
	}
	// Only TotalSeasons == 0 makes this return true
	assert.True(t, s.NeedsMetadataEnrichment("en"))
}

func TestSeries_NeedsMetadataEnrichment_TotalSeasonsOneDoesNotTrigger(t *testing.T) {
	s := &Series{
		SeriesId:      NewSeriesId("123"),
		SchemaVersion: CurrentSchemaVersion,
		TotalSeasons:  1,
		Language:      "",
	}
	// None of the conditions trigger: SchemaVersion is current, total > 0, locale is empty
	assert.False(t, s.NeedsMetadataEnrichment(""))
}

func TestSeries_NeedsMetadataEnrichment_LocaleMismatch(t *testing.T) {
	s := &Series{
		SeriesId:      NewSeriesId("123"),
		SchemaVersion: CurrentSchemaVersion,
		TotalSeasons:  5,
		Language:      "pt-BR",
	}
	// Locale mismatch should trigger enrichment even with valid schema and seasons
	assert.True(t, s.NeedsMetadataEnrichment("en-US"))
}

func TestSeries_NeedsMetadataEnrichment_SchemaOutdated(t *testing.T) {
	s := &Series{
		SeriesId:      NewSeriesId("123"),
		SchemaVersion: CurrentSchemaVersion - 1,
		TotalSeasons:  5,
		Language:      "",
	}
	assert.True(t, s.NeedsMetadataEnrichment(""))
}

func TestSeries_ApplyLocale_Fallback(t *testing.T) {
	s := &Series{
		SeriesId:    NewSeriesId("123"),
		Title:       "Fallback Title",
		Description: "Fallback Desc",
		PosterUrl:   "/fallback.jpg",
		Localized: map[string]LocalizedData{
			"pt-BR": {Title: "B99 PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
		},
	}
	s.ApplyLocale("de-DE")
	assert.Equal(t, "Fallback Title", s.Title)
}
