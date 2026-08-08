package valueobject

import "strings"

type MediaType string

const (
	MediaTypeSeries MediaType = "SERIES"
	MediaTypeMovie  MediaType = "MOVIE"
	MediaTypeGame   MediaType = "GAME"
	MediaTypeBook   MediaType = "BOOK"
)

func ParseMediaType(raw string) (MediaType, bool) {
	mediaType := MediaType(strings.ToUpper(strings.TrimSpace(raw)))
	if mediaType.IsValid() {
		return mediaType, true
	}
	return "", false
}

func (m MediaType) IsValid() bool {
	return m == MediaTypeSeries || m == MediaTypeMovie || m == MediaTypeGame || m == MediaTypeBook
}

func (m MediaType) String() string { return string(m) }
