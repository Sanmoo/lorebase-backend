package valueobject

type MediaType string

const (
    MediaTypeSeries MediaType = "SERIES"
    MediaTypeMovie  MediaType = "MOVIE"
)

func (m MediaType) IsValid() bool {
    return m == MediaTypeSeries || m == MediaTypeMovie
}

func (m MediaType) String() string { return string(m) }
