package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

type Bundle struct {
	locales    map[string]map[string]string
	baseLocale string
}

func New(localeFS fs.FS, patterns ...string) (*Bundle, error) {
	locales := make(map[string]map[string]string)

	for _, pattern := range patterns {
		matches, err := fs.Glob(localeFS, pattern)
		if err != nil {
			return nil, fmt.Errorf("failed to glob locale files: %w", err)
		}
		for _, match := range matches {
			data, err := fs.ReadFile(localeFS, match)
			if err != nil {
				return nil, fmt.Errorf("failed to read locale file %s: %w", match, err)
			}
			var entries map[string]string
			if err := json.Unmarshal(data, &entries); err != nil {
				return nil, fmt.Errorf("failed to unmarshal locale file %s: %w", match, err)
			}
			localeName := strings.TrimSuffix(filepath.Base(match), ".json")
			locales[localeName] = entries
		}
	}

	return &Bundle{locales: locales, baseLocale: "en-US"}, nil
}

func (b *Bundle) T(locale, key string, args ...any) string {
	return b.lookup(locale, key, args...)
}

func (b *Bundle) lookup(locale, key string, args ...any) string {
	if m, ok := b.locales[locale]; ok {
		if text, ok := m[key]; ok {
			return b.format(text, args)
		}
	}

	base := strings.SplitN(locale, "-", 2)[0]
	for code := range b.locales {
		if code == base || strings.HasPrefix(code, base+"-") {
			if m, ok := b.locales[code]; ok {
				if text, ok := m[key]; ok {
					return b.format(text, args)
				}
			}
		}
	}

	if m, ok := b.locales[b.baseLocale]; ok {
		if text, ok := m[key]; ok {
			return b.format(text, args)
		}
	}

	return key
}

func (b *Bundle) format(text string, args []any) string {
	if len(args) == 0 {
		return text
	}
	return fmt.Sprintf(text, args...)
}
