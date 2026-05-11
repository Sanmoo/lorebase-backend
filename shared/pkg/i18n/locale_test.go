package i18n

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseAcceptLanguage_ExactMatch(t *testing.T) {
	locale := ParseAcceptLanguage("pt-BR", "en-US", "pt-BR", "es")
	assert.Equal(t, "pt-BR", locale)
}

func TestParseAcceptLanguage_FallbackToBase(t *testing.T) {
	locale := ParseAcceptLanguage("pt", "en-US", "pt-BR", "es")
	assert.Equal(t, "pt-BR", locale)
}

func TestParseAcceptLanguage_FallbackToEnglish(t *testing.T) {
	locale := ParseAcceptLanguage("de-DE", "en-US", "pt-BR", "es")
	assert.Equal(t, "en-US", locale)
}

func TestParseAcceptLanguage_EmptyReturnsDefault(t *testing.T) {
	locale := ParseAcceptLanguage("", "en-US", "pt-BR", "es")
	assert.Equal(t, "en-US", locale)
}

func TestParseAcceptLanguage_QualityPrecedence(t *testing.T) {
	locale := ParseAcceptLanguage("es;q=0.5, pt-BR;q=1.0, en-US;q=0.8", "en-US", "pt-BR", "es")
	assert.Equal(t, "pt-BR", locale)
}

func TestParseAcceptLanguage_ComplexHeader(t *testing.T) {
	locale := ParseAcceptLanguage("en-US,en;q=0.9,pt-BR;q=0.8,pt;q=0.7", "en-US", "pt-BR", "es")
	assert.Equal(t, "en-US", locale)
}

func TestParseAcceptLanguage_NoSupportedReturnsDefault(t *testing.T) {
	locale := ParseAcceptLanguage("fr-FR,de-DE", "en-US", "pt-BR", "es")
	assert.Equal(t, "en-US", locale)
}

func TestParseAcceptLanguage_ZeroQualitySkipped(t *testing.T) {
	locale := ParseAcceptLanguage("de-DE;q=0, pt-BR;q=1.0", "en-US", "pt-BR", "es")
	assert.Equal(t, "pt-BR", locale)
}

func TestParseAcceptLanguage_MalformedQualityIgnored(t *testing.T) {
	locale := ParseAcceptLanguage("pt-BR;q=abc", "en-US", "pt-BR", "es")
	assert.Equal(t, "pt-BR", locale)
}

func TestParseAcceptLanguage_EmptyPartsIgnored(t *testing.T) {
	locale := ParseAcceptLanguage("pt-BR,,en-US", "en-US", "pt-BR", "es")
	assert.Equal(t, "pt-BR", locale)
}
