package i18n

import (
	"sort"
	"strconv"
	"strings"
)

func ParseAcceptLanguage(header string, defaultLocale string, supported ...string) string {
	if header == "" {
		return defaultLocale
	}

	supportedMap := make(map[string]bool, len(supported)+1)
	supportedBase := make(map[string]string)
	for _, l := range supported {
		supportedMap[l] = true
		base := strings.SplitN(l, "-", 2)[0]
		supportedBase[base] = l
	}
	supportedMap[defaultLocale] = true
	defaultBase := strings.SplitN(defaultLocale, "-", 2)[0]
	supportedBase[defaultBase] = defaultLocale

	type acceptLang struct {
		locale  string
		quality float64
	}
	var parsed []acceptLang

	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		quality := 1.0
		if idx := strings.Index(part, ";q="); idx >= 0 {
			q, err := strconv.ParseFloat(part[idx+3:], 64)
			if err == nil {
				quality = q
			}
			part = part[:idx]
		}
		if quality <= 0 {
			continue
		}
		parsed = append(parsed, acceptLang{locale: part, quality: quality})
	}

	sort.Slice(parsed, func(i, j int) bool {
		return parsed[i].quality > parsed[j].quality
	})

	for _, al := range parsed {
		locale := al.locale
		if supportedMap[locale] {
			return locale
		}
		base := strings.SplitN(locale, "-", 2)[0]
		if mapped, ok := supportedBase[base]; ok {
			return mapped
		}
	}

	return defaultLocale
}
