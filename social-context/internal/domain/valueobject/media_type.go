package valueobject

type MediaType string

const (
	MediaTypeSeries MediaType = "SERIES"
	MediaTypeMovie  MediaType = "MOVIE"
	MediaTypeGame   MediaType = "GAME"
)

func (m MediaType) IsValid() bool {
	return m == MediaTypeSeries || m == MediaTypeMovie || m == MediaTypeGame
}

func (m MediaType) String() string {
	return string(m)
}
